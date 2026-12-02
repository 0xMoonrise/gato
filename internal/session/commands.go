package session

import (
	"io"
	"net"
	"os"
	"strings"

	"github.com/0xMoonrise/gato/internal/config"
	"github.com/0xMoonrise/gato/internal/transfer"
)

type commandAction int

const (
	actionContinue commandAction = iota
	actionReturnToShell
	actionExitSession
)

var commandNames = []string{
	"clear",
	"exit",
	"get",
	"help",
	"put",
	"shell",
}

type commandHandler struct {
	cfg   *config.Config
	files *transfer.Transfer
}

func newCommandHandler(cfg *config.Config) *commandHandler {
	return &commandHandler{
		cfg:   cfg,
		files: transfer.NewTransfer(cfg),
	}
}

func (h *commandHandler) Execute(command string, conn net.Conn) commandAction {
	name, argument, hasArgument := strings.Cut(command, " ")
	name = strings.ToLower(strings.TrimSpace(name))
	argument = strings.TrimSpace(argument)

	switch name {
	case "get", "download":
		if !hasArgument || argument == "" {
			h.cfg.Log.FWarning(os.Stderr, "Usage: get <remote_file>\r")
			return actionContinue
		}
		h.files.GetFile(argument, conn)

	case "put", "upload":
		if !hasArgument || argument == "" {
			h.cfg.Log.FWarning(os.Stderr, "Usage: put <local_file>\r")
			return actionContinue
		}
		h.files.PutFile(argument, conn)

	case "shell", "back", "resume":
		h.cfg.Log.FInfo(os.Stdout, "Returning to remote shell...\r")
		return actionReturnToShell

	case "clear", "cls":
		clearScreen(os.Stdout)

	case "help", "?":
		showHelp(os.Stdout)

	case "exit", "quit":
		h.cfg.Log.FInfo(os.Stdout, "Closing connection...\r")
		return actionExitSession

	default:
		h.cfg.Log.FWarningf(os.Stderr, "Unknown command: %s (try 'help')\r", name)
	}

	return actionContinue
}

func matchingCommands(prefix string) []string {
	matches := make([]string, 0, len(commandNames))
	for _, name := range commandNames {
		if strings.HasPrefix(name, prefix) {
			matches = append(matches, name)
		}
	}
	return matches
}

func showHelp(w io.Writer) {
	io.WriteString(w, "\r\n"+
		"Commands:\r\n"+
		"  get, download <file>    Download a remote file\r\n"+
		"  put, upload <file>      Upload a local file\r\n"+
		"  shell, back             Return to the remote shell\r\n"+
		"  clear                   Clear the screen\r\n"+
		"  help                    Show this help\r\n"+
		"  exit, quit              Close the session\r\n"+
		"\r\n"+
		"Keys:\r\n"+
		"  Ctrl+Space              Toggle command mode\r\n"+
		"  Up / Down               Command history\r\n"+
		"  Left / Right            Move the cursor\r\n"+
		"  Home / End              Start or end of line\r\n"+
		"  Tab                     Complete command\r\n"+
		"  Ctrl+A / Ctrl+E         Start or end of line\r\n"+
		"  Ctrl+W                  Delete previous word\r\n"+
		"  Ctrl+U / Ctrl+K         Delete to start or end\r\n"+
		"  Ctrl+C / ESC            Cancel the line\r\n"+
		"  Ctrl+]                  Force quit\r\n\r\n"+
		"Command mode stays active. Use 'shell' or Ctrl+Space to return to the shell.\r\n\r\n")
}
