// Behaviour tests for `ci-track`, ci's track decision (spec state-maintenance, change
// maintenance-blocks), one per scenario. They call the command's API in-process,
// citrack.Main, in a fresh working directory that stands for ci's checkout, with git and tofu
// faked in-process (fakecli.InProcess): the fake git answers the comparison of the pull
// request's commits with a diff the test writes out.
package citrack_test

import (
	"io"
	"testing"

	"github.com/tunnel49/tackler/internal/citrack"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// decision describes one run of the track decision.
type decision struct {
	event string // GITHUB_EVENT_NAME; "" is pull_request
	// files are the checkout's files (slash path -> content).
	files map[string]string
	// rules are the fake programs' answers.
	rules []fakecli.Rule
}

// decide runs the track decision and returns what it left.
func decide(t *testing.T, d decision) inproc.Result {
	t.Helper()
	fake := fakecli.InProcess(t)
	fake.Answer(t, d.rules...)
	event := d.event
	if event == "" {
		event = "pull_request"
	}
	env := map[string]string{"GITHUB_EVENT_NAME": event}
	return inproc.Invoke(t, inproc.Invocation{Env: env, Files: d.files, Fake: fake},
		func(dir string, env []string, stdout, stderr io.Writer) int {
			return citrack.Main(fake.Runner(), dir, env, stdout, stderr)
		})
}

// Scenario: A push takes the normal track
func TestAPushTakesTheNormalTrack(t *testing.T) {
	res := decide(t, decision{event: "push"})
	if res.Code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", res.Code, res.Stderr)
	}
	if res.Output != "track=normal\n" {
		t.Errorf("GITHUB_OUTPUT holds %q, want track=normal", res.Output)
	}
	if len(res.Calls) != 0 {
		t.Errorf("the decision called %d programs, want none: %v", len(res.Calls), res.Calls)
	}
}
