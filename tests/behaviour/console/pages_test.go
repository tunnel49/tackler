package console_test

import (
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
