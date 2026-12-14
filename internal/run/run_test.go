package run_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
)

func TestCapturesOutputAndExitCode(t *testing.T) {
	res, err := run.Command{Name: "/bin/sh", Args: []string{"-c", "echo out; echo err >&2; exit 3"}}.Run()
	if err != nil || res.Code != 3 || res.Stdout != "out\n" || res.Stderr != "err\n" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestAProgramThatCantStartIsAnError(t *testing.T) {
	if _, err := (run.Command{Name: "/nonexistent"}).Run(); err == nil {
		t.Fatal("no error")
	}
}

func TestDirAndExactEnvironment(t *testing.T) {
	dir := t.TempDir()
	res, err := run.Command{Name: "/bin/sh", Args: []string{"-c", "pwd; echo [$A] [$HOME]"}, Dir: dir, Env: []string{"A=x"}}.Run()
	want, _ := filepath.EvalSymlinks(dir)
	if err != nil || res.Stdout != want+"\n[x] []\n" {
		t.Fatalf("%q %v", res.Stdout, err)
	}
}

func TestPassThroughCopiesOutput(t *testing.T) {
	var out, errb bytes.Buffer
	res, err := run.Command{Name: "/bin/sh", Args: []string{"-c", "echo shown; echo warn >&2"}, Stdout: &out, Stderr: &errb}.Run()
	if err != nil || out.String() != "shown\n" || errb.String() != "warn\n" || !strings.Contains(res.Stdout, "shown") {
		t.Fatalf("%q %q %+v %v", out.String(), errb.String(), res, err)
	}
}

// Exec is the Runner that starts real programs, as Command.Run does.
func TestExecIsARunner(t *testing.T) {
	var r run.Runner = run.Exec{}
	res, err := r.Run(run.Command{Name: "/bin/sh", Args: []string{"-c", "echo out; exit 4"}})
	if err != nil || res.Code != 4 || res.Stdout != "out\n" {
		t.Fatalf("%+v %v", res, err)
	}
	if _, err := r.Run(run.Command{Name: "/nonexistent"}); err == nil {
		t.Fatal("no error")
	}
}

func TestFailedCarriesTheProgramsOwnMessage(t *testing.T) {
	res, err := run.Command{Name: "/bin/sh", Args: []string{"-c", "echo 'ERROR: PERMISSION_DENIED on the ring' >&2; exit 1"}}.Run()
	f := res.Failed(err)
	if f == nil || !strings.Contains(f.Error(), "ERROR: PERMISSION_DENIED on the ring") {
		t.Fatalf("Failed = %v, want the program's message", f)
	}
	if f := (run.Result{Code: 2, Stdout: "ya29.a-token\n"}).Failed(nil); f == nil || strings.Contains(f.Error(), "ya29") {
		t.Errorf("Failed = %v, want a failure that never repeats standard output (it can hold a token)", f)
	}
	if f := (run.Result{}).Failed(nil); f != nil {
		t.Errorf("Failed = %v for exit 0", f)
	}
	if _, err := (run.Command{Name: "/nonexistent"}).Run(); (run.Result{}).Failed(err) == nil {
		t.Error("a program that can't start is no failure")
	}
}

func TestStdinIsGivenToTheProgram(t *testing.T) {
	res, err := run.Command{Name: "/bin/cat", Stdin: strings.NewReader("given\n")}.Run()
	if err != nil || res.Stdout != "given\n" {
		t.Fatalf("%+v %v", res, err)
	}
}
