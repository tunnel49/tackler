package signin_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/signin"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// homeWith is the signed-in page of a service whose organization has the installed Apps list.
func homeWith(t *testing.T, list []githubapi.Installation) page {
	t.Helper()
	s := start(t, func(f fakes, _ *signin.Config) { f.github.SetInstallations("tunnel49", list) })
	return s.get(t, "/", s.signedIn(t))
}

// Scenario: An App that isn't installed
func TestAnAppThatIsntInstalled(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
	})
	if !rowWith(p.body, "t49-tackler-labels", "isn't installed", `href="/setup?app=t49-tackler-labels"`, `href="https://github.com/apps/t49-tackler-labels/installations/new"`) {
		t.Errorf("no row says t49-tackler-labels isn't installed with links to its setup and install pages:\n%s", p.body)
	}
}
