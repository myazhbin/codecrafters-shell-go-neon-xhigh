package shell

import (
	"io"
	"strconv"
)

type builtinFunc func(s *Shell, args []string, out, errOut io.Writer) int

func (s *Shell) initBuiltins() {
	s.builtins = map[string]builtinFunc{
		"exit": builtinExit,
	}
}

func builtinExit(s *Shell, args []string, out, errOut io.Writer) int {
	code := 0
	if len(args) > 0 {
		if n, err := strconv.Atoi(args[0]); err == nil {
			code = n
		}
	}
	s.shouldExit = true
	s.exitCode = code
	return code
}
