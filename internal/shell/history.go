package shell

import (
	"fmt"
	"io"
)

func (s *Shell) addHistory(line string) {
	if line == "" {
		return
	}
	s.history = append(s.history, line)
}

func builtinHistory(s *Shell, args []string, out, errOut io.Writer) int {
	for i, entry := range s.history {
		fmt.Fprintf(out, "%5d  %s\n", i+1, entry)
	}
	return 0
}
