package shell

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// isExecutableFile reports whether path exists, is not a directory, and has at least one execute bit set.
func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	if info.IsDir() {
		return false
	}
	return info.Mode()&0111 != 0
}

// findExecutable searches PATH (or direct path if name contains a path separator)
// for an executable file and returns its path.
func findExecutable(name string) (string, bool) {
	if name == "" {
		return "", false
	}

	if strings.ContainsRune(name, os.PathSeparator) {
		if isExecutableFile(name) {
			return name, true
		}
		return "", false
	}

	pathEnv := os.Getenv("PATH")
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir == "" {
			dir = "."
		}
		fullPath := filepath.Join(dir, name)
		if isExecutableFile(fullPath) {
			return fullPath, true
		}
	}

	return "", false
}

// runExternal finds and executes an external command.
// Returns (found, exitCode).
func (s *Shell) runExternal(name string, args []string, in io.Reader, out, errOut io.Writer) (bool, int) {
	fullPath, ok := findExecutable(name)
	if !ok {
		return false, 127
	}

	cmd := exec.Command(fullPath, args...)
	cmd.Args[0] = name
	if f, ok := in.(*os.File); ok {
		cmd.Stdin = f
	}
	cmd.Stdout = out
	cmd.Stderr = errOut

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return true, exitErr.ExitCode()
		}
		return true, 1
	}
	return true, 0
}
