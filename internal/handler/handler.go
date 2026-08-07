package handler

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"

	"github.com/0xMoonrise/gato/internal/config"
	"github.com/0xMoonrise/gato/internal/pipe"
	"golang.org/x/term"
)

func writeNoEcho(conn net.Conn, cmd string) error {
	if _, err := conn.Write([]byte(cmd)); err != nil {
		return fmt.Errorf("write failed: %w", err)
	}

	conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	defer conn.SetReadDeadline(time.Time{})

	_, err := io.ReadAll(conn)

	if err, ok := err.(net.Error); ok && err.Timeout() {
		return nil
	}

	if err != nil {
		return fmt.Errorf("read failed: %w", err)
	}

	return nil
}

func Handle(conn net.Conn, cfg *config.Config) {
	defer conn.Close()

	cols, rows, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		cfg.Log.Warningf("couldn't get terminal size: %s", err.Error())
		cols, rows = 80, 24
	}

	cfg.Log.Infof("configuring shell with size: %dx%d", cols, rows)

	if err := writeNoEcho(conn, string(recipe(cfg))); err != nil {
		cfg.Log.Errorf("failed to send recipe: %v", err)
		return
	}

	time.Sleep(500 * time.Millisecond)
	sttyCmd := fmt.Sprintf("stty rows %d columns %d\n", rows, cols)
	if err := writeNoEcho(conn, sttyCmd); err != nil {
		cfg.Log.Errorf("failed to send stty command: %v", err)
		return
	}

	time.Sleep(100 * time.Millisecond)

	if _, err := conn.Write([]byte("\n")); err != nil {
		cfg.Log.Errorf("failed to send newline: %v", err)
		return
	}

	time.Sleep(100 * time.Millisecond)

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		cfg.Log.Errorf("failed to set raw mode: %v", err)
		return
	}

	defer func() {
		cfg.Log.Debug("restoring term\r")
		if err := term.Restore(int(os.Stdin.Fd()), oldState); err != nil {
			cfg.Log.Errorf("failed to restore terminal: %v", err)
		}
	}()
	pipe := pipe.NewPipe(cfg, oldState)
	pipe.Start(conn)

	cfg.Log.Info("connection terminated, exiting...\r")
}

func recipe(cfg *config.Config) []byte {
	items := cfg.Shell.Recipe
	cfg.Log.Debug("setting up recipe:")
	for _, item := range items {
		cfg.Log.Debug(item)
	}

	return []byte(strings.Join(items, ";") + "\r\n")
}
