package signin_test

// Scenarios of openspec/changes/app-blocked-modules/specs/web-sign-in/spec.md.

import (
	"testing"

	"github.com/tunnel49/tackler/internal/signin"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// blocked is how a row names the modules Plan leaves out for its App.
const blocked = "Plan leaves out: "

// Scenario: A module App that isn't ready blocks its module
func TestAModuleAppThatIsntReadyBlocksItsModule(t *testing.T) {
	p := homeWith(t, labelsInstalled[:1])
	if !rowWith(p.body, "t49-tackler-labels", "not created", blocked+"labels") || rowWith(p.body, "t49-tackler-labels", "planning") || rowWith(p.body, "t49-tackler-labels", "repos") {
		t.Errorf("t49-tackler-labels's row doesn't name labels alone as blocked:\n%s", p.body)
	}
}

// Scenario: The read-only App blocks every module
func TestTheReadOnlyAppBlocksEveryModule(t *testing.T) {
	s := start(t, func(f fakes, c *signin.Config) {
		env := settings()
		env["APP_MANIFESTS"] = `[{"name":"t49-tackler-labels","url":"https://tackler.example","public":false,"default_permissions":{"issues":"write"}},{"name":"t49-tackler-plan"}]`
		env["APP_KEYS"] = `{"t49-tackler-labels":"app-labels","t49-tackler-plan":"app-readonly"}`
		c.Env = environ(env)
		f.github.SetInstallations("tunnel49", labelsInstalled[:1])
	})
	p := s.get(t, "/", s.signedIn(t))
	if !rowWith(p.body, "t49-tackler-plan", blocked+"labels, planning, repos") {
		t.Errorf("t49-tackler-plan's row doesn't name labels, planning and repos as blocked:\n%s", p.body)
	}
}

// Scenario: A ready App blocks nothing
func TestAReadyAppBlocksNothing(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{labelsInstalled[1]})
	if !rowWith(p.body, "t49-tackler-labels", "ready") || rowWith(p.body, "t49-tackler-labels", blocked) {
		t.Errorf("t49-tackler-labels's row isn't ready, or names blocked modules:\n%s", p.body)
	}
	if rowWith(p.body, "t49-tackler-signin", blocked) {
		t.Errorf("the sign-in App's row names blocked modules:\n%s", p.body)
	}
}
