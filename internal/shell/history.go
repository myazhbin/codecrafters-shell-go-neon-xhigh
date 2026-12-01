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

func (s *Shell) loadStartupHistory() {
	path := os.Getenv("HISTFILE")
	if path == "" {
		return
	}
	if err := s.readHistoryFile(path); err == nil {
		s.historySavedIdx = len(s.history)
	}
}

func (s *Shell) saveExitHistory() {
	path := os.Getenv("HISTFILE")
	if path == "" {
		return
	}
	_ = s.appendHistoryFile(path)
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

func (s *Shell) appendHistoryFile(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if s.historySavedIdx < len(s.history) {
		var sb strings.Builder
		for _, entry := range s.history[s.historySavedIdx:] {
			sb.WriteString(entry)
			sb.WriteByte('\n')
		}
		if _, err := f.WriteString(sb.String()); err != nil {
			return err
		}
		s.historySavedIdx = len(s.history)
	}
	return nil
}

func builtinHistory(s *Shell, args []string, out, errOut io.Writer) int {
	if len(args) > 0 && (args[0] == "-r" || args[0] == "-w" || args[0] == "-a") {
		path := os.Getenv("HISTFILE")
		if len(args) > 1 {
			path = args[1]
		}
		if path == "" {
			return 0
		}
		var err error
		switch args[0] {
		case "-r":
			err = s.readHistoryFile(path)
		case "-w":
			err = s.writeHistoryFile(path)
		case "-a":
			err = s.appendHistoryFile(path)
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
