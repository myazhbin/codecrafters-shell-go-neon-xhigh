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
