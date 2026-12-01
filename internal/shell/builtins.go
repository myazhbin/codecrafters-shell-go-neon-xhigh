package shell

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type builtinFunc func(s *Shell, args []string, out, errOut io.Writer) int

func (s *Shell) initBuiltins() {
	s.builtins = map[string]builtinFunc{
		"exit":     builtinExit,
		"echo":     builtinEcho,
		"type":     builtinType,
		"pwd":      builtinPwd,
		"cd":       builtinCd,
		"complete": builtinComplete,
		"jobs":     builtinJobs,
		"history":  builtinHistory,
		"declare":  builtinDeclare,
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

func builtinPwd(s *Shell, args []string, out, errOut io.Writer) int {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(errOut, "pwd: %v\n", err)
		return 1
	}
	fmt.Fprintln(out, wd)
	return 0
}

func builtinCd(s *Shell, args []string, out, errOut io.Writer) int {
	var target string
	if len(args) == 0 {
		target = os.Getenv("HOME")
	} else {
		target = args[0]
		if target == "~" {
			target = os.Getenv("HOME")
		} else if strings.HasPrefix(target, "~/") {
			target = filepath.Join(os.Getenv("HOME"), target[2:])
		}
	}

	if err := os.Chdir(target); err != nil {
		fmt.Fprintf(errOut, "cd: %s: No such file or directory\n", target)
		return 1
	}
	return 0
}

func builtinComplete(s *Shell, args []string, out, errOut io.Writer) int {
	if len(args) == 0 || (args[0] == "-p" && len(args) == 1) {
		var cmds []string
		for cmdName := range s.completions {
			cmds = append(cmds, cmdName)
		}
		sort.Strings(cmds)
		for _, cmdName := range cmds {
			fmt.Fprintf(out, "complete -C '%s' %s\n", s.completions[cmdName], cmdName)
		}
		return 0
	}

	switch args[0] {
	case "-p":
		exitCode := 0
		for _, cmdName := range args[1:] {
			if completer, ok := s.completions[cmdName]; ok {
				fmt.Fprintf(out, "complete -C '%s' %s\n", completer, cmdName)
			} else {
				fmt.Fprintf(errOut, "complete: %s: no completion specification\n", cmdName)
				exitCode = 1
			}
		}
		return exitCode

	case "-C":
		if len(args) >= 3 {
			completer := args[1]
			for _, cmdName := range args[2:] {
				s.completions[cmdName] = completer
			}
		}
		return 0

	case "-r":
		if len(args) == 1 {
			clear(s.completions)
		} else {
			for _, cmdName := range args[1:] {
				delete(s.completions, cmdName)
			}
		}
		return 0
	}

	return 0
}
