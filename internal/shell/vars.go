package shell

import (
	"fmt"
	"io"
	"sort"
)

func builtinDeclare(s *Shell, args []string, out, errOut io.Writer) int {
	if len(args) > 0 && args[0] == "-p" {
		if len(args) == 1 {
			names := make([]string, 0, len(s.vars))
			for k := range s.vars {
				names = append(names, k)
			}
			sort.Strings(names)
			for _, name := range names {
				fmt.Fprintf(out, "declare -- %s=\"%s\"\n", name, s.vars[name])
			}
			return 0
		}
		exitCode := 0
		for _, name := range args[1:] {
			if val, ok := s.vars[name]; ok {
				fmt.Fprintf(out, "declare -- %s=\"%s\"\n", name, val)
			} else {
				fmt.Fprintf(errOut, "declare: %s: not found\n", name)
				exitCode = 1
			}
		}
		return exitCode
	}
	return 0
}
