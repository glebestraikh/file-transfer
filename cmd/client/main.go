package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"

	"custom-file-transfer-protocol/internal/client/adapter/out"
	"custom-file-transfer-protocol/internal/client/service"
)

func main() {
	addr := flag.String("address", "", "Server address (required)")
	port := flag.Int("port", 0, "Server port (required)")
	file := flag.String("file", "", "File path to transfer (required)")
	flag.Parse()

	if *addr == "" || *port == 0 || *file == "" {
		log.Println("Missing required flags: -address, -port, -file")
		flag.PrintDefaults()
		os.Exit(1)
	}

	if _, err := net.ResolveIPAddr("ip", *addr); err != nil {
		log.Printf("Invalid IP address: %s", *addr)
		os.Exit(1)
	}

	if *port < 1 || *port > 65535 {
		log.Printf("Port %d is out of range (1-65535)\n", *port)
		os.Exit(1)
	}

	connector := out.NewTCPConnector(fmt.Sprintf("%s:%d", *addr, *port))

	transferService := service.NewTransferService(connector)

	// Отправка файла
	log.Printf("Starting file transfer: %s", *file)
	if err := transferService.SendFile(*file); err != nil {
		log.Printf("Transfer failed: %v", err)
		os.Exit(1)
	}

	log.Println("File transferred successfully")
}
