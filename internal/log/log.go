package log

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARNING
	ERROR
)

const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
)

type Logger struct {
	Level  Level
	logger *log.Logger
}

func NewLogger(level Level) *Logger {
	return &Logger{
		Level:  level,
		logger: log.New(os.Stdout, "", log.Ldate|log.Ltime),
	}
}

func (l *Logger) ChangeLevel(level Level) {
	l.Level = level
}

func (l *Logger) format(w io.Writer, level Level, color, msg string) {
	if level >= l.Level {
		timestamp := time.Now().Format("2006/01/02 15:04:05")
		fmt.Fprintf(w, "%s[%-*s]%s %s %s\n",
			color,
			7,
			level.String(),
			colorReset,
			timestamp,
			msg,
		)
	}
}

func (l *Logger) Debug(msg any) {
	l.format(os.Stdout, DEBUG, colorCyan, fmt.Sprint(msg))
}

func (l *Logger) Info(msg any) {
	l.format(os.Stdout, INFO, colorGreen, fmt.Sprint(msg))
}

func (l *Logger) Warning(msg any) {
	l.format(os.Stdout, WARNING, colorYellow, fmt.Sprint(msg))
}

func (l *Logger) Error(msg any) {
	l.format(os.Stderr, ERROR, colorRed, fmt.Sprint(msg))
}

func (l *Logger) Debugf(format string, args ...any) {
	l.format(os.Stdout, DEBUG, colorCyan, fmt.Sprintf(format, args...))
}

func (l *Logger) Infof(format string, args ...any) {
	l.format(os.Stdout, INFO, colorGreen, fmt.Sprintf(format, args...))
}

func (l *Logger) Warningf(format string, args ...any) {
	l.format(os.Stdout, WARNING, colorYellow, fmt.Sprintf(format, args...))
}

func (l *Logger) Errorf(format string, args ...any) {
	l.format(os.Stderr, ERROR, colorRed, fmt.Sprintf(format, args...))
}

func (l *Logger) FDebug(w io.Writer, msg any) {
	l.format(w, DEBUG, colorCyan, fmt.Sprint(msg))
}

func (l *Logger) FInfo(w io.Writer, msg any) {
	l.format(w, INFO, colorGreen, fmt.Sprint(msg))
}

func (l *Logger) FWarning(w io.Writer, msg any) {
	l.format(w, WARNING, colorYellow, fmt.Sprint(msg))
}

func (l *Logger) FError(w io.Writer, msg any) {
	l.format(w, ERROR, colorRed, fmt.Sprint(msg))
}

func (l *Logger) FDebugf(w io.Writer, format string, args ...any) {
	l.format(w, DEBUG, colorCyan, fmt.Sprintf(format, args...))
}

func (l *Logger) FInfof(w io.Writer, format string, args ...any) {
	l.format(w, INFO, colorGreen, fmt.Sprintf(format, args...))
}

func (l *Logger) FWarningf(w io.Writer, format string, args ...any) {
	l.format(w, WARNING, colorYellow, fmt.Sprintf(format, args...))
}

func (l *Logger) FErrorf(w io.Writer, format string, args ...any) {
	l.format(w, ERROR, colorRed, fmt.Sprintf(format, args...))
}

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARNING:
		return "WARNING"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}
