package shell

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeclareBuiltinRegistered(t *testing.T) {
	out, errOut, code := runShell(t, "type declare\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ declare is a shell builtin\n$ "
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestDeclarePrintMissingVariable(t *testing.T) {
	out, errOut, code := runShell(t, "declare -p missing_variable\nexit\n")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if out != "$ $ " {
		t.Fatalf("expected stdout %q, got %q", "$ $ ", out)
	}
	expectedErr := "declare: missing_variable: not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestDeclareStoreAndDisplay(t *testing.T) {
	input := "declare foo=bar\n" +
		"declare -p foo\n" +
		"declare -p missing_variable\n" +
		"declare foo=bar2\n" +
		"declare -p foo\n" +
		"declare empty=\n" +
		"declare -p empty\n" +
		"exit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ $ declare -- foo=\"bar\"\n" +
		"$ $ $ declare -- foo=\"bar2\"\n" +
		"$ $ declare -- empty=\"\"\n" +
		"$ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "declare: missing_variable: not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestDeclareValidateVariableNames(t *testing.T) {
	input := "declare 23=x\n" +
		"declare foo-bar=1\n" +
		"declare =empty\n" +
		"declare _FOO_1=bar\n" +
		"declare -p _FOO_1\n" +
		"declare -p 23\n" +
		"exit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	expectedOut := "$ $ $ $ $ declare -- _FOO_1=\"bar\"\n$ $ "
	if out != expectedOut {
		t.Fatalf("expected stdout %q, got %q", expectedOut, out)
	}
	expectedErr := "declare: `23=x': not a valid identifier\n" +
		"declare: `foo-bar=1': not a valid identifier\n" +
		"declare: `=empty': not a valid identifier\n" +
		"declare: 23: not found\n"
	if errOut != expectedErr {
		t.Fatalf("expected stderr %q, got %q", expectedErr, errOut)
	}
}

func TestExpandSimpleVariables(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "arg_printer")
	body := "#!/bin/sh\necho \"argc=$#\"\ni=1\nfor a in \"$@\"; do\n  echo \"arg$i=$a\"\n  i=$((i+1))\ndone\n"
	if err := os.WriteFile(script, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	input := "declare Variable_1=Value_1\n" +
		"declare Variable_2=Value2\n" +
		"echo $Variable_1 $Variable_2\n" +
		"arg_printer $Variable_1 $Variable_2\n" +
		"echo '$Variable_1' \"$Variable_1\" \\$Variable_1 \"\\$Variable_1\"\n" +
		"echo pre-$Variable_1/post\n" +
		"declare -p Variable_1\n" +
		"exit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ $ $ Value_1 Value2\n" +
		"$ argc=2\narg1=Value_1\narg2=Value2\n" +
		"$ $Variable_1 Value_1 $Variable_1 $Variable_1\n" +
		"$ pre-Value_1/post\n" +
		"$ declare -- Variable_1=\"Value_1\"\n" +
		"$ "
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestExpandBracedVariables(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "arg_printer")
	body := "#!/bin/sh\necho \"argc=$#\"\ni=1\nfor a in \"$@\"; do\n  echo \"arg$i=$a\"\n  i=$((i+1))\ndone\n"
	if err := os.WriteFile(script, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	input := "declare Item=widget\n" +
		"declare Foo1=Bar2\n" +
		"declare Var1=foo\n" +
		"declare Var2=bar\n" +
		"echo ${Var1}end\n" +
		"echo ${Var1}and${Var2}\n" +
		"arg_printer stock_${Item}_id ${Foo1}\n" +
		"echo \"in_${Item}_quotes\" '${Item}' \\${Item}\n" +
		"exit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ $ $ $ $ fooend\n" +
		"$ fooandbar\n" +
		"$ argc=2\narg1=stock_widget_id\narg2=Bar2\n" +
		"$ in_widget_quotes ${Item} ${Item}\n" +
		"$ "
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}

func TestExpandEmptyAndUnsetVariables(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "arg_printer")
	body := "#!/bin/sh\necho \"argc=$#\"\ni=1\nfor a in \"$@\"; do\n  echo \"arg$i=[$a]\"\n  i=$((i+1))\ndone\n"
	if err := os.WriteFile(script, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	input := "declare existing=existingsvalue\n" +
		"declare empty=\n" +
		"arg_printer ${missing1}end ${existing} ${missing2} $missing3 $empty\n" +
		"arg_printer \"${missing2}\" \"$empty\" pre$missing1\n" +
		"exit\n"
	out, errOut, code := runShell(t, input)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, errOut)
	}
	expected := "$ $ $ argc=2\narg1=[end]\narg2=[existingsvalue]\n" +
		"$ argc=3\narg1=[]\narg2=[]\narg3=[pre]\n" +
		"$ "
	if out != expected {
		t.Fatalf("expected stdout %q, got %q", expected, out)
	}
}
