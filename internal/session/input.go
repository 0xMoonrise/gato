package session

import (
	"bytes"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/0xMoonrise/gato/internal/config"
)

const (
	keyCtrlSpace    = 0
	keyCtrlRBracket = 29
	commandPrompt   = "gato> "
)

type bridge struct {
	cfg         *config.Config
	commandMode atomic.Bool
	commands    *commandHandler
	editor      *lineEditor
	outputMu    sync.Mutex
	output      bytes.Buffer
}

func newBridge(cfg *config.Config) *bridge {
	return &bridge{
		cfg:      cfg,
		commands: newCommandHandler(cfg),
		editor:   newLineEditor(commandPrompt),
	}
}

func (b *bridge) Start(conn net.Conn) {
	source := newKeySource(os.Stdin)
	done := make(chan struct{}, 2)

	go func() {
		defer func() { done <- struct{}{} }()
		b.readInput(conn, source)
	}()

	go func() {
		defer func() { done <- struct{}{} }()
		if _, err := io.Copy(remoteOutput{bridge: b}, conn); err != nil {
			b.cfg.Log.Debugf("connection read: %v\r", err)
		}
	}()

	<-done
	conn.Close()
}

func (b *bridge) readInput(conn net.Conn, source *keySource) {
	for {
		if b.commandMode.Load() {
			key, err := readCommandKey(source)
			if err != nil {
				b.cfg.Log.Errorf("stdin: %v", err)
				return
			}
			if b.handleCommandKey(key, conn) {
				return
			}
			continue
		}

		value, err := source.next(0)
		if err != nil {
			b.cfg.Log.Errorf("stdin: %v", err)
			return
		}

		switch {
		case value == keyCtrlSpace:
			b.enterCommandMode()

		case value == keyCtrlRBracket:
			os.Stdout.WriteString("\n\r")
			b.cfg.Log.Info("Exit sequence detected\r")
			return

		default:
			if _, err := conn.Write([]byte{value}); err != nil {
				b.cfg.Log.Debugf("connection write: %v\r", err)
				return
			}
		}
	}
}

func (b *bridge) enterCommandMode() {
	b.commandMode.Store(true)
	b.editor.reset()
	b.writeLocal("\r\n")
	b.renderPrompt()
}

func (b *bridge) leaveCommandMode() {
	b.commandMode.Store(false)
	b.outputMu.Lock()
	defer b.outputMu.Unlock()

	b.flushOutputLocked(true)
	os.Stdout.WriteString("\r\n")
}

func (b *bridge) handleCommandKey(k key, conn net.Conn) bool {
	redraw := false

	switch k.kind {
	case keyEnter:
		return b.executeCommand(conn)

	case keyToggleCommand:
		b.leaveCommandMode()
		return false

	case keyForceQuit:
		os.Stdout.WriteString("\n\r")
		b.cfg.Log.Info("Exit sequence detected\r")
		return true

	case keyRune:
		b.editor.insert(k.r)
		redraw = true

	case keyBackspace:
		redraw = b.editor.backspace()

	case keyDelete:
		redraw = b.editor.deleteForward()

	case keyLeft:
		redraw = b.editor.moveLeft()

	case keyRight:
		redraw = b.editor.moveRight()

	case keyHome:
		redraw = b.editor.moveHome()

	case keyEnd:
		redraw = b.editor.moveEnd()

	case keyUp:
		redraw = b.editor.historyPrev()

	case keyDown:
		redraw = b.editor.historyNext()

	case keyCtrlA:
		redraw = b.editor.moveHome()

	case keyCtrlE:
		redraw = b.editor.moveEnd()

	case keyCtrlK:
		redraw = b.editor.killToEnd()

	case keyCtrlU:
		redraw = b.editor.killToStart()

	case keyCtrlW:
		redraw = b.editor.deleteWord()

	case keyCtrlL:
		clearScreen(os.Stdout)
		redraw = true

	case keyTab:
		b.completeCommand()

	case keyEscape, keyCtrlC:
		if b.editor.empty() {
			b.leaveCommandMode()
			return false
		}
		b.editor.reset()
		redraw = true

	case keyCtrlD:
		if b.editor.empty() {
			b.leaveCommandMode()
			return false
		}
		redraw = b.editor.deleteForward()
	}

	if redraw {
		b.renderPrompt()
	}

	return false
}

func (b *bridge) executeCommand(conn net.Conn) bool {
	command := strings.TrimSpace(b.editor.value())
	b.writeLocal("\r\n")

	if command == "" {
		b.renderPrompt()
		return false
	}

	b.editor.addHistory(command)

	switch b.commands.Execute(command, conn) {
	case actionExitSession:
		return true

	case actionReturnToShell:
		b.leaveCommandMode()

	default:
		b.editor.reset()
		b.renderPrompt()
	}

	return false
}

func (b *bridge) completeCommand() {
	value := b.editor.value()
	if strings.ContainsAny(value, " \t") {
		return
	}

	matches := matchingCommands(value)
	switch len(matches) {
	case 0:
		return

	case 1:
		b.editor.setValue(matches[0] + " ")
		b.renderPrompt()

	default:
		b.writeLocal("\r\n" + strings.Join(matches, "  ") + "\r\n")
		b.renderPrompt()
	}
}

func (b *bridge) writeLocal(value string) {
	b.outputMu.Lock()
	defer b.outputMu.Unlock()
	os.Stdout.WriteString(value)
}

func (b *bridge) renderPrompt() {
	b.outputMu.Lock()
	defer b.outputMu.Unlock()

	b.flushOutputLocked(true)
	b.editor.render(os.Stdout)
}

func (b *bridge) flushOutputLocked(ensureNewline bool) {
	if b.output.Len() == 0 {
		return
	}

	data := b.output.Bytes()
	os.Stdout.Write(data)
	if ensureNewline && data[len(data)-1] != '\n' && data[len(data)-1] != '\r' {
		os.Stdout.WriteString("\r\n")
	}
	b.output.Reset()
}

type remoteOutput struct {
	bridge *bridge
}

func (w remoteOutput) Write(p []byte) (int, error) {
	b := w.bridge

	b.outputMu.Lock()
	defer b.outputMu.Unlock()

	if b.commandMode.Load() {
		return b.output.Write(p)
	}

	return os.Stdout.Write(p)
}
