// Behaviour tests for the sign-in App's setup page and its manifest setting, one per scenario of
// the web-sign-in spec added by openspec/changes/signin-setup-page.
package signin_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/signin"
)

// checkRefusesToStart starts the service with SIGNIN_MANIFEST set to value and fails the test
// unless it stops before listening, with a log that holds each of want, and no request reached
// any fake.
func checkRefusesToStart(t *testing.T, value string, want ...string) {
	t.Helper()
	f := newFakes(t)
	env := settings()
	env["SIGNIN_MANIFEST"] = value
	var log bytes.Buffer
	svc, err := signin.New(config(f, env, &log))
	if err == nil || svc != nil {
		t.Fatalf("New with SIGNIN_MANIFEST=%s = %v, %v; want an error and no service", value, svc, err)
	}
	for _, w := range want {
		if !strings.Contains(log.String(), w) {
			t.Errorf("the log doesn't hold %q:\n%s", w, log.String())
		}
	}
	if n := f.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// Scenario: A manifest that isn't a JSON object
func TestAManifestThatIsntAJSONObject(t *testing.T) {
	for what, value := range map[string]string{
		"not JSON":         `{"name":`,
		"JSON, not object": `["t49-tackler-signin"]`,
	} {
		t.Run(what, func(t *testing.T) {
			checkRefusesToStart(t, value, "SIGNIN_MANIFEST", "isn't a JSON object")
		})
	}
}

// Scenario: A manifest for another address
func TestAManifestForAnotherAddress(t *testing.T) {
	for what, value := range map[string]string{
		"another address": `{"name":"t49-tackler-signin","url":"https://tackler.example","callback_urls":["https://elsewhere.example/callback"],"public":false}`,
		"two addresses":   `{"name":"t49-tackler-signin","url":"https://tackler.example","callback_urls":["https://tackler.example/callback","https://elsewhere.example/callback"],"public":false}`,
		"no address":      `{"name":"t49-tackler-signin","url":"https://tackler.example","public":false}`,
	} {
		t.Run(what, func(t *testing.T) {
			checkRefusesToStart(t, value, "SIGNIN_MANIFEST", "https://tackler.example/callback")
		})
	}
}

// attribute is the unescaped value of the attribute name in the start tag tag, or "".
func attribute(tag, name string) string {
	m := regexp.MustCompile(`\s` + name + `="([^"]*)"`).FindStringSubmatch(tag)
	if m == nil {
		return ""
	}
	return html.UnescapeString(m[1])
}

// setupForm is the Create form of a setup page: its method, its action and the value of its
// field manifest.
type setupForm struct{ method, action, manifest string }

func formOf(t *testing.T, p page) setupForm {
	t.Helper()
	form := regexp.MustCompile(`<form\s[^>]*>`).FindString(p.body)
	field := regexp.MustCompile(`<input\s[^>]*name="manifest"[^>]*>`).FindString(p.body)
	if form == "" || field == "" {
		t.Fatalf("the page holds no form with a field manifest:\n%s", p.body)
	}
	return setupForm{attribute(form, "method"), attribute(form, "action"), attribute(field, "value")}
}

// state is the state in the form's action.
func (f setupForm) state(t *testing.T) string {
	t.Helper()
	u, err := url.Parse(f.action)
	if err != nil {
		t.Fatalf("the form's action %q: %v", f.action, err)
	}
	return u.Query().Get("state")
}

// sameJSON reports whether a and b are the same JSON value.
func sameJSON(t *testing.T, a, b string) bool {
	t.Helper()
	var va, vb any
	if err := json.Unmarshal([]byte(a), &va); err != nil {
		t.Errorf("%q isn't JSON: %v", a, err)
		return false
	}
	if err := json.Unmarshal([]byte(b), &vb); err != nil {
		t.Errorf("%q isn't JSON: %v", b, err)
		return false
	}
	return reflect.DeepEqual(va, vb)
}

// setupManifest is the manifest the setup page offers: the spec's, with its redirect_url.
const setupManifest = `{"name":"t49-tackler-signin","url":"https://tackler.example","callback_urls":["https://tackler.example/callback"],"public":false,"redirect_url":"https://tackler.example/setup"}`

// Scenario: The Create form
func TestTheCreateForm(t *testing.T) {
	s := start(t)
	p := s.get(t, signinSetup)
	if p.status != 200 {
		t.Fatalf("GET /setup = %d with\n%s\nwant 200", p.status, p.body)
	}
	f := formOf(t, p)
	state := f.state(t)
	want := s.github.WebURL() + "/organizations/tunnel49/settings/apps/new?state=" + url.QueryEscape(state)
	if f.method != "post" || f.action != want || state == "" {
		t.Errorf("the form posts by %q to %q, want post to %s with a state", f.method, f.action, want)
	}
	if !sameJSON(t, f.manifest, setupManifest) {
		t.Errorf("the field manifest holds %s, want %s", f.manifest, setupManifest)
	}
	shown := regexp.MustCompile(`(?s)<pre>(.*?)</pre>`).FindStringSubmatch(p.body)
	if shown == nil || !sameJSON(t, html.UnescapeString(shown[1]), setupManifest) {
		t.Errorf("the page doesn't show the manifest as text:\n%s", p.body)
	}
	if n := s.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// setupCookie is the name of the setup cookie.
const setupCookie = "__Host-setup"

// Scenario: The setup cookie
func TestTheSetupCookie(t *testing.T) {
	s := start(t)
	p := s.get(t, signinSetup)
	c := cookieNamed(p, setupCookie)
	if c == nil {
		t.Fatalf("GET /setup sets no %s cookie: %q", setupCookie, p.header.Values("Set-Cookie"))
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 3600 {
		t.Errorf("the setup cookie is %q, want HttpOnly, Secure, SameSite=Lax, Path=/ and Max-Age=3600", c.Raw)
	}
	state := formOf(t, p).state(t)
	if state == "" {
		t.Fatal("the form has no state to look for")
	}
	decoded, _ := base64.RawURLEncoding.DecodeString(c.Value)
	if strings.Contains(c.Value, state) || bytes.Contains(decoded, []byte(state)) {
		t.Errorf("the setup cookie %q holds the state %q", c.Value, state)
	}
}

// Scenario: Every setup has its own state
func TestEverySetupHasItsOwnState(t *testing.T) {
	random := &randomSource{}
	s := start(t, func(_ fakes, c *signin.Config) { c.Random = random })
	first, second := s.get(t, signinSetup), s.get(t, signinSetup)
	s1, s2 := formOf(t, first).state(t), formOf(t, second).state(t)
	c1, c2 := cookieNamed(first, setupCookie), cookieNamed(second, setupCookie)
	if c1 == nil || c2 == nil {
		t.Fatalf("a GET /setup set no %s cookie", setupCookie)
	}
	if s1 == s2 {
		t.Errorf("both setups have the state %q", s1)
	}
	if c1.Value == c2.Value {
		t.Errorf("both setups have the setup cookie value %q", c1.Value)
	}
	for i, v := range []string{s1, s2} {
		random.checkRandom(t, fmt.Sprintf("setup %d's state", i+1), v)
	}
}

// setupBack is the path GitHub sends the browser back to after a setup with state.
func setupBack(state string) string {
	return "/setup?code=c0de-setup&state=" + url.QueryEscape(state)
}

// startSetup asks for GET /setup and gives its form's state and the setup cookie it sets.
func (s *service) startSetup(t *testing.T) (string, *http.Cookie) {
	t.Helper()
	p := s.get(t, signinSetup)
	c := cookieNamed(p, setupCookie)
	if c == nil {
		t.Fatalf("GET /setup sets no %s cookie", setupCookie)
	}
	return formOf(t, p).state(t), c
}

// Scenario: The setup page's policy
func TestTheSetupPagesPolicy(t *testing.T) {
	s := start(t)
	create := s.get(t, signinSetup)
	state, cookie := s.startSetup(t)
	pages := map[string]page{
		"GET /setup":                    create,
		"the return with its state":     s.get(t, setupBack(state), cookie),
		"the return with another state": s.get(t, setupBack("YW5vdGhlci1zdGF0ZS10aGUtc2VydmljZS1uZXZlci1nYXZl"), cookie),
	}
	want := map[string]string{}
	for name, value := range securityHeaders {
		want[name] = value
	}
	want["Content-Security-Policy"] = "default-src 'none'; style-src 'self'; img-src 'self'; form-action " +
		s.github.WebURL() + "; frame-ancestors 'none'; base-uri 'none'"
	for what, p := range pages {
		for name, value := range want {
			if got := p.header.Values(name); len(got) != 1 || got[0] != value {
				t.Errorf("%s carries %s: %q, want exactly %q", what, name, got, value)
			}
		}
	}
}

// importWorkflow is the address of the workflow that imports the App's key.
const importWorkflow = "https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml"

// Scenario: The code is shown with the steps (as the one string to copy, <App name>:<code>)
func TestTheCodeIsShownWithTheSteps(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetup(t)
	p := s.get(t, setupBack(state), cookie)
	if p.status != 200 {
		t.Fatalf("the return = %d with\n%s\nwant 200", p.status, p.body)
	}
	for _, want := range []string{"t49-tackler-signin:c0de-setup", "Setup · Import an App key", `href="` + importWorkflow + `"`} {
		if !strings.Contains(p.body, want) {
			t.Errorf("the page doesn't hold %s:\n%s", want, p.body)
		}
	}
	if n := s.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// checkSetupRefused fails the test unless p is a 400 that doesn't hold the code and links to
// /setup.
func checkSetupRefused(t *testing.T, what string, p page) {
	t.Helper()
	if p.status != http.StatusBadRequest || strings.Contains(p.body, "c0de-setup") || !strings.Contains(p.body, `href="/setup"`) {
		t.Errorf("%s = %d with\n%s\nwant 400 without the code, with a link to /setup", what, p.status, p.body)
	}
}

// Scenario: A return without its valid state is refused
func TestAReturnWithoutItsValidStateIsRefused(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetup(t)
	b, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil || len(b) < 17 {
		t.Fatalf("the setup cookie %q isn't base64url of at least 17 bytes: %v", cookie.Value, err)
	}
	b[len(b)-17] ^= 1 // one bit of one character, past any nonce and before any tag
	altered := &http.Cookie{Name: setupCookie, Value: base64.RawURLEncoding.EncodeToString(b)}
	for what, p := range map[string]page{
		"no state":       s.get(t, "/setup?code=c0de-setup", cookie),
		"another state":  s.get(t, setupBack("YW5vdGhlci1zdGF0ZS10aGUtc2VydmljZS1uZXZlci1nYXZl"), cookie),
		"no cookie":      s.get(t, setupBack(state)),
		"altered cookie": s.get(t, setupBack(state), altered),
	} {
		checkSetupRefused(t, "the return with "+what, p)
	}
}

// Scenario: An expired setup is refused
func TestAnExpiredSetupIsRefused(t *testing.T) {
	now := newClock()
	s := start(t, func(_ fakes, c *signin.Config) { c.Now = now.Now })
	state, cookie := s.startSetup(t)
	now.move(time.Hour + time.Second)
	checkSetupRefused(t, "the return an hour and one second after GET /setup", s.get(t, setupBack(state), cookie))
}

// Scenario: A restart cancels setups under way
func TestARestartCancelsSetupsUnderWay(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetup(t)
	again, err := signin.New(config(s.fakes, settings(), s.log)) // the same settings, against the same fakes
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv := httptest.NewServer(again)
	t.Cleanup(srv.Close)
	restarted := &service{s.fakes, again, srv.URL, s.log}
	checkSetupRefused(t, "the return after a restart", restarted.get(t, setupBack(state), cookie))
}

// Scenario: The code's page is neither kept nor referred
func TestTheCodesPageIsNeitherKeptNorReferred(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetup(t)
	p := s.get(t, setupBack(state), cookie)
	for name, want := range map[string]string{"Cache-Control": "no-store", "Referrer-Policy": "no-referrer"} {
		if got := p.header.Values(name); len(got) != 1 || got[0] != want {
			t.Errorf("the code's page carries %s: %q, want exactly %q", name, got, want)
		}
	}
}

// Scenario: The code never reaches the log
func TestTheCodeNeverReachesTheLog(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetup(t)
	other := "YW5vdGhlci1zdGF0ZS10aGUtc2VydmljZS1uZXZlci1nYXZl"
	s.get(t, setupBack(state), cookie)
	s.get(t, setupBack(other), cookie)
	for _, secret := range []string{"c0de-setup", state, other} {
		if strings.Contains(s.log.String(), secret) {
			t.Errorf("the log holds %q:\n%s", secret, s.log.String())
		}
	}
}

// Scenario: A pre-sign-in cookie isn't a setup cookie
func TestAPreSignInCookieIsntASetupCookie(t *testing.T) {
	s := start(t)
	state, signInCookie := s.startSignIn(t)
	asSetup := &http.Cookie{Name: setupCookie, Value: signInCookie.Value}
	checkSetupRefused(t, "the return with the pre-sign-in cookie as the setup cookie", s.get(t, setupBack(state), asSetup))
}

// Scenario: A setup cookie isn't a pre-sign-in cookie
func TestASetupCookieIsntAPreSignInCookie(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetup(t)
	asSignIn := &http.Cookie{Name: preSignIn, Value: cookie.Value}
	p := s.get(t, "/callback?code=c0de&state="+url.QueryEscape(state), asSignIn)
	if p.status != http.StatusBadRequest {
		t.Errorf("the callback with the setup cookie as the pre-sign-in cookie = %d, want 400", p.status)
	}
	if n := len(s.tokenRequests()); n != 0 {
		t.Errorf("%d requests reached GitHub's token address, want none", n)
	}
}
