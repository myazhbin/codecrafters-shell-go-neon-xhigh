package main

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/internal/shell"
)

func main() {
	s := shell.New(os.Stdin, os.Stdout, os.Stderr)
	os.Exit(s.Run())
}
