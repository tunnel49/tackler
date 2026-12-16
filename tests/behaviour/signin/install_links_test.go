package signin_test

import (
	"github.com/tunnel49/tackler/internal/signin"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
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

// Scenario: The sign-in App isn't installed
func TestTheSignInAppIsntInstalled(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetInstallations("tunnel49", []githubapi.Installation{
			{ID: 1, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z"},
		})
	})
	p := s.get(t, "/", s.signedIn(t))
	if !strings.Contains(p.body, `href="`+installLink+`"`) || !strings.Contains(p.body, "t49-tackler-signin isn't installed") {
		t.Errorf("the page doesn't say t49-tackler-signin isn't installed with a link to %s:\n%s", installLink, p.body)
	}
}

// Scenario: The sign-in App is installed
func TestTheSignInAppIsInstalled(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetInstallations("tunnel49", []githubapi.Installation{
			{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
		})
	})
	p := s.get(t, "/", s.signedIn(t))
	if p.status != 200 || strings.Contains(p.body, installLink) {
		t.Errorf("GET / = %d with\n%s\nwant 200 without the sign-in App's install link", p.status, p.body)
	}
}

// Scenario: The installed Apps couldn't be read
func TestTheInstalledAppsCouldntBeRead(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	s.github.FailPath("GET", "/orgs/tunnel49/installations", 502, `{"message":"Server Error"}`)
	p := s.get(t, "/", cookie)
	if !strings.Contains(p.body, "Server Error") || strings.Contains(p.body, "installations/new") {
		t.Errorf("GET / = %d with\n%s\nwant GitHub's failure and no install link", p.status, p.body)
	}
}
