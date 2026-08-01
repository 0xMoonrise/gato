package commands

import (
	"net"
	"os"
	"strings"

	"github.com/0xMoonrise/gato/internal/config"
	"github.com/0xMoonrise/gato/internal/transfer"
)

type Repl struct {
	c *config.Config
	t *transfer.Transfer
}

func NewRepl(c *config.Config) *Repl {
	t := transfer.NewTransfer(c)
	return &Repl{
		c: c,
		t: t,
	}
}

func (r Repl) Handle(cmd string, conn net.Conn) {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "get":
		if len(parts) != 2 {
			r.c.Log.FWarning(os.Stderr, "Usage: get <remote_file>\r")
			return
		}

		r.t.GetFile(parts[1], conn)

	case "put":
		if len(parts) != 2 {
			r.c.Log.FWarning(os.Stderr, "Usage: put <local_file>\r")
			return
		}
		r.t.PutFile(parts[1], conn)

	case "help", "?":
		showHelp()

	case "exit", "quit":
		r.c.Log.FInfo(os.Stdout, "Closing connection...\r")
		conn.Close()
		os.Exit(0)

	default:
		r.c.Log.FWarningf(os.Stderr, "Unknown command: %s\r", parts[0])
	}
}

func showHelp() {
	os.Stdout.WriteString("\r\n" +
		"┌─────────────────────────────────────────┐\r\n" +
		"│ Commands:                               │\r\n" +
		"│  get <file>   - Download remote file    │\r\n" +
		"│  put <file>   - Upload local file       │\r\n" +
		"│  help         - Show this help          │\r\n" +
		"│  exit         - Close connection        │\r\n" +
		"├─────────────────────────────────────────┤\r\n" +
		"│ Ctrl+Space    - Enter command mode      │\r\n" +
		"│ Ctrl+]        - Force quit              │\r\n" +
		"│ ESC           - Cancel command          │\r\n" +
		"└─────────────────────────────────────────┘\r\n\r\n")
}
