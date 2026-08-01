package listener

import (
	"fmt"
	"net"
	"os"

	"github.com/0xMoonrise/gato/internal/config"
	"github.com/0xMoonrise/gato/internal/handler"
	"golang.org/x/term"
)

func Listen(cfg *config.Config) error {

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("stdin is not a terminal")
	}

	addr := net.JoinHostPort(cfg.Listener.Host, cfg.Listener.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	cfg.Log.Infof("Listening on %s", addr)
	conn, err := ln.Accept()
	if err != nil {
		return fmt.Errorf("accept error: %w", err)
	}

	cfg.Log.Infof("New connection from %s", conn.RemoteAddr())
	handler.Handle(conn, cfg)

	return nil
}
