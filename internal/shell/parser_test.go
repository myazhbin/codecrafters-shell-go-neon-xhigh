package shell

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseSingleQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "preserves multiple spaces",
			input:    "echo 'hello    world'",
			expected: []string{"echo", "hello    world"},
		},
		{
			name:     "collapses unquoted spaces",
			input:    "echo hello    world",
			expected: []string{"echo", "hello", "world"},
		},
		{
			name:     "concatenates adjacent single-quoted strings",
			input:    "echo 'hello''world'",
			expected: []string{"echo", "helloworld"},
		},
		{
			name:     "empty quotes in word",
			input:    "echo hello''world",
			expected: []string{"echo", "helloworld"},
		},
		{
			name:     "standalone empty single quotes",
			input:    "echo ''",
			expected: []string{"echo", ""},
		},
		{
			name:     "single quoted filenames with spaces",
			input:    "cat '/tmp/file name' '/tmp/file name with spaces'",
			expected: []string{"cat", "/tmp/file name", "/tmp/file name with spaces"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseArgs(tc.input)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("ParseArgs(%q) = %#v, want %#v", tc.input, got, tc.expected)
			}
		})
	}
}

func TestSingleQuotesEndToEnd(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "file name")
	f2 := filepath.Join(dir, "file name with spaces")
	if err := os.WriteFile(f1, []byte("content1 "), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("content2\n"), 0644); err != nil {
		t.Fatal(err)
	}

	input := "echo 'world     test'\ncat '" + f1 + "' '" + f2 + "'\nexit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ world     test\n$ content1 content2\n$ "
	if out != expected {
		t.Fatalf("expected %q, got %q", expected, out)
	}
}

func TestParseDoubleQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "preserves multiple spaces",
			input:    `echo "hello    world"`,
			expected: []string{"echo", "hello    world"},
		},
		{
			name:     "adjacent double quotes concatenated",
			input:    `echo "hello""world"`,
			expected: []string{"echo", "helloworld"},
		},
		{
			name:     "double quote adjacent to unquoted",
			input:    `echo "hello"world`,
			expected: []string{"echo", "helloworld"},
		},
		{
			name:     "single quote literal inside double quotes",
			input:    `echo "shell's test"`,
			expected: []string{"echo", "shell's test"},
		},
		{
			name:     "double quote literal inside single quotes",
			input:    `echo 'say "hi"'`,
			expected: []string{"echo", `say "hi"`},
		},
		{
			name:     "separate double-quoted args",
			input:    `echo "quz  hello"  "bar"`,
			expected: []string{"echo", "quz  hello", "bar"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseArgs(tc.input)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("ParseArgs(%q) = %#v, want %#v", tc.input, got, tc.expected)
			}
		})
	}
}

func TestParseBackslashOutsideQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "escaped spaces",
			input:    `echo three\ \ \ spaces`,
			expected: []string{"echo", "three   spaces"},
		},
		{
			name:     "escaped space followed by unescaped spaces",
			input:    `echo before\     after`,
			expected: []string{"echo", "before ", "after"},
		},
		{
			name:     "escaped regular letter",
			input:    `echo test\nexample`,
			expected: []string{"echo", "testnexample"},
		},
		{
			name:     "escaped backslash",
			input:    `echo hello\\world`,
			expected: []string{"echo", `hello\world`},
		},
		{
			name:     "escaped quotes",
			input:    `echo \'\"literal quotes\"\'`,
			expected: []string{"echo", `'"literal`, `quotes"'`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseArgs(tc.input)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("ParseArgs(%q) = %#v, want %#v", tc.input, got, tc.expected)
			}
		})
	}
}

func TestParseBackslashWithinSingleQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "multiple backslashes preserved",
			input:    `echo 'shell\\\nscript'`,
			expected: []string{"echo", `shell\\\nscript`},
		},
		{
			name:     "backslash before quote preserved",
			input:    `echo 'example\"test'`,
			expected: []string{"echo", `example\"test`},
		},
		{
			name:     "trailing backslash before closing single quote",
			input:    `cat /tmp/'two slashes \3\'`,
			expected: []string{"cat", `/tmp/two slashes \3\`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseArgs(tc.input)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("ParseArgs(%q) = %#v, want %#v", tc.input, got, tc.expected)
			}
		})
	}
}

func TestParseBackslashWithinDoubleQuotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "escaped backslash inside double quotes",
			input:    `echo "A \\ escapes itself"`,
			expected: []string{"echo", `A \ escapes itself`},
		},
		{
			name:     "escaped double quote inside double quotes",
			input:    `echo "A \" inside double quotes"`,
			expected: []string{"echo", `A " inside double quotes`},
		},
		{
			name:     "non-special backslash stays literal in double quotes",
			input:    `echo "just'one'\\n'backslash"`,
			expected: []string{"echo", `just'one'\n'backslash`},
		},
		{
			name:     "literal backslash before n inside double quotes",
			input:    `echo "hello\nworld"`,
			expected: []string{"echo", `hello\nworld`},
		},
		{
			name:     "mixed inside and outside double quotes",
			input:    `echo "inside\"literal_quote."outside\"`,
			expected: []string{"echo", `inside"literal_quote.outside"`},
		},
		{
			name:     "cat with escaped double quote and backslash filenames",
			input:    `cat /tmp/"number 1" /tmp/"doublequote \" 2" /tmp/"backslash \\ 3"`,
			expected: []string{"cat", `/tmp/number 1`, `/tmp/doublequote " 2`, `/tmp/backslash \ 3`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseArgs(tc.input)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("ParseArgs(%q) = %#v, want %#v", tc.input, got, tc.expected)
			}
		})
	}
}

func TestQuotedExecutable(t *testing.T) {
	dir := t.TempDir()
	dataFile := filepath.Join(dir, "data.txt")
	if err := os.WriteFile(dataFile, []byte("secret-content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	exe1 := filepath.Join(dir, `exe with "quotes"`)
	exe2 := filepath.Join(dir, `exe with 'single quotes'`)
	script := "#!/bin/sh\ncat \"$1\"\n"
	if err := os.WriteFile(exe1, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe2, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	input := `'exe with "quotes"' ` + dataFile + "\n" +
		`"exe with 'single quotes'" ` + dataFile + "\n" +
		"exit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ secret-content\n$ secret-content\n$ "
	if out != expected {
		t.Fatalf("expected %q, got %q", expected, out)
	}
}
