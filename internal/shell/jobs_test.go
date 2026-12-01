package shell

import (
	"bytes"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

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

func TestStartBackgroundJob(t *testing.T) {
	var out, errOut syncBuffer
	s := New(strings.NewReader("sleep 0.2 &\necho immediately\nexit\n"), &out, &errOut)

	start := time.Now()
	code := s.Run()
	elapsed := time.Since(start)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut.String())
	}
	// Must not block waiting for sleep 0.2 before echoing
	if elapsed > 150*time.Millisecond {
		t.Fatalf("shell blocked for %v waiting on background job", elapsed)
	}

	got := out.String()
	re := regexp.MustCompile(`^\$ \[1\] \d+\n\$ immediately\n\$ $`)
	if !re.MatchString(got) {
		t.Fatalf("unexpected stdout: %q", got)
	}

	// Wait for background goroutine to finish cleanly
	s.jobsMu.Lock()
	jobs := append([]*Job(nil), s.jobs...)
	s.jobsMu.Unlock()
	for _, j := range jobs {
		<-j.doneCh
	}
}
