package shell

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	_ = os.Unsetenv("HISTFILE")
	os.Exit(m.Run())
}

func runShell(t *testing.T, input string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	s := New(strings.NewReader(input), &out, &errOut)
	code := s.Run()
	return out.String(), errOut.String(), code
}

func TestHandleInvalidCommand(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedOut string
		expectedErr string
	}{
		{
			name:        "simple invalid command",
			input:       "xyz\n",
			expectedOut: "$ $ ",
			expectedErr: "xyz: command not found\n",
		},
		{
			name:        "invalid command with CRLF",
			input:       "invalid_cmd\r\n",
			expectedOut: "$ $ ",
			expectedErr: "invalid_cmd: command not found\n",
		},
		{
			name:        "empty EOF",
			input:       "",
			expectedOut: "$ ",
			expectedErr: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut, code := runShell(t, tc.input)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d", code)
			}
			if out != tc.expectedOut {
				t.Fatalf("expected stdout %q, got %q", tc.expectedOut, out)
			}
			if errOut != tc.expectedErr {
				t.Fatalf("expected stderr %q, got %q", tc.expectedErr, errOut)
			}
		})
	}
}

func TestREPL(t *testing.T) {
	input := "invalid_command_1\ninvalid_command_2\ninvalid_command_3\n"
	expectedOut := "$ $ $ $ "
	expectedErr := "invalid_command_1: command not found\n" +
		"invalid_command_2: command not found\n" +
		"invalid_command_3: command not found\n"

	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestExitBuiltin(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedOut  string
		expectedErr  string
		expectedCode int
	}{
		{
			name:         "exit after invalid command",
			input:        "invalid_command_1\nexit\nextra_command\n",
			expectedOut:  "$ $ ",
			expectedErr:  "invalid_command_1: command not found\n",
			expectedCode: 0,
		},
		{
			name:         "exit with explicit status code",
			input:        "exit 42\n",
			expectedOut:  "$ ",
			expectedErr:  "",
			expectedCode: 42,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut, code := runShell(t, tc.input)
			if code != tc.expectedCode {
				t.Fatalf("expected exit code %d, got %d", tc.expectedCode, code)
			}
			if out != tc.expectedOut {
				t.Fatalf("expected stdout %q, got %q", tc.expectedOut, out)
			}
			if errOut != tc.expectedErr {
				t.Fatalf("expected stderr %q, got %q", tc.expectedErr, errOut)
			}
		})
	}
}

func TestEchoBuiltin(t *testing.T) {
	input := "echo hello world\necho one two three\necho\nexit\n"
	expected := "$ hello world\n$ one two three\n$ \n$ "

	out, _, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestTypeBuiltin(t *testing.T) {
	input := "type echo\ntype exit\ntype type\ntype invalid_command\nexit\n"
	expected := "$ echo is a shell builtin\n" +
		"$ exit is a shell builtin\n" +
		"$ type is a shell builtin\n" +
		"$ invalid_command: not found\n" +
		"$ "

	out, _, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestTypeLocateExecutables(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	missingDir := filepath.Join(t.TempDir(), "does_not_exist")

	nonExec := filepath.Join(dir1, "mytool")
	if err := os.WriteFile(nonExec, []byte("#!/bin/sh\n"), 0644); err != nil {
		t.Fatal(err)
	}
	execInDir2 := filepath.Join(dir2, "mytool")
	if err := os.WriteFile(execInDir2, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}

	echoExec := filepath.Join(dir1, "echo")
	if err := os.WriteFile(echoExec, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}

	nonExecOnly := filepath.Join(dir1, "noexec")
	if err := os.WriteFile(nonExecOnly, []byte("text"), 0644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", strings.Join([]string{missingDir, dir1, dir2}, string(os.PathListSeparator)))

	input := "type mytool\ntype echo\ntype noexec\ntype missing_cmd\nexit\n"
	expected := "$ mytool is " + execInDir2 + "\n" +
		"$ echo is a shell builtin\n" +
		"$ noexec: not found\n" +
		"$ missing_cmd: not found\n" +
		"$ "

	out, _, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestRunExternalProgram(t *testing.T) {
	dir := t.TempDir()
	scriptPath := filepath.Join(dir, "my_echo_prog")
	script := "#!/bin/sh\nprintf 'args:%s|%s\\n' \"$1\" \"$2\"\n"
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, errOut, code := runShell(t, "my_echo_prog hello world\nmissing_prog\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expectedOut := "$ args:hello|world\n$ $ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "missing_prog: command not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestPwdBuiltin(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	out, _, code := runShell(t, "pwd\ntype pwd\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ " + wd + "\n$ pwd is a shell builtin\n$ "
	if out != expected {
		t.Fatalf("expected %q, got %q", expected, out)
	}
}

func TestCdAbsolutePaths(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	tmpDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	missingDir := filepath.Join(tmpDir, "does_not_exist")

	input := "cd " + tmpDir + "\npwd\ncd " + missingDir + "\npwd\nexit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ $ " + tmpDir + "\n$ $ " + tmpDir + "\n$ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "cd: " + missingDir + ": No such file or directory\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestCdRelativePaths(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(base, "local", "bin")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}

	input := "cd " + base + "\n" +
		"cd ./local/bin\n" +
		"pwd\n" +
		"cd ../../\n" +
		"pwd\n" +
		"cd local\n" +
		"pwd\n" +
		"cd ./missing\n" +
		"pwd\n" +
		"exit\n"

	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ $ $ " + nested + "\n$ $ " + base + "\n$ $ " + filepath.Join(base, "local") + "\n$ $ " + filepath.Join(base, "local") + "\n$ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "cd: ./missing: No such file or directory\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestCdHomeDirectory(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	homeDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(homeDir, "sub")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	otherDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", homeDir)

	input := "cd " + otherDir + "\npwd\ncd ~\npwd\ncd ~/sub\npwd\ncd\npwd\nexit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expectedOut := "$ $ " + otherDir + "\n$ $ " + homeDir + "\n$ $ " + subDir + "\n$ $ " + homeDir + "\n$ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
}
