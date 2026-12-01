package shell

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type completionMatch struct {
	name  string // basename or command name
	isDir bool
}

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

func fileMatches(arg string) (dirPrefix string, basePrefix string, matches []completionMatch) {
	slash := strings.LastIndexByte(arg, '/')
	searchDir := "."
	if slash != -1 {
		dirPrefix = arg[:slash+1]
		basePrefix = arg[slash+1:]
		searchDir = dirPrefix
	} else {
		basePrefix = arg
	}

	entries, err := os.ReadDir(searchDir)
	if err != nil {
		return dirPrefix, basePrefix, nil
	}

	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(basePrefix, ".") {
			continue
		}
		if !strings.HasPrefix(name, basePrefix) {
			continue
		}
		isDir := entry.IsDir()
		if !isDir {
			if info, err := os.Stat(filepath.Join(searchDir, name)); err == nil && info.IsDir() {
				isDir = true
			}
		}
		matches = append(matches, completionMatch{name: name, isDir: isDir})
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].name < matches[j].name
	})
	return dirPrefix, basePrefix, matches
}

func (s *Shell) handleTab(buf []byte, tabCount int) ([]byte, int) {
	line := string(buf)
	lastSpace := strings.LastIndexAny(line, " \t")

	if lastSpace == -1 {
		// Command completion (first word)
		prefix := line
		matches := s.commandMatches(prefix)
		return s.applySimpleCompletions(buf, prefix, matches, tabCount)
	}

	// Check programmable completion first
	trimmedLeft := strings.TrimLeft(line, " \t")
	firstSpace := strings.IndexAny(trimmedLeft, " \t")
	if firstSpace != -1 {
		cmdName := trimmedLeft[:firstSpace]
		if completer, ok := s.completions[cmdName]; ok {
			arg := line[lastSpace+1:]
			return s.handleProgrammableCompletion(buf, completer, cmdName, line, arg, tabCount)
		}
	}

	// Argument (filename) completion
	arg := line[lastSpace+1:]
	_, basePrefix, matches := fileMatches(arg)

	if len(matches) == 0 {
		fmt.Fprint(s.out, "\x07")
		return buf, 0
	}

	if len(matches) == 1 {
		m := matches[0]
		suffix := m.name[len(basePrefix):]
		if m.isDir {
			suffix += "/"
		} else {
			suffix += " "
		}
		buf = append(buf, suffix...)
		fmt.Fprint(s.out, suffix)
		return buf, 0
	}

	names := make([]string, len(matches))
	display := make([]string, len(matches))
	for i, m := range matches {
		names[i] = m.name
		if m.isDir {
			display[i] = m.name + "/"
		} else {
			display[i] = m.name
		}
	}

	lcp := longestCommonPrefix(names)
	if len(lcp) > len(basePrefix) {
		suffix := lcp[len(basePrefix):]
		buf = append(buf, suffix...)
		fmt.Fprint(s.out, suffix)
		return buf, 0
	}

	if tabCount == 1 {
		fmt.Fprint(s.out, "\x07")
		return buf, tabCount
	}

	fmt.Fprintf(s.out, "\n%s\n$ %s", strings.Join(display, "  "), string(buf))
	return buf, tabCount
}

func (s *Shell) applySimpleCompletions(buf []byte, prefix string, matches []string, tabCount int) ([]byte, int) {
	if len(matches) == 0 {
		fmt.Fprint(s.out, "\x07")
		return buf, 0
	}

	if len(matches) == 1 {
		m := matches[0]
		if strings.HasPrefix(m, prefix) {
			completion := m[len(prefix):] + " "
			buf = append(buf, completion...)
			fmt.Fprint(s.out, completion)
		} else {
			erase := strings.Repeat("\b \b", len(prefix))
			buf = append(buf[:len(buf)-len(prefix)], (m + " ")...)
			fmt.Fprint(s.out, erase+m+" ")
		}
		return buf, 0
	}

	lcp := longestCommonPrefix(matches)
	if strings.HasPrefix(lcp, prefix) && len(lcp) > len(prefix) {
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
	return buf, tabCount
}

func (s *Shell) runCompleter(completer, cmdName, line, currentWord, prevWord string) []string {
	exePath := completer
	if resolved, ok := findExecutable(completer); ok {
		exePath = resolved
	}

	cmd := exec.Command(exePath, cmdName, currentWord, prevWord)
	cmd.Env = append(os.Environ(),
		"COMP_LINE="+line,
		"COMP_POINT="+strconv.Itoa(len(line)),
	)
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return nil
	}

	rawLines := strings.Split(string(out), "\n")
	var candidates []string
	seen := make(map[string]bool)
	for _, l := range rawLines {
		l = strings.TrimRight(l, "\r")
		if l == "" || seen[l] {
			continue
		}
		seen[l] = true
		candidates = append(candidates, l)
	}
	sort.Strings(candidates)
	return candidates
}

func (s *Shell) handleProgrammableCompletion(buf []byte, completer, cmdName, line, arg string, tabCount int) ([]byte, int) {
	lastSpace := strings.LastIndexAny(line, " \t")
	before := strings.Fields(line[:lastSpace])
	prevWord := ""
	if len(before) >= 1 {
		prevWord = before[len(before)-1]
	}

	candidates := s.runCompleter(completer, cmdName, line, arg, prevWord)
	return s.applySimpleCompletions(buf, arg, candidates, tabCount)
}
