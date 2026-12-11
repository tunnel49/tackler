package behaviour_test

// Behaviour tests: the built command as drift.yaml runs it, with a fake gh on PATH.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

func env(ws string) map[string]string {
	return map[string]string{
		"GITHUB_REPOSITORY": "tunnel49/tackler", "GITHUB_SERVER_URL": "https://github.com",
		"GITHUB_RUN_ID": "99", "GITHUB_WORKSPACE": ws,
	}
}

func TestDriftOpensIssueAndFails(t *testing.T) {
	bin := clitest.Build(t, "./cmd/drift-issue")
	ws := t.TempDir()
	_ = os.MkdirAll(filepath.Join(ws, "tofu", "1-resman"), 0o755)
	_ = os.WriteFile(filepath.Join(ws, "tofu", "1-resman", "drift.md"), []byte("## Root 1-resman: drift\n~ x\n"), 0o644)
	f := clitest.NewFake(t, false, clitest.Rule{Prefix: "gh issue create", Stdout: "https://github.com/tunnel49/tackler/issues/12\n"})
	res := f.Run(bin, ws, env(ws), "0-bootstrap=success", "1-resman=failure", "2-workloads=success")
	if res.Code != 1 || !strings.Contains(res.Output, "opened https://github.com/tunnel49/tackler/issues/12") || !strings.Contains(res.Output, "::error title=1-resman: drift::") {
		t.Fatalf("%+v", res)
	}
	calls := f.Calls()
	last := calls[len(calls)-1]
	if !strings.HasPrefix(last.Line, "gh issue create --title ") || !strings.Contains(last.Stdin, "https://github.com/tunnel49/tackler/actions/runs/99") || !strings.Contains(last.Stdin, "~ x") {
		t.Errorf("create: %s\n%s", last.Line, last.Stdin)
	}
}

func TestUpdatesTheOpenIssue(t *testing.T) {
	bin := clitest.Build(t, "./cmd/drift-issue")
	f := clitest.NewFake(t, false, clitest.Rule{Prefix: "gh issue list", Stdout: "7\n"})
	res := f.Run(bin, t.TempDir(), env(""), "2-workloads=failure")
	if res.Code != 1 || !strings.Contains(res.Output, "updated #7") {
		t.Fatalf("%+v", res)
	}
	if f.HasPrefix("gh issue create") || !f.Has("gh issue edit 7 --body-file - --repo tunnel49/tackler") {
		t.Errorf("calls: %v", f.Lines())
	}
}

func TestAllCleanClosesAndPasses(t *testing.T) {
	bin := clitest.Build(t, "./cmd/drift-issue")
	f := clitest.NewFake(t, false, clitest.Rule{Prefix: "gh issue list", Stdout: "12\n"})
	res := f.Run(bin, t.TempDir(), env(""), "0-bootstrap=success", "2-workloads=skipped")
	if res.Code != 0 || !strings.Contains(res.Output, "closed #12") {
		t.Fatalf("%+v", res)
	}
}

func TestGhFailureIsAnnotated(t *testing.T) {
	bin := clitest.Build(t, "./cmd/drift-issue")
	f := clitest.NewFake(t, false, clitest.Rule{Prefix: "gh issue list", Code: 1, Stderr: "HTTP 401"})
	res := f.Run(bin, t.TempDir(), env(""), "0-bootstrap=success")
	if res.Code != 1 || !strings.Contains(res.Output, "::error title=drift issue::") {
		t.Fatalf("%+v", res)
	}
}
