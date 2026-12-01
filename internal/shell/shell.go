package shell

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Shell holds the runtime state and I/O streams for the shell.
type Shell struct {
	in  io.Reader
	out io.Writer
	err io.Writer
}

// New creates a new Shell with the given I/O streams.
func New(in io.Reader, out, errOut io.Writer) *Shell {
	return &Shell{
		in:  in,
		out: out,
		err: errOut,
	}
}

// Run executes the shell REPL loop and returns the exit status code.
func (s *Shell) Run() int {
	reader := bufio.NewReader(s.in)

	for {
		fmt.Fprint(s.out, "$ ")

		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			return 0
		}

		command := strings.TrimRight(line, "\r\n")
		if command != "" {
			fmt.Fprintf(s.out, "%s: command not found\n", command)
		}

		if err != nil {
			return 0
		}
	}
}
