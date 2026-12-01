package shell

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// Job represents a background job managed by the shell.
type Job struct {
	ID          int
	PID         int
	Command     string
	Done        bool
	Err         error
	doneCh      chan struct{}
	proc        *os.Process
	openedFiles []*os.File
}

func (s *Shell) nextJobIDLocked() int {
	maxID := 0
	for _, j := range s.jobs {
		if j.ID > maxID {
			maxID = j.ID
		}
	}
	return maxID + 1
}

func (s *Shell) startBackgroundJob(cmdLine string, name string, args []string, out, errOut io.Writer, openedFiles []*os.File) bool {
	fullPath, ok := findExecutable(name)
	if !ok {
		for _, f := range openedFiles {
			_ = f.Close()
		}
		return false
	}

	c := exec.Command(fullPath, args...)
	c.Args[0] = name
	c.Stdout = out
	c.Stderr = errOut

	if err := c.Start(); err != nil {
		for _, f := range openedFiles {
			_ = f.Close()
		}
		fmt.Fprintf(errOut, "%s: %v\n", name, err)
		return true
	}

	displayCmd := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(cmdLine), "&"))
	_, outIsFile := out.(*os.File)
	_, errIsFile := errOut.(*os.File)
	useSyncWait := outIsFile && errIsFile

	s.jobsMu.Lock()
	job := &Job{
		ID:      s.nextJobIDLocked(),
		PID:     c.Process.Pid,
		Command: displayCmd,
		doneCh:  make(chan struct{}),
	}
	if useSyncWait {
		job.proc = c.Process
		job.openedFiles = openedFiles
	}
	s.jobs = append(s.jobs, job)
	s.jobsMu.Unlock()

	fmt.Fprintf(s.out, "[%d] %d\n", job.ID, job.PID)

	if !useSyncWait {
		go func() {
			err := c.Wait()
			for _, f := range openedFiles {
				_ = f.Close()
			}
			s.jobsMu.Lock()
			job.Done = true
			job.Err = err
			s.jobsMu.Unlock()
			close(job.doneCh)
		}()
	}

	return true
}

func (s *Shell) pollJobsLocked() {
	for _, job := range s.jobs {
		if job.Done || job.proc == nil {
			continue
		}
		var ws syscall.WaitStatus
		wpid, err := syscall.Wait4(job.PID, &ws, syscall.WNOHANG, nil)
		if wpid == job.PID || err == syscall.ECHILD {
			for _, f := range job.openedFiles {
				_ = f.Close()
			}
			job.openedFiles = nil
			_ = job.proc.Release()
			job.proc = nil
			job.Done = true
			close(job.doneCh)
		}
	}
}

func formatJobLine(job *Job, marker byte, status string, includeAmp bool) string {
	cmdStr := job.Command
	if includeAmp {
		cmdStr += " &"
	}
	return fmt.Sprintf("[%d]%c  %-24s%s\n", job.ID, marker, status, cmdStr)
}

func jobMarker(idx, total int) byte {
	if idx == total-1 {
		return '+'
	}
	if idx == total-2 {
		return '-'
	}
	return ' '
}

func builtinJobs(s *Shell, args []string, out, errOut io.Writer) int {
	s.jobsMu.Lock()
	defer s.jobsMu.Unlock()

	s.pollJobsLocked()

	total := len(s.jobs)
	remaining := make([]*Job, 0, total)
	for i, job := range s.jobs {
		marker := jobMarker(i, total)
		if job.Done {
			fmt.Fprint(out, formatJobLine(job, marker, "Done", false))
		} else {
			fmt.Fprint(out, formatJobLine(job, marker, "Running", true))
			remaining = append(remaining, job)
		}
	}
	s.jobs = remaining
	return 0
}

// reapCompletedJobs prints Done status for any completed background jobs
// and removes them from the job table.
func (s *Shell) reapCompletedJobs() {
	s.jobsMu.Lock()
	defer s.jobsMu.Unlock()

	if len(s.jobs) == 0 {
		return
	}

	s.pollJobsLocked()

	total := len(s.jobs)
	remaining := make([]*Job, 0, total)
	for i, job := range s.jobs {
		if job.Done {
			marker := jobMarker(i, total)
			fmt.Fprint(s.out, formatJobLine(job, marker, "Done", false))
		} else {
			remaining = append(remaining, job)
		}
	}
	s.jobs = remaining
}
