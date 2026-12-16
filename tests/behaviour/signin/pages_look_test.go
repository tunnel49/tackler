package signin_test

// Scenarios of openspec/changes/pages-look/specs/web-sign-in/spec.md.

import (
	"regexp"
	"strings"
	"testing"
)

// Scenario: The stylesheet
func TestTheStylesheet(t *testing.T) {
	s := start(t)
	p := s.get(t, "/style.css")
	if p.status != 200 || p.header.Get("Content-Type") != "text/css; charset=utf-8" {
		t.Errorf("GET /style.css = %d %q, want 200 text/css; charset=utf-8", p.status, p.header.Get("Content-Type"))
	}
	checkHeaders(t, "GET /style.css", p)
	if n := s.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// foreign is an element that loads something from another origin.
var foreign = regexp.MustCompile(`<(link|img|script)[^>]*(src|href)="http`)

// Scenario: Every page links the stylesheet
func TestEveryPageLinksTheStylesheet(t *testing.T) {
	s := start(t)
	pages := map[string]page{"GET / without a session": s.get(t, "/")}
	state, jar := s.startSetup(t)
	pages["GET /setup?app=t49-tackler-signin"] = s.get(t, signinSetup)
	pages["the setup's return"] = s.get(t, setupBack(state), jar)
	pages["GET / signed in"] = s.get(t, "/", s.signedIn(t))
	s.secrets.RemoveVersions(secretName)
	pages["GET /signin, not set up"] = s.get(t, "/signin")
	for what, p := range pages {
		if !strings.Contains(p.body, `<link rel="stylesheet" href="/style.css">`) {
			t.Errorf("%s doesn't link /style.css:\n%s", what, p.body)
		}
		if m := foreign.FindString(p.body); m != "" {
			t.Errorf("%s loads from another origin: %s", what, m)
		}
	}
}

// Scenario: The Create page's summary
func TestTheCreatePagesSummary(t *testing.T) {
	s := start(t)
	p := s.get(t, "/setup?app=t49-tackler-labels")
	outside, folded, ok := strings.Cut(p.body, "<details")
	if !ok {
		t.Fatalf("the Create page holds no <details> element:\n%s", p.body)
	}
	for _, want := range []string{"t49-tackler-labels", "issues: write"} {
		if !strings.Contains(outside, want) {
			t.Errorf("the Create page doesn't show %q outside <details>:\n%s", want, p.body)
		}
	}
	if !strings.Contains(folded, "&#34;default_permissions&#34;") && !strings.Contains(folded, `"default_permissions"`) {
		t.Errorf("the manifest's JSON isn't inside <details>:\n%s", folded)
	}
}
