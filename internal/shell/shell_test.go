package shell

import (
	"bytes"
	"strings"
	"testing"
)

func TestHandleInvalidCommand(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple invalid command",
			input:    "xyz\n",
			expected: "$ xyz: command not found\n$ ",
		},
		{
			name:     "invalid command with CRLF",
			input:    "invalid_cmd\r\n",
			expected: "$ invalid_cmd: command not found\n$ ",
		},
		{
			name:     "empty EOF",
			input:    "",
			expected: "$ ",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			s := New(strings.NewReader(tc.input), &out, &errOut)
			code := s.Run()
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d", code)
			}
			if out.String() != tc.expected {
				t.Fatalf("expected stdout %q, got %q", tc.expected, out.String())
			}
		})
	}
}

func TestREPL(t *testing.T) {
	input := "invalid_command_1\ninvalid_command_2\ninvalid_command_3\n"
	expected := "$ invalid_command_1: command not found\n" +
		"$ invalid_command_2: command not found\n" +
		"$ invalid_command_3: command not found\n" +
		"$ "

	var out, errOut bytes.Buffer
	s := New(strings.NewReader(input), &out, &errOut)
	code := s.Run()
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out.String() != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out.String())
	}
}

func TestExitBuiltin(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedOut  string
		expectedCode int
	}{
		{
			name:         "exit after invalid command",
			input:        "invalid_command_1\nexit\nextra_command\n",
			expectedOut:  "$ invalid_command_1: command not found\n$ ",
			expectedCode: 0,
		},
		{
			name:         "exit with explicit status code",
			input:        "exit 42\n",
			expectedOut:  "$ ",
			expectedCode: 42,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			s := New(strings.NewReader(tc.input), &out, &errOut)
			code := s.Run()
			if code != tc.expectedCode {
				t.Fatalf("expected exit code %d, got %d", tc.expectedCode, code)
			}
			if out.String() != tc.expectedOut {
				t.Fatalf("expected stdout %q, got %q", tc.expectedOut, out.String())
			}
		})
	}
}

func TestEchoBuiltin(t *testing.T) {
	input := "echo hello world\necho one two three\necho\nexit\n"
	expected := "$ hello world\n$ one two three\n$ \n$ "

	var out, errOut bytes.Buffer
	s := New(strings.NewReader(input), &out, &errOut)
	code := s.Run()
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out.String() != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out.String())
	}
}

func TestTypeBuiltin(t *testing.T) {
	input := "type echo\ntype exit\ntype type\ntype invalid_command\nexit\n"
	expected := "$ echo is a shell builtin\n" +
		"$ exit is a shell builtin\n" +
		"$ type is a shell builtin\n" +
		"$ invalid_command: not found\n" +
		"$ "

	var out, errOut bytes.Buffer
	s := New(strings.NewReader(input), &out, &errOut)
	code := s.Run()
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out.String() != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out.String())
	}
}
