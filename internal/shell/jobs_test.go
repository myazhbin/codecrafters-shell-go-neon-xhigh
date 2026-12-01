package shell

import "testing"

func TestJobsBuiltinEmpty(t *testing.T) {
	out, errOut, code := runShell(t, "type jobs\njobs\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ jobs is a shell builtin\n$ $ "
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}
