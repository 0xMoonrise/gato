package pipe

import (
	"io"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/0xMoonrise/gato/internal/config"
	"github.com/0xMoonrise/gato/internal/repl"
	"golang.org/x/term"
)

const (
	keyCtrlSpace  = 0
	keyCtrlC      = 3
	keyCtrlRBrack = 29
	keyEnter      = 13
	keyESC        = 27
	keyBackspace  = 127
	keySpace      = 32
)

type inputState struct {
	commandMode bool
	buffer      []byte
	r           *repl.Repl
}

type Pipe struct {
	c     *config.Config
	state *inputState
	term  *term.State
}

func NewPipe(c *config.Config, term *term.State) *Pipe {

	state := &inputState{}
	state.r = repl.NewRepl(c)

	return &Pipe{
		c:     c,
		state: state,
		term:  term,
	}
}

func (p *Pipe) Start(conn net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		p.readInput(conn)
	}()

	go func() {
		defer wg.Done()
		io.Copy(os.Stdout, conn)
	}()
	wg.Wait()
	conn.Close()
}

func (p *Pipe) readInput(conn net.Conn) {
	buf := make([]byte, 1)

	for {

		if _, err := os.Stdin.Read(buf); err != nil {
			p.c.Log.Errorf("stdin: %v", err)
			return
		}

		switch {
		case buf[0] == keyCtrlSpace:
			p.toggleCommandMode()

		case buf[0] == keyCtrlRBrack && !p.state.commandMode:
			os.Stdout.WriteString("\n\r")
			p.c.Log.Info("Exit sequence detected\r")
			conn.Close()
			return
		case p.state.commandMode:
			p.processCommandKey(buf[0], conn)

		default:
			conn.Write(buf)
		}
	}
}

func (p *Pipe) toggleCommandMode() {
	p.state.commandMode = !p.state.commandMode
	p.state.buffer = nil

	if p.state.commandMode {
		os.Stdout.WriteString("\r\n>>> ")
	} else {
		os.Stdout.WriteString("\r\n")
	}
}

func (p *Pipe) processCommandKey(key byte, conn net.Conn) {
	switch key {
	case keyEnter:
		p.executeCommand(conn)

	case keyESC:
		p.cancelCommand()

	case keyBackspace:
		p.deleteLastChar()

	default:
		if key >= keySpace {
			p.appendChar(key)
		}
	}
}

func (p *Pipe) executeCommand(conn net.Conn) {
	cmd := strings.TrimSpace(string(p.state.buffer))
	os.Stdout.WriteString("\r\n")

	if cmd != "" {
		p.state.r.Handle(cmd, conn)
	}

	p.state.commandMode = false
	p.state.buffer = nil
}

func (p *Pipe) cancelCommand() {
	p.state.commandMode = false
	p.state.buffer = nil
	os.Stdout.WriteString("\r\n")
}

func (p *Pipe) deleteLastChar() {
	if len(p.state.buffer) > 0 {
		p.state.buffer = p.state.buffer[:len(p.state.buffer)-1]
		os.Stdout.WriteString("\b \b")
	}
}

func (p *Pipe) appendChar(char byte) {
	p.state.buffer = append(p.state.buffer, char)
	os.Stdout.WriteString(string(char))
}
