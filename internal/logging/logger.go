package logging

import (
	"fmt"
	"io"
	"os"
	"time"
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarning
	LevelError
)

const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
)

type Logger struct {
	Level Level
}

func NewLogger(level Level) *Logger {
	return &Logger{Level: level}
}

func (l *Logger) SetLevel(level Level) {
	l.Level = level
}

func (l *Logger) emit(w io.Writer, level Level, format string, args ...any) {
	if level < l.Level {
		return
	}

	fmt.Fprintf(w, "[%s] [%s%s%s] %s\n",
		time.Now().Format("15:04:05"),
		level.color(),
		level.String(),
		colorReset,
		fmt.Sprintf(format, args...),
	)
}

func (l *Logger) Debug(msg any) {
	l.emit(os.Stdout, LevelDebug, "%s", msg)
}

func (l *Logger) Info(msg any) {
	l.emit(os.Stdout, LevelInfo, "%s", msg)
}

func (l *Logger) Warning(msg any) {
	l.emit(os.Stdout, LevelWarning, "%s", msg)
}

func (l *Logger) Error(msg any) {
	l.emit(os.Stderr, LevelError, "%s", msg)
}

func (l *Logger) Debugf(format string, args ...any) {
	l.emit(os.Stdout, LevelDebug, format, args...)
}

func (l *Logger) Infof(format string, args ...any) {
	l.emit(os.Stdout, LevelInfo, format, args...)
}

func (l *Logger) Warningf(format string, args ...any) {
	l.emit(os.Stdout, LevelWarning, format, args...)
}

func (l *Logger) Errorf(format string, args ...any) {
	l.emit(os.Stderr, LevelError, format, args...)
}

func (l *Logger) FDebug(w io.Writer, msg any) {
	l.emit(w, LevelDebug, "%s", msg)
}

func (l *Logger) FInfo(w io.Writer, msg any) {
	l.emit(w, LevelInfo, "%s", msg)
}

func (l *Logger) FWarning(w io.Writer, msg any) {
	l.emit(w, LevelWarning, "%s", msg)
}

func (l *Logger) FError(w io.Writer, msg any) {
	l.emit(w, LevelError, "%s", msg)
}

func (l *Logger) FDebugf(w io.Writer, format string, args ...any) {
	l.emit(w, LevelDebug, format, args...)
}

func (l *Logger) FInfof(w io.Writer, format string, args ...any) {
	l.emit(w, LevelInfo, format, args...)
}

func (l *Logger) FWarningf(w io.Writer, format string, args ...any) {
	l.emit(w, LevelWarning, format, args...)
}

func (l *Logger) FErrorf(w io.Writer, format string, args ...any) {
	l.emit(w, LevelError, format, args...)
}

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarning:
		return "WARNING"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

func (l Level) color() string {
	switch l {
	case LevelDebug:
		return colorCyan
	case LevelInfo:
		return colorGreen
	case LevelWarning:
		return colorYellow
	case LevelError:
		return colorRed
	default:
		return colorReset
	}
}
