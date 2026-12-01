package shell

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func writeExecScript(path, content string) error {
	return os.WriteFile(path, []byte(content), 0755)
}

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

func TestBackgroundJobOutput(t *testing.T) {
	dir := t.TempDir()
	script := dir + "/bg_printer"
	body := "#!/bin/sh\nsleep 0.05\necho \"hello from background\"\n"
	if err := writeExecScript(script, body); err != nil {
		t.Fatal(err)
	}

	var out, errOut syncBuffer
	s := New(strings.NewReader(script+" &\necho foreground\nsleep 0.15\nexit\n"), &out, &errOut)
	code := s.Run()
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut.String())
	}

	s.jobsMu.Lock()
	jobs := append([]*Job(nil), s.jobs...)
	s.jobsMu.Unlock()
	for _, j := range jobs {
		<-j.doneCh
	}

	got := out.String()
	if !strings.Contains(got, "foreground\n") || !strings.Contains(got, "hello from background\n") {
		t.Fatalf("expected both foreground and background output, got %q", got)
	}
}

func TestListSingleJob(t *testing.T) {
	var out, errOut syncBuffer
	s := New(strings.NewReader("sleep 0.3 &\njobs\nexit\n"), &out, &errOut)
	code := s.Run()
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut.String())
	}

	got := out.String()
	expectedLine := "[1]+  Running                 sleep 0.3 &\n"
	if !strings.Contains(got, expectedLine) {
		t.Fatalf("expected %q in stdout, got %q", expectedLine, got)
	}

	s.jobsMu.Lock()
	jobs := append([]*Job(nil), s.jobs...)
	s.jobsMu.Unlock()
	for _, j := range jobs {
		<-j.doneCh
	}
}

func TestListMultipleJobs(t *testing.T) {
	var out, errOut syncBuffer
	s := New(strings.NewReader("sleep 0.3 &\njobs\nsleep 0.4 &\njobs\nsleep 0.5 &\njobs\nexit\n"), &out, &errOut)
	code := s.Run()
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut.String())
	}

	got := out.String()
	wantSubstrings := []string{
		"[1]+  Running                 sleep 0.3 &\n",
		"[1]-  Running                 sleep 0.3 &\n[2]+  Running                 sleep 0.4 &\n",
		"[1]   Running                 sleep 0.3 &\n[2]-  Running                 sleep 0.4 &\n[3]+  Running                 sleep 0.5 &\n",
	}
	for _, want := range wantSubstrings {
		if !strings.Contains(got, want) {
			t.Fatalf("expected substring %q in stdout, got %q", want, got)
		}
	}

	s.jobsMu.Lock()
	jobs := append([]*Job(nil), s.jobs...)
	s.jobsMu.Unlock()
	for _, j := range jobs {
		<-j.doneCh
	}
}

func TestReapOneJob(t *testing.T) {
	var out, errOut syncBuffer
	s := New(strings.NewReader("sleep 0.1 &\njobs\nsleep 0.2\njobs\njobs\nexit\n"), &out, &errOut)
	code := s.Run()
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut.String())
	}

	got := out.String()
	runningLine := "[1]+  Running                 sleep 0.1 &\n"
	doneLine := "[1]+  Done                    sleep 0.1\n"
	if !strings.Contains(got, runningLine) {
		t.Fatalf("expected running line %q in %q", runningLine, got)
	}
	if strings.Count(got, doneLine) != 1 {
		t.Fatalf("expected done line %q exactly once in %q", doneLine, got)
	}
}

