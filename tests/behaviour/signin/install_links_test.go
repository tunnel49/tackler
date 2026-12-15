package signin_test

import (
	"strings"
	"testing"
)

// installLink is GitHub's install page of the sign-in App.
const installLink = "https://github.com/apps/t49-tackler-signin/installations/new"

// Scenario: The install link follows the import
func TestTheInstallLinkFollowsTheImport(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetup(t)
	p := s.get(t, setupBack(state), cookie)
	if p.status != 200 {
		t.Fatalf("the return = %d with\n%s\nwant 200", p.status, p.body)
	}
	imp := strings.Index(p.body, `href="`+importWorkflow+`"`)
	inst := strings.Index(p.body, `href="`+installLink+`"`)
	if inst < 0 || imp < 0 || inst < imp {
		t.Errorf("the page doesn't link to %s after the import workflow:\n%s", installLink, p.body)
	}
	if n := s.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// Scenario: A refused return shows no install link
func TestARefusedReturnShowsNoInstallLink(t *testing.T) {
	s := start(t)
	_, cookie := s.startSetup(t)
	p := s.get(t, setupBack("YW5vdGhlci1zdGF0ZS10aGUtc2VydmljZS1uZXZlci1nYXZl"), cookie)
	if p.status != 400 || strings.Contains(p.body, "installations/new") {
		t.Errorf("the return with another state = %d with\n%s\nwant 400 without an install link", p.status, p.body)
	}
}
