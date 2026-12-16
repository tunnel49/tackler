// Behaviour tests for `plan-compare`, ci's comparison of what each stage plans at a pull
// request's merge base and at its head (spec plan-compare, change ci-plan-compare), one per
// scenario. They call the command's API in-process, plancompare.Main, in a fresh working
// directory that stands for ci's checkout. git is faked in-process (fakecli.InProcess): it
// answers the merge base and writes each commit's tree, which the test gives as files, as the
// archive the command asks for. tofu is the real one (design.md, Decision 3), planning small
// stages of terraform_data, which is built in: nothing is downloaded.
package plancompare_test

import (
	"io"
	"testing"

	"github.com/tunnel49/tackler/internal/plancompare"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// comparison describes one run of the comparison.
type comparison struct {
	event string // GITHUB_EVENT_NAME; "" is pull_request
}

// compare runs the comparison and returns what it left.
func compare(t *testing.T, c comparison) inproc.Result {
	t.Helper()
	fake := fakecli.InProcess(t)
	event := c.event
	if event == "" {
		event = "pull_request"
	}
	env := map[string]string{"GITHUB_EVENT_NAME": event}
	return inproc.Invoke(t, inproc.Invocation{Env: env, Fake: fake},
		func(dir string, env []string, stdout, stderr io.Writer) int {
			return plancompare.Main(fake.Runner(), dir, env, stdout, stderr)
		})
}

// Scenario: A push compares nothing
func TestAPushComparesNothing(t *testing.T) {
	res := compare(t, comparison{event: "push"})
	if res.Code != 0 {
		t.Fatalf("Scenario %q: exit %d, want 0; stderr:\n%s", "A push compares nothing", res.Code, res.Stderr)
	}
	if len(res.Calls) != 0 {
		t.Errorf("Scenario %q: the comparison called %d programs, want none: %v", "A push compares nothing", len(res.Calls), res.Calls)
	}
	if res.Summary != "" {
		t.Errorf("Scenario %q: the run page holds %q, want nothing", "A push compares nothing", res.Summary)
	}
}
