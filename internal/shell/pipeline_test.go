package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDualCommandPipeline(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "fruits.txt")
	content := "apple\nbanana\ncherry\ndate\nelderberry\n"
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	out, errOut, code := runShell(t, "cat "+filePath+" | wc -l\nyes hello | head -n 3\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	if !strings.Contains(out, "5") {
		t.Fatalf("expected line count 5 in stdout, got %q", out)
	}
	if !strings.Contains(out, "hello\nhello\nhello\n") {
		t.Fatalf("expected 3 hellos from streaming pipeline, got %q", out)
	}
}

func TestPipelinesWithBuiltins(t *testing.T) {
	input := "echo apple-orange | wc -c\nls | type exit\necho hello | type echo\nexit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	if !strings.Contains(out, "13\n") {
		t.Fatalf("expected byte count 13 in stdout, got %q", out)
	}
	if !strings.Contains(out, "exit is a shell builtin\n") {
		t.Fatalf("expected 'exit is a shell builtin' in stdout, got %q", out)
	}
	if !strings.Contains(out, "echo is a shell builtin\n") {
		t.Fatalf("expected 'echo is a shell builtin' in stdout, got %q", out)
	}
}

func TestMultiCommandPipelines(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "lines.txt")
	content := "alpha\nbeta\ngamma\ndelta\nepsilon\n"
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	outFile := filepath.Join(dir, "piped.txt")

	input := "cat " + filePath + " | head -n 4 | tail -n 2 | grep gamma\n" +
		"echo one two three | tr ' ' '\\n' | sort | wc -l > " + outFile + "\n" +
		"exit\n"

	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	if !strings.Contains(out, "gamma\n") {
		t.Fatalf("expected 'gamma' in stdout, got %q", out)
	}
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != "3" {
		t.Fatalf("expected 3 in redirected pipeline file, got %q", string(data))
	}
}
