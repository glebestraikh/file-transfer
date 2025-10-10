package in

import (
	"log"
	"net"
)

// TCPListener слушает входящие TCP соединения
type TCPListener struct {
	addr string
}

func NewTCPListener(addr string) *TCPListener {
	return &TCPListener{addr: addr}
}

// Start начинает принимать соединения
func (l *TCPListener) Start(handler *ConnectionHandler) error {
	listener, err := net.Listen("tcp", l.addr)
	if err != nil {
		return err
	}
	defer func(listener net.Listener) {
		err := listener.Close()
		if err != nil {
			log.Printf("Failed to close listener: %v", err)
		}
	}(listener)

	log.Printf("Listening on %s", l.addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		log.Printf("Accepted connection from %s", conn.RemoteAddr())
		go handler.Handle(conn)
	}
}
