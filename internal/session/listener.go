package session

import (
	"fmt"
	"net"
	"os"

	"github.com/0xMoonrise/gato/internal/config"
	"golang.org/x/term"
)

func Serve(cfg *config.Config) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("stdin is not a terminal")
	}

	addr := net.JoinHostPort(cfg.Listener.Host, cfg.Listener.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	defer ln.Close()

	cfg.Log.Infof("Listening on %s", addr)
	conn, err := ln.Accept()
	if err != nil {
		return fmt.Errorf("accept connection: %w", err)
	}

	cfg.Log.Infof("New connection from %s", conn.RemoteAddr())
	handle(conn, cfg)

	return nil
}
