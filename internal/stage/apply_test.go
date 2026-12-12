package stage_test

// Unit tests of Apply's settings order (design.md Decision 3), its messages (Decisions 2, 4, 7
// and 9) and its run page sections.

import (
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

// wantStop checks that the run stopped with exactly msg, before any call, and wrote nothing to
// the run page.
func wantStop(t *testing.T, res clitest.Result, msg string) {
	t.Helper()
	if res.Code != 1 || res.Stderr != "::error::"+msg+"\n" {
		t.Errorf("exit %d, stderr:\n%s\nwant:\n::error::%s", res.Code, res.Stderr, msg)
	}
	if res.Summary != "" {
		t.Errorf("run page written: %q", res.Summary)
	}
}

func noCalls(t *testing.T, res clitest.Result) {
	t.Helper()
	for _, c := range res.Calls {
		t.Errorf("called %s", c.Line())
	}
}

func TestApplysWrongArgumentsPrintItsUsage(t *testing.T) {
	for _, args := range [][]string{{"apply"}, {"apply", "1-resman", "2-workloads"}, {"apply", "-auto-approve"}, {"apply", "--stage=1-resman"}} {
		res := applyResman(t, applyFake(t), func(o *clitest.Options) { o.Args = args })
		if res.Code != 2 || res.Stderr != "usage: stage apply <stage>\n" {
			t.Errorf("%q: exit %d, stderr %q", args, res.Code, res.Stderr)
		}
		noCalls(t, res)
	}
}

func TestAnUnknownStageIsNamedBeforeTheSettings(t *testing.T) {
	for _, stage := range []string{"3-nothing", "resman", "1-RESMAN", "../1-resman"} {
		res := applyResman(t, applyFake(t), func(o *clitest.Options) {
			o.Args = []string{"apply", stage}
			o.Env = map[string]string{}
			o.Files["tofu/3-nothing.txt"] = ""
			o.Files["fresh.tfplan"] = "not a stage's"
			o.Files["tofu/fresh.tfplan"] = "not a stage's"
		})
		wantStop(t, res, "unknown stage "+stage)
		noCalls(t, res)
		if !res.Exists("fresh.tfplan") || !res.Exists("tofu/fresh.tfplan") {
			t.Errorf("%s: a file outside the stages was removed", stage)
		}
	}
}
