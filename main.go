package main

import (
	"os"

	"github.com/0xMoonrise/gato/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
