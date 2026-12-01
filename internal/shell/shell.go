package shell

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Shell holds the runtime state and I/O streams for the shell.
type Shell struct {
	in         io.Reader
	out        io.Writer
	err        io.Writer
	builtins   map[string]builtinFunc
	shouldExit bool
	exitCode   int
}

// New creates a new Shell with the given I/O streams.
func New(in io.Reader, out, errOut io.Writer) *Shell {
	s := &Shell{
		in:  in,
		out: out,
		err: errOut,
	}
	s.initBuiltins()
	return s
}

// Run executes the shell REPL loop and returns the exit status code.
func (s *Shell) Run() int {
	reader := bufio.NewReader(s.in)

	for {
		fmt.Fprint(s.out, "$ ")

		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			return s.exitCode
		}

		trimmed := strings.TrimRight(line, "\r\n")
		s.evalLine(trimmed)

		if s.shouldExit {
			return s.exitCode
		}

		if err != nil {
			return s.exitCode
		}
	}
}

func (s *Shell) evalLine(line string) {
	args := ParseArgs(line)
	if len(args) == 0 {
		return
	}

	cmd := args[0]
	if fn, ok := s.builtins[cmd]; ok {
		fn(s, args[1:], s.out, s.err)
		return
	}

	if found, _ := s.runExternal(cmd, args[1:], s.in, s.out, s.err); found {
		return
	}

	fmt.Fprintf(s.out, "%s: command not found\n", cmd)
}
