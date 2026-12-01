package shell

import "testing"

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
