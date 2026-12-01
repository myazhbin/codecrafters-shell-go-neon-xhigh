package shell

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryBuiltinRegistered(t *testing.T) {
	out, errOut, code := runShell(t, "type history\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ history is a shell builtin\n$ "
	if out != expected {
		t.Fatalf("expected %q, got %q", expected, out)
	}
}

func TestHistoryListing(t *testing.T) {
	t.Setenv("HISTFILE", "")
	input := "echo hello\necho world\ninvalid_command\nhistory\nexit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ hello\n" +
		"$ world\n" +
		"$ $     1  echo hello\n" +
		"    2  echo world\n" +
		"    3  invalid_command\n" +
		"    4  history\n" +
		"$ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "invalid_command: command not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestHistoryLimit(t *testing.T) {
	input := "echo hello\necho world\ninvalid_command\nhistory 2\nhistory 10\nhistory 0\nexit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ hello\n" +
		"$ world\n" +
		"$ $     3  invalid_command\n" +
		"    4  history 2\n" +
		"$     1  echo hello\n" +
		"    2  echo world\n" +
		"    3  invalid_command\n" +
		"    4  history 2\n" +
		"    5  history 10\n" +
		"$ $ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "invalid_command: command not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestHistoryUpArrowNavigation(t *testing.T) {
	input := "echo hello\necho world\n\x1b[A\x1b[A\x1b[A\nexit\n"
	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ echo hello\nhello\n" +
		"$ echo world\nworld\n" +
		"$ \r\x1b[K$ echo world\r\x1b[K$ echo hello\nhello\n" +
		"$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestHistoryDownArrowNavigation(t *testing.T) {
	// Navigate up twice, down once, down again to restore saved draft, and extra down is no-op
	input := "echo hello\necho world\necho partial\x1b[A\x1b[A\x1b[B\x1b[B\x1b[B\nexit\n"
	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ echo hello\nhello\n" +
		"$ echo world\nworld\n" +
		"$ echo partial" +
		"\r\x1b[K$ echo world" +
		"\r\x1b[K$ echo hello" +
		"\r\x1b[K$ echo world" +
		"\r\x1b[K$ echo partial\npartial\n" +
		"$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestHistoryExecuteRecalled(t *testing.T) {
	input := "echo hello\necho world\n\x1b[A\x1b[A\x1b[B\nhistory\nexit\n"
	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ echo hello\nhello\n" +
		"$ echo world\nworld\n" +
		"$ \r\x1b[K$ echo world\r\x1b[K$ echo hello\r\x1b[K$ echo world\nworld\n" +
		"$ history\n" +
		"    1  echo hello\n" +
		"    2  echo world\n" +
		"    3  echo world\n" +
		"    4  history\n" +
		"$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestHistoryReadFromFile(t *testing.T) {
	dir := t.TempDir()
	histPath := filepath.Join(dir, "hist.txt")
	if err := os.WriteFile(histPath, []byte("echo hello\necho world\n\n"), 0644); err != nil {
		t.Fatal(err)
	}

	input := "history -r " + histPath + "\nhistory\nexit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ $     1  history -r " + histPath + "\n" +
		"    2  echo hello\n" +
		"    3  echo world\n" +
		"    4  history\n" +
		"$ "
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestHistoryWriteToFile(t *testing.T) {
	dir := t.TempDir()
	histPath := filepath.Join(dir, "written.txt")

	input := "echo hello\necho world\nhistory -w " + histPath + "\nexit\n"
	_, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}

	data, err := os.ReadFile(histPath)
	if err != nil {
		t.Fatalf("failed reading history file: %v", err)
	}
	expected := "echo hello\necho world\nhistory -w " + histPath + "\n"
	if string(data) != expected {
		t.Fatalf("expected file %q, got %q", expected, string(data))
	}
}

func TestHistoryAppendToFile(t *testing.T) {
	dir := t.TempDir()
	histPath := filepath.Join(dir, "append.txt")
	if err := os.WriteFile(histPath, []byte("echo initial_1\necho initial_2\n"), 0644); err != nil {
		t.Fatal(err)
	}

	input := "echo first_new\nhistory -a " + histPath + "\necho second_new\nhistory -a " + histPath + "\nexit\n"
	_, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}

	data, err := os.ReadFile(histPath)
	if err != nil {
		t.Fatalf("failed reading history file: %v", err)
	}
	expected := "echo initial_1\n" +
		"echo initial_2\n" +
		"echo first_new\n" +
		"history -a " + histPath + "\n" +
		"echo second_new\n" +
		"history -a " + histPath + "\n"
	if string(data) != expected {
		t.Fatalf("expected file %q, got %q", expected, string(data))
	}
}

func TestHistoryReadOnStartup(t *testing.T) {
	dir := t.TempDir()
	histPath := filepath.Join(dir, "startup_hist.txt")
	if err := os.WriteFile(histPath, []byte("echo hello\necho world\n\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HISTFILE", histPath)

	out, errOut, code := runShell(t, "history\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$     1  echo hello\n" +
		"    2  echo world\n" +
		"    3  history\n" +
		"$ "
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestHistoryWriteOnExit(t *testing.T) {
	dir := t.TempDir()
	histPath := filepath.Join(dir, "exit_hist.txt")
	t.Setenv("HISTFILE", histPath)

	_, errOut, code := runShell(t, "echo hello\necho world\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}

	data, err := os.ReadFile(histPath)
	if err != nil {
		t.Fatalf("failed reading history file: %v", err)
	}
	expected := "echo hello\necho world\nexit\n"
	if string(data) != expected {
		t.Fatalf("expected file %q, got %q", expected, string(data))
	}
}

func TestHistoryAppendOnExit(t *testing.T) {
	dir := t.TempDir()
	histPath := filepath.Join(dir, "append_exit_hist.txt")
	if err := os.WriteFile(histPath, []byte("echo initial_command_1\necho initial_command_2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HISTFILE", histPath)

	_, errOut, code := runShell(t, "echo new_command\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}

	data, err := os.ReadFile(histPath)
	if err != nil {
		t.Fatalf("failed reading history file: %v", err)
	}
	expected := "echo initial_command_1\necho initial_command_2\necho new_command\nexit\n"
	if string(data) != expected {
		t.Fatalf("expected file %q, got %q", expected, string(data))
	}
}
