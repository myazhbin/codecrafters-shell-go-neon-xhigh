package shell

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

type builtinFunc func(s *Shell, args []string, out, errOut io.Writer) int

func (s *Shell) initBuiltins() {
	s.builtins = map[string]builtinFunc{
		"exit": builtinExit,
		"echo": builtinEcho,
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

func builtinEcho(s *Shell, args []string, out, errOut io.Writer) int {
	fmt.Fprintln(out, strings.Join(args, " "))
	return 0
}
