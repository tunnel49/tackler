package run_test

import (
	"github.com/tunnel49/tackler/internal/run"

	"context"
	"strings"
	"testing"
)

func TestExecCapturesOutputCodeEnvDirAndStdin(t *testing.T) {
	dir := t.TempDir()
	res, err := run.Exec{}.Run(context.Background(), "sh", []string{"-c", `pwd; echo "$X"; cat; echo oops >&2; exit 3`},
		run.Opts{Dir: dir, Env: map[string]string{"X": "from-env"}, Stdin: "from-stdin\n"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Code != 3 || res.Stderr != "oops\n" {
		t.Errorf("code %d, stderr %q", res.Code, res.Stderr)
	}
	lines := strings.Split(strings.TrimSpace(res.Stdout), "\n")
	if len(lines) != 3 || !strings.HasSuffix(lines[0], strings.TrimPrefix(dir, "/private")) || lines[1] != "from-env" || lines[2] != "from-stdin" {
		t.Errorf("stdout %q", res.Stdout)
	}
}

func TestExecCannotStart(t *testing.T) {
	if _, err := (run.Exec{}).Run(context.Background(), "no-such-command-tackler", nil, run.Opts{}); err == nil {
		t.Fatal("want an error for a command that doesn't exist")
	}
}

func TestOutput(t *testing.T) {
	got, err := run.Output(context.Background(), run.Exec{}, "sh", []string{"-c", "echo '  hi  '"}, run.Opts{})
	if err != nil || got != "hi" {
		t.Fatalf("%q, %v", got, err)
	}
	_, err = run.Output(context.Background(), run.Exec{}, "sh", []string{"-c", "echo denied >&2; exit 1"}, run.Opts{})
	if err == nil || !strings.Contains(err.Error(), "exit 1: denied") {
		t.Fatalf("got %v", err)
	}
}

func TestFakeAnswersByPrefixAndRecords(t *testing.T) {
	var seen []string
	f := &run.Fake{
		Responses: []run.Response{{Prefix: "gcloud auth", Result: run.Result{Stdout: "tok"}}, {Prefix: "gcloud", Result: run.Result{Code: 1}}},
		OnRun:     func(c run.Call) { seen = append(seen, c.Name) },
	}
	r1, _ := f.Run(context.Background(), "gcloud", []string{"auth", "print-access-token"}, run.Opts{})
	r2, _ := f.Run(context.Background(), "gcloud", []string{"kms"}, run.Opts{})
	r3, _ := f.Run(context.Background(), "tofu", []string{"plan"}, run.Opts{Dir: "d"})
	if r1.Stdout != "tok" || r2.Code != 1 || r3.Code != 0 {
		t.Errorf("answers: %+v %+v %+v", r1, r2, r3)
	}
	if got := strings.Join(f.Lines(), "|"); got != "gcloud auth print-access-token|gcloud kms|tofu plan" || f.Calls[2].Opts.Dir != "d" || len(seen) != 3 {
		t.Errorf("recorded: %s, %v", got, seen)
	}
}
