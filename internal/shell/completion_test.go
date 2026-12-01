package shell

import (
	"bytes"
	"strings"
	"testing"
)

func runShellInteractive(t *testing.T, input string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	s := New(strings.NewReader(input), &out, &errOut)
	s.interactiveTest = true
	code := s.Run()
	return out.String(), errOut.String(), code
}

func TestBuiltinCompletion(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedOut string
	}{
		{
			name:        "complete echo",
			input:       "ech\thello\nexi\t\n",
			expectedOut: "$ echo hello\nhello\n$ exit \n",
		},
		{
			name:        "complete exit directly",
			input:       "exi\t\n",
			expectedOut: "$ exit \n",
		},
		{
			name:        "backspace then complete",
			input:       "ecj\x7fh\tworld\nexit\n",
			expectedOut: "$ ecj\b \bh" + "o world\nworld\n$ exit\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut, code := runShellInteractive(t, tc.input)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
			}
			if out != tc.expectedOut {
				t.Fatalf("expected stdout %q, got %q", tc.expectedOut, out)
			}
		})
	}
}

func TestCompletionWithArguments(t *testing.T) {
	input := "ech\thello\nech\tfoo bar\nexi\t0\n"
	expected := "$ echo hello\nhello\n$ echo foo bar\nfoo bar\n$ exit 0\n"

	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestMissingCompletions(t *testing.T) {
	input := "xyz\t\nexit\n"
	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ xyz\x07\n$ exit\n"
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "xyz: command not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}
