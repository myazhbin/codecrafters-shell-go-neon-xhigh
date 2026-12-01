package shell

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
)

type pipePair struct {
	r *os.File
	w *os.File
}

type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (sw *syncWriter) Write(p []byte) (int, error) {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	return sw.w.Write(p)
}

func (s *Shell) runPipeline(cmds []Command) {
	n := len(cmds)
	if n == 0 {
		return
	}

	sharedErr := s.err
	if _, isFile := sharedErr.(*os.File); !isFile {
		sharedErr = &syncWriter{w: sharedErr}
	}

	pipes := make([]pipePair, n-1)
	for i := 0; i < n-1; i++ {
		r, w, err := os.Pipe()
		if err != nil {
			for j := 0; j < i; j++ {
				_ = pipes[j].r.Close()
				_ = pipes[j].w.Close()
			}
			fmt.Fprintf(s.err, "pipe error: %v\n", err)
			return
		}
		pipes[i] = pipePair{r: r, w: w}
	}

	var wg sync.WaitGroup

	for i, cmd := range cmds {
		var pipeIn *os.File
		var pipeOut *os.File
		if i > 0 {
			pipeIn = pipes[i-1].r
		}
		if i < n-1 {
			pipeOut = pipes[i].w
		}

		var out io.Writer = s.out
		if pipeOut != nil {
			out = pipeOut
		}
		var errOut io.Writer = sharedErr

		var redirFiles []*os.File
		redirOK := true
		for _, r := range cmd.Redirects {
			flags := os.O_CREATE | os.O_WRONLY
			if r.Append {
				flags |= os.O_APPEND
			} else {
				flags |= os.O_TRUNC
			}
			f, err := os.OpenFile(r.Path, flags, 0644)
			if err != nil {
				fmt.Fprintf(s.err, "%s: %v\n", r.Path, err)
				redirOK = false
				break
			}
			redirFiles = append(redirFiles, f)
			if r.FD == 2 {
				errOut = f
			} else {
				out = f
			}
		}

		closeAll := func() {
			if pipeIn != nil {
				_ = pipeIn.Close()
			}
			if pipeOut != nil {
				_ = pipeOut.Close()
			}
			for _, f := range redirFiles {
				_ = f.Close()
			}
		}

		if !redirOK || len(cmd.Args) == 0 {
			closeAll()
			continue
		}

		name := cmd.Args[0]
		args := cmd.Args[1:]

		if fn, isBuiltin := s.builtins[name]; isBuiltin {
			wg.Add(1)
			go func(fn builtinFunc, args []string, out, errOut io.Writer, pIn, pOut *os.File, rFiles []*os.File) {
				defer wg.Done()
				defer func() {
					if pOut != nil {
						_ = pOut.Close()
					}
					if pIn != nil {
						_ = pIn.Close()
					}
					for _, f := range rFiles {
						_ = f.Close()
					}
				}()
				// Execute builtin (avoid mutating parent exit flag inside a pipeline sub-stage)
				if name != "exit" {
					fn(s, args, out, errOut)
				}
			}(fn, args, out, errOut, pipeIn, pipeOut, redirFiles)
			continue
		}

		fullPath, ok := findExecutable(name)
		if !ok {
			fmt.Fprintf(errOut, "%s: command not found\n", name)
			closeAll()
			continue
		}

		c := exec.Command(fullPath, args...)
		c.Args[0] = name
		if pipeIn != nil {
			c.Stdin = pipeIn
		} else if f, ok := s.in.(*os.File); ok {
			c.Stdin = f
		}
		c.Stdout = out
		c.Stderr = errOut

		if err := c.Start(); err != nil {
			fmt.Fprintf(errOut, "%s: %v\n", name, err)
			closeAll()
			continue
		}

		// Parent immediately closes pipe ends passed to child so EOF / SIGPIPE propagate cleanly.
		if pipeIn != nil {
			_ = pipeIn.Close()
		}
		if pipeOut != nil {
			_ = pipeOut.Close()
		}
		for _, f := range redirFiles {
			_ = f.Close()
		}

		wg.Add(1)
		go func(c *exec.Cmd) {
			defer wg.Done()
			_ = c.Wait()
		}(c)
	}

	wg.Wait()
}
