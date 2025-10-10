package service

import (
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"

	"custom-file-transfer-protocol/internal/client/adapter/out"
)

const transferPort = 4444

// TransferService управляет процессом передачи файла
type TransferService struct {
	connector *out.TCPConnector
}

func NewTransferService(connector *out.TCPConnector) *TransferService {
	return &TransferService{connector: connector}
}

// SendFile выполняет полный цикл передачи файла
func (tc *TransferService) SendFile(filePath string) error {
	// Проверяем файл
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("file not found: %w", err)
	}

	if fileInfo.IsDir() {
		return fmt.Errorf("path is a directory, not a file")
	}

	fileName := filepath.Base(filePath)
	fileSize := fileInfo.Size()

	log.Printf("File: %s, Size: %d bytes", fileName, fileSize)

	// Подключаемся к серверу
	if err := tc.connector.Connect(); err != nil {
		return err
	}
	defer func(connector *out.TCPConnector) {
		err := connector.Close()
		if err != nil {
			log.Printf("Failed to close connection: %v", err)
		}
	}(tc.connector)

	log.Println("Connected to server")

	// Шаг 1: Отправляем информацию о файле
	if err := tc.connector.SendFileInfo(fileName, fileSize); err != nil {
		return fmt.Errorf("failed to send file info: %w", err)
	}

	resp, err := tc.connector.ReceiveResponse()
	if err != nil {
		return err
	}

	if resp.Type != "success" {
		return fmt.Errorf("server error: %s", resp.Message)
	}

	// Проверяем, был ли файл переименован
	if resp.FileName != "" {
		log.Printf("Server renamed file: %s -> %s", fileName, resp.FileName)
		fileName = resp.FileName
	}

	// Шаг 2: Создаём слушатель для передачи данных
	localAddr := tc.connector.LocalAddr().(*net.TCPAddr)
	localIP := localAddr.IP.String()

	fileSender := out.NewFileSender(transferPort)
	listener, err := fileSender.StartListener(localIP)
	if err != nil {
		return err
	}
	defer func(listener net.Listener) {
		err := listener.Close()
		if err != nil {
			log.Printf("Failed to close listener: %v", err)
		}
	}(listener)

	log.Printf("Listening for data transfer on %s:%d", localIP, transferPort)

	// Шаг 3: Уведомляем сервер о готовности
	if err := tc.connector.SendStartTransfer(transferPort); err != nil {
		return fmt.Errorf("failed to send start_transfer: %w", err)
	}

	// Извлекаем IP сервера из адреса подключения
	remoteAddr := tc.connector.LocalAddr().String()
	parts := strings.Split(remoteAddr, ":")
	serverIP := parts[0]

	// Если это локальный адрес, используем адрес сервера из connector
	if serverIP == "127.0.0.1" || serverIP == "::1" {
		serverIP = strings.Split(tc.connector.ServerAddr, ":")[0]
	}

	// Шаг 4: Отправляем файл
	log.Println("Sending file data...")
	if err := fileSender.AcceptAndSend(listener, serverIP, filePath); err != nil {
		return fmt.Errorf("failed to send file: %w", err)
	}

	log.Println("File data sent")

	// Шаг 5: Завершаем передачу
	if err := tc.connector.SendEndTransfer(); err != nil {
		return fmt.Errorf("failed to send end_transfer: %w", err)
	}

	resp, err = tc.connector.ReceiveResponse()
	if err != nil {
		return err
	}

	if resp.Type != "success" {
		return fmt.Errorf("server error: %s", resp.Message)
	}

	return nil
}
