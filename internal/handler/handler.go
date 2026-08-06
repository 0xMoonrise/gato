package handler

import (
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/0xMoonrise/gato/internal/config"
	"github.com/0xMoonrise/gato/internal/pipe"
	"golang.org/x/term"
)

func Handle(conn net.Conn, cfg *config.Config) {
	defer conn.Close()
	defer os.Exit(0)

	cols, rows, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		cfg.Log.Warningf("Warning: couldn't get terminal size: %s", err.Error())
		cols, rows = 80, 24
	}

	cfg.Log.Infof("Configuring shell with size: %dx%d", cols, rows)
	conn.Write(recipe(cfg))
	time.Sleep(500 * time.Millisecond)

	sttyCmd := fmt.Sprintf("stty rows %d columns %d\n", rows, cols)
	conn.Write([]byte(sttyCmd))
	time.Sleep(100 * time.Millisecond)

	//conn.Write([]byte("clear\n"))
	//time.Sleep(100 * time.Millisecond)

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		cfg.Log.Errorf("Error setting raw mode: %v", err)
		return
	}

	defer term.Restore(int(os.Stdin.Fd()), oldState)

	pipe := pipe.NewPipe(cfg)
	pipe.Start(conn)

	cfg.Log.Info("Connection terminated, exiting...")
}

func recipe(cfg *config.Config) []byte {
	items := cfg.Shell.Recipe
	cfg.Log.Debug(items)
	return []byte(strings.Join(items, ";") + "\n\r")
}
