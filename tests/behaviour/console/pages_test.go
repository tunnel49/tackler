package console_test

import (
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"html"
	"net/http"
	"strings"
	"testing"
)

// Scenario: The signed-out page
func TestTheSignedOutPage(t *testing.T) {
	b := open(t, setup{})
	p := b.get("/")
	if p.StatusCode != http.StatusOK {
		t.Fatalf("GET / = %d, want 200:\n%s", p.StatusCode, p.body)
	}
	for _, want := range []string{"Sign in with GitHub", `method="post"`, `action="/signin"`} {
		if !strings.Contains(p.body, want) {
			t.Errorf("the signed-out page doesn't hold %q:\n%s", want, p.body)
		}
	}
	if strings.Contains(strings.ToLower(p.body), "<script") {
		t.Errorf("the page holds a script:\n%s", p.body)
	}
}

// Scenario: The headers of each page
func TestTheHeadersOfEachPage(t *testing.T) {
	b := open(t, setup{})
	for _, path := range []string{"/", "/setup", "/callback?code=abc&state=def", "/no-such-page"} {
		p := b.get(path)
		csp := p.Header.Get("Content-Security-Policy")
		for _, want := range []string{"default-src 'none'", "frame-ancestors 'none'", "base-uri 'none'", "form-action 'self' https://github.com"} {
			if !strings.Contains(csp, want) {
				t.Errorf("GET %s: CSP %q doesn't hold %q", path, csp, want)
			}
		}
		if strings.Contains(csp, "script-src") {
			t.Errorf("GET %s: CSP %q allows a script", path, csp)
		}
		for name, want := range map[string]string{
			"Cross-Origin-Opener-Policy": "same-origin",
			"Referrer-Policy":            "no-referrer",
			"X-Content-Type-Options":     "nosniff",
			"Cache-Control":              "no-store",
		} {
			if got := p.Header.Get(name); got != want {
				t.Errorf("GET %s: %s = %q, want %q", path, name, got, want)
			}
		}
	}
}

// signedIn is a browser on the console, signed in as the approver.
func signedIn(t *testing.T, s setup) *browser {
	t.Helper()
	b := open(t, s)
	if p := b.complete(b.signIn(), approver); p.StatusCode != http.StatusOK {
		t.Fatalf("the approver's sign-in = %d:\n%s", p.StatusCode, p.body)
	}
	return b
}

// Scenario: The installed Apps are listed
// (with Scenario: GitHub's data is shown as text only)
func TestTheInstalledAppsAreListed(t *testing.T) {
	b := open(t, setup{})
	b.github.SetInstallations("tunnel49", []githubapi.Installation{
		{ID: 1, AppSlug: "t49-tackler-plan", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z"},
		{ID: 2, AppSlug: "<script>alert(1)</script>", RepositorySelection: "selected", CreatedAt: "2026-12-02T11:00:00Z"},
	})
	if p := b.complete(b.signIn(), approver); p.StatusCode != http.StatusOK {
		t.Fatalf("sign-in = %d", p.StatusCode)
	}
	p := b.get("/")
	for _, want := range []string{"t49-tackler-plan", "all", "2026-12-01", "selected", "2026-12-02", "&lt;script&gt;alert(1)&lt;/script&gt;"} {
		if !strings.Contains(p.body, want) {
			t.Errorf("the signed-in page doesn't hold %q:\n%s", want, p.body)
		}
	}
	if strings.Contains(p.body, "<script>") {
		t.Errorf("GitHub's data reached the page as HTML:\n%s", p.body)
	}
	var asked bool
	for _, r := range b.github.Requests() {
		if r.Path == "/orgs/tunnel49/installations" && strings.HasPrefix(r.Token, "ghu_") {
			asked = true
		}
	}
	if !asked {
		t.Errorf("the installations were not read with the approver's token")
	}
}

// Scenario: GitHub refuses the installations
func TestGitHubRefusesTheInstallations(t *testing.T) {
	b := signedIn(t, setup{})
	b.github.FailInstallations(http.StatusForbidden, `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest"}`)
	p := b.get("/")
	for _, want := range []string{"Signed in as owner-login", "403: Resource not accessible by integration"} {
		if !strings.Contains(html.UnescapeString(p.body), want) {
			t.Errorf("the page doesn't hold %q:\n%s", want, p.body)
		}
	}
	if !strings.Contains(b.log.String(), "403: Resource not accessible by integration") {
		t.Errorf("the log doesn't hold GitHub's message:\n%s", b.log.String())
	}
}

// Scenario: Wrong method and oversized body
func TestWrongMethodAndOversizedBody(t *testing.T) {
	b := open(t, setup{})
	if p := b.post("/", nil); p.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST / = %d, want 405", p.StatusCode)
	}
	if p := b.get("/signin"); p.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET /signin = %d, want 405", p.StatusCode)
	}
	big := strings.NewReader("x=" + strings.Repeat("a", 1<<20))
	p := b.do(http.MethodPost, "/signin", big, map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Origin": b.srv.URL})
	if p.StatusCode != http.StatusRequestEntityTooLarge || p.Header.Get("Location") != "" {
		t.Errorf("POST /signin with 1 MB = %d to %q, want 413 and no sign-in", p.StatusCode, p.Header.Get("Location"))
	}
}
