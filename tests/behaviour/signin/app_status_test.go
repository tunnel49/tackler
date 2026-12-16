package signin_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/signin"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// tags are an HTML tag, dropped from a cell's text.
var tags = regexp.MustCompile(`<[^>]*>`)

// cells are the texts of the cells of app's row in the table of Tackler's Apps, by column header.
func cells(body, app string) map[string]string {
	_, rest, ok := strings.Cut(body, "<th>Tackler's App</th>")
	if !ok {
		return nil
	}
	header, rest, _ := strings.Cut(rest, "</tr>")
	names := []string{"Tackler's App"}
	for _, th := range strings.Split(header, "<th")[1:] {
		_, th, _ = strings.Cut(th, ">")
		th, _, _ = strings.Cut(th, "</th>")
		names = append(names, th)
	}
	table, _, _ := strings.Cut(rest, "</table>")
	for _, row := range strings.Split(table, "<tr")[1:] {
		row, _, _ = strings.Cut(row, "</tr>")
		tds := strings.Split(row, "<td")[1:]
		var texts []string
		for _, td := range tds {
			_, td, _ = strings.Cut(td, ">")
			td, _, _ = strings.Cut(td, "</td>")
			texts = append(texts, strings.TrimSpace(tags.ReplaceAllString(td, "")))
		}
		if len(texts) > 0 && texts[0] == app {
			out := map[string]string{}
			for i, t := range texts {
				if i < len(names) {
					out[names[i]] = t
				}
			}
			return out
		}
	}
	return nil
}

// checks are the check columns, in order.
var checks = []string{"Created", "Key imported", "Installed", "Permissions"}

// marked says whether app's row has, under each column named in want, the cell text there; a
// want ending in "…" matches a cell that starts with it.
func marked(t *testing.T, body, app string, want map[string]string) {
	t.Helper()
	got := cells(body, app)
	for col, w := range want {
		c, ok := got[col]
		if !ok || (strings.HasSuffix(w, "…") && !strings.HasPrefix(c, strings.TrimSuffix(w, "…"))) || (!strings.HasSuffix(w, "…") && c != w) {
			t.Errorf("%s's %s cell = %q, want %q (row %v)", app, col, c, w, got)
		}
	}
}

// every is want with mark under every check.
func every(mark string) map[string]string {
	out := map[string]string{}
	for _, c := range checks {
		out[c] = mark
	}
	return out
}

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
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Created": "✗", "Key imported": "–", "Installed": "✗", "Permissions": "–"})
	if !rowWith(p.body, "t49-tackler-labels", `href="/setup?app=t49-tackler-labels"`) || rowWith(p.body, "t49-tackler-labels", "/installations/new") {
		t.Errorf("no row says t49-tackler-labels is not created, with its setup page alone:\n%s", p.body)
	}
}

// Scenario: An App that isn't installed
func TestAnAppThatIsntInstalled(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
	}, "t49-tackler-labels")
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Created": "✓", "Key imported": "✓", "Installed": "✗", "Permissions": "–"})
	if !rowWith(p.body, "t49-tackler-labels", `href="https://github.com/apps/t49-tackler-labels/installations/new"`) || rowWith(p.body, "t49-tackler-labels", "/setup?app=") {
		t.Errorf("no row says t49-tackler-labels is not installed, with its install page alone:\n%s", p.body)
	}
}

// Scenario: The sign-in App's row
func TestTheSignInAppsRow(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
			Permissions: map[string]string{"issues": "write", "metadata": "read"}},
	}, "t49-tackler-signin")
	marked(t, p.body, "t49-tackler-signin", map[string]string{"Created": "✓", "Key imported": "n/a", "Installed": "✗"})
	if !rowWith(p.body, "t49-tackler-signin", `href="https://github.com/apps/t49-tackler-signin/installations/new"`) || rowWith(p.body, "t49-tackler-signin", "/setup") {
		t.Errorf("the sign-in App's row doesn't link to its install page alone:\n%s", p.body)
	}
	marked(t, p.body, "t49-tackler-labels", every("✓"))
}

// Scenario: A ready App
func TestAReadyApp(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
			Permissions: map[string]string{"issues": "write", "metadata": "read"}},
	})
	marked(t, p.body, "t49-tackler-labels", every("✓"))
	if got := cells(p.body, "t49-tackler-labels"); len(got) != len(checks)+3 {
		t.Errorf("t49-tackler-labels's row has the columns %v, want the App, %v, Next step and Blocks", got, checks)
	}
	if rowWith(p.body, "t49-tackler-labels", "href=") {
		t.Errorf("t49-tackler-labels's row holds a link:\n%s", p.body)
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
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Installed": "⚠", "Permissions": "✓"})
	if !rowWith(p.body, "t49-tackler-labels", installation7) {
		t.Errorf("t49-tackler-labels's row doesn't say selected repositories only with a link to its installation:\n%s", p.body)
	}
}

// Scenario: An App behind its manifest's permissions
func TestAnAppBehindItsManifestsPermissions(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
			Permissions: map[string]string{"issues": "read", "metadata": "read"}},
	})
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Installed": "✓", "Permissions": "✗"})
	if !rowWith(p.body, "t49-tackler-labels", installation7) {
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
	marked(t, p.body, "t49-tackler-signin", map[string]string{"Created": "✗"})
	if !rowWith(p.body, "t49-tackler-signin", `href="/setup?app=t49-tackler-signin"`) {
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
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Created": "? …", "Key imported": "–"})
	if !strings.Contains(cells(p.body, "t49-tackler-labels")["Created"], "example-failure") {
		t.Errorf("t49-tackler-labels's Created cell doesn't hold example-failure:\n%s", p.body)
	}
	if !rowWith(p.body, "t49-tackler-labels", `href="/setup?app=t49-tackler-labels"`, `href="https://github.com/apps/t49-tackler-labels/installations/new"`) {
		t.Errorf("no row of t49-tackler-labels holds example-failure with its setup and install pages:\n%s", p.body)
	}
}

// Requirement: Each check's cell holds a mark

// Scenario: Checks that can't be made
func TestChecksThatCantBeMade(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
	})
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Created": "✗", "Installed": "✗", "Key imported": "–", "Permissions": "–"})
}

// Scenario: The sign-in App on selected repositories
func TestTheSignInAppOnSelectedRepositories(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{
		{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z",
			Permissions: map[string]string{"organization_administration": "read", "metadata": "read"}},
	})
	marked(t, p.body, "t49-tackler-signin", map[string]string{"Installed": "✓"})
}

// Scenario: The legend
func TestTheLegend(t *testing.T) {
	p := homeWith(t, []githubapi.Installation{labelsInstalled[1]})
	_, after, ok := strings.Cut(p.body, "<th>Tackler's App</th>")
	if !ok {
		t.Fatalf("no table of Tackler's Apps:\n%s", p.body)
	}
	_, after, _ = strings.Cut(after, "</table>")
	after, _, _ = strings.Cut(after, "<table")
	for _, mark := range []string{"✓", "✗", "⚠", "–", "n/a", "?"} {
		if !strings.Contains(after, mark) {
			t.Errorf("the legend below the table doesn't explain %q:\n%s", mark, after)
		}
	}
}
