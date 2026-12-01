package shell

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

type shellVar struct {
	value    string
	hasValue bool
}

func formatDeclareLine(name string, v shellVar) string {
	if !v.hasValue {
		return fmt.Sprintf("declare -- %s\n", name)
	}
	escaped := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		`$`, `\$`,
		"`", "\\`",
	).Replace(v.value)
	return fmt.Sprintf("declare -- %s=\"%s\"\n", name, escaped)
}

func builtinDeclare(s *Shell, args []string, out, errOut io.Writer) int {
	if len(args) > 0 && args[0] == "-p" {
		if len(args) == 1 {
			names := make([]string, 0, len(s.vars))
			for k := range s.vars {
				names = append(names, k)
			}
			sort.Strings(names)
			for _, name := range names {
				fmt.Fprint(out, formatDeclareLine(name, s.vars[name]))
			}
			return 0
		}
		exitCode := 0
		for _, name := range args[1:] {
			if v, ok := s.vars[name]; ok {
				fmt.Fprint(out, formatDeclareLine(name, v))
			} else {
				fmt.Fprintf(errOut, "declare: %s: not found\n", name)
				exitCode = 1
			}
		}
		return exitCode
	}

	if len(args) == 0 {
		names := make([]string, 0, len(s.vars))
		for k := range s.vars {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, name := range names {
			if s.vars[name].hasValue {
				fmt.Fprintf(out, "%s=%s\n", name, s.vars[name].value)
			}
		}
		return 0
	}

	for _, arg := range args {
		if name, val, hasEq := strings.Cut(arg, "="); hasEq {
			s.vars[name] = shellVar{value: val, hasValue: true}
		} else {
			if _, exists := s.vars[arg]; !exists {
				s.vars[arg] = shellVar{hasValue: false}
			}
		}
	}
	return 0
}
