package shell

import "testing"

func TestDeclareBuiltinRegistered(t *testing.T) {
	out, errOut, code := runShell(t, "type declare\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ declare is a shell builtin\n$ "
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestDeclarePrintMissingVariable(t *testing.T) {
	out, errOut, code := runShell(t, "declare -p missing_variable\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != "$ $ " {
		t.Fatalf("expected stdout %q, got %q", "$ $ ", out)
	}
	expectedErr := "declare: missing_variable: not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestDeclareStoreAndDisplay(t *testing.T) {
	input := "declare foo=bar\n" +
		"declare -p foo\n" +
		"declare -p missing_variable\n" +
		"declare foo=bar2\n" +
		"declare -p foo\n" +
		"declare empty=\n" +
		"declare -p empty\n" +
		"exit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ $ declare -- foo=\"bar\"\n" +
		"$ $ $ declare -- foo=\"bar2\"\n" +
		"$ $ declare -- empty=\"\"\n" +
		"$ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "declare: missing_variable: not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}
