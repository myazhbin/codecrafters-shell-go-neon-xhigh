package shell

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

// Shell holds the runtime state and I/O streams for the shell.
type Shell struct {
	in              io.Reader
	out             io.Writer
	err             io.Writer
	builtins        map[string]builtinFunc
	completions     map[string]string
	vars            map[string]shellVar
	jobsMu          sync.Mutex
	jobs             []*Job
	history          []string
	historySavedIdx  int
	shouldExit       bool
	exitCode         int
	interactiveTest  bool
}

// New creates a new Shell with the given I/O streams.
func New(in io.Reader, out, errOut io.Writer) *Shell {
	s := &Shell{
		in:          in,
		out:         out,
		err:         errOut,
		completions: make(map[string]string),
		vars:        make(map[string]shellVar),
	}
	s.initBuiltins()
	return s
}

// Run executes the shell REPL loop and returns the exit status code.
func (s *Shell) Run() int {
	s.loadStartupHistory()
	defer s.saveExitHistory()
	interactive := s.isInteractive()
	var reader *bufio.Reader
	if !interactive {
		reader = bufio.NewReader(s.in)
	}

	for {
		s.reapCompletedJobs()
		fmt.Fprint(s.out, "$ ")

		var line string
		var err error
		if interactive {
			line, err = s.readLineInteractive()
			if err != nil && len(line) == 0 {
				return s.exitCode
			}
		} else {
			line, err = reader.ReadString('\n')
			if err != nil && len(line) == 0 {
				return s.exitCode
			}
			line = strings.TrimRight(line, "\r\n")
		}

		s.evalLine(line)

		if s.shouldExit {
			return s.exitCode
		}

		if err != nil {
			return s.exitCode
		}
	}
}

func (s *Shell) evalLine(line string) {
	if strings.TrimSpace(line) != "" {
		s.addHistory(line)
	}
	pl := ParsePipelineWithLookup(line, s.lookupVar)
	if len(pl.Commands) == 0 {
		return
	}

	if len(pl.Commands) > 1 {
		s.runPipeline(pl.Commands)
		return
	}

	cmd := pl.Commands[0]
	if len(cmd.Args) == 0 {
		return
	}

	out := s.out
	errOut := s.err
	var openedFiles []*os.File
	closeFiles := func() {
		for _, f := range openedFiles {
			_ = f.Close()
		}
	}

	for _, r := range cmd.Redirects {
		flags := os.O_CREATE | os.O_WRONLY
		if r.Append {
			flags |= os.O_APPEND
		} else {
			flags |= os.O_TRUNC
		}
		f, err := os.OpenFile(r.Path, flags, 0644)
		if err != nil {
			closeFiles()
			fmt.Fprintf(s.err, "%s: %v\n", r.Path, err)
			return
		}
		openedFiles = append(openedFiles, f)
		if r.FD == 2 {
			errOut = f
		} else {
			out = f
		}
	}

	name := cmd.Args[0]
	if cmd.Background {
		if found := s.startBackgroundJob(line, name, cmd.Args[1:], out, errOut, openedFiles); found {
			return
		}
		fmt.Fprintf(errOut, "%s: command not found\n", name)
		return
	}

	defer closeFiles()

	if fn, ok := s.builtins[name]; ok {
		fn(s, cmd.Args[1:], out, errOut)
		return
	}

	if found, _ := s.runExternal(name, cmd.Args[1:], s.in, out, errOut); found {
		return
	}

	fmt.Fprintf(errOut, "%s: command not found\n", name)
}
