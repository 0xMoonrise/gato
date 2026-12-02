package session

import (
	"errors"
	"io"
	"time"
	"unicode/utf8"
)

const (
	escapeTimeout    = 25 * time.Millisecond
	utf8Timeout      = 25 * time.Millisecond
	keySourceBufSize = 16
)

var errKeyTimeout = errors.New("key read timeout")

type keyEvent struct {
	b   byte
	err error
}

type keySource struct {
	events  chan keyEvent
	pending []byte
}

func newKeySource(r io.Reader) *keySource {
	source := &keySource{events: make(chan keyEvent, keySourceBufSize)}

	go func() {
		buf := make([]byte, 1)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				source.events <- keyEvent{b: buf[0]}
			}
			if err != nil {
				source.events <- keyEvent{err: err}
				close(source.events)
				return
			}
		}
	}()

	return source
}

func (s *keySource) next(timeout time.Duration) (byte, error) {
	if len(s.pending) > 0 {
		b := s.pending[0]
		s.pending = s.pending[1:]
		return b, nil
	}

	if timeout <= 0 {
		event, ok := <-s.events
		if !ok {
			return 0, io.EOF
		}
		return event.b, event.err
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case event, ok := <-s.events:
		if !ok {
			return 0, io.EOF
		}
		return event.b, event.err
	case <-timer.C:
		return 0, errKeyTimeout
	}
}

func (s *keySource) push(b byte) {
	s.pending = append(s.pending, b)
}

type keyKind int

const (
	keyUnknown keyKind = iota
	keyRune
	keyEnter
	keyBackspace
	keyDelete
	keyLeft
	keyRight
	keyUp
	keyDown
	keyHome
	keyEnd
	keyEscape
	keyTab
	keyToggleCommand
	keyForceQuit
	keyCtrlA
	keyCtrlC
	keyCtrlD
	keyCtrlE
	keyCtrlK
	keyCtrlL
	keyCtrlU
	keyCtrlW
)

type key struct {
	kind keyKind
	r    rune
}

func readCommandKey(source *keySource) (key, error) {
	b, err := source.next(0)
	if err != nil {
		return key{}, err
	}

	switch b {
	case 0:
		return key{kind: keyToggleCommand}, nil
	case 1:
		return key{kind: keyCtrlA}, nil
	case 3:
		return key{kind: keyCtrlC}, nil
	case 4:
		return key{kind: keyCtrlD}, nil
	case 5:
		return key{kind: keyCtrlE}, nil
	case 8, 127:
		return key{kind: keyBackspace}, nil
	case 9:
		return key{kind: keyTab}, nil
	case 10, 13:
		return key{kind: keyEnter}, nil
	case 11:
		return key{kind: keyCtrlK}, nil
	case 12:
		return key{kind: keyCtrlL}, nil
	case 21:
		return key{kind: keyCtrlU}, nil
	case 23:
		return key{kind: keyCtrlW}, nil
	case 27:
		return readEscapeSequence(source), nil
	case 29:
		return key{kind: keyForceQuit}, nil
	}

	if b >= 32 && b < 127 {
		return key{kind: keyRune, r: rune(b)}, nil
	}

	if b >= utf8.RuneSelf {
		return readUTF8Rune(source, b)
	}

	return key{kind: keyUnknown}, nil
}

func readEscapeSequence(source *keySource) key {
	next, err := source.next(escapeTimeout)
	if err != nil {
		return key{kind: keyEscape}
	}

	if next != '[' && next != 'O' {
		source.push(next)
		return key{kind: keyEscape}
	}

	first, err := source.next(escapeTimeout)
	if err != nil {
		return key{kind: keyEscape}
	}

	switch first {
	case 'A':
		return key{kind: keyUp}
	case 'B':
		return key{kind: keyDown}
	case 'C':
		return key{kind: keyRight}
	case 'D':
		return key{kind: keyLeft}
	case 'H':
		return key{kind: keyHome}
	case 'F':
		return key{kind: keyEnd}
	}

	if first < '0' || first > '9' {
		return key{kind: keyUnknown}
	}

	params := []byte{first}
	for {
		b, err := source.next(escapeTimeout)
		if err != nil {
			return key{kind: keyEscape}
		}
		if b == '~' {
			break
		}
		if b >= 'A' && b <= 'Z' {
			return key{kind: keyUnknown}
		}
		params = append(params, b)
		if len(params) > keySourceBufSize {
			return key{kind: keyEscape}
		}
	}

	switch params[0] {
	case '1', '7':
		return key{kind: keyHome}
	case '3':
		return key{kind: keyDelete}
	case '4', '8':
		return key{kind: keyEnd}
	default:
		return key{kind: keyUnknown}
	}
}

func readUTF8Rune(source *keySource, first byte) (key, error) {
	length := utf8Length(first)
	if length <= 1 {
		return key{kind: keyUnknown}, nil
	}

	buf := []byte{first}
	for len(buf) < length {
		b, err := source.next(utf8Timeout)
		if err != nil {
			break
		}
		buf = append(buf, b)
	}

	r, _ := utf8.DecodeRune(buf)
	return key{kind: keyRune, r: r}, nil
}

func utf8Length(first byte) int {
	switch {
	case first&0xE0 == 0xC0:
		return 2
	case first&0xF0 == 0xE0:
		return 3
	case first&0xF8 == 0xF0:
		return 4
	default:
		return 1
	}
}
