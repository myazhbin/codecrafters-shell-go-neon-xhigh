package shell

import (
	"os"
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
