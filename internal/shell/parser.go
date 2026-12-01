package shell

import "strings"

// ParseArgs splits a command line into arguments.
func ParseArgs(line string) []string {
	return strings.Fields(line)
}
