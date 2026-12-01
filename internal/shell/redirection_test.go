package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedirectStdout(t *testing.T) {
	dir := t.TempDir()
	outFile1 := filepath.Join(dir, "out1.txt")
	outFile2 := filepath.Join(dir, "out2.txt")
	existingFile := filepath.Join(dir, "hello.txt")
	missingFile := filepath.Join(dir, "nonexistent.txt")

	if err := os.WriteFile(existingFile, []byte("blueberry\n"), 0644); err != nil {
		t.Fatal(err)
	}

	input := "echo Hello James > " + outFile1 + "\n" +
		"echo Overwritten 1> " + outFile1 + "\n" +
		"cat " + existingFile + " " + missingFile + " 1> " + outFile2 + "\n" +
		"exit\n"

	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != "$ $ $ $ " {
		t.Fatalf("expected only prompts on stdout, got %q", out)
	}
	if !strings.Contains(errOut, "No such file or directory") {
		t.Fatalf("expected cat error on stderr, got %q", errOut)
	}

	data1, err := os.ReadFile(outFile1)
	if err != nil {
		t.Fatal(err)
	}
	if string(data1) != "Overwritten\n" {
		t.Fatalf("expected %q in outFile1, got %q", "Overwritten\n", string(data1))
	}

	data2, err := os.ReadFile(outFile2)
	if err != nil {
		t.Fatal(err)
	}
	if string(data2) != "blueberry\n" {
		t.Fatalf("expected %q in outFile2, got %q", "blueberry\n", string(data2))
	}
}

func TestQuotedRedirectCharIsLiteral(t *testing.T) {
	out, _, code := runShell(t, "echo '>' \">\"\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != "$ > >\n$ " {
		t.Fatalf("expected %q, got %q", "$ > >\n$ ", out)
	}
}
