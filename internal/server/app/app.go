package app

import (
	"fmt"
	"log"

	"custom-file-transfer-protocol/internal/server/adapter/in"
	"custom-file-transfer-protocol/internal/server/cli"
	"custom-file-transfer-protocol/internal/server/service"
)

func Run() {
	args := cli.Parse()

	// Инициализация сервисов
	fileService := service.NewFileService()
	transferService := service.NewTransferService()

	// Создаём TCP-слушатель и обработчик
	listener := in.NewTCPListener(fmt.Sprintf("0.0.0.0:%d", args.Port))
	handler := in.NewConnectionHandler(fileService, transferService)

	log.Printf("Server starting on port %d", args.Port)
	if err := listener.Start(handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
