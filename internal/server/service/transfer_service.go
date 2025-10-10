package service

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"custom-file-transfer-protocol/internal/server/model"
)

const (
	bufferSize    = 32 * 1024 // 32 KB
	clientTimeout = time.Minute
	speedInterval = 1 * time.Second
)

// TransferService управляет передачей данных файла
type TransferService struct{}

func NewTransferService() *TransferService {
	return &TransferService{}
}

// ReceiveFile принимает файл от клиента по TCP
func (s *TransferService) ReceiveFile(clientAddr string, transferPort int, session *model.Session) error {
	// Подключаемся к клиенту
	addr := fmt.Sprintf("%s:%d", clientAddr, transferPort)
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to client: %w", err)
	}
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			log.Printf("Failed to close connection: %v", err)
		}
	}(conn)

	// Открываем файл для записи
	file, err := os.OpenFile(session.FilePath, os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Printf("Failed to close file: %v", err)
		}
	}(file)

	// Запускаем мониторинг скорости
	speedMonitor := newSpeedMonitor(session)
	speedMonitor.start()
	defer speedMonitor.stop()

	// Читаем данные
	buffer := make([]byte, bufferSize)
	for session.ReceivedSize < session.ExpectedSize {
		err := conn.SetReadDeadline(time.Now().Add(clientTimeout))
		if err != nil {
			return err
		}

		n, err := conn.Read(buffer)
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to read data: %w", err)
		}

		if _, err := file.Write(buffer[:n]); err != nil {
			return fmt.Errorf("failed to write to file: %w", err)
		}

		session.ReceivedSize += int64(n)
	}

	// Финальный отчёт о скорости
	speedMonitor.reportFinal()

	return nil
}

// speedMonitor отслеживает скорость передачи
type speedMonitor struct {
	session  *model.Session
	ticker   *time.Ticker
	done     chan bool
	lastSize int64
	lastTime time.Time
}

func newSpeedMonitor(session *model.Session) *speedMonitor {
	return &speedMonitor{
		session:  session,
		ticker:   time.NewTicker(speedInterval),
		done:     make(chan bool),
		lastSize: 0,
		lastTime: time.Now(),
	}
}

func (sm *speedMonitor) start() {
	go func() {
		for {
			select {
			case <-sm.ticker.C:
				sm.report()
			case <-sm.done:
				return
			}
		}
	}()
}

func (sm *speedMonitor) stop() {
	sm.ticker.Stop()
	sm.done <- true
}

func (sm *speedMonitor) report() {
	now := time.Now()
	elapsed := now.Sub(sm.lastTime).Seconds()
	totalElapsed := now.Sub(sm.session.StartTime).Seconds()

	if elapsed == 0 {
		return
	}

	// Мгновенная скорость
	instantSpeed := float64(sm.session.ReceivedSize-sm.lastSize) / elapsed

	// Средняя скорость за всю сессию
	avgSpeed := float64(sm.session.ReceivedSize) / totalElapsed

	log.Printf("[%s] Instant: %s | Average: %s | Progress: %d/%d bytes",
		sm.session.ClientAddr,
		formatSpeed(instantSpeed),
		formatSpeed(avgSpeed),
		sm.session.ReceivedSize,
		sm.session.ExpectedSize,
	)

	sm.lastSize = sm.session.ReceivedSize
	sm.lastTime = now
}

func (sm *speedMonitor) reportFinal() {
	totalElapsed := time.Since(sm.session.StartTime).Seconds()
	avgSpeed := float64(sm.session.ReceivedSize) / totalElapsed

	log.Printf("[%s] Transfer complete | Average speed: %s | Total: %d bytes in %.2fs",
		sm.session.ClientAddr,
		formatSpeed(avgSpeed),
		sm.session.ReceivedSize,
		totalElapsed,
	)
}

func formatSpeed(bytesPerSec float64) string {
	switch {
	case bytesPerSec < 1024:
		return fmt.Sprintf("%.2f B/s", bytesPerSec)
	case bytesPerSec < 1024*1024:
		return fmt.Sprintf("%.2f KB/s", bytesPerSec/1024)
	case bytesPerSec < 1024*1024*1024:
		return fmt.Sprintf("%.2f MB/s", bytesPerSec/(1024*1024))
	default:
		return fmt.Sprintf("%.2f GB/s", bytesPerSec/(1024*1024*1024))
	}
}
