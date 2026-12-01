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
