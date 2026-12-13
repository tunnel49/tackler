package console_test

import (
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/googleapi"
	"html"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"
)

// signIn posts to /signin and returns the query of the GitHub authorize address it was sent to.
func (b *browser) signIn() url.Values {
	b.t.Helper()
	p := b.post("/signin", nil)
	if p.StatusCode != http.StatusSeeOther && p.StatusCode != http.StatusFound {
		b.t.Fatalf("POST /signin = %d, want a redirect:\n%s", p.StatusCode, p.body)
	}
	to, err := url.Parse(p.Header.Get("Location"))
	if err != nil {
		b.t.Fatal(err)
	}
	if got := to.Scheme + "://" + to.Host + to.Path; got != b.github.URL()+"/login/oauth/authorize" {
		b.t.Fatalf("sign-in sent the browser to %s, want GitHub's authorize page", got)
	}
	return to.Query()
}

// Scenario: Sign-in sends the browser to GitHub
func TestSignInSendsTheBrowserToGitHub(t *testing.T) {
	b := open(t, setup{})
	p := b.post("/signin", nil)
	q := b.signIn()
	for k, want := range map[string]string{"client_id": clientID, "redirect_uri": b.srv.URL + "/callback", "code_challenge_method": "S256"} {
		if got := q.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if q.Get("state") == "" || len(q.Get("code_challenge")) != 43 {
		t.Errorf("no state or no S256 challenge: %v", q)
	}
	cookies := p.Cookies()
	if len(cookies) == 0 {
		t.Fatalf("sign-in set no cookie")
	}
	for _, c := range cookies {
		if !c.HttpOnly || !c.Secure {
			t.Errorf("cookie %s is not HttpOnly and Secure", c.Name)
		}
		if strings.Contains(c.Value, q.Get("state")) {
			t.Errorf("cookie %s holds the state", c.Name)
		}
	}
	other := b.signIn()
	if other.Get("state") == q.Get("state") || other.Get("code_challenge") == q.Get("code_challenge") {
		t.Errorf("two sign-ins got the same state or challenge")
	}
}

// complete has user consent on GitHub to the sign-in whose authorize query is q, and opens the
// callback GitHub sends the browser back to.
func (b *browser) complete(q url.Values, user githubapi.User) page {
	b.t.Helper()
	code, err := b.github.Authorize(q, user)
	if err != nil {
		b.t.Fatalf("GitHub would refuse the sign-in: %v", err)
	}
	return b.get("/callback?" + url.Values{"code": {code}, "state": {q.Get("state")}}.Encode())
}

// exchanges are the requests made to GitHub's token exchange.
func (b *browser) exchanges() []githubapi.Request {
	var out []githubapi.Request
	for _, r := range b.github.Requests() {
		if r.Path == "/login/oauth/access_token" {
			out = append(out, r)
		}
	}
	return out
}

// Scenario: The approver signs in
// (with Scenario: The secret is read with the service's identity)
func TestTheApproverSignsIn(t *testing.T) {
	b := open(t, setup{})
	q := b.signIn()
	p := b.complete(q, approver)
	if p.StatusCode != http.StatusOK || !strings.Contains(p.body, `http-equiv="refresh"`) {
		t.Fatalf("callback = %d, want 200 with a page that sends the browser on:\n%s", p.StatusCode, p.body)
	}
	ex := b.exchanges()
	if len(ex) != 1 {
		t.Fatalf("%d exchanges, want 1", len(ex))
	}
	form, _ := url.ParseQuery(ex[0].Body)
	if ex[0].Method != http.MethodPost || ex[0].Query != "" {
		t.Errorf("exchange %s with query %q, want a POST with everything in the body", ex[0].Method, ex[0].Query)
	}
	for k, want := range map[string]string{"client_id": clientID, "client_secret": clientSecret, "redirect_uri": b.srv.URL + "/callback"} {
		if form.Get(k) != want {
			t.Errorf("exchange %s = %q, want %q", k, form.Get(k), want)
		}
	}
	var session *http.Cookie
	for _, c := range p.Cookies() {
		if c.Name == "__Host-session" {
			session = c
		}
	}
	if session == nil || !session.HttpOnly || !session.Secure || session.SameSite != http.SameSiteStrictMode {
		t.Fatalf("no HttpOnly, Secure, SameSite=Strict session cookie: %v", p.Cookies())
	}
	for _, tok := range b.github.UserTokens() {
		if strings.Contains(session.Value, tok.Value) {
			t.Errorf("the session cookie holds the token")
		}
	}
	home := b.get("/")
	if !strings.Contains(home.body, "Signed in as owner-login") {
		t.Errorf("/ doesn't say who is signed in:\n%s", home.body)
	}
	g := b.google.Requests()
	if len(g) < 2 || g[0].MetadataFlavor != "Google" || !strings.HasSuffix(g[1].Path, "/versions/latest:access") || g[1].Authorization != "Bearer "+googleapi.Token {
		t.Errorf("the secret wasn't read with the metadata server's token: %+v", g)
	}
}

// everything is what the browser got in p: status line, headers, cookies, body.
func everything(p page) string {
	var b strings.Builder
	for k, vs := range p.Header {
		b.WriteString(k + ": " + strings.Join(vs, ", ") + "\n")
	}
	b.WriteString(p.body)
	return b.String()
}

// Scenario: The token never reaches the browser
// (with Scenario: No refresh token is kept)
func TestTheTokenNeverReachesTheBrowser(t *testing.T) {
	b := open(t, setup{})
	q := b.signIn()
	code, err := b.github.Authorize(q, approver)
	if err != nil {
		t.Fatal(err)
	}
	pages := []page{b.get("/callback?" + url.Values{"code": {code}, "state": {q.Get("state")}}.Encode()), b.get("/"), b.get("/setup")}
	tokens := b.github.UserTokens()
	if len(tokens) != 1 {
		t.Fatalf("%d user tokens made, want 1", len(tokens))
	}
	for i, p := range pages {
		for _, secret := range []string{tokens[0].Value, tokens[0].Refresh, code, clientSecret} {
			if strings.Contains(everything(p), secret) {
				t.Errorf("answer %d holds %.8s…", i, secret)
			}
		}
	}
	for _, secret := range []string{tokens[0].Value, tokens[0].Refresh, code, clientSecret} {
		if strings.Contains(b.log.String(), secret) {
			t.Errorf("the log holds %.8s…", secret)
		}
	}
}

// Scenario: Someone else is refused and their token revoked
func TestSomeoneElseIsRefusedAndTheirTokenRevoked(t *testing.T) {
	b := open(t, setup{})
	p := b.complete(b.signIn(), stranger)
	if p.StatusCode != http.StatusForbidden {
		t.Errorf("callback for someone else = %d, want 403:\n%s", p.StatusCode, p.body)
	}
	for _, c := range p.Cookies() {
		if c.Name == "__Host-session" && c.MaxAge >= 0 {
			t.Errorf("a session cookie was set for someone else")
		}
	}
	tokens := b.github.UserTokens()
	if len(tokens) != 1 || !tokens[0].Revoked {
		t.Errorf("someone else's token was not revoked: %+v", tokens)
	}
	if home := b.get("/"); !strings.Contains(home.body, "Sign in with GitHub") {
		t.Errorf("/ is not the signed-out page after a refused sign-in:\n%s", home.body)
	}
}

// Scenario: A callback without the browser's state is refused
func TestACallbackWithoutTheBrowsersStateIsRefused(t *testing.T) {
	t.Run("another state", func(t *testing.T) {
		b := open(t, setup{})
		q := b.signIn()
		code, _ := b.github.Authorize(q, approver)
		p := b.get("/callback?" + url.Values{"code": {code}, "state": {"forged"}}.Encode())
		refusedBeforeGitHub(t, b, p)
	})
	t.Run("no sign-in cookie", func(t *testing.T) {
		b := open(t, setup{})
		q := b.signIn()
		code, _ := b.github.Authorize(q, approver)
		b.client.Jar, _ = cookiejar.New(nil)
		p := b.get("/callback?" + url.Values{"code": {code}, "state": {q.Get("state")}}.Encode())
		refusedBeforeGitHub(t, b, p)
	})
	t.Run("a state already used", func(t *testing.T) {
		b := open(t, setup{})
		q := b.signIn()
		b.complete(q, approver)
		before := len(b.exchanges())
		code, _ := b.github.Authorize(q, approver)
		p := b.get("/callback?" + url.Values{"code": {code}, "state": {q.Get("state")}}.Encode())
		if p.StatusCode != http.StatusBadRequest || len(b.exchanges()) != before {
			t.Errorf("a reused state = %d with %d more exchanges, want 400 and none", p.StatusCode, len(b.exchanges())-before)
		}
	})
}

func refusedBeforeGitHub(t *testing.T, b *browser, p page) {
	t.Helper()
	if p.StatusCode != http.StatusBadRequest {
		t.Errorf("callback = %d, want 400:\n%s", p.StatusCode, p.body)
	}
	if n := len(b.exchanges()); n != 0 {
		t.Errorf("GitHub was asked to exchange the code %d times", n)
	}
}

// Scenario: GitHub refuses the code
func TestGitHubRefusesTheCode(t *testing.T) {
	t.Run("the exchange", func(t *testing.T) {
		b := open(t, setup{})
		q := b.signIn()
		p := b.get("/callback?" + url.Values{"code": {"not-a-code"}, "state": {q.Get("state")}}.Encode())
		shownAndLogged(t, b, p, "The code passed is incorrect or expired.")
	})
	t.Run("the user", func(t *testing.T) {
		b := open(t, setup{})
		b.github.FailUser(http.StatusInternalServerError, `{"message":"Server Error"}`)
		p := b.complete(b.signIn(), approver)
		shownAndLogged(t, b, p, "500: Server Error")
	})
}

// shownAndLogged checks that p shows upstream's message, the log holds it, and no session was made.
func shownAndLogged(t *testing.T, b *browser, p page, message string) {
	t.Helper()
	if p.StatusCode < 400 {
		t.Errorf("answer = %d, want an error", p.StatusCode)
	}
	if !strings.Contains(html.UnescapeString(p.body), message) {
		t.Errorf("the page doesn't hold %q:\n%s", message, p.body)
	}
	if !strings.Contains(b.log.String(), message) {
		t.Errorf("the log doesn't hold %q:\n%s", message, b.log.String())
	}
	if home := b.get("/"); !strings.Contains(home.body, "Sign in with GitHub") {
		t.Errorf("a session was made:\n%s", home.body)
	}
}

// notSetUp checks that a sign-in was not started: 503, a page that says so, and no redirect.
func notSetUp(t *testing.T, p page, message string) {
	t.Helper()
	if p.StatusCode != http.StatusServiceUnavailable || p.Header.Get("Location") != "" {
		t.Errorf("POST /signin = %d to %q, want 503 and no redirect", p.StatusCode, p.Header.Get("Location"))
	}
	for _, want := range []string{"isn't set up yet", message} {
		if !strings.Contains(html.UnescapeString(p.body), want) {
			t.Errorf("the page doesn't hold %q:\n%s", want, p.body)
		}
	}
}

// Scenario: A sign-in is not set up yet
func TestASignInIsNotSetUpYet(t *testing.T) {
	t.Run("no secret version", func(t *testing.T) {
		b := open(t, setup{noSecret: true})
		notSetUp(t, b.post("/signin", nil), "not found or has no versions")
	})
	t.Run("no client ID", func(t *testing.T) {
		b := open(t, setup{env: map[string]string{"CONFIG_DIR": configDir(t, "")}})
		notSetUp(t, b.post("/signin", nil), "signin.client-id")
	})
}

// Scenario: Google refuses the secret
func TestGoogleRefusesTheSecret(t *testing.T) {
	b := open(t, setup{})
	b.google.FailSecrets(http.StatusForbidden, `{"error":{"code":403,"message":"Permission 'secretmanager.versions.access' denied","status":"PERMISSION_DENIED"}}`)
	p := b.post("/signin", nil)
	notSetUp(t, p, "Permission 'secretmanager.versions.access' denied")
	if !strings.Contains(b.log.String(), "Permission 'secretmanager.versions.access' denied") {
		t.Errorf("the log doesn't hold Google's message:\n%s", b.log.String())
	}
}

// endedAndRevoked checks that / is the signed-out page and the approver's token is revoked.
func endedAndRevoked(t *testing.T, b *browser) {
	t.Helper()
	if p := b.get("/"); !strings.Contains(p.body, "Sign in with GitHub") || strings.Contains(p.body, "Signed in as") {
		t.Errorf("/ is not the signed-out page:\n%s", p.body)
	}
	tokens := b.github.UserTokens()
	if len(tokens) != 1 || !tokens[0].Revoked {
		t.Errorf("the session's token was not revoked: %+v", tokens)
	}
}

// Scenario: An idle session ends
func TestAnIdleSessionEnds(t *testing.T) {
	b := signedIn(t, setup{})
	b.clock.add(59 * time.Minute)
	if p := b.get("/"); !strings.Contains(p.body, "Signed in as") {
		t.Fatalf("the session ended before an hour idle:\n%s", p.body)
	}
	b.clock.add(61 * time.Minute)
	endedAndRevoked(t, b)
}

// Scenario: A session ends after eight hours
func TestASessionEndsAfterEightHours(t *testing.T) {
	b := signedIn(t, setup{})
	for i := 0; i < 16; i++ {
		b.clock.add(30 * time.Minute)
		if p := b.get("/"); !strings.Contains(p.body, "Signed in as") {
			t.Fatalf("the session ended after %d minutes:\n%s", (i+1)*30, p.body)
		}
	}
	b.clock.add(time.Minute)
	endedAndRevoked(t, b)
}

// Scenario: Sign-out
func TestSignOut(t *testing.T) {
	b := signedIn(t, setup{})
	p := b.post("/signout", nil)
	if p.StatusCode != http.StatusSeeOther {
		t.Errorf("POST /signout = %d, want 303 to /", p.StatusCode)
	}
	var cleared bool
	for _, c := range p.Cookies() {
		cleared = cleared || (c.Name == "__Host-session" && c.MaxAge < 0)
	}
	if !cleared {
		t.Errorf("the session cookie was not cleared: %v", p.Cookies())
	}
	endedAndRevoked(t, b)
}

// Scenario: Sign-out from elsewhere is refused
func TestSignOutFromElsewhereIsRefused(t *testing.T) {
	b := signedIn(t, setup{})
	if p := b.get("/signout"); p.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET /signout = %d, want 405", p.StatusCode)
	}
	p := b.do(http.MethodPost, "/signout", nil, map[string]string{"Origin": "https://evil.example"})
	if p.StatusCode != http.StatusForbidden {
		t.Errorf("POST /signout from another site = %d, want 403", p.StatusCode)
	}
	if home := b.get("/"); !strings.Contains(home.body, "Signed in as") {
		t.Errorf("the session ended:\n%s", home.body)
	}
	if tokens := b.github.UserTokens(); len(tokens) != 1 || tokens[0].Revoked {
		t.Errorf("the token was revoked: %+v", tokens)
	}
}

// Scenario: Sign-in attempts are logged
func TestSignInAttemptsAreLogged(t *testing.T) {
	b := open(t, setup{})
	b.complete(b.signIn(), approver)
	other := open(t, setup{})
	other.complete(other.signIn(), stranger)
	if !strings.Contains(b.log.String(), "GitHub user 97741965 (owner-login) signed in") {
		t.Errorf("the log doesn't name the approver's sign-in:\n%s", b.log.String())
	}
	if !strings.Contains(other.log.String(), "GitHub user 1234 (someone-else) refused") {
		t.Errorf("the log doesn't name the refused sign-in:\n%s", other.log.String())
	}
	for _, br := range []*browser{b, other} {
		for _, tok := range br.github.UserTokens() {
			for _, secret := range []string{tok.Value, tok.Refresh, clientSecret} {
				if strings.Contains(br.log.String(), secret) {
					t.Errorf("the log holds %.8s…", secret)
				}
			}
		}
		for _, r := range br.github.Requests() {
			if r.Path == "/login/oauth/access_token" {
				form, _ := url.ParseQuery(r.Body)
				if strings.Contains(br.log.String(), form.Get("code")) {
					t.Errorf("the log holds the code")
				}
			}
		}
	}
}
