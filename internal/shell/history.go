package shell

import (
	"fmt"
	"io"
	"strconv"
)

func (s *Shell) addHistory(line string) {
	if line == "" {
		return
	}
	s.history = append(s.history, line)
}

func builtinHistory(s *Shell, args []string, out, errOut io.Writer) int {
	start := 0
	if len(args) > 0 {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 0 {
			fmt.Fprintf(errOut, "history: %s: numeric argument required\n", args[0])
			return 1
		}
		if n < len(s.history) {
			start = len(s.history) - n
		}
	}

	for i := start; i < len(s.history); i++ {
		fmt.Fprintf(out, "%5d  %s\n", i+1, s.history[i])
	}
	return 0
}
