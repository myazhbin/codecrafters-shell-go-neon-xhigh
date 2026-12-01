package shell

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompleteBuiltinRegistered(t *testing.T) {
	out, errOut, code := runShell(t, "type complete\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ complete is a shell builtin\n$ "
	if out != expected {
		t.Fatalf("expected %q, got %q", expected, out)
	}
}

func TestCompletePrintMissingSpecification(t *testing.T) {
	out, errOut, code := runShell(t, "complete -p git\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != "$ $ " {
		t.Fatalf("expected stdout %q, got %q", "$ $ ", out)
	}
	expectedErr := "complete: git: no completion specification\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestCompleteRegisterAndDisplay(t *testing.T) {
	input := "complete   -C    /path/to/git/completer   git\n" +
		"complete -p git\n" +
		"complete -C /path/to/docker/completer docker\n" +
		"complete -p docker\n" +
		"complete -p unknown\n" +
		"exit\n"

	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ $ complete -C '/path/to/git/completer' git\n" +
		"$ $ complete -C '/path/to/docker/completer' docker\n" +
		"$ $ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "complete: unknown: no completion specification\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestProgrammableSingleCompletion(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "docker_completer")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho run\n"), 0755); err != nil {
		t.Fatal(err)
	}

	input := "complete -C " + script + " docker\ndocker \t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ complete -C " + script + " docker\n$ docker run \n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestProgrammableNoCompletions(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "empty_completer")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
		t.Fatal(err)
	}

	input := "complete -C " + script + " docker\ndocker xyz\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ complete -C " + script + " docker\n$ docker xyz\x07\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestProgrammableCompletionArgs(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "git_completer")
	body := `#!/bin/sh
if [ "$1" = "mygit" ] && [ "$2" = "set" ] && [ "$3" = "remote" ]; then
  echo "set-url"
elif [ "$1" = "mygit" ] && [ "$2" = "" ] && [ "$3" = "mygit" ]; then
  echo "status"
fi
`
	if err := os.WriteFile(script, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}

	input := "complete -C " + script + " mygit\nmygit remote set\t\nmygit \t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ complete -C " + script + " mygit\n$ mygit remote set-url \n$ mygit status \n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestProgrammableCompletionEnvVars(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "env_completer")
	body := `#!/bin/sh
if [ "$COMP_LINE" = "mygit ad" ] && [ "$COMP_POINT" = "8" ] && [ "$1" = "mygit" ] && [ "$2" = "ad" ]; then
  echo "add"
fi
`
	if err := os.WriteFile(script, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}

	input := "complete -C " + script + " mygit\nmygit ad\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ complete -C " + script + " mygit\n$ mygit add \n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
	// Verify COMP_LINE was not leaked into shell's own environment
	if _, ok := os.LookupEnv("COMP_LINE"); ok {
		t.Fatalf("COMP_LINE leaked into shell environment")
	}
}

func TestProgrammableMultipleCandidates(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "multi_completer")
	body := "#!/bin/sh\nprintf 'push\\nadd\\ncommit\\n'\n"
	if err := os.WriteFile(script, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}

	input := "complete -C " + script + " mygit\nmygit \t\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ complete -C " + script + " mygit\n$ mygit \x07\nadd  commit  push\n$ mygit \n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestProgrammableLCP(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "lcp_completer")
	body := `#!/bin/sh
case "$2" in
  c) printf 'checkout\ncherry-pick\n' ;;
  chec) printf 'checkout\n' ;;
esac
`
	if err := os.WriteFile(script, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}

	input := "complete -C " + script + " mygit\nmygit c\tc\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ complete -C " + script + " mygit\n$ mygit checkout \n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestCompleteUnregister(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	emptyDir := t.TempDir()
	scriptDir := t.TempDir()
	script := filepath.Join(scriptDir, "git_completer")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho checkout\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(emptyDir); err != nil {
		t.Fatal(err)
	}

	input := "complete -C " + script + " mygit\n" +
		"complete -r mygit\n" +
		"complete -r nonexistent\n" +
		"complete -p mygit\n" +
		"mygit \t\n" +
		"exit\n"
	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ complete -C " + script + " mygit\n" +
		"$ complete -r mygit\n" +
		"$ complete -r nonexistent\n" +
		"$ complete -p mygit\n" +
		"$ mygit \x07\n" +
		"$ exit\n"
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "complete: mygit: no completion specification\nmygit: command not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}
