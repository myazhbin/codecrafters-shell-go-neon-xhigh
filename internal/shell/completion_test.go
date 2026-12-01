package shell

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runShellInteractive(t *testing.T, input string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	s := New(strings.NewReader(input), &out, &errOut)
	s.interactiveTest = true
	code := s.Run()
	return out.String(), errOut.String(), code
}

func TestBuiltinCompletion(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedOut string
	}{
		{
			name:        "complete echo",
			input:       "ech\thello\nexi\t\n",
			expectedOut: "$ echo hello\nhello\n$ exit \n",
		},
		{
			name:        "complete exit directly",
			input:       "exi\t\n",
			expectedOut: "$ exit \n",
		},
		{
			name:        "backspace then complete",
			input:       "ecj\x7fh\tworld\nexit\n",
			expectedOut: "$ ecj\b \bh" + "o world\nworld\n$ exit\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut, code := runShellInteractive(t, tc.input)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
			}
			if out != tc.expectedOut {
				t.Fatalf("expected stdout %q, got %q", tc.expectedOut, out)
			}
		})
	}
}

func TestCompletionWithArguments(t *testing.T) {
	input := "ech\thello\nech\tfoo bar\nexi\t0\n"
	expected := "$ echo hello\nhello\n$ echo foo bar\nfoo bar\n$ exit 0\n"

	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestMissingCompletions(t *testing.T) {
	input := "xyz\t\nexit\n"
	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ xyz\x07\n$ exit\n"
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "xyz: command not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestExecutableCompletion(t *testing.T) {
	dir := t.TempDir()
	missingDir := filepath.Join(t.TempDir(), "nonexistent")

	exePath := filepath.Join(dir, "custom_executable")
	if err := os.WriteFile(exePath, []byte("#!/bin/sh\necho ran\n"), 0755); err != nil {
		t.Fatal(err)
	}
	nonExecPath := filepath.Join(dir, "custom_nonexec")
	if err := os.WriteFile(nonExecPath, []byte("text"), 0644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", strings.Join([]string{missingDir, dir}, string(os.PathListSeparator)))

	input := "custom\t\nexit\n"
	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ custom_executable \nran\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestMultipleCompletions(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	for _, p := range []string{
		filepath.Join(dir1, "xyz_quz"),
		filepath.Join(dir2, "xyz_bar"),
		filepath.Join(dir1, "xyz_baz"),
		filepath.Join(dir2, "xyz_bar"), // duplicate across PATH
	} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("PATH", strings.Join([]string{dir1, dir2}, string(os.PathListSeparator)))

	input := "xyz_\t\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ xyz_\x07\nxyz_bar  xyz_baz  xyz_quz\n$ xyz_\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestPartialCompletions(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"xyz_foo", "xyz_foo_bar", "xyz_foo_bar_baz"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\necho ok\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("PATH", dir)

	input := "xyz_\t_\t_\t\nexit\n"
	out, errOut, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ xyz_foo_bar_baz \nok\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestFileCompletion(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hi\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hello_world.py"), []byte("print(1)\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	input := "cat re\t\nxyz hello\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ cat readme.txt \nhi\n$ xyz hello_world.py \n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestNestedFileCompletion(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	dir := t.TempDir()
	nestedDir := filepath.Join(dir, "path", "to")
	if err := os.MkdirAll(nestedDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, "file.txt"), []byte("nested-ok\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	input := "cat path/to/f\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ cat path/to/file.txt \nnested-ok\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestDirectoryCompletion(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "pig", "dog"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pig", "dog", "note.txt"), []byte("ok\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	input := "cat \t\t\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ cat pig/dog/note.txt \nok\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestMissingFileCompletions(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	input := "cat absent_filenam\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ cat absent_filenam\x07\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestMultipleFileMatches(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bar.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "foo"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	input := "echo \t\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ echo \x07\nbar.txt  foo/\n$ echo \n\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestPartialFileCompletions(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	dir := t.TempDir()
	for _, d := range []string{"xyz_foo", "xyz_foo_bar", "xyz_foo_bar_baz"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.txt"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	input := "echo xyz_\t_\t_\t\necho r\ta\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ echo xyz_foo_bar_baz/\nxyz_foo_bar_baz/\n$ echo readme.txt \nreadme.txt\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestMultiArgumentCompletions(t *testing.T) {
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWd) }()

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "bar"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "foo"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	input := "echo \t\tb\t f\tx\t\nexit\n"
	out, _, code := runShellInteractive(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expected := "$ echo \x07\nbar/  foo\n$ echo bar/ foo x\x07\nbar/ foo x\n$ exit\n"
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}
