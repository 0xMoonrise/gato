package commands

import (
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/0xMoonrise/gato/internal/transfer"
)

func Handle(cmd string, conn net.Conn) {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "get":
		if len(parts) != 2 {
			fmt.Fprintf(os.Stderr, "\r\n[WARNING] Usage: get <remote_file>\r\n")
			return
		}
		transfer.GetFile(parts[1], conn)

	case "put":
		if len(parts) != 2 {
			fmt.Fprintf(os.Stderr, "\r\n[WARNING] Usage: put <local_file>\r\n")
			return
		}
		transfer.PutFile(parts[1], conn)

	case "help", "?":
		showHelp()

	case "exit", "quit":
		fmt.Fprintf(os.Stderr, "\r\n[INFO] Closing connection...\r\n")
		conn.Close()
		os.Exit(0)

	default:
		fmt.Fprintf(os.Stderr, "\r\n[WARNING] Unknown command: %s\r\n", parts[0])
	}
}

func showHelp() {
	fmt.Fprintf(os.Stderr, "\r\n"+
		"┌─────────────────────────────────────────┐\r\n"+
		"│ Commands:                               │\r\n"+
		"│  get <file>   - Download remote file    │\r\n"+
		"│  put <file>   - Upload local file       │\r\n"+
		"│  help         - Show this help          │\r\n"+
		"│  exit         - Close connection        │\r\n"+
		"├─────────────────────────────────────────┤\r\n"+
		"│ Ctrl+Space    - Enter command mode      │\r\n"+
		"│ Ctrl+]        - Force quit              │\r\n"+
		"│ ESC           - Cancel command          │\r\n"+
		"└─────────────────────────────────────────┘\r\n\r\n")
}
