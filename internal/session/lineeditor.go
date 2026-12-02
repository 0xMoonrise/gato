package session

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

type lineEditor struct {
	prompt       string
	buffer       []rune
	cursor       int
	history      []string
	historyIndex int
	draft        []rune
}

func newLineEditor(prompt string) *lineEditor {
	return &lineEditor{
		prompt:       prompt,
		historyIndex: 0,
	}
}

func (e *lineEditor) reset() {
	e.buffer = nil
	e.cursor = 0
	e.historyIndex = len(e.history)
	e.draft = nil
}

func (e *lineEditor) value() string {
	return string(e.buffer)
}

func (e *lineEditor) setValue(value string) {
	e.buffer = []rune(value)
	e.cursor = len(e.buffer)
}

func (e *lineEditor) empty() bool {
	return len(e.buffer) == 0
}

func (e *lineEditor) insert(r rune) {
	e.buffer = append(e.buffer, 0)
	copy(e.buffer[e.cursor+1:], e.buffer[e.cursor:])
	e.buffer[e.cursor] = r
	e.cursor++
}

func (e *lineEditor) backspace() bool {
	if e.cursor == 0 {
		return false
	}
	e.buffer = append(e.buffer[:e.cursor-1], e.buffer[e.cursor:]...)
	e.cursor--
	return true
}

func (e *lineEditor) deleteForward() bool {
	if e.cursor >= len(e.buffer) {
		return false
	}
	e.buffer = append(e.buffer[:e.cursor], e.buffer[e.cursor+1:]...)
	return true
}

func (e *lineEditor) moveLeft() bool {
	if e.cursor == 0 {
		return false
	}
	e.cursor--
	return true
}

func (e *lineEditor) moveRight() bool {
	if e.cursor >= len(e.buffer) {
		return false
	}
	e.cursor++
	return true
}

func (e *lineEditor) moveHome() bool {
	if e.cursor == 0 {
		return false
	}
	e.cursor = 0
	return true
}

func (e *lineEditor) moveEnd() bool {
	if e.cursor == len(e.buffer) {
		return false
	}
	e.cursor = len(e.buffer)
	return true
}

func (e *lineEditor) killToStart() bool {
	if e.cursor == 0 {
		return false
	}
	e.buffer = append([]rune(nil), e.buffer[e.cursor:]...)
	e.cursor = 0
	return true
}

func (e *lineEditor) killToEnd() bool {
	if e.cursor >= len(e.buffer) {
		return false
	}
	e.buffer = e.buffer[:e.cursor]
	return true
}

func (e *lineEditor) deleteWord() bool {
	if e.cursor == 0 {
		return false
	}

	start := e.cursor
	for start > 0 && unicode.IsSpace(e.buffer[start-1]) {
		start--
	}
	for start > 0 && !unicode.IsSpace(e.buffer[start-1]) {
		start--
	}

	e.buffer = append(e.buffer[:start], e.buffer[e.cursor:]...)
	e.cursor = start
	return true
}

func (e *lineEditor) historyPrev() bool {
	if len(e.history) == 0 || e.historyIndex == 0 {
		return false
	}

	if e.historyIndex == len(e.history) {
		e.draft = append([]rune(nil), e.buffer...)
	}

	e.historyIndex--
	e.buffer = []rune(e.history[e.historyIndex])
	e.cursor = len(e.buffer)
	return true
}

func (e *lineEditor) historyNext() bool {
	if e.historyIndex >= len(e.history) {
		return false
	}

	e.historyIndex++
	if e.historyIndex == len(e.history) {
		e.buffer = append([]rune(nil), e.draft...)
	} else {
		e.buffer = []rune(e.history[e.historyIndex])
	}
	e.cursor = len(e.buffer)
	return true
}

func (e *lineEditor) addHistory(command string) {
	command = strings.TrimSpace(command)
	if command == "" {
		return
	}

	if len(e.history) == 0 || e.history[len(e.history)-1] != command {
		e.history = append(e.history, command)
	}

	e.historyIndex = len(e.history)
	e.draft = nil
}

func (e *lineEditor) render(w io.Writer) {
	fmt.Fprintf(w, "\r\x1b[K%s%s", e.prompt, string(e.buffer))
	if remaining := len(e.buffer) - e.cursor; remaining > 0 {
		fmt.Fprintf(w, "\x1b[%dD", remaining)
	}
}

func clearScreen(w io.Writer) {
	io.WriteString(w, "\x1b[2J\x1b[H")
}
