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

func TestCompletePrintMissingSpecification(t *testing.T) {
	out, errOut, code := runShell(t, "complete -p git\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != "$ $ " {
		t.Fatalf("expected stdout %q, got %q", "$ $ ", out)
	}
	expectedErr := "complete: git: no completion specification\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}
