package pipe

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"

	"github.com/0xMoonrise/gato/internal/commands"
)

const (
	keyCtrlSpace  = 0
	keyCtrlRBrack = 29
	keyEnter      = 13
	keyESC        = 27
	keyBackspace  = 127
	keySpace      = 32
)

type inputState struct {
	commandMode bool
	buffer      []byte
}

func Start(conn net.Conn) {
	done := make(chan struct{})
	state := &inputState{}

	go func() {
		defer close(done)
		readInput(conn, state)
	}()

	go func() {
		defer close(done)
		io.Copy(os.Stdout, conn)
	}()

	<-done
	conn.Close()
}

func readInput(conn net.Conn, state *inputState) {
	buf := make([]byte, 1)

	for {

		if _, err := os.Stdin.Read(buf); err != nil {
			return
		}

		switch {
		case buf[0] == keyCtrlSpace:
			toggleCommandMode(state)

		case buf[0] == keyCtrlRBrack && !state.commandMode:
			log.Println("Exit sequence detected")
			return

		case state.commandMode:
			processCommandKey(buf[0], conn, state)

		default:
			conn.Write(buf)
		}
	}
}

func toggleCommandMode(state *inputState) {
	state.commandMode = !state.commandMode
	state.buffer = nil

	if state.commandMode {
		fmt.Fprintf(os.Stderr, "\r\n>>> ")
	} else {
		fmt.Fprintf(os.Stderr, "\r\n")
	}
}

func processCommandKey(key byte, conn net.Conn, state *inputState) {
	switch key {
	case keyEnter:
		executeCommand(conn, state)

	case keyESC:
		cancelCommand(state)

	case keyBackspace:
		deleteLastChar(state)

	default:
		if key >= keySpace {
			appendChar(key, state)
		}
	}
}

func executeCommand(conn net.Conn, state *inputState) {
	cmd := strings.TrimSpace(string(state.buffer))
	fmt.Fprintf(os.Stderr, "\r\n")

	if cmd != "" {
		commands.Handle(cmd, conn)
	}

	state.commandMode = false
	state.buffer = nil
}

func cancelCommand(state *inputState) {
	state.commandMode = false
	state.buffer = nil
	fmt.Fprintf(os.Stderr, "\r\n")
}

func deleteLastChar(state *inputState) {
	if len(state.buffer) > 0 {
		state.buffer = state.buffer[:len(state.buffer)-1]
		fmt.Fprintf(os.Stderr, "\b \b")
	}
}

func appendChar(char byte, state *inputState) {
	state.buffer = append(state.buffer, char)
	fmt.Fprintf(os.Stderr, "%c", char)
}
