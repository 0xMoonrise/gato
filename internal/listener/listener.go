package listener

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/0xMoonrise/gato/internal/handler"
	"golang.org/x/term"
)

func Listen(host, port string) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("stdin is not a terminal")
	}

	addr := net.JoinHostPort(host, port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	log.Printf("Listening on %s", addr)

	conn, err := ln.Accept()
	if err != nil {
		return fmt.Errorf("accept error: %w", err)
	}

	log.Printf("New connection from %s", conn.RemoteAddr())
	handler.Handle(conn)

	return nil
}
