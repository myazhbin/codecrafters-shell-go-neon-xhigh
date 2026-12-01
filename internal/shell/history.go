package shell

import "io"

func (s *Shell) addHistory(line string) {
	if line == "" {
		return
	}
	s.history = append(s.history, line)
}

func builtinHistory(s *Shell, args []string, out, errOut io.Writer) int {
	return 0
}
