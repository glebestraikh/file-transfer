package cli

import (
	"flag"
	"fmt"
	"net"
	"os"
)

type CliArgs struct {
	Address string
	Port    int
	File    string
}

func Parse() *CliArgs {
	addr := flag.String("address", "", "Server address (required)")
	port := flag.Int("port", 0, "Server port (required)")
	file := flag.String("file", "", "File path to transfer (required)")
	flag.Parse()

	if *addr == "" || *port == 0 || *file == "" {
		fmt.Println("Missing required flags: -address, -port, -file")
		flag.PrintDefaults()
		os.Exit(1)
	}

	if _, err := net.ResolveIPAddr("ip", *addr); err != nil {
		fmt.Printf("Invalid IP address: %s\n", *addr)
		os.Exit(1)
	}

	if *port < 1 || *port > 65535 {
		fmt.Printf("Port %d is out of range (1-65535)\n", *port)
		os.Exit(1)
	}

	return &CliArgs{
		Address: *addr,
		Port:    *port,
		File:    *file,
	}
}
