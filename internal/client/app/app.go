package app

import (
	"fmt"
	"log"

	"custom-file-transfer-protocol/internal/client/adapter/out"
	"custom-file-transfer-protocol/internal/client/cli"
	"custom-file-transfer-protocol/internal/client/service"
)

func Run() {
	args := cli.Parse()

	connector := out.NewTCPConnector(fmt.Sprintf("%s:%d", args.Address, args.Port))
	transferService := service.NewTransferService(connector)

	log.Printf("Starting file transfer: %s", args.File)

	if err := transferService.SendFile(args.File); err != nil {
		log.Printf("Transfer failed: %v", err)
		return
	}

	log.Println("File transferred successfully")
}
