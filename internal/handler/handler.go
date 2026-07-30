package handler

import (
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/0xMoonrise/gato/internal/pipe"
	"golang.org/x/term"
)

func Handle(conn net.Conn) {
	defer conn.Close()
	defer os.Exit(0)

	cols, rows, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		log.Printf("Warning: couldn't get terminal size: %v", err)
		cols, rows = 80, 24
	}

	log.Printf("Configuring shell with size: %dx%d", cols, rows)

	conn.Write([]byte("python3 -c \"import pty, os; os.environ['TERM']='xterm-256color'; pty.spawn('/bin/bash')\"\n"))
	time.Sleep(500 * time.Millisecond)

	sttyCmd := fmt.Sprintf("stty rows %d columns %d\n", rows, cols)
	conn.Write([]byte(sttyCmd))
	time.Sleep(100 * time.Millisecond)

	conn.Write([]byte("clear\n"))
	time.Sleep(100 * time.Millisecond)

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		log.Printf("Error setting raw mode: %v", err)
		return
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	pipe.Start(conn)
	log.Println("Connection terminated, exiting...")
}
