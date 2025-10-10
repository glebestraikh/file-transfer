package out

import (
	"fmt"
	"io"
	"net"
	"os"
)

const bufferSize = 32 * 1024 // 32 KB

// FileSender отправляет содержимое файла по сети
type FileSender struct {
	listenPort int
}

func NewFileSender(port int) *FileSender {
	return &FileSender{listenPort: port}
}

// StartListener создаёт слушатель для входящего соединения от сервера
func (s *FileSender) StartListener(localIP string) (net.Listener, error) {
	addr := fmt.Sprintf("%s:%d", localIP, s.listenPort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to start listener: %w", err)
	}
	return listener, nil
}

// AcceptAndSend принимает соединение от сервера и отправляет файл
func (s *FileSender) AcceptAndSend(listener net.Listener, serverIP string, filePath string) error {
	// Ожидаем соединение от сервера
	conn, err := listener.Accept()
	if err != nil {
		return fmt.Errorf("failed to accept connection: %w", err)
	}
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			fmt.Printf("Failed to close connection: %v\n", err)
		}
	}(conn)

	// Проверяем, что подключился именно сервер
	remoteIP := conn.RemoteAddr().(*net.TCPAddr).IP.String()
	if remoteIP != serverIP {
		return fmt.Errorf("unexpected connection from %s, expected %s", remoteIP, serverIP)
	}

	// Открываем файл
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Printf("Failed to close file: %v\n", err)
		}
	}(file)

	// Отправляем данные
	buffer := make([]byte, bufferSize)
	for {
		n, err := file.Read(buffer)
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to read file: %w", err)
		}

		if _, err := conn.Write(buffer[:n]); err != nil {
			return fmt.Errorf("failed to send data: %w", err)
		}
	}

	return nil
}
