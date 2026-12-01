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

func TestRedirectStderr(t *testing.T) {
	dir := t.TempDir()
	errFile1 := filepath.Join(dir, "err1.txt")
	errFile2 := filepath.Join(dir, "err2.txt")
	existingFile := filepath.Join(dir, "pear.txt")
	missingFile := filepath.Join(dir, "nonexistent.txt")

	if err := os.WriteFile(existingFile, []byte("pear\n"), 0644); err != nil {
		t.Fatal(err)
	}

	input := "echo Maria file cannot be found 2> " + errFile1 + "\n" +
		"cat " + existingFile + " " + missingFile + " 2> " + errFile2 + "\n" +
		"exit\n"

	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if errOut != "" {
		t.Fatalf("expected empty stderr on shell, got %q", errOut)
	}
	expectedOut := "$ Maria file cannot be found\n$ pear\n$ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}

	data1, err := os.ReadFile(errFile1)
	if err != nil {
		t.Fatal(err)
	}
	if len(data1) != 0 {
		t.Fatalf("expected empty errFile1, got %q", string(data1))
	}

	data2, err := os.ReadFile(errFile2)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data2), "No such file or directory") {
		t.Fatalf("expected cat error in errFile2, got %q", string(data2))
	}
}

func TestAppendStdout(t *testing.T) {
	dir := t.TempDir()
	outFile := filepath.Join(dir, "append.txt")

	input := "echo first >> " + outFile + "\n" +
		"echo second 1>> " + outFile + "\n" +
		"echo third >> " + outFile + "\n" +
		"exit\n"

	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	if out != "$ $ $ $ " {
		t.Fatalf("expected only prompts on stdout, got %q", out)
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	expected := "first\nsecond\nthird\n"
	if string(data) != expected {
		t.Fatalf("expected %q, got %q", expected, string(data))
	}
}

func TestAppendStderr(t *testing.T) {
	dir := t.TempDir()
	errFile := filepath.Join(dir, "errors.txt")
	missing1 := filepath.Join(dir, "missing1")
	missing2 := filepath.Join(dir, "missing2")

	input := "echo James says Error 2>> " + errFile + "\n" +
		"cat " + missing1 + " 2>> " + errFile + "\n" +
		"cat " + missing2 + " 2>> " + errFile + "\n" +
		"exit\n"

	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if errOut != "" {
		t.Fatalf("expected empty stderr, got %q", errOut)
	}
	expectedOut := "$ James says Error\n$ $ $ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}

	data, err := os.ReadFile(errFile)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, "missing1") || !strings.Contains(content, "missing2") {
		t.Fatalf("expected both errors appended in errFile, got %q", content)
	}
}
