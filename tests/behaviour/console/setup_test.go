package console_test

import (
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

var (
	formAction    = regexp.MustCompile(`<form method="post" action="([^"]+)"`)
	manifestField = regexp.MustCompile(`<input type="hidden" name="manifest" value="([^"]+)"`)
)

// createForm opens /setup and returns the form's address and the manifest it posts.
func (b *browser) createForm() (*url.URL, map[string]any) {
	b.t.Helper()
	p := b.get("/setup")
	if p.StatusCode != http.StatusOK {
		b.t.Fatalf("GET /setup = %d:\n%s", p.StatusCode, p.body)
	}
	a, m := formAction.FindStringSubmatch(p.body), manifestField.FindStringSubmatch(p.body)
	if a == nil || m == nil {
		b.t.Fatalf("/setup holds no form with a manifest:\n%s", p.body)
	}
	to, err := url.Parse(html.UnescapeString(a[1]))
	if err != nil {
		b.t.Fatal(err)
	}
	var manifest map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &manifest); err != nil {
		b.t.Fatalf("the manifest field is not JSON: %v\n%s", err, m[1])
	}
	return to, manifest
}

// Scenario: The setup page posts the manifest
func TestTheSetupPagePostsTheManifest(t *testing.T) {
	b := open(t, setup{})
	to, manifest := b.createForm()
	if got := to.Scheme + "://" + to.Host + to.Path; got != b.github.URL()+"/organizations/tunnel49/settings/apps/new" {
		t.Errorf("the form posts to %s, want GitHub's new App page of tunnel49", got)
	}
	if to.Query().Get("state") == "" {
		t.Errorf("the form's address holds no state: %s", to)
	}
	if manifest["name"] != "t49-tackler-signin" || manifest["redirect_url"] != b.srv.URL+"/setup" {
		t.Errorf("the manifest is not the sign-in App's with redirect_url %s/setup: %v", b.srv.URL, manifest)
	}
	if _, other := b.createForm(); other == nil {
		t.Fatal("no second form")
	}
}

// Scenario: The code is shown with the way on
func TestTheCodeIsShownWithTheWayOn(t *testing.T) {
	b := open(t, setup{})
	to, _ := b.createForm()
	p := b.get("/setup?" + url.Values{"code": {"0123456789abcdef"}, "state": {to.Query().Get("state")}}.Encode())
	if p.StatusCode != http.StatusOK {
		t.Fatalf("GET /setup with the code = %d:\n%s", p.StatusCode, p.body)
	}
	for _, want := range []string{"0123456789abcdef", b.github.URL() + "/tunnel49/tackler/actions/workflows/app-import.yaml", "t49-tackler-signin"} {
		if !strings.Contains(p.body, want) {
			t.Errorf("the page doesn't hold %q:\n%s", want, p.body)
		}
	}
}

// Scenario: A code for another browser is not shown
func TestACodeForAnotherBrowserIsNotShown(t *testing.T) {
	b := open(t, setup{})
	b.createForm()
	p := b.get("/setup?" + url.Values{"code": {"0123456789abcdef"}, "state": {"forged"}}.Encode())
	if p.StatusCode != http.StatusBadRequest || strings.Contains(p.body, "0123456789abcdef") {
		t.Errorf("a code with another state = %d, shown: %v", p.StatusCode, strings.Contains(p.body, "0123456789abcdef"))
	}
}
