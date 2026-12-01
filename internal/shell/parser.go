package shell

import "strings"

type tokenKind int

const (
	tokenWord tokenKind = iota
	tokenRedir
	tokenAmp
)

type token struct {
	kind   tokenKind
	text   string
	fd     int
	append bool
}

// Redirection represents an output redirection (>, 1>, 2>, >>, 1>>, 2>>).
type Redirection struct {
	FD     int
	Path   string
	Append bool
}

// Command represents a parsed single command with its arguments and redirections.
type Command struct {
	Args       []string
	Redirects  []Redirection
	Background bool
}

// tokenize splits a shell line into word and operator tokens while honoring quoting/escaping rules.
func tokenize(line string) []token {
	var tokens []token
	var cur strings.Builder
	inToken := false
	hasQuoteOrEscape := false
	inSingle := false
	inDouble := false

	flushWord := func() {
		if inToken {
			tokens = append(tokens, token{kind: tokenWord, text: cur.String()})
			cur.Reset()
			inToken = false
			hasQuoteOrEscape = false
		}
	}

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
				hasQuoteOrEscape = true
			}
		case '\'':
			inSingle = true
			inToken = true
			hasQuoteOrEscape = true
		case '"':
			inDouble = true
			inToken = true
			hasQuoteOrEscape = true
		case ' ', '\t':
			flushWord()
		case '>':
			fd := 1
			if inToken && !hasQuoteOrEscape && (cur.String() == "1" || cur.String() == "2") {
				if cur.String() == "2" {
					fd = 2
				}
				cur.Reset()
				inToken = false
				hasQuoteOrEscape = false
			} else {
				flushWord()
			}
			isAppend := false
			if i+1 < len(line) && line[i+1] == '>' {
				isAppend = true
				i++
			}
			tokens = append(tokens, token{kind: tokenRedir, fd: fd, append: isAppend})
		case '&':
			flushWord()
			tokens = append(tokens, token{kind: tokenAmp})
		default:
			cur.WriteByte(ch)
			inToken = true
		}
	}

	flushWord()
	return tokens
}

// ParseCommand parses a command line into arguments and redirections.
func ParseCommand(line string) Command {
	tokens := tokenize(line)
	var cmd Command
	if len(tokens) > 0 && tokens[len(tokens)-1].kind == tokenAmp {
		cmd.Background = true
		tokens = tokens[:len(tokens)-1]
	}
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if tok.kind == tokenRedir {
			if i+1 < len(tokens) && tokens[i+1].kind == tokenWord {
				cmd.Redirects = append(cmd.Redirects, Redirection{
					FD:     tok.fd,
					Path:   tokens[i+1].text,
					Append: tok.append,
				})
				i++
			}
			continue
		}
		if tok.kind == tokenWord {
			cmd.Args = append(cmd.Args, tok.text)
		}
	}
	return cmd
}

// ParseArgs splits a command line into arguments, respecting shell quoting rules.
func ParseArgs(line string) []string {
	return ParseCommand(line).Args
}
