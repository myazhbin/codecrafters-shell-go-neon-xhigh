package shell

import "testing"

func TestCompleteBuiltinRegistered(t *testing.T) {
	out, errOut, code := runShell(t, "type complete\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ complete is a shell builtin\n$ "
	if out != expected {
		t.Fatalf("expected %q, got %q", expected, out)
	}
}
