package clitest_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

// shell runs a shell script as the command under test, so these tests exercise the fake the way a
// built command does: through PATH.
func shell(t *testing.T, script string) string {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	p := filepath.Join(t.TempDir(), "cmd.sh")
	if err := os.WriteFile(p, []byte("#!"+sh+"\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRuleAnswersFirstMatchingPrefix(t *testing.T) {
	f := clitest.NewFake(t, false,
		clitest.Rule{Prefix: "gcloud kms", Stdout: "key\n", Stderr: "warn\n", Code: 3},
		clitest.Rule{Prefix: "gcloud", Stdout: "other\n"},
	)
	res := f.Run(shell(t, "gcloud kms keys list --x; echo code=$?\n"), t.TempDir(), nil)
	if !strings.Contains(res.Output, "key\n") || !strings.Contains(res.Output, "warn\n") || !strings.Contains(res.Output, "code=3") {
		t.Fatalf("%+v", res)
	}
}

func TestOnceRuleAnswersOnce(t *testing.T) {
	f := clitest.NewFake(t, false, clitest.Rule{Prefix: "tofu plan", Code: 2, Once: true})
	res := f.Run(shell(t, "tofu plan; echo a=$?; tofu plan; echo b=$?\n"), t.TempDir(), nil)
	if !strings.Contains(res.Output, "a=2") || !strings.Contains(res.Output, "b=0") {
		t.Fatalf("%+v", res)
	}
}

func TestContainsNarrowsARule(t *testing.T) {
	f := clitest.NewFake(t, false, clitest.Rule{Prefix: "tofu plan", Contains: "-refresh=false", Code: 2})
	res := f.Run(shell(t, "tofu plan; echo a=$?; tofu plan -refresh=false; echo b=$?\n"), t.TempDir(), nil)
	if !strings.Contains(res.Output, "a=0") || !strings.Contains(res.Output, "b=2") {
		t.Fatalf("%+v", res)
	}
}

func TestCallsRecordLineDirAndCredentials(t *testing.T) {
	f := clitest.NewFake(t, false)
	dir := t.TempDir()
	env := map[string]string{"GOOGLE_OAUTH_ACCESS_TOKEN": "tok", "TF_ENCRYPTION": "enc", "OTHER": "x"}
	f.Run(shell(t, "tofu init -input=false\n"), dir, env)
	calls := f.Calls()
	if len(calls) != 1 {
		t.Fatalf("%+v", calls)
	}
	c := calls[0]
	if c.Line != "tofu init -input=false" || c.Env["GOOGLE_OAUTH_ACCESS_TOKEN"] != "tok" || c.Env["TF_ENCRYPTION"] != "enc" || c.Env["OTHER"] != "" {
		t.Errorf("%+v", c)
	}
	if got, _ := filepath.EvalSymlinks(c.Dir); got != mustEval(t, dir) {
		t.Errorf("dir %q, want %q", c.Dir, dir)
	}
	if !f.Has("tofu init -input=false") || !f.HasPrefix("tofu init") || f.HasPrefix("gcloud") {
		t.Errorf("%v", f.Lines())
	}
}

func TestRuleCreatesAFileInTheWorkingDirectory(t *testing.T) {
	f := clitest.NewFake(t, false, clitest.Rule{Prefix: "tofu plan", Creates: "plan.tfplan"})
	dir := t.TempDir()
	f.Run(shell(t, "tofu plan -out=plan.tfplan\n"), dir, nil)
	if _, err := os.Stat(filepath.Join(dir, "plan.tfplan")); err != nil {
		t.Fatal(err)
	}
}

func TestDescribeMissing(t *testing.T) {
	f := clitest.NewFake(t, true)
	res := f.Run(shell(t, "gcloud storage objects describe gs://b/o; echo code=$?\n"), t.TempDir(), nil)
	if !strings.Contains(res.Output, "NOT_FOUND") || !strings.Contains(res.Output, "code=1") {
		t.Fatalf("%+v", res)
	}
}

func TestNoCallsYet(t *testing.T) {
	if calls := clitest.NewFake(t, false).Calls(); len(calls) != 0 {
		t.Fatal(calls)
	}
}

func mustEval(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
