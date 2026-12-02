package session

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"

	"github.com/0xMoonrise/gato/internal/config"
	"golang.org/x/term"
)

const (
	echoDrainTimeout = 200 * time.Millisecond
	recipeDelay      = 500 * time.Millisecond
	promptDelay      = 100 * time.Millisecond
	fallbackCols     = 80
	fallbackRows     = 24
)

func handle(conn net.Conn, cfg *config.Config) {
	defer conn.Close()

	cols, rows := terminalSize(cfg)
	cfg.Log.Infof("configuring shell with size: %dx%d", cols, rows)

	if err := sendAndDrain(conn, setupScript(cfg)); err != nil {
		cfg.Log.Errorf("failed to send shell recipe: %v", err)
		return
	}

	time.Sleep(recipeDelay)

	sttyCommand := fmt.Sprintf("stty rows %d columns %d\n", rows, cols)
	if err := sendAndDrain(conn, []byte(sttyCommand)); err != nil {
		cfg.Log.Errorf("failed to send stty command: %v", err)
		return
	}

	time.Sleep(promptDelay)

	if _, err := conn.Write([]byte("\n")); err != nil {
		cfg.Log.Errorf("failed to send newline: %v", err)
		return
	}

	time.Sleep(promptDelay)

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

	newBridge(cfg).Start(conn)

	cfg.Log.Info("connection terminated, exiting...\r")
}

func terminalSize(cfg *config.Config) (int, int) {
	cols, rows, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		cfg.Log.Warningf("couldn't get terminal size: %s", err.Error())
		return fallbackCols, fallbackRows
	}
	return cols, rows
}

func sendAndDrain(conn net.Conn, data []byte) error {
	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	if err := conn.SetReadDeadline(time.Now().Add(echoDrainTimeout)); err != nil {
		return fmt.Errorf("set deadline: %w", err)
	}
	defer conn.SetReadDeadline(time.Time{})

	_, err := io.Copy(io.Discard, conn)
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}

	return nil
}

func setupScript(cfg *config.Config) []byte {
	items := cfg.Shell.Recipe
	cfg.Log.Debug("setting up shell recipe:")
	for _, item := range items {
		cfg.Log.Debug(item)
	}

	return []byte(strings.Join(items, ";") + "\r\n")
}
