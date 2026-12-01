package shell

import (
	"fmt"
	"sort"
	"strings"
)

func (s *Shell) handleTab(buf []byte, tabCount int) []byte {
	line := string(buf)
	if strings.ContainsAny(line, " \t") {
		return buf
	}

	prefix := line
	var matches []string
	for name := range s.builtins {
		if strings.HasPrefix(name, prefix) {
			matches = append(matches, name)
		}
	}
	sort.Strings(matches)

	if len(matches) == 0 {
		fmt.Fprint(s.out, "\x07")
		return buf
	}

	if len(matches) == 1 {
		completion := matches[0][len(prefix):] + " "
		buf = append(buf, completion...)
		fmt.Fprint(s.out, completion)
	}

	return buf
}
