package run_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
)

func sh(t *testing.T) string {
	t.Helper()
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("no /bin/sh")
	}
	return "/bin/sh"
}

func TestExitCodeAndOutputAreReturned(t *testing.T) {
	res, err := run.Exec{}.Run(context.Background(), sh(t), []string{"-c", "echo out; echo err >&2; exit 3"}, run.Opts{})
	if err != nil || res.Code != 3 || res.Stdout != "out\n" || res.Stderr != "err\n" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestAMissingProgramIsAnError(t *testing.T) {
	if _, err := (run.Exec{}).Run(context.Background(), "/nonexistent/prog", nil, run.Opts{}); err == nil {
		t.Fatal("no error")
	}
}

func TestDirAndEnv(t *testing.T) {
	dir := t.TempDir()
	res, err := run.Exec{}.Run(context.Background(), sh(t), []string{"-c", "pwd; echo $A"}, run.Opts{Dir: dir, Env: map[string]string{"A": "x"}})
	want, _ := filepath.EvalSymlinks(dir)
	if err != nil || res.Stdout != want+"\nx\n" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestDroppedPrefixesAreNotInherited(t *testing.T) {
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "/creds.json")
	t.Setenv("KEEP_ME", "yes")
	res, err := run.Exec{}.Run(context.Background(), sh(t), []string{"-c", "echo [$GOOGLE_APPLICATION_CREDENTIALS] [$GOOGLE_OAUTH_ACCESS_TOKEN] [$KEEP_ME]"},
		run.Opts{Drop: []string{"GOOGLE_"}, Env: map[string]string{"GOOGLE_OAUTH_ACCESS_TOKEN": "tok"}})
	if err != nil || strings.TrimSpace(res.Stdout) != "[] [tok] [yes]" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestStreamWritesToOut(t *testing.T) {
	var buf bytes.Buffer
	res, err := run.Exec{Out: &buf}.Run(context.Background(), sh(t), []string{"-c", "echo shown; echo also >&2"}, run.Opts{Stream: true})
	if err != nil || !strings.Contains(buf.String(), "shown") || !strings.Contains(buf.String(), "also") || res.Code != 0 {
		t.Fatalf("%+v %v %q", res, err, buf.String())
	}
}
