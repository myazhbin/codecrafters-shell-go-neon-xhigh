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
		"type": builtinType,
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

func builtinType(s *Shell, args []string, out, errOut io.Writer) int {
	exitCode := 0
	for _, name := range args {
		if _, ok := s.builtins[name]; ok {
			fmt.Fprintf(out, "%s is a shell builtin\n", name)
			continue
		}
		if fullPath, ok := findExecutable(name); ok {
			fmt.Fprintf(out, "%s is %s\n", name, fullPath)
			continue
		}
		fmt.Fprintf(out, "%s: not found\n", name)
		exitCode = 1
	}
	return exitCode
}
