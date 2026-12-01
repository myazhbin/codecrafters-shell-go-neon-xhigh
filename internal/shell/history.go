package shell

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func (s *Shell) addHistory(line string) {
	if line == "" {
		return
	}
	s.history = append(s.history, line)
}

func (s *Shell) readHistoryFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	for _, l := range lines {
		l = strings.TrimRight(l, "\r")
		if l == "" {
			continue
		}
		s.history = append(s.history, l)
	}
	return nil
}

func (s *Shell) writeHistoryFile(path string) error {
	var sb strings.Builder
	for _, entry := range s.history {
		sb.WriteString(entry)
		sb.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func builtinHistory(s *Shell, args []string, out, errOut io.Writer) int {
	if len(args) > 0 && (args[0] == "-r" || args[0] == "-w") {
		path := os.Getenv("HISTFILE")
		if len(args) > 1 {
			path = args[1]
		}
		if path == "" {
			return 0
		}
		var err error
		if args[0] == "-r" {
			err = s.readHistoryFile(path)
		} else {
			err = s.writeHistoryFile(path)
		}
		if err != nil {
			fmt.Fprintf(errOut, "history: %s: %v\n", path, err)
			return 1
		}
		return 0
	}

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
