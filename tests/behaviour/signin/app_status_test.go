package signin_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/signin"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// homeWith is the signed-in page of a service whose organization has the installed Apps list,
// and GitHub knows the Apps named known.
func homeWith(t *testing.T, list []githubapi.Installation, known ...string) page {
	t.Helper()
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetInstallations("tunnel49", list)
		f.github.SetKnownApps(known...)
	})
	return s.get(t, "/", s.signedIn(t))
}

// Scenario: An App that isn't created
func TestAnAppThatIsntCreated(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
	})
	if !rowWith(p.body, "t49-tackler-labels", "not created", `href="/setup?app=t49-tackler-labels"`) || rowWith(p.body, "t49-tackler-labels", "/installations/new") {
		t.Errorf("no row says t49-tackler-labels is not created, with its setup page alone:\n%s", p.body)
	}
}

// Scenario: An App that isn't installed
func TestAnAppThatIsntInstalled(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
	}, "t49-tackler-labels")
	if !rowWith(p.body, "t49-tackler-labels", "not installed", `href="https://github.com/apps/t49-tackler-labels/installations/new"`) || rowWith(p.body, "t49-tackler-labels", "/setup?app=") {
		t.Errorf("no row says t49-tackler-labels is not installed, with its install page alone:\n%s", p.body)
	}
}

// Scenario: The sign-in App's row
func TestTheSignInAppsRow(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
			Permissions: map[string]string{"issues": "write", "metadata": "read"}},
	}, "t49-tackler-signin")
	if !rowWith(p.body, "t49-tackler-signin", "not installed", `href="https://github.com/apps/t49-tackler-signin/installations/new"`) || rowWith(p.body, "t49-tackler-signin", "/setup") {
		t.Errorf("the sign-in App's row doesn't link to its install page alone:\n%s", p.body)
	}
	if !rowWith(p.body, "t49-tackler-labels", "ready") {
		t.Errorf("no row says t49-tackler-labels is ready:\n%s", p.body)
	}
}

// Scenario: A ready App
func TestAReadyApp(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
			Permissions: map[string]string{"issues": "write", "metadata": "read"}},
	})
	if !rowWith(p.body, "t49-tackler-labels", "ready") || rowWith(p.body, "t49-tackler-labels", "href=") {
		t.Errorf("t49-tackler-labels's row doesn't say ready, or holds a link:\n%s", p.body)
	}
}

// installation7 is the settings page of the labels App's installation in the scenarios.
const installation7 = `href="https://github.com/organizations/tunnel49/settings/installations/7"`

// Scenario: An App on selected repositories only
func TestAnAppOnSelectedRepositoriesOnly(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "selected", CreatedAt: "2026-12-01T10:00:00Z",
			Permissions: map[string]string{"issues": "write", "metadata": "read"}},
	})
	if !rowWith(p.body, "t49-tackler-labels", "selected repositories only", installation7) {
		t.Errorf("t49-tackler-labels's row doesn't say selected repositories only with a link to its installation:\n%s", p.body)
	}
}

// Scenario: An App behind its manifest's permissions
func TestAnAppBehindItsManifestsPermissions(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
			Permissions: map[string]string{"issues": "read", "metadata": "read"}},
	})
	if !rowWith(p.body, "t49-tackler-labels", "permissions differ from its manifest", installation7) {
		t.Errorf("t49-tackler-labels's row doesn't say its permissions differ, with a link to its installation:\n%s", p.body)
	}
}

// Scenario: No rows when the installed Apps couldn't be read
func TestNoRowsWhenTheInstalledAppsCouldntBeRead(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	s.github.FailPath("GET", "/orgs/tunnel49/installations", 502, `{"message":"Server Error"}`)
	p := s.get(t, "/", cookie)
	if strings.Contains(p.body, "t49-tackler-labels") {
		t.Errorf("the page shows a row for t49-tackler-labels though the installed Apps couldn't be read:\n%s", p.body)
	}
}

// Requirement: The setup page without an App leads to the start

// Scenario: /setup leads to the start
func TestSetupLeadsToTheStart(t *testing.T) {
	s := start(t)
	session := s.signedIn(t)
	before := s.requests()
	for what, p := range map[string]page{"signed out": s.get(t, "/setup"), "signed in": s.get(t, "/setup", session)} {
		if p.status != 303 || p.header.Get("Location") != "/" {
			t.Errorf("GET /setup %s = %d to %q, want 303 to /", what, p.status, p.header.Get("Location"))
		}
		if got := p.header.Values("Set-Cookie"); len(got) != 0 {
			t.Errorf("GET /setup %s sets cookies %q, want none", what, got)
		}
	}
	if n := s.requests() - before; n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// Scenario: The sign-in App's row, when GitHub doesn't know it (the create link is the same for
// every App)
func TestTheSignInAppsCreateLink(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
			Permissions: map[string]string{"issues": "write", "metadata": "read"}},
	})
	if !rowWith(p.body, "t49-tackler-signin", "not created", `href="/setup?app=t49-tackler-signin"`) {
		t.Errorf("the sign-in App's row doesn't link to /setup?app=t49-tackler-signin:\n%s", p.body)
	}
}

// Requirement: GitHub's failed answer about an App is shown in its row

// Scenario: GitHub can't tell
func TestGitHubCantTell(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetInstallations("tunnel49", []githubapi.Installation{
			{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
		})
		f.github.FailPath("GET", "/apps/t49-tackler-labels", 500, `{"message":"example-failure"}`)
	})
	p := s.get(t, "/", s.signedIn(t))
	if !rowWith(p.body, "t49-tackler-labels", "example-failure", `href="/setup?app=t49-tackler-labels"`, `href="https://github.com/apps/t49-tackler-labels/installations/new"`) {
		t.Errorf("no row of t49-tackler-labels holds example-failure with its setup and install pages:\n%s", p.body)
	}
}
