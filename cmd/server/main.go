package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"custom-file-transfer-protocol/internal/server/adapter/in"
	"custom-file-transfer-protocol/internal/server/service"
)

func main() {
	port := flag.Int("port", 0, "Server port (required)")
	flag.Parse()

	if *port == 0 {
		log.Println("Missing required flag: -port")
		flag.PrintDefaults()
		os.Exit(1)
	}

	if *port < 1 || *port > 65535 {
		log.Printf("Port %d is out of range (1-65535)\n", *port)
		os.Exit(1)
	}

	// Инициализация сервисов
	fileService := service.NewFileService()
	transferService := service.NewTransferService()

	// Запуск сервера
	listener := in.NewTCPListener(fmt.Sprintf("0.0.0.0:%d", *port))
	handler := in.NewConnectionHandler(fileService, transferService)

	log.Printf("Server starting on port %d", *port)
	if err := listener.Start(handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
