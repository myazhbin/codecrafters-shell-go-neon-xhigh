package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func (s *Shell) commandMatches(prefix string) []string {
	seen := make(map[string]bool)
	var matches []string

	for name := range s.builtins {
		if strings.HasPrefix(name, prefix) && !seen[name] {
			seen[name] = true
			matches = append(matches, name)
		}
	}

	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			dir = "."
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasPrefix(name, prefix) || seen[name] {
				continue
			}
			if isExecutableFile(filepath.Join(dir, name)) {
				seen[name] = true
				matches = append(matches, name)
			}
		}
	}

	sort.Strings(matches)
	return matches
}

func (s *Shell) handleTab(buf []byte, tabCount int) ([]byte, int) {
	line := string(buf)
	if strings.ContainsAny(line, " \t") {
		return buf, 0
	}

	prefix := line
	matches := s.commandMatches(prefix)

	if len(matches) == 0 {
		fmt.Fprint(s.out, "\x07")
		return buf, 0
	}

	if len(matches) == 1 {
		completion := matches[0][len(prefix):] + " "
		buf = append(buf, completion...)
		fmt.Fprint(s.out, completion)
		return buf, 0
	}

	if tabCount == 1 {
		fmt.Fprint(s.out, "\x07")
		return buf, tabCount
	}

	fmt.Fprintf(s.out, "\n%s\n$ %s", strings.Join(matches, "  "), string(buf))
	return buf, 0
}
