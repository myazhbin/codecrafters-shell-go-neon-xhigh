package shell

import (
	"fmt"
	"io"
	"os"
)

func (s *Shell) isInteractive() bool {
	if s.interactiveTest {
		return true
	}
	if f, ok := s.in.(*os.File); ok {
		return isTerminal(f.Fd())
	}
	return false
}

// readLineInteractive reads one line byte-by-byte in raw terminal mode,
// handling echo, backspace, and Tab autocompletion.
func (s *Shell) readLineInteractive() (string, error) {
	if f, ok := s.in.(*os.File); ok && isTerminal(f.Fd()) {
		state, err := enableRawMode(f.Fd())
		if err == nil {
			defer func() { _ = restoreTermMode(f.Fd(), state) }()
		}
	}

	var buf []byte
	var b [1]byte
	tabCount := 0
	histIdx := len(s.history)
	savedLine := ""

	replaceLine := func(newLine string) {
		fmt.Fprintf(s.out, "\r\x1b[K$ %s", newLine)
		buf = append(buf[:0], newLine...)
	}

	for {
		n, err := s.in.Read(b[:])
		if n == 0 {
			if err != nil {
				if len(buf) > 0 {
					return string(buf), nil
				}
				return "", err
			}
			continue
		}

		ch := b[0]
		switch ch {
		case '\n', '\r':
			fmt.Fprint(s.out, "\n")
			return string(buf), nil

		case 0x04: // Ctrl-D (EOF)
			if len(buf) == 0 {
				return "", io.EOF
			}

		case 0x03: // Ctrl-C
			fmt.Fprint(s.out, "^C\n")
			return "", nil

		case 0x7f, 0x08: // Backspace / Delete
			tabCount = 0
			if len(buf) > 0 {
				buf = buf[:len(buf)-1]
				fmt.Fprint(s.out, "\b \b")
			}

		case '\t':
			tabCount++
			buf, tabCount = s.handleTab(buf, tabCount)

		case 0x1b: // Escape sequence (e.g. arrow keys)
			tabCount = 0
			var seq [2]byte
			n1, _ := s.in.Read(seq[0:1])
			if n1 == 1 && (seq[0] == '[' || seq[0] == 'O') {
				n2, _ := s.in.Read(seq[1:2])
				if n2 == 1 {
					switch seq[1] {
					case 'A': // Up arrow
						if histIdx > 0 {
							if histIdx == len(s.history) {
								savedLine = string(buf)
							}
							histIdx--
							replaceLine(s.history[histIdx])
						}
					case 'B': // Down arrow
						if histIdx < len(s.history) {
							histIdx++
							if histIdx == len(s.history) {
								replaceLine(savedLine)
							} else {
								replaceLine(s.history[histIdx])
							}
						}
					}
				}
			}

		default:
			if ch >= 32 {
				tabCount = 0
				buf = append(buf, ch)
				_, _ = s.out.Write([]byte{ch})
			}
		}
	}
}
