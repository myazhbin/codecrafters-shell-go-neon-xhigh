package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func longestCommonPrefix(items []string) string {
	if len(items) == 0 {
		return ""
	}
	prefix := items[0]
	for _, s := range items[1:] {
		for !strings.HasPrefix(s, prefix) {
			if len(prefix) == 0 {
				return ""
			}
			prefix = prefix[:len(prefix)-1]
		}
	}
	return prefix
}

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

	lcp := longestCommonPrefix(matches)
	if len(lcp) > len(prefix) {
		suffix := lcp[len(prefix):]
		buf = append(buf, suffix...)
		fmt.Fprint(s.out, suffix)
		return buf, 0
	}

	if tabCount == 1 {
		fmt.Fprint(s.out, "\x07")
		return buf, tabCount
	}

	fmt.Fprintf(s.out, "\n%s\n$ %s", strings.Join(matches, "  "), string(buf))
	return buf, 0
}
