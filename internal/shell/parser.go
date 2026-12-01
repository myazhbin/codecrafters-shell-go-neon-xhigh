package shell

import "strings"

// ParseArgs splits a command line into arguments, respecting shell quoting rules.
func ParseArgs(line string) []string {
	var args []string
	var cur strings.Builder
	inToken := false
	inSingle := false
	inDouble := false

	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inSingle {
			if ch == '\'' {
				inSingle = false
			} else {
				cur.WriteByte(ch)
			}
			continue
		}

		if inDouble {
			if ch == '"' {
				inDouble = false
			} else if ch == '\\' && i+1 < len(line) && (line[i+1] == '"' || line[i+1] == '\\') {
				i++
				cur.WriteByte(line[i])
			} else {
				cur.WriteByte(ch)
			}
			continue
		}

		switch ch {
		case '\\':
			if i+1 < len(line) {
				i++
				cur.WriteByte(line[i])
				inToken = true
			}
		case '\'':
			inSingle = true
			inToken = true
		case '"':
			inDouble = true
			inToken = true
		case ' ', '\t':
			if inToken {
				args = append(args, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			cur.WriteByte(ch)
			inToken = true
		}
	}

	if inToken {
		args = append(args, cur.String())
	}

	return args
}