func TestReapMultipleJobs(t *testing.T) {
	// Use io.Pipe so we can let jobs finish while the shell is waiting at the prompt,
	// testing explicit reaping via `jobs`.
	pr, pw := io.Pipe()
	var out, errOut syncBuffer
	s := New(pr, &out, &errOut)

	done := make(chan int, 1)
	go func() {
		done <- s.Run()
	}()

	writeCmd := func(cmd string) {
		_, _ = io.WriteString(pw, cmd+"\n")
	}

	writeCmd("sleep 0.7 &")
	writeCmd("sleep 0.05 &")
	writeCmd("sleep 0.25 &")
	time.Sleep(150 * time.Millisecond)
	writeCmd("jobs")
	time.Sleep(200 * time.Millisecond)
	writeCmd("jobs")
	writeCmd("jobs")
	writeCmd("exit")
	_ = pw.Close()

	code := <-done
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut.String())
	}

	got := out.String()
	want1 := "[1]   Running                 sleep 0.7 &\n[2]-  Done                    sleep 0.05\n[3]+  Running                 sleep 0.25 &\n"
	want2 := "[1]-  Running                 sleep 0.7 &\n[3]+  Done                    sleep 0.25\n"
	want3 := "[1]+  Running                 sleep 0.7 &\n"
	for _, want := range []string{want1, want2, want3} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in stdout, got %q", want, got)
		}
	}

	s.jobsMu.Lock()
	jobs := append([]*Job(nil), s.jobs...)
	s.jobsMu.Unlock()
	for _, j := range jobs {
		<-j.doneCh
	}
}

func TestReapBeforeNextPrompt(t *testing.T) {
	pr, pw := io.Pipe()
	var out, errOut syncBuffer
	s := New(pr, &out, &errOut)

	done := make(chan int, 1)
	go func() {
		done <- s.Run()
	}()

	_, _ = io.WriteString(pw, "sleep 0.5 &\nsleep 0.05 &\n")
	time.Sleep(150 * time.Millisecond)
	_, _ = io.WriteString(pw, "echo banana\njobs\nexit\n")
	_ = pw.Close()

	code := <-done
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut.String())
	}

	got := out.String()
	want := "banana\n[2]+  Done                    sleep 0.05\n$ [1]+  Running                 sleep 0.5 &\n"
	if !strings.Contains(got, want) {
		t.Fatalf("expected %q in stdout, got %q", want, got)
	}

	s.jobsMu.Lock()
	jobs := append([]*Job(nil), s.jobs...)
	s.jobsMu.Unlock()
	for _, j := range jobs {
		<-j.doneCh
	}
}

func TestRecycleJobNumbers(t *testing.T) {
	// Case 1: All jobs finish -> resets to [1]
	t.Run("reset to 1 when table empty", func(t *testing.T) {
		pr, pw := io.Pipe()
		var out, errOut syncBuffer
		s := New(pr, &out, &errOut)

		done := make(chan int, 1)
		go func() { done <- s.Run() }()

		_, _ = io.WriteString(pw, "sleep 0.05 &\n")
		time.Sleep(150 * time.Millisecond)
		_, _ = io.WriteString(pw, "echo done\nsleep 0.3 &\njobs\nexit\n")
		_ = pw.Close()

		<-done
		got := out.String()
		if !strings.Contains(got, "[1]+  Done                    sleep 0.05\n") {
			t.Fatalf("expected reaped job 1 in %q", got)
		}
		if !strings.Contains(got, "[1]+  Running                 sleep 0.3 &\n") {
			t.Fatalf("expected recycled job [1] in %q", got)
		}
		s.jobsMu.Lock()
		jobs := append([]*Job(nil), s.jobs...)
		s.jobsMu.Unlock()
		for _, j := range jobs {
			<-j.doneCh
		}
	})

	// Case 2: Job 2 exits while Job 1 remains -> next job gets [2]
	t.Run("reuse highest+1 when job 2 finishes", func(t *testing.T) {
		pr, pw := io.Pipe()
		var out, errOut syncBuffer
		s := New(pr, &out, &errOut)

		done := make(chan int, 1)
		go func() { done <- s.Run() }()

		_, _ = io.WriteString(pw, "sleep 0.5 &\nsleep 0.05 &\n")
		time.Sleep(150 * time.Millisecond)
		_, _ = io.WriteString(pw, "echo word\nsleep 0.4 &\njobs\nexit\n")
		_ = pw.Close()

		<-done
		got := out.String()
		want := "[1]-  Running                 sleep 0.5 &\n[2]+  Running                 sleep 0.4 &\n"
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in %q", want, got)
		}
		s.jobsMu.Lock()
		jobs := append([]*Job(nil), s.jobs...)
		s.jobsMu.Unlock()
		for _, j := range jobs {
			<-j.doneCh
		}
	})
}
