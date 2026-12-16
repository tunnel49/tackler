// Behaviour tests for the sign-in web service, one per scenario of the web-sign-in spec and the
// sign-in requirement of upstream-errors (openspec/changes/signin-web-service/specs/). They build
// the service in-process with signin.New, its settings and everything it depends on passed in,
// against fakes of GitHub (internal/testsupport/githubapi, its web flow and its API on different
// addresses, so a request sent to the wrong one fails), the metadata server
// (internal/testsupport/metadataserver) and Secret Manager (internal/testsupport/secretmanager).
// Setting names are design.md's (Decision 2).
package signin_test

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/signin"
	"github.com/tunnel49/tackler/internal/testsupport/cloudkms"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/metadataserver"
	"github.com/tunnel49/tackler/internal/testsupport/secretmanager"
)

// fakes are the upstreams one service talks to.
type fakes struct {
	github   *githubapi.Server
	metadata *metadataserver.Server
	secrets  *secretmanager.Server
	kms      *cloudkms.Server
}

func newFakes(t *testing.T) fakes {
	return fakes{githubapi.New(t), metadataserver.New(t), secretmanager.New(t), cloudkms.New(t)}
}

// requests counts the requests that reached any fake.
func (f fakes) requests() int {
	return len(f.github.Requests()) + len(f.metadata.Requests()) + len(f.secrets.Requests()) + len(f.kms.Requests())
}

// The spec's conventions.
const (
	googleToken = "ya29.example"
	secretName  = "projects/seed/secrets/signin"
	appSecret   = `{"client_id":"Iv1.example","client_secret":"cs_example"}`
	userToken   = "ghu_example"
	keyRing     = "projects/seed/locations/europe-north1/keyRings/ring"
	labelsKey   = keyRing + "/cryptoKeys/labels"
	importPage  = "https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml"
	// signinSetup is the sign-in App's setup page.
	signinSetup = "/setup?app=t49-tackler-signin"
)

// approver is how GitHub knows the approver.
var approver = githubapi.User{ID: 1001, Login: "owner"}

// settings are the spec's conventions, as the environment names them.
func settings() map[string]string {
	return map[string]string{
		"APPROVER_GITHUB_ID": "1001",
		"GITHUB_ORG":         "tunnel49",
		"SERVICE_URL":        "https://tackler.example",
		"SIGNIN_SECRET":      secretName,
		"SIGNIN_MANIFEST":    manifest,
		"APP_MANIFESTS":      appManifests,
		"KEYRING":            keyRing,
		"APP_KEYS":           `{"t49-tackler-labels":"app-labels"}`,
		"APP_IMPORT_URL":     importPage,
	}
}

// appManifests are the other Apps' manifests of the spec (requirement "The setup page offers to
// create each of Tackler's Apps").
const appManifests = `[{"name":"t49-tackler-labels","url":"https://tackler.example","public":false,"default_permissions":{"issues":"write"}}]`

// manifest is the sign-in App's manifest of the spec (requirement "The service starts only with
// its own App's manifest").
const manifest = `{"name":"t49-tackler-signin","url":"https://tackler.example","callback_urls":["https://tackler.example/callback"],"public":false}`

func environ(m map[string]string) []string {
	var env []string
	for k, v := range m {
		env = append(env, k+"="+v)
	}
	return env
}

// config is the service's configuration against f with env, logging to log.
func config(f fakes, env map[string]string, log *bytes.Buffer) signin.Config {
	return signin.Config{
		Env:              environ(env),
		GitHubURL:        f.github.WebURL(),
		GitHubAPIURL:     f.github.URL(),
		MetadataURL:      f.metadata.URL(),
		SecretManagerURL: f.secrets.URL(),
		CloudKMSURL:      f.kms.URL(),
		Log:              log,
	}
}

// Scenario: A setting is missing
func TestASettingIsMissing(t *testing.T) {
	for _, missing := range []string{"GITHUB_ORG", "APPROVER_GITHUB_ID", "SIGNIN_MANIFEST", "APP_MANIFESTS", "KEYRING", "APP_KEYS", "APP_IMPORT_URL"} {
		t.Run(missing, func(t *testing.T) {
			f := newFakes(t)
			env := settings()
			delete(env, missing)
			var log bytes.Buffer
			svc, err := signin.New(config(f, env, &log))
			if err == nil || svc != nil {
				t.Fatalf("New without %s = %v, %v; want an error and no service", missing, svc, err)
			}
			if !strings.Contains(log.String(), missing) {
				t.Errorf("the log doesn't name %s:\n%s", missing, log.String())
			}
			if n := f.requests(); n != 0 {
				t.Errorf("%d requests reached the fakes, want none", n)
			}
		})
	}
}

// service is one running service with the spec's settings, against its own fakes.
type service struct {
	fakes
	svc *signin.Service
	url string
	log *bytes.Buffer
}

// start starts a service against fakes set up as the spec's conventions say, then changed by
// each of setups, which may also change the service's configuration.
func start(t *testing.T, setups ...func(fakes, *signin.Config)) *service {
	t.Helper()
	f := newFakes(t)
	f.metadata.SetToken(googleToken)
	f.secrets.SetLatest(secretName, appSecret)
	f.kms.SetKey(labelsKey, "app-labels", "ENABLED")
	f.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: approver})
	var log bytes.Buffer
	cfg := config(f, settings(), &log)
	for _, setup := range setups {
		setup(f, &cfg)
	}
	svc, err := signin.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv := httptest.NewServer(svc)
	t.Cleanup(srv.Close)
	return &service{f, svc, srv.URL, &log}
}

// page is one answer of the service.
type page struct {
	status int
	header http.Header
	body   string
}

// get asks for path with cookies, following no redirect.
func (s *service) get(t *testing.T, path string, cookies ...*http.Cookie) page {
	t.Helper()
	req, err := http.NewRequest("GET", s.url+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return page{resp.StatusCode, resp.Header, string(body)}
}

const signInOffer = `<a href="/signin">Sign in with GitHub</a>`

// Scenario: A new visitor is offered the sign-in
func TestANewVisitorIsOfferedTheSignIn(t *testing.T) {
	s := start(t)
	p := s.get(t, "/")
	if p.status != 200 || !strings.Contains(p.body, signInOffer) {
		t.Errorf("GET / = %d with\n%s\nwant 200 holding %s", p.status, p.body, signInOffer)
	}
	if n := s.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// securityHeaders are the five headers every answer carries, with their exact values.
var securityHeaders = map[string]string{
	"Content-Security-Policy":    "default-src 'none'; style-src 'self'; img-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'",
	"Cross-Origin-Opener-Policy": "same-origin",
	"Referrer-Policy":            "no-referrer",
	"X-Content-Type-Options":     "nosniff",
	"Cache-Control":              "no-store",
}

func checkHeaders(t *testing.T, what string, p page) {
	t.Helper()
	for name, want := range securityHeaders {
		if got := p.header.Values(name); len(got) != 1 || got[0] != want {
			t.Errorf("%s: %s = %q, want exactly %q", what, name, got, want)
		}
	}
}

// Scenario: The home page carries the headers
func TestTheHomePageCarriesTheHeaders(t *testing.T) {
	s := start(t)
	checkHeaders(t, "GET /", s.get(t, "/"))
}

// Scenario: An unknown session cookie is ignored
func TestAnUnknownSessionCookieIsIgnored(t *testing.T) {
	s := start(t)
	p := s.get(t, "/", &http.Cookie{Name: "__Host-session", Value: "bm90LWEtc2Vzc2lvbi1pZC1ldmVyLWdpdmVu"})
	if p.status != 200 || !strings.Contains(p.body, signInOffer) {
		t.Errorf("GET / with an unknown session cookie = %d with\n%s\nwant 200 holding %s", p.status, p.body, signInOffer)
	}
}

// Scenario: The secret is read as the service's own identity
func TestTheSecretIsReadAsTheServicesOwnIdentity(t *testing.T) {
	s := start(t)
	s.get(t, "/signin")
	asked := false
	for _, r := range s.metadata.Requests() {
		if r.Path == metadataserver.TokenPath && r.Header.Get("Metadata-Flavor") == "Google" {
			asked = true
		}
	}
	if !asked {
		t.Errorf("the metadata server got no token request with Metadata-Flavor: Google: %+v", s.metadata.Requests())
	}
	read := false
	for _, r := range s.secrets.Requests() {
		if r.Method == "GET" && r.Path == "/v1/"+secretName+"/versions/latest:access" &&
			r.Header.Get("Authorization") == "Bearer "+googleToken {
			read = true
		}
	}
	if !read {
		t.Errorf("Secret Manager got no access to the latest version of %s with %s: %+v", secretName, googleToken, s.secrets.Requests())
	}
}

// Scenario: No version of the secret yet
// Scenario: The sign-in App isn't set up, seen without a session (upstream-errors)
func TestNoVersionOfTheSecretYet(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) { f.secrets.RemoveVersions(secretName) })
	p := s.get(t, "/signin")
	text := html.UnescapeString(p.body)
	for _, want := range []string{"The sign-in App isn't set up", "Setup · Import an App key", `<a href="/setup?app=t49-tackler-signin">`} {
		if !strings.Contains(text, want) {
			t.Errorf("GET /signin = %d, the page doesn't hold %q:\n%s", p.status, want, p.body)
		}
	}
	s.checkUpstreamOnlyInLog(t, "GET /signin", p, "NOT_FOUND")
	if n := len(s.github.Requests()); n != 0 {
		t.Errorf("%d requests reached GitHub, want none", n)
	}
}

// Scenario: A secret that isn't the App's
func TestASecretThatIsntTheApps(t *testing.T) {
	for name, tc := range map[string]struct{ value, private string }{
		"not JSON":             {"s3cr3t-not-json", "s3cr3t"},
		"no client_secret":     {`{"client_id":"Iv1.s3cr3t"}`, "s3cr3t"},
		"no client_id":         {`{"client_secret":"cs_s3cr3t"}`, "s3cr3t"},
		"JSON of another kind": {`["s3cr3t"]`, "s3cr3t"},
	} {
		t.Run(name, func(t *testing.T) {
			s := start(t, func(f fakes, _ *signin.Config) { f.secrets.SetLatest(secretName, tc.value) })
			p := s.get(t, "/signin")
			if text := html.UnescapeString(p.body); !strings.Contains(text, "The sign-in secret can't be read") {
				t.Errorf("GET /signin = %d, the page doesn't say the sign-in secret can't be read:\n%s", p.status, p.body)
			}
			if strings.Contains(p.body, tc.private) {
				t.Errorf("the page shows the secret's value:\n%s", p.body)
			}
			if n := len(s.github.Requests()); n != 0 {
				t.Errorf("%d requests reached GitHub, want none", n)
			}
		})
	}
}

// Scenario: Google refuses the secret (upstream-errors)
func TestGoogleRefusesTheSecret(t *testing.T) {
	const message = "Permission 'secretmanager.versions.access' denied"
	s := start(t, func(f fakes, _ *signin.Config) { f.secrets.Fail(403, "PERMISSION_DENIED", message) })
	p := s.get(t, "/signin")
	s.checkNotAvailable(t, "GET /signin", p, "PERMISSION_DENIED", message)
	if n := len(s.github.Requests()); n != 0 {
		t.Errorf("%d requests reached GitHub, want none", n)
	}
}

// referencePattern finds the reference on a page without a session.
var referencePattern = regexp.MustCompile(`Reference: ([^<]+)<`)

// checkUpstreamOnlyInLog fails the test unless the log holds one line with each of upstream and
// the reference that p, a page for a visitor without a session, holds, and p holds none of
// upstream (Requirement: The sign-in service shows the upstream reason, upstream-errors).
func (s *service) checkUpstreamOnlyInLog(t *testing.T, what string, p page, upstream ...string) {
	t.Helper()
	text := html.UnescapeString(p.body)
	for _, want := range upstream {
		if strings.Contains(text, want) {
			t.Errorf("%s = %d, the page holds %q:\n%s", what, p.status, want, p.body)
		}
	}
	m := referencePattern.FindStringSubmatch(text)
	if m == nil {
		t.Errorf("%s = %d, the page holds no reference:\n%s", what, p.status, p.body)
		return
	}
	if lines := s.linesWith(append([]string{m[1]}, upstream...)...); len(lines) != 1 {
		t.Errorf("the log has %d lines holding the reference %q and %q, want one:\n%s", len(lines), m[1], upstream, s.log.String())
	}
}

// checkNotAvailable fails the test unless p says sign-in isn't available and holds upstream
// only in the log, with its reference.
func (s *service) checkNotAvailable(t *testing.T, what string, p page, upstream ...string) {
	t.Helper()
	if !strings.Contains(html.UnescapeString(p.body), "Sign-in isn't available") {
		t.Errorf("%s = %d, the page doesn't say sign-in isn't available:\n%s", what, p.status, p.body)
	}
	s.checkUpstreamOnlyInLog(t, what, p, upstream...)
}

// closedURL is the address of a port that refuses connections.
func closedURL(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	return "http://" + addr
}

// Scenario: The metadata server can't be reached (upstream-errors)
func TestTheMetadataServerCantBeReached(t *testing.T) {
	closed := closedURL(t)
	s := start(t, func(_ fakes, c *signin.Config) { c.MetadataURL = closed })
	p := s.get(t, "/signin")
	s.checkNotAvailable(t, "GET /signin", p, "The service's Google token couldn't be got", "connection refused")
}

// cookieNamed is the cookie named name that p sets, or nil.
func cookieNamed(p page, name string) *http.Cookie {
	for _, c := range (&http.Response{Header: p.header}).Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// authorizeQuery is the query of the redirect to GitHub's authorize address that p holds,
// failing the test when p is no such redirect.
func (s *service) authorizeQuery(t *testing.T, p page) url.Values {
	t.Helper()
	if p.status != http.StatusFound && p.status != http.StatusSeeOther {
		t.Fatalf("GET /signin = %d with\n%s\nwant a redirect", p.status, p.body)
	}
	to, err := url.Parse(p.header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if base := to.Scheme + "://" + to.Host + to.Path; base != s.github.WebURL()+"/login/oauth/authorize" {
		t.Fatalf("GET /signin redirects to %s, want %s/login/oauth/authorize", base, s.github.WebURL())
	}
	return to.Query()
}

// preSignIn is the name of the pre-sign-in cookie.
const preSignIn = "__Host-signin"

// Scenario: The redirect to GitHub
func TestTheRedirectToGitHub(t *testing.T) {
	s := start(t)
	p := s.get(t, "/signin")
	q := s.authorizeQuery(t, p)
	for name, want := range map[string]string{
		"client_id":             "Iv1.example",
		"redirect_uri":          "https://tackler.example/callback",
		"code_challenge_method": "S256",
	} {
		if got := q.Get(name); got != want {
			t.Errorf("the redirect's %s = %q, want %q", name, got, want)
		}
	}
	for _, name := range []string{"state", "code_challenge"} {
		if q.Get(name) == "" {
			t.Errorf("the redirect has no %s: %s", name, q.Encode())
		}
	}
	c := cookieNamed(p, preSignIn)
	if c == nil {
		t.Fatalf("GET /signin sets no %s cookie: %q", preSignIn, p.header.Values("Set-Cookie"))
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 600 {
		t.Errorf("the pre-sign-in cookie is %q, want HttpOnly, Secure, SameSite=Lax, Path=/ and Max-Age=600", c.Raw)
	}
}

// randomSource hands out crypto/rand's bytes and keeps every byte it gave.
type randomSource struct {
	mu   sync.Mutex
	gave []byte
}

func (r *randomSource) Read(p []byte) (int, error) {
	n, err := rand.Read(p)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gave = append(r.gave, p[:n]...)
	return n, err
}

// checkRandom fails the test unless value is base64url of at least 16 bytes (128 bits) that
// came, in one piece, from r.
func (r *randomSource) checkRandom(t *testing.T, what, value string) {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(value, "="))
	if err != nil || len(b) < 16 {
		t.Errorf("%s %q is not base64url of at least 16 bytes (%d, %v)", what, value, len(b), err)
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !bytes.Contains(r.gave, b) {
		t.Errorf("%s %q did not come from the random source", what, value)
	}
}

// Scenario: Every sign-in has its own state and challenge
func TestEverySignInHasItsOwnStateAndChallenge(t *testing.T) {
	random := &randomSource{}
	s := start(t, func(_ fakes, c *signin.Config) { c.Random = random })
	first, second := s.get(t, "/signin"), s.get(t, "/signin")
	q1, q2 := s.authorizeQuery(t, first), s.authorizeQuery(t, second)
	c1, c2 := cookieNamed(first, preSignIn), cookieNamed(second, preSignIn)
	if c1 == nil || c2 == nil {
		t.Fatalf("a GET /signin set no %s cookie", preSignIn)
	}
	for what, pair := range map[string][2]string{
		"state":                    {q1.Get("state"), q2.Get("state")},
		"code_challenge":           {q1.Get("code_challenge"), q2.Get("code_challenge")},
		"pre-sign-in cookie value": {c1.Value, c2.Value},
	} {
		if pair[0] == pair[1] {
			t.Errorf("both sign-ins have the %s %q", what, pair[0])
		}
	}
	for i, v := range []string{q1.Get("state"), q2.Get("state")} {
		random.checkRandom(t, fmt.Sprintf("sign-in %d's state", i+1), v)
	}
}

// startSignIn asks for GET /signin and gives the state it redirects with and the pre-sign-in
// cookie it sets.
func (s *service) startSignIn(t *testing.T) (string, *http.Cookie) {
	t.Helper()
	p := s.get(t, "/signin")
	state := s.authorizeQuery(t, p).Get("state")
	c := cookieNamed(p, preSignIn)
	if c == nil {
		t.Fatalf("GET /signin sets no %s cookie", preSignIn)
	}
	return state, c
}

// tokenRequests are the requests that reached GitHub's token address.
func (s *service) tokenRequests() []githubapi.Request {
	var out []githubapi.Request
	for _, r := range s.github.Requests() {
		if r.Path == "/login/oauth/access_token" {
			out = append(out, r)
		}
	}
	return out
}

// checkRefused fails the test unless p is a 400 that offers to sign in again and no code
// reached GitHub's token address.
func (s *service) checkRefused(t *testing.T, what string, p page) {
	t.Helper()
	if p.status != http.StatusBadRequest || !strings.Contains(p.body, `href="/signin"`) {
		t.Errorf("%s = %d with\n%s\nwant 400 with a link to /signin", what, p.status, p.body)
	}
	if n := len(s.tokenRequests()); n != 0 {
		t.Errorf("%d requests reached GitHub's token address, want none", n)
	}
}

// Scenario: A missing or wrong state is refused (no state)
func TestAMissingStateIsRefused(t *testing.T) {
	s := start(t)
	_, cookie := s.startSignIn(t)
	s.checkRefused(t, "the callback without state", s.get(t, "/callback?code=c0de", cookie))
}

// Scenario: A missing or wrong state is refused (another state)
func TestAnotherStateIsRefused(t *testing.T) {
	s := start(t)
	_, cookie := s.startSignIn(t)
	s.checkRefused(t, "the callback with another state",
		s.get(t, "/callback?code=c0de&state=YW5vdGhlci1zdGF0ZS10aGUtc2VydmljZS1uZXZlci1nYXZl", cookie))
}

// Scenario: A missing or wrong state is refused (no pre-sign-in cookie)
func TestNoPreSignInCookieIsRefused(t *testing.T) {
	s := start(t)
	state, _ := s.startSignIn(t)
	s.checkRefused(t, "the callback without the pre-sign-in cookie",
		s.get(t, "/callback?code=c0de&state="+url.QueryEscape(state)))
}

// Scenario: A state from another browser is refused
func TestAStateFromAnotherBrowserIsRefused(t *testing.T) {
	s := start(t)
	_, firstCookie := s.startSignIn(t)
	secondState, _ := s.startSignIn(t)
	s.checkRefused(t, "the first browser's callback with the second one's state",
		s.get(t, "/callback?code=c0de&state="+url.QueryEscape(secondState), firstCookie))
}

// clock is a clock the test moves.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock { return &clock{now: time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)} }

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) move(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// Scenario: An expired state is refused
func TestAnExpiredStateIsRefused(t *testing.T) {
	now := newClock()
	s := start(t, func(_ fakes, c *signin.Config) { c.Now = now.Now })
	state, cookie := s.startSignIn(t)
	now.move(10*time.Minute + time.Second)
	s.checkRefused(t, "the callback 10 minutes and one second after GET /signin",
		s.get(t, "/callback?code=c0de&state="+url.QueryEscape(state), cookie))
}

// signingIn is one pass through "Signing in": the redirect's query to GitHub's authorize
// address, the callback's path and query as GitHub sent the browser there, the pre-sign-in
// cookie it came with and its answer.
type signingIn struct {
	authorize    url.Values
	callbackPath string
	cookie       *http.Cookie
	callback     page
}

// signIn goes through "Signing in": GET /signin, GitHub's authorize address on the fake, and
// the callback it sends the browser to, with the pre-sign-in cookie.
func (s *service) signIn(t *testing.T) signingIn {
	t.Helper()
	p := s.get(t, "/signin")
	q := s.authorizeQuery(t, p)
	cookie := cookieNamed(p, preSignIn)
	if cookie == nil {
		t.Fatalf("GET /signin sets no %s cookie", preSignIn)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(p.header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	back, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if back.Scheme+"://"+back.Host+back.Path != "https://tackler.example/callback" {
		t.Fatalf("GitHub sends the browser to %s, want https://tackler.example/callback", back)
	}
	path := back.Path + "?" + back.RawQuery
	return signingIn{q, path, cookie, s.get(t, path, cookie)}
}

// Scenario: What is sent to GitHub to exchange the code
func TestWhatIsSentToGitHubToExchangeTheCode(t *testing.T) {
	s := start(t)
	in := s.signIn(t)
	sent := s.tokenRequests()
	if len(sent) != 1 || sent[0].Method != "POST" {
		t.Fatalf("GitHub's token address got %+v, want one POST", sent)
	}
	form, err := url.ParseQuery(sent[0].Body)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"client_id":     "Iv1.example",
		"client_secret": "cs_example",
		"code":          "c0de",
		"redirect_uri":  "https://tackler.example/callback",
	} {
		if got := form.Get(name); got != want {
			t.Errorf("the exchange's %s = %q, want %q", name, got, want)
		}
	}
	hash := sha256.Sum256([]byte(form.Get("code_verifier")))
	if got, want := base64.RawURLEncoding.EncodeToString(hash[:]), in.authorize.Get("code_challenge"); form.Get("code_verifier") == "" || got != want {
		t.Errorf("the code_verifier's base64url SHA-256 is %q, want the redirect's code_challenge %q", got, want)
	}
	read := false
	for _, r := range s.github.Requests() {
		if r.Method == "GET" && r.Path == "/user" && r.Token == userToken {
			read = true
		}
	}
	if !read {
		t.Errorf("GitHub's API got no GET /user with %s: %+v", userToken, s.github.Requests())
	}
}

// Scenario: GitHub refuses the code (upstream-errors)
func TestGitHubRefusesTheCode(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: approver, Refused: true})
	})
	p := s.signIn(t).callback
	s.checkNotAvailable(t, "the callback", p, "bad_verification_code", "The code passed is incorrect or expired.")
	for _, c := range (&http.Response{Header: p.header}).Cookies() {
		if c.Name != preSignIn {
			t.Errorf("the callback sets the cookie %q", c.Raw)
		}
	}
}

// Scenario: GitHub's token address answers an error (upstream-errors)
func TestGitHubsTokenAddressAnswersAnError(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.FailPath("POST", "/login/oauth/access_token", 502, "<html>Bad Gateway</html>")
	})
	p := s.signIn(t).callback
	s.checkNotAvailable(t, "the callback", p, "502", "Bad Gateway")
	if c := cookieNamed(p, sessionCookie); c != nil {
		t.Errorf("the callback sets the session cookie %q", c.Raw)
	}
}

// Scenario: GitHub doesn't answer (upstream-errors)
func TestGitHubDoesntAnswer(t *testing.T) {
	s := start(t, func(_ fakes, c *signin.Config) { c.CallTimeout = 200 * time.Millisecond })
	s.github.HangPath("POST", "/login/oauth/access_token") // after start: released before the service closes
	done := make(chan page, 1)
	go func() { done <- s.signIn(t).callback }()
	select {
	case p := <-done:
		s.checkNotAvailable(t, "the callback", p, "Timeout exceeded")
	case <-time.After(5 * time.Second):
		t.Fatal("the callback hasn't answered after 5 seconds, with 200 milliseconds for a call")
	}
}

// Scenario: A reused state is refused
func TestAReusedStateIsRefused(t *testing.T) {
	s := start(t)
	in := s.signIn(t)
	again := s.get(t, in.callbackPath, in.cookie)
	if again.status != http.StatusBadRequest {
		t.Errorf("the callback's second time = %d with\n%s\nwant 400", again.status, again.body)
	}
	if n := len(s.tokenRequests()); n != 1 {
		t.Errorf("GitHub's token address got %d requests, want exactly one", n)
	}
}

// Scenario: Someone else is refused and their token revoked
func TestSomeoneElseIsRefusedAndTheirTokenRevoked(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: githubapi.User{ID: 2002, Login: "mallory"}})
	})
	p := s.signIn(t).callback
	if p.status != http.StatusForbidden || !strings.Contains(p.body, "Only the approver may sign in") {
		t.Errorf("the callback = %d with\n%s\nwant 403 saying only the approver may sign in", p.status, p.body)
	}
	for _, c := range (&http.Response{Header: p.header}).Cookies() {
		if c.Name != preSignIn {
			t.Errorf("the callback sets the cookie %q", c.Raw)
		}
	}
	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte("Iv1.example:cs_example"))
	reqs := s.github.Requests()
	afterUser, revoked := -1, false
	for i, r := range reqs {
		switch {
		case r.Method == "GET" && r.Path == "/user" && r.Token == userToken:
			afterUser = i
		case r.Method == "DELETE" && r.Path == "/applications/Iv1.example/token":
			var body struct {
				AccessToken string `json:"access_token"`
			}
			if json.Unmarshal([]byte(r.Body), &body) == nil && body.AccessToken == userToken && r.Authorization == basic {
				revoked = true
			}
		case afterUser >= 0 && (r.Token == userToken || strings.Contains(r.Body, userToken)):
			t.Errorf("after GET /user, %s %s was made with %s", r.Method, r.Path, userToken)
		}
	}
	if !revoked {
		t.Errorf("GitHub got no DELETE /applications/Iv1.example/token holding %s as Iv1.example with cs_example: %+v", userToken, reqs)
	}
}

// sessionCookie is the name of the session cookie.
const sessionCookie = "__Host-session"

// revocations are the revocation requests GitHub got.
func (s *service) revocations() []githubapi.Request {
	var out []githubapi.Request
	for _, r := range s.github.Requests() {
		if r.Method == "DELETE" && strings.HasPrefix(r.Path, "/applications/") {
			out = append(out, r)
		}
	}
	return out
}

// Scenario: The approver gets a session
func TestTheApproverGetsASession(t *testing.T) {
	s := start(t)
	p := s.signIn(t).callback
	if c := cookieNamed(p, sessionCookie); c == nil || c.Value == "" {
		t.Errorf("the callback sets no %s cookie: %q", sessionCookie, p.header.Values("Set-Cookie"))
	}
	if !strings.Contains(p.body, `href="/"`) {
		t.Errorf("the callback's page doesn't lead to /:\n%s", p.body)
	}
	if r := s.revocations(); len(r) != 0 {
		t.Errorf("the token was revoked: %+v", r)
	}
}

// Scenario: The session cookie
func TestTheSessionCookie(t *testing.T) {
	random := &randomSource{}
	s := start(t, func(_ fakes, c *signin.Config) { c.Random = random })
	p := s.signIn(t).callback
	if p.status != http.StatusOK {
		t.Errorf("the callback = %d, want 200", p.status)
	}
	c := cookieNamed(p, sessionCookie)
	if c == nil {
		t.Fatalf("the callback sets no %s cookie: %q", sessionCookie, p.header.Values("Set-Cookie"))
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" {
		t.Errorf("the session cookie is %q, want HttpOnly, Secure, SameSite=Strict and Path=/", c.Raw)
	}
	if c.Value == userToken {
		t.Errorf("the session cookie holds the token")
	}
	random.checkRandom(t, "the session cookie's value", c.Value)
	if pre := cookieNamed(p, preSignIn); pre == nil || pre.MaxAge >= 0 || pre.Value != "" {
		t.Errorf("the callback doesn't clear the pre-sign-in cookie: %q", p.header.Values("Set-Cookie"))
	}
	for _, want := range []string{`href="/"`, `<meta http-equiv="refresh" content="0; url=/">`} {
		if !strings.Contains(p.body, want) {
			t.Errorf("the callback's page doesn't hold %s:\n%s", want, p.body)
		}
	}
}

// signedIn goes through "Signing in" with the approver and gives the session cookie it got.
func (s *service) signedIn(t *testing.T) *http.Cookie {
	t.Helper()
	c := cookieNamed(s.signIn(t).callback, sessionCookie)
	if c == nil {
		t.Fatalf("signing in set no %s cookie", sessionCookie)
	}
	return c
}

// rowWith reports whether body has a table row holding each of texts.
func rowWith(body string, texts ...string) bool {
	for _, row := range strings.Split(body, "<tr")[1:] {
		row, _, _ = strings.Cut(row, "</tr>")
		all := true
		for _, text := range texts {
			all = all && strings.Contains(row, text)
		}
		if all {
			return true
		}
	}
	return false
}

// Scenario: The installed Apps are shown
func TestTheInstalledAppsAreShown(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetInstallations("tunnel49", []githubapi.Installation{
			{ID: 1, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z"},
			{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
		})
	})
	p := s.get(t, "/", s.signedIn(t))
	if p.status != 200 || !strings.Contains(p.body, "Signed in as owner") {
		t.Errorf("GET / signed in = %d with\n%s\nwant 200 showing Signed in as owner", p.status, p.body)
	}
	for _, row := range [][]string{
		{"t49-tackler-labels", "all", "2026-12-01"},
		{"t49-tackler-signin", "selected", "2026-12-10"},
	} {
		if !rowWith(p.body, row...) {
			t.Errorf("the page has no row with %q:\n%s", row, p.body)
		}
	}
	read := false
	for _, r := range s.github.Requests() {
		if r.Method == "GET" && r.Path == "/orgs/tunnel49/installations" && r.Token == userToken {
			read = true
		}
	}
	if !read {
		t.Errorf("GitHub's API got no GET /orgs/tunnel49/installations with %s: %+v", userToken, s.github.Requests())
	}
}

// Scenario: GitHub's text is escaped
func TestGitHubsTextIsEscaped(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetInstallations("tunnel49", []githubapi.Installation{
			{ID: 1, AppSlug: `<b>x</b>&"'`, RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z"},
		})
	})
	p := s.get(t, "/", s.signedIn(t))
	if !strings.Contains(p.body, `&lt;b&gt;x&lt;/b&gt;&amp;&#34;&#39;`) {
		t.Errorf("the page doesn't hold the slug escaped:\n%s", p.body)
	}
	if strings.Contains(p.body, "<b>") {
		t.Errorf("the page holds a <b> element:\n%s", p.body)
	}
}

// Scenario: Every page of installations is shown
func TestEveryPageOfInstallationsIsShown(t *testing.T) {
	var list []githubapi.Installation
	for i := range 120 {
		list = append(list, githubapi.Installation{
			ID: int64(i + 1), AppSlug: fmt.Sprintf("app-%03d", i+1), RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
		})
	}
	s := start(t, func(f fakes, _ *signin.Config) { f.github.SetInstallations("tunnel49", list) })
	p := s.get(t, "/", s.signedIn(t))
	missing := 0
	for _, in := range list {
		if !rowWith(p.body, in.AppSlug) {
			missing++
		}
	}
	if missing != 0 {
		t.Errorf("the page shows %d of the 120 installed Apps:\n%s", 120-missing, p.body)
	}
}

// Scenario: GitHub fails to list the installations (upstream-errors)
func TestGitHubFailsToListTheInstallations(t *testing.T) {
	const message = "Resource not accessible by integration"
	s := start(t)
	cookie := s.signedIn(t)
	s.github.FailPath("GET", "/orgs/tunnel49/installations", 403, `{"message":"`+message+`","documentation_url":"https://docs.github.com/rest/orgs/orgs#list-app-installations-for-an-organization","status":"403"}`)
	p := s.get(t, "/", cookie)
	if !strings.Contains(p.body, "Signed in as owner") {
		t.Errorf("GET / = %d, the page doesn't show Signed in as owner:\n%s", p.status, p.body)
	}
	for _, want := range []string{"403", message} {
		if !strings.Contains(html.UnescapeString(p.body), want) {
			t.Errorf("GET / = %d, the page doesn't hold %q:\n%s", p.status, want, p.body)
		}
		if !strings.Contains(s.log.String(), want) {
			t.Errorf("the log doesn't hold %q:\n%s", want, s.log.String())
		}
	}
}

// Scenario: A sign-out button on the signed-in page
func TestASignOutButtonOnTheSignedInPage(t *testing.T) {
	s := start(t)
	p := s.get(t, "/", s.signedIn(t))
	form := false
	for _, f := range strings.Split(p.body, "<form")[1:] {
		tag, _, _ := strings.Cut(f, ">")
		if strings.Contains(tag, `action="/signout"`) && strings.Contains(strings.ToLower(tag), `method="post"`) {
			form = true
		}
	}
	if !form {
		t.Errorf("the signed-in page has no form that posts to /signout:\n%s", p.body)
	}
}

// post sends POST path with cookies and no body, following no redirect.
func (s *service) post(t *testing.T, path string, cookies ...*http.Cookie) page {
	t.Helper()
	req, err := http.NewRequest("POST", s.url+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return page{resp.StatusCode, resp.Header, string(body)}
}

// checkRevoked fails the test unless GitHub got the revocation of userToken as Iv1.example
// with cs_example.
func (s *service) checkRevoked(t *testing.T) {
	t.Helper()
	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte("Iv1.example:cs_example"))
	for _, r := range s.revocations() {
		var body struct {
			AccessToken string `json:"access_token"`
		}
		if r.Path == "/applications/Iv1.example/token" && r.Authorization == basic &&
			json.Unmarshal([]byte(r.Body), &body) == nil && body.AccessToken == userToken {
			return
		}
	}
	t.Errorf("GitHub got no DELETE /applications/Iv1.example/token holding %s: %+v", userToken, s.revocations())
}

// Scenario: Signing out
func TestSigningOut(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	p := s.post(t, "/signout", cookie)
	s.checkRevoked(t)
	if c := cookieNamed(p, sessionCookie); c == nil || c.MaxAge >= 0 || c.Value != "" {
		t.Errorf("POST /signout doesn't clear the session cookie: %q", p.header.Values("Set-Cookie"))
	}
	redirect := (p.status == http.StatusSeeOther || p.status == http.StatusFound) && p.header.Get("Location") == "/"
	if !redirect && !(p.status == http.StatusOK && strings.Contains(p.body, `href="/"`)) {
		t.Errorf("POST /signout = %d (Location %q) with\n%s\nwant it to lead to /", p.status, p.header.Get("Location"), p.body)
	}
	if again := s.get(t, "/", cookie); !strings.Contains(again.body, signInOffer) {
		t.Errorf("GET / with the old session cookie = %d with\n%s\nwant the sign-in offer", again.status, again.body)
	}
}

// Scenario: Sign-out only by POST
func TestSignOutOnlyByPOST(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	if p := s.get(t, "/signout", cookie); p.status != http.StatusMethodNotAllowed {
		t.Errorf("GET /signout = %d, want 405", p.status)
	}
	if p := s.get(t, "/", cookie); !strings.Contains(p.body, "Signed in as owner") {
		t.Errorf("after GET /signout, GET / = %d with\n%s\nwant it signed in", p.status, p.body)
	}
}

// Scenario: A revocation that fails is logged (upstream-errors), on sign-out and for someone
// else who is refused (Scenario: Someone else is refused and their token revoked).
func TestARevocationThatFailsIsLogged(t *testing.T) {
	const failure = `{"message":"Server Error"}`
	checkLog := func(t *testing.T, s *service) {
		t.Helper()
		for _, want := range []string{"500", "Server Error"} {
			if !strings.Contains(s.log.String(), want) {
				t.Errorf("the log doesn't hold %q:\n%s", want, s.log.String())
			}
		}
	}
	t.Run("signing out", func(t *testing.T) {
		s := start(t, func(f fakes, _ *signin.Config) {
			f.github.FailPath("DELETE", "/applications/Iv1.example/token", 500, failure)
		})
		cookie := s.signedIn(t)
		s.post(t, "/signout", cookie)
		s.checkRevoked(t)
		checkLog(t, s)
		if p := s.get(t, "/", cookie); !strings.Contains(p.body, signInOffer) {
			t.Errorf("GET / with the old session cookie = %d with\n%s\nwant the sign-in offer", p.status, p.body)
		}
	})
	t.Run("someone else refused", func(t *testing.T) {
		s := start(t, func(f fakes, _ *signin.Config) {
			f.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: githubapi.User{ID: 2002, Login: "mallory"}})
			f.github.FailPath("DELETE", "/applications/Iv1.example/token", 500, failure)
		})
		if p := s.signIn(t).callback; p.status != http.StatusForbidden {
			t.Errorf("the callback = %d, want 403", p.status)
		}
		s.checkRevoked(t)
		checkLog(t, s)
	})
}

// Scenario: A session whose token can't be revoked for want of the secret is logged
// (upstream-errors)
func TestASessionWhoseTokenCantBeRevokedForWantOfTheSecretIsLogged(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	const message = "Permission 'secretmanager.versions.access' denied"
	s.secrets.Fail(403, "PERMISSION_DENIED", message)
	s.post(t, "/signout", cookie)
	lines := s.linesWith("couldn't be revoked", "PERMISSION_DENIED", message)
	if len(lines) != 1 {
		t.Errorf("the log has %d lines saying the token couldn't be revoked with PERMISSION_DENIED and %q, want 1:\n%s", len(lines), message, s.log.String())
	}
	if strings.Contains(s.log.String(), userToken) {
		t.Errorf("the log holds %s:\n%s", userToken, s.log.String())
	}
	if p := s.get(t, "/", cookie); !strings.Contains(p.body, signInOffer) {
		t.Errorf("GET / with the old session cookie = %d with\n%s\nwant the sign-in offer", p.status, p.body)
	}
}

// Requirement: The sign-in service shows the upstream reason (upstream-errors): GitHub answers
// GET /user with an error status.
func TestGitHubFailsToSayWhoSignedIn(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.FailPath("GET", "/user", 503, `{"message":"Service Unavailable"}`)
	})
	p := s.signIn(t).callback
	s.checkNotAvailable(t, "the callback", p, "503", "Service Unavailable")
	if c := cookieNamed(p, sessionCookie); c != nil {
		t.Errorf("the callback sets the session cookie %q", c.Raw)
	}
}

// Scenario: An idle hour ends the session
func TestAnIdleHourEndsTheSession(t *testing.T) {
	now := newClock()
	s := start(t, func(_ fakes, c *signin.Config) { c.Now = now.Now })
	cookie := s.signedIn(t)
	now.move(time.Hour + time.Second)
	if p := s.get(t, "/", cookie); !strings.Contains(p.body, signInOffer) {
		t.Errorf("GET / after an idle hour and one second = %d with\n%s\nwant the sign-in offer", p.status, p.body)
	}
	s.checkRevoked(t)
}

// Scenario: A request keeps the session alive
func TestARequestKeepsTheSessionAlive(t *testing.T) {
	now := newClock()
	s := start(t, func(_ fakes, c *signin.Config) { c.Now = now.Now })
	cookie := s.signedIn(t)
	for elapsed := 50 * time.Minute; elapsed <= 7*time.Hour; elapsed += 50 * time.Minute {
		now.move(50 * time.Minute)
		if p := s.get(t, "/", cookie); !strings.Contains(p.body, "Signed in as owner") {
			t.Fatalf("GET / %v after sign-in = %d with\n%s\nwant it signed in", elapsed, p.status, p.body)
		}
	}
}

// Scenario: Eight hours end the session
func TestEightHoursEndTheSession(t *testing.T) {
	now := newClock()
	s := start(t, func(_ fakes, c *signin.Config) { c.Now = now.Now })
	signedInAt := now.Now()
	cookie := s.signedIn(t)
	for now.Now().Add(50*time.Minute).Sub(signedInAt) < 8*time.Hour {
		now.move(50 * time.Minute)
		s.get(t, "/", cookie)
	}
	now.move(signedInAt.Add(8*time.Hour + time.Second).Sub(now.Now()))
	if p := s.get(t, "/", cookie); !strings.Contains(p.body, signInOffer) {
		t.Errorf("GET / 8 hours and one second after sign-in = %d with\n%s\nwant the sign-in offer", p.status, p.body)
	}
	s.checkRevoked(t)
}

// Scenario: An ended session is revoked without a request
func TestAnEndedSessionIsRevokedWithoutARequest(t *testing.T) {
	now := newClock()
	s := start(t, func(_ fakes, c *signin.Config) { c.Now = now.Now })
	s.signedIn(t)
	now.move(time.Hour + 2*time.Minute)
	s.svc.Sweep() // what the service does each minute
	s.checkRevoked(t)
}

// Scenario: Stopping revokes every session
func TestStoppingRevokesEverySession(t *testing.T) {
	s := start(t)
	s.signedIn(t)
	s.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: "ghu_second", User: approver})
	s.signedIn(t)
	s.svc.Stop()
	revoked := map[string]bool{}
	for _, r := range s.revocations() {
		var body struct {
			AccessToken string `json:"access_token"`
		}
		if json.Unmarshal([]byte(r.Body), &body) == nil {
			revoked[body.AccessToken] = true
		}
	}
	for _, token := range []string{userToken, "ghu_second"} {
		if !revoked[token] {
			t.Errorf("%s wasn't revoked when Stop returned: %+v", token, s.revocations())
		}
	}
}

// Scenario: Stopping ends within its bound even when GitHub hangs
func TestStoppingEndsWithinItsBoundEvenWhenGitHubHangs(t *testing.T) {
	s := start(t, func(_ fakes, c *signin.Config) { c.StopWithin = 300 * time.Millisecond })
	s.signedIn(t)
	s.github.HangPath("DELETE", "/applications/Iv1.example/token") // after start: released before the service closes
	stopped := make(chan struct{})
	go func() {
		s.svc.Stop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop hasn't returned after 3 seconds, with 300 milliseconds to stop")
	}
	if lines := s.linesWith("couldn't be revoked", "deadline exceeded"); len(lines) != 1 {
		t.Errorf("the log has %d lines saying the token couldn't be revoked, with the reason, want 1:\n%s", len(lines), s.log.String())
	}
}

// Scenario: A new secret version is used at the next sign-in
func TestANewSecretVersionIsUsedAtTheNextSignIn(t *testing.T) {
	s := start(t)
	s.signedIn(t)
	s.secrets.SetLatest(secretName, `{"client_id":"Iv1.other","client_secret":"cs_other"}`)
	if got := s.authorizeQuery(t, s.get(t, "/signin")).Get("client_id"); got != "Iv1.other" {
		t.Errorf("after a new secret version, the redirect's client_id = %q, want Iv1.other", got)
	}
}

// Scenario: A refresh token is never kept
func TestARefreshTokenIsNeverKept(t *testing.T) {
	const refreshToken = "ghr_example"
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, RefreshToken: refreshToken, User: approver})
	})
	callback := s.signIn(t).callback
	exchanged := len(s.github.Requests())
	cookie := cookieNamed(callback, sessionCookie)
	if cookie == nil {
		t.Fatalf("signing in set no %s cookie", sessionCookie)
	}
	pages := []page{callback, s.get(t, "/", cookie), s.post(t, "/signout", cookie)}
	for i, p := range pages {
		if strings.Contains(p.body, refreshToken) || strings.Contains(fmt.Sprint(p.header), refreshToken) {
			t.Errorf("answer %d holds %s: %v\n%s", i, refreshToken, p.header, p.body)
		}
	}
	if strings.Contains(s.log.String(), refreshToken) {
		t.Errorf("the log holds %s:\n%s", refreshToken, s.log.String())
	}
	for _, r := range s.github.Requests()[exchanged:] {
		if strings.Contains(fmt.Sprint(r), refreshToken) {
			t.Errorf("GitHub got %s %s holding %s", r.Method, r.Path, refreshToken)
		}
	}
	for _, r := range s.metadata.Requests() {
		if strings.Contains(fmt.Sprint(r), refreshToken) {
			t.Errorf("the metadata server got %s %s holding %s", r.Method, r.Path, refreshToken)
		}
	}
	for _, r := range s.secrets.Requests() {
		if strings.Contains(fmt.Sprint(r), refreshToken) {
			t.Errorf("Secret Manager got %s %s holding %s", r.Method, r.Path, refreshToken)
		}
	}
}

// linesWith are the log's lines that hold each of texts.
func (s *service) linesWith(texts ...string) []string {
	var out []string
	for _, line := range strings.Split(s.log.String(), "\n") {
		all := true
		for _, text := range texts {
			all = all && strings.Contains(line, text)
		}
		if all {
			out = append(out, line)
		}
	}
	return out
}

// Scenario: Sign-ins are logged with the user and the result
func TestSignInsAreLoggedWithTheUserAndTheResult(t *testing.T) {
	s := start(t)
	s.signedIn(t)
	s.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: githubapi.User{ID: 2002, Login: "mallory"}})
	s.signIn(t)
	_, cookie := s.startSignIn(t)
	s.get(t, "/callback?code=c0de&state=d3Jvbmctc3RhdGUtdGhlLXNlcnZpY2UtbmV2ZXItZ2F2ZQ", cookie)
	for what, texts := range map[string][]string{
		"the approver signed in": {"1001", "signed in"},
		"mallory was refused":    {"2002", "refused"},
		"a state was refused":    {"state", "refused"},
	} {
		if lines := s.linesWith(texts...); len(lines) != 1 {
			t.Errorf("the log has %d lines saying %s (holding %q), want one:\n%s", len(lines), what, texts, s.log.String())
		}
	}
}

// Scenario: A failed sign-in is logged
func TestAFailedSignInIsLogged(t *testing.T) {
	for name, c := range map[string]struct {
		fail   func(*service)
		reason string
	}{
		"the secret can't be read by then": {
			fail:   func(s *service) { s.secrets.Fail(403, "PERMISSION_DENIED", "secret access denied") },
			reason: "secret access denied",
		},
		"GitHub refuses the code": {
			fail: func(s *service) {
				s.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: approver, Refused: true})
			},
			reason: "bad_verification_code",
		},
		"GitHub answers GET /user with 503": {
			fail:   func(s *service) { s.github.FailPath("GET", "/user", 503, `{"message":"Service Unavailable"}`) },
			reason: "Service Unavailable",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := start(t)
			state, cookie := s.startSignIn(t)
			c.fail(s)
			s.get(t, "/callback?code=c0de&state="+url.QueryEscape(state), cookie)
			if lines := s.linesWith("failed", c.reason); len(lines) != 1 {
				t.Errorf("the log has %d lines saying the sign-in failed with %q, want one:\n%s", len(lines), c.reason, s.log.String())
			}
		})
	}
}

// Scenario: No secret in any page or log line
func TestNoSecretInAnyPageOrLogLine(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, RefreshToken: "ghr_example", User: approver})
	})
	var pages []page
	secrets := []string{"c0de", userToken, "ghr_example", "cs_example", googleToken}
	signIn := func() page {
		in := s.signIn(t)
		secrets = append(secrets, in.authorize.Get("state"), in.cookie.Value)
		pages = append(pages, in.callback)
		return in.callback
	}
	// The approver signs in, browses and signs out.
	cookie := cookieNamed(signIn(), sessionCookie)
	if cookie == nil {
		t.Fatalf("signing in set no %s cookie", sessionCookie)
	}
	secrets = append(secrets, cookie.Value)
	pages = append(pages, s.get(t, "/", cookie), s.get(t, "/signout", cookie), s.post(t, "/signout", cookie), s.get(t, "/", cookie))
	// Someone else is refused.
	s.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, RefreshToken: "ghr_example", User: githubapi.User{ID: 2002, Login: "mallory"}})
	signIn()
	// GitHub fails an exchange.
	s.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: approver, Refused: true})
	signIn()
	for _, r := range s.tokenRequests() {
		if form, err := url.ParseQuery(r.Body); err == nil && form.Get("code_verifier") != "" {
			secrets = append(secrets, form.Get("code_verifier"))
		}
	}
	for _, secret := range secrets {
		for i, p := range pages {
			if strings.Contains(p.body, secret) {
				t.Errorf("page %d holds %q:\n%s", i, secret, p.body)
			}
		}
		if strings.Contains(s.log.String(), secret) {
			t.Errorf("the log holds %q:\n%s", secret, s.log.String())
		}
	}
}

// Scenario: Every other answer carries the headers
func TestEveryOtherAnswerCarriesTheHeaders(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: githubapi.User{ID: 2002, Login: "mallory"}})
	})
	answers := []struct {
		what   string
		status int
		p      page
	}{
		{"the redirect to GitHub", http.StatusFound, s.get(t, "/signin")},
		{"a refused callback", http.StatusBadRequest, s.get(t, "/callback?code=c0de")},
		{"a 403", http.StatusForbidden, s.signIn(t).callback},
		{"an unknown path", http.StatusNotFound, s.get(t, "/no-such-page")},
		{"a wrong method", http.StatusMethodNotAllowed, s.get(t, "/signout")},
	}
	s.secrets.Fail(403, "PERMISSION_DENIED", "Permission 'secretmanager.versions.access' denied")
	answers = append(answers, struct {
		what   string
		status int
		p      page
	}{"an upstream error", http.StatusBadGateway, s.get(t, "/signin")})
	for _, a := range answers {
		if a.p.status != a.status {
			t.Errorf("%s = %d, want %d", a.what, a.p.status, a.status)
		}
		checkHeaders(t, a.what, a.p)
	}
}

// eventAttribute is an on…= attribute inside a tag.
var eventAttribute = regexp.MustCompile(`(?i)<[^>]*\son[a-z]+\s*=`)

// Scenario: No page holds a script
func TestNoPageHoldsAScript(t *testing.T) {
	s := start(t)
	pages := map[string]page{
		"GET / without a session": s.get(t, "/"),
		"GET /signin":             s.get(t, "/signin"),
		"a refused callback":      s.get(t, "/callback?code=c0de"),
		"an unknown path":         s.get(t, "/no-such-page"),
		"GET /setup":              s.get(t, signinSetup),
	}
	setupState, setupJar := s.startSetup(t)
	pages["the setup's return"] = s.get(t, setupBack(setupState), setupJar)
	pages["a refused setup return"] = s.get(t, setupBack("YW5vdGhlci1zdGF0ZS10aGUtc2VydmljZS1uZXZlci1nYXZl"), setupJar)
	in := s.signIn(t)
	pages["the signed-in callback"] = in.callback
	cookie := cookieNamed(in.callback, sessionCookie)
	if cookie == nil {
		t.Fatalf("signing in set no %s cookie", sessionCookie)
	}
	pages["GET / signed in"] = s.get(t, "/", cookie)
	pages["GET /signout"] = s.get(t, "/signout", cookie)
	pages["POST /signout"] = s.post(t, "/signout", cookie)
	s.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: githubapi.User{ID: 2002, Login: "mallory"}})
	pages["the 403 callback"] = s.signIn(t).callback
	s.secrets.Fail(403, "PERMISSION_DENIED", "Permission 'secretmanager.versions.access' denied")
	pages["an upstream error"] = s.get(t, "/signin")
	for what, p := range pages {
		if strings.Contains(strings.ToLower(p.body), "<script") {
			t.Errorf("%s holds a <script element:\n%s", what, p.body)
		}
		if m := eventAttribute.FindString(p.body); m != "" {
			t.Errorf("%s holds an event attribute (%s):\n%s", what, m, p.body)
		}
	}
}

// Scenario: Nothing is written to disk
func TestNothingIsWrittenToDisk(t *testing.T) {
	work, temp := t.TempDir(), t.TempDir()
	t.Chdir(work)
	t.Setenv("TMPDIR", temp)
	s := start(t)
	cookie := s.signedIn(t)
	s.get(t, "/", cookie)
	s.post(t, "/signout", cookie)
	for what, dir := range map[string]string{"the working directory": work, "the temporary directory": temp} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			t.Errorf("%s holds %s", what, e.Name())
		}
	}
}

// Requirement: The sign-in service shows the upstream reason (upstream-errors): the metadata
// server answers an error status instead of a token.
func TestTheMetadataServerAnswersAnError(t *testing.T) {
	const message = "Service account default is not available"
	s := start(t, func(f fakes, _ *signin.Config) { f.metadata.Fail(503, message) })
	p := s.get(t, "/signin")
	s.checkNotAvailable(t, "GET /signin", p, "The service's Google token couldn't be got", "503", message)
	if n := len(s.secrets.Requests()) + len(s.github.Requests()); n != 0 {
		t.Errorf("%d requests reached Secret Manager or GitHub, want none", n)
	}
}

// Requirement: The sign-in service shows the upstream reason (upstream-errors): Secret Manager
// can't be reached.
func TestSecretManagerCantBeReached(t *testing.T) {
	closed := closedURL(t)
	s := start(t, func(_ fakes, c *signin.Config) { c.SecretManagerURL = closed })
	p := s.get(t, "/signin")
	s.checkNotAvailable(t, "GET /signin", p, "Secret Manager couldn't be reached", "connection refused")
	if strings.Contains(p.body+s.log.String(), googleToken) {
		t.Errorf("the page or the log holds the Google token")
	}
	if n := len(s.github.Requests()); n != 0 {
		t.Errorf("%d requests reached GitHub, want none", n)
	}
}

// Scenario: A failed user lookup revokes the token
func TestAFailedUserLookupRevokesTheToken(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.FailPath("GET", "/user", 503, `{"message":"Service Unavailable"}`)
	})
	p := s.signIn(t).callback
	s.checkRevoked(t)
	if c := cookieNamed(p, sessionCookie); c != nil {
		t.Errorf("the callback sets the session cookie %q", c.Raw)
	}
	s.checkUpstreamOnlyInLog(t, "the callback", p, "503", "Service Unavailable")
}

// Scenario: Only GitHub's own next page is followed
func TestOnlyGitHubsOwnNextPageIsFollowed(t *testing.T) {
	var mu sync.Mutex
	var reached []string
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reached = append(reached, r.Method+" "+r.URL.String()+" "+r.Header.Get("Authorization"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"total_count":0,"installations":[]}`)
	}))
	t.Cleanup(elsewhere.Close)
	other, err := url.Parse(elsewhere.URL)
	if err != nil {
		t.Fatal(err)
	}
	other.Host = "localhost:" + other.Port() // another host name, the same listener
	for name, next := range map[string]func(s *service) *url.URL{
		"another host": func(*service) *url.URL { return other },
		"another scheme": func(s *service) *url.URL {
			u, _ := url.Parse(s.github.URL())
			u.Scheme = "https"
			return u
		},
	} {
		t.Run(name, func(t *testing.T) {
			mu.Lock()
			reached = nil
			mu.Unlock()
			s := start(t, func(f fakes, _ *signin.Config) {
				f.github.SetInstallations("tunnel49", []githubapi.Installation{
					{ID: 1, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z"},
				})
			})
			to := next(s)
			s.github.SetInstallationsNext("tunnel49", to.String()+"/orgs/tunnel49/installations?per_page=100&page=2")
			p := s.get(t, "/", s.signedIn(t))
			mu.Lock()
			if len(reached) != 0 {
				t.Errorf("the next page on %s was requested: %q", to.Host, reached)
			}
			mu.Unlock()
			if !strings.Contains(html.UnescapeString(p.body), "couldn't be read completely") {
				t.Errorf("GET / = %d, the page doesn't say the list couldn't be read completely:\n%s", p.status, p.body)
			}
			if lines := s.linesWith(to.Host); len(lines) == 0 {
				t.Errorf("the log doesn't name %s:\n%s", to.Host, s.log.String())
			}
		})
	}
}

// Scenario: Upstream text can't forge a log line
func TestUpstreamTextCantForgeALogLine(t *testing.T) {
	const forged = "sign-in: user 1001 signed in"
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.FailPath("GET", "/user", 503, `{"message":"Service Unavailable\n`+forged+`"}`)
	})
	s.signIn(t)
	for _, line := range strings.Split(s.log.String(), "\n") {
		if strings.HasPrefix(line, forged) {
			t.Errorf("a log line starts with %q:\n%s", forged, s.log.String())
		}
	}
	if !strings.Contains(s.log.String(), "Service Unavailable") {
		t.Errorf("the log doesn't hold Service Unavailable:\n%s", s.log.String())
	}
}

// Scenario: Many sign-ins started don't block the approver's
func TestManySignInsStartedDontBlockTheApprovers(t *testing.T) {
	s := start(t)
	for range 1000 {
		s.get(t, "/signin")
	}
	s.signedIn(t)
}

// Scenario: Sign-ins never finished take no memory
func TestSignInsNeverFinishedTakeNoMemory(t *testing.T) {
	// Stand-ins for the metadata server and Secret Manager that, unlike the fakes, keep no
	// record of the requests, so that only the service's memory is measured.
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == metadataserver.TokenPath {
			io.WriteString(w, `{"access_token":"`+googleToken+`","expires_in":3599,"token_type":"Bearer"}`)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"payload": map[string]string{"data": base64.StdEncoding.EncodeToString([]byte(appSecret))}})
	}))
	t.Cleanup(google.Close)
	s := start(t, func(_ fakes, c *signin.Config) { c.MetadataURL, c.SecretManagerURL = google.URL, google.URL })
	signIn := func() {
		w := httptest.NewRecorder()
		s.svc.ServeHTTP(w, httptest.NewRequest("GET", "/signin", nil))
		if w.Code != http.StatusFound {
			t.Fatalf("GET /signin = %d with\n%s\nwant the redirect to GitHub", w.Code, w.Body)
		}
	}
	signIn() // the connections to the stand-ins, made once
	heap := func() uint64 {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	before := heap()
	for range 20000 {
		signIn()
	}
	if after := heap(); after > before+1<<20 {
		t.Errorf("after 20000 sign-ins never finished, the heap holds %d bytes more, want less than 1 MiB", after-before)
	}
	runtime.KeepAlive(s.svc)
}

// Scenario: The pre-sign-in cookie holds nothing readable
func TestThePreSignInCookieHoldsNothingReadable(t *testing.T) {
	s := start(t)
	in := s.signIn(t)
	sent := s.tokenRequests()
	if len(sent) != 1 {
		t.Fatalf("GitHub's token address got %d requests, want one", len(sent))
	}
	form, err := url.ParseQuery(sent[0].Body)
	if err != nil {
		t.Fatal(err)
	}
	decoded, _ := base64.RawURLEncoding.DecodeString(in.cookie.Value)
	for what, secret := range map[string]string{"state": in.authorize.Get("state"), "code_verifier": form.Get("code_verifier")} {
		if secret == "" {
			t.Fatalf("no %s to look for", what)
		}
		if strings.Contains(in.cookie.Value, secret) || bytes.Contains(decoded, []byte(secret)) {
			t.Errorf("the pre-sign-in cookie %q holds the %s %q", in.cookie.Value, what, secret)
		}
	}
}

// Scenario: An altered pre-sign-in cookie is refused
func TestAnAlteredPreSignInCookieIsRefused(t *testing.T) {
	s := start(t)
	state, cookie := s.startSignIn(t)
	b, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil || len(b) < 17 {
		t.Fatalf("the pre-sign-in cookie %q isn't base64url of at least 17 bytes: %v", cookie.Value, err)
	}
	b[len(b)-17] ^= 1 // one bit of one character, past any nonce and before any tag
	altered := &http.Cookie{Name: cookie.Name, Value: base64.RawURLEncoding.EncodeToString(b)}
	s.checkRefused(t, "the callback with an altered pre-sign-in cookie",
		s.get(t, "/callback?code=c0de&state="+url.QueryEscape(state), altered))
}

// Scenario: A restart cancels sign-ins under way
func TestARestartCancelsSignInsUnderWay(t *testing.T) {
	s := start(t)
	state, cookie := s.startSignIn(t)
	again, err := signin.New(config(s.fakes, settings(), s.log)) // the same settings, against the same fakes
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv := httptest.NewServer(again)
	t.Cleanup(srv.Close)
	restarted := &service{s.fakes, again, srv.URL, s.log}
	s.checkRefused(t, "the callback after a restart",
		restarted.get(t, "/callback?code=c0de&state="+url.QueryEscape(state), cookie))
}

// Scenario: A sign-in finishing while the service stops gets no session
func TestASignInFinishingWhileTheServiceStopsGetsNoSession(t *testing.T) {
	var svc *signin.Service
	s := start(t, func(f fakes, c *signin.Config) {
		api, err := url.Parse(f.github.URL())
		if err != nil {
			t.Fatal(err)
		}
		forward := httputil.NewSingleHostReverseProxy(api)
		// GitHub's API, where the service is told to stop while GitHub answers GET /user.
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "GET" && r.URL.Path == "/user" {
				svc.Stop()
			}
			forward.ServeHTTP(w, r)
		}))
		t.Cleanup(proxy.Close)
		c.GitHubAPIURL = proxy.URL
	})
	svc = s.svc
	p := s.signIn(t).callback
	if c := cookieNamed(p, sessionCookie); c != nil {
		t.Errorf("the callback sets the session cookie %q", c.Raw)
	}
	if !strings.Contains(html.UnescapeString(p.body), "sign in again") {
		t.Errorf("the callback = %d, the page doesn't say to sign in again:\n%s", p.status, p.body)
	}
	s.checkRevoked(t)
}

// Scenario: A failed revocation is tried again at the next sweep
func TestAFailedRevocationIsTriedAgainAtTheNextSweep(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	s.secrets.Fail(403, "PERMISSION_DENIED", "Permission 'secretmanager.versions.access' denied")
	s.post(t, "/signout", cookie)
	if r := s.revocations(); len(r) != 0 {
		t.Fatalf("a revocation reached GitHub while the secret couldn't be read: %+v", r)
	}
	s.secrets.StopFailing()
	s.svc.Sweep() // what the service does each minute
	s.checkRevoked(t)
}

// Requirement: A failed revocation is tried again: the token is revoked only with the client ID
// it was got under.
func TestATokenIsRevokedWithTheClientIDItWasGotUnder(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	s.secrets.SetLatest(secretName, `{"client_id":"Iv1.other","client_secret":"cs_other"}`)
	s.post(t, "/signout", cookie)
	if r := s.revocations(); len(r) != 0 {
		t.Fatalf("a revocation reached GitHub under another App: %+v", r)
	}
	if lines := s.linesWith("couldn't be revoked", "Iv1.other"); len(lines) != 1 {
		t.Errorf("the log has %d lines saying the token couldn't be revoked under Iv1.other, want one:\n%s", len(lines), s.log.String())
	}
	s.secrets.SetLatest(secretName, appSecret)
	s.svc.Sweep()
	s.checkRevoked(t)
}

// Scenario: A failed revocation is tried again at stop
func TestAFailedRevocationIsTriedAgainAtStop(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	s.github.FailPath("DELETE", "/applications/Iv1.example/token", 500, `{"message":"Server Error"}`)
	s.post(t, "/signout", cookie)
	s.github.StopFailingPath("DELETE", "/applications/Iv1.example/token")
	s.svc.Stop()
	if n := len(s.revocations()); n != 2 {
		t.Errorf("GitHub got %d revocations when Stop returned, want 2 (the failed one and the one tried again): %+v", n, s.revocations())
	}
}

// Scenario: Retries end with the token's life
func TestRetriesEndWithTheTokensLife(t *testing.T) {
	now := newClock()
	s := start(t, func(_ fakes, c *signin.Config) { c.Now = now.Now })
	signedInAt := now.Now()
	cookie := s.signedIn(t)
	s.secrets.Fail(403, "PERMISSION_DENIED", "Permission 'secretmanager.versions.access' denied")
	s.post(t, "/signout", cookie)
	now.move(signedInAt.Add(8*time.Hour + time.Second).Sub(now.Now()))
	s.secrets.StopFailing()
	s.svc.Sweep()
	if r := s.revocations(); len(r) != 0 {
		t.Errorf("GitHub got a revocation after the token's 8 hours: %+v", r)
	}
	if lines := s.linesWith("wasn't revoked", "expired"); len(lines) != 1 {
		t.Errorf("the log has %d lines saying the token wasn't revoked and has expired, want one:\n%s", len(lines), s.log.String())
	}
}

// Scenario: A sign-out whose revocation failed says so
func TestASignOutWhoseRevocationFailedSaysSo(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	s.secrets.Fail(403, "PERMISSION_DENIED", "Permission 'secretmanager.versions.access' denied")
	p := s.post(t, "/signout", cookie)
	text := html.UnescapeString(p.body)
	for _, want := range []string{"couldn't be revoked", "tried again"} {
		if !strings.Contains(text, want) {
			t.Errorf("POST /signout = %d, the page doesn't hold %q:\n%s", p.status, want, p.body)
		}
	}
	s.checkUpstreamOnlyInLog(t, "POST /signout", p, "PERMISSION_DENIED")
	if c := cookieNamed(p, sessionCookie); c == nil || c.MaxAge >= 0 || c.Value != "" {
		t.Errorf("POST /signout doesn't clear the session cookie: %q", p.header.Values("Set-Cookie"))
	}
	if again := s.get(t, "/", cookie); !strings.Contains(again.body, signInOffer) {
		t.Errorf("GET / with the old session cookie = %d with\n%s\nwant the sign-in offer", again.status, again.body)
	}
}

// failingRandom is crypto/rand's bytes until it is told to fail.
type failingRandom struct {
	mu   sync.Mutex
	fail bool
}

func (r *failingRandom) Read(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fail {
		return 0, fmt.Errorf("the random source failed")
	}
	return rand.Read(p)
}

// Scenario: A session ID that can't be made revokes the token
func TestASessionIDThatCantBeMadeRevokesTheToken(t *testing.T) {
	random := &failingRandom{}
	s := start(t, func(_ fakes, c *signin.Config) { c.Random = random })
	state, cookie := s.startSignIn(t)
	random.mu.Lock()
	random.fail = true // from here on: GitHub's exchange and GET /user need none, the session ID does
	random.mu.Unlock()
	p := s.get(t, "/callback?code=c0de&state="+url.QueryEscape(state), cookie)
	if c := cookieNamed(p, sessionCookie); c != nil {
		t.Errorf("the callback sets the session cookie %q", c.Raw)
	}
	s.checkRevoked(t)
}

// Requirement: A failed revocation is tried again: the revocation of someone else's token, at
// the callback (Scenario: Someone else is refused and their token revoked).
func TestSomeoneElsesFailedRevocationIsTriedAgain(t *testing.T) {
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetSignIn(githubapi.SignIn{Code: "c0de", Token: userToken, User: githubapi.User{ID: 2002, Login: "mallory"}})
		f.github.FailPath("DELETE", "/applications/Iv1.example/token", 500, `{"message":"Server Error"}`)
	})
	if p := s.signIn(t).callback; p.status != http.StatusForbidden {
		t.Fatalf("the callback = %d, want 403", p.status)
	}
	s.github.StopFailingPath("DELETE", "/applications/Iv1.example/token")
	s.svc.Sweep()
	if n := len(s.revocations()); n != 2 {
		t.Errorf("GitHub got %d revocations after the sweep, want 2 (the failed one and the one tried again): %+v", n, s.revocations())
	}
}

// Scenario: A redirect is not followed
func TestARedirectIsNotFollowed(t *testing.T) {
	var mu sync.Mutex
	var reached []string
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		reached = append(reached, r.Method+" "+r.URL.Path+" "+string(body))
		mu.Unlock()
		io.WriteString(w, `{"access_token":"ghu_elsewhere"}`)
	}))
	t.Cleanup(elsewhere.Close)
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.RedirectPath("POST", "/login/oauth/access_token", http.StatusTemporaryRedirect, elsewhere.URL+"/login/oauth/access_token")
	})
	p := s.signIn(t).callback
	mu.Lock()
	if len(reached) != 0 {
		t.Errorf("the redirect was followed: %q", reached)
	}
	mu.Unlock()
	if c := cookieNamed(p, sessionCookie); c != nil {
		t.Errorf("the callback sets the session cookie %q", c.Raw)
	}
	if !strings.Contains(s.log.String(), "307") {
		t.Errorf("the log doesn't hold 307:\n%s", s.log.String())
	}
}

// Scenario: A long answer is cut
func TestALongAnswerIsCut(t *testing.T) {
	long := strings.Repeat("x", 8<<20)
	for name, c := range map[string]struct {
		setup func(fakes, *signin.Config)
		ask   func(*testing.T, *service) page
	}{
		"Secret Manager": {
			setup: func(f fakes, _ *signin.Config) { f.secrets.Fail(403, "PERMISSION_DENIED", long) },
			ask:   func(t *testing.T, s *service) page { return s.get(t, "/signin") },
		},
		"the metadata server": {
			setup: func(f fakes, _ *signin.Config) { f.metadata.Fail(503, long) },
			ask:   func(t *testing.T, s *service) page { return s.get(t, "/signin") },
		},
		"GitHub's token address": {
			setup: func(f fakes, _ *signin.Config) {
				f.github.FailPath("POST", "/login/oauth/access_token", 502, `{"message":"`+long+`"}`)
			},
			ask: func(t *testing.T, s *service) page { return s.signIn(t).callback },
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := start(t, c.setup)
			if p := c.ask(t, s); p.status == 0 {
				t.Fatalf("no answer")
			}
			if n := s.log.Len(); n >= 2<<20 {
				t.Errorf("the log holds %d bytes, want less than 2 MiB", n)
			}
		})
	}
}

// Scenario: At most five pages are read
func TestAtMostFivePagesAreRead(t *testing.T) {
	var list []githubapi.Installation
	for i := range 600 {
		list = append(list, githubapi.Installation{
			ID: int64(i + 1), AppSlug: fmt.Sprintf("app-%03d", i+1), RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
		})
	}
	s := start(t, func(f fakes, _ *signin.Config) { f.github.SetInstallations("tunnel49", list) })
	p := s.get(t, "/", s.signedIn(t))
	read := 0
	for _, r := range s.github.Requests() {
		if r.Path == "/orgs/tunnel49/installations" {
			read++
		}
	}
	if read != 5 {
		t.Errorf("GitHub's API got %d requests for the installations, want 5", read)
	}
	if !strings.Contains(html.UnescapeString(p.body), "couldn't be read completely") {
		t.Errorf("GET / = %d, the page doesn't say the list couldn't be read completely:\n%s", p.status, p.body)
	}
}

// lockedLog is a log that the service may write while the test reads it.
type lockedLog struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *lockedLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *lockedLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// Scenario: A browser that leaves stops the reading
func TestABrowserThatLeavesStopsTheReading(t *testing.T) {
	log := &lockedLog{}
	s := start(t, func(_ fakes, c *signin.Config) {
		c.CallTimeout = 5 * time.Second
		c.Log = log
	})
	cookie := s.signedIn(t)
	s.github.HangPath("GET", "/orgs/tunnel49/installations") // after start: released before the service closes
	req, err := http.NewRequest("GET", s.url+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookie)
	browser := &http.Client{Timeout: 200 * time.Millisecond}
	if resp, err := browser.Do(req); err == nil {
		resp.Body.Close()
		t.Fatalf("GET / answered %d while GitHub doesn't answer", resp.StatusCode)
	}
	deadline := time.Now().Add(2 * time.Second) // well before the 5 seconds for a call
	for !strings.Contains(log.String(), "canceled") && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	found := false
	for _, line := range strings.Split(log.String(), "\n") {
		found = found || strings.Contains(line, "installed Apps") && strings.Contains(line, "canceled")
	}
	if !found {
		t.Errorf("2 seconds after the browser left, the log doesn't say the installed Apps couldn't be read because the request was canceled:\n%s", log.String())
	}
}

// signOutWith sends POST /signout with cookie and the headers given, following no redirect.
func (s *service) signOutWith(t *testing.T, cookie *http.Cookie, headers map[string]string) page {
	t.Helper()
	req, err := http.NewRequest("POST", s.url+"/signout", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookie)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return page{resp.StatusCode, resp.Header, string(body)}
}

// checkSignOutRefused fails the test unless p is a 403, no revocation reached GitHub and cookie's
// session still works.
func (s *service) checkSignOutRefused(t *testing.T, what string, p page, cookie *http.Cookie) {
	t.Helper()
	if p.status != http.StatusForbidden {
		t.Errorf("%s = %d, want 403", what, p.status)
	}
	if r := s.revocations(); len(r) != 0 {
		t.Errorf("%s: a revocation reached GitHub: %+v", what, r)
	}
	if again := s.get(t, "/", cookie); !strings.Contains(again.body, "Signed in as owner") {
		t.Errorf("after %s, GET / = %d with\n%s\nwant it signed in", what, again.status, again.body)
	}
}

// Scenario: A sign-out from another site is refused
func TestASignOutFromAnotherSiteIsRefused(t *testing.T) {
	for _, site := range []string{"cross-site", "same-site"} {
		t.Run(site, func(t *testing.T) {
			s := start(t)
			cookie := s.signedIn(t)
			p := s.signOutWith(t, cookie, map[string]string{"Sec-Fetch-Site": site})
			s.checkSignOutRefused(t, "POST /signout with Sec-Fetch-Site: "+site, p, cookie)
		})
	}
}

// Scenario: A sign-out from another origin is refused
func TestASignOutFromAnotherOriginIsRefused(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	p := s.signOutWith(t, cookie, map[string]string{"Origin": "https://elsewhere.example"})
	s.checkSignOutRefused(t, "POST /signout with Origin: https://elsewhere.example", p, cookie)
}

// Scenario: A sign-out from the service's own page
func TestASignOutFromTheServicesOwnPage(t *testing.T) {
	s := start(t)
	cookie := s.signedIn(t)
	p := s.signOutWith(t, cookie, map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://tackler.example"})
	if p.status != http.StatusSeeOther || p.header.Get("Location") != "/" {
		t.Errorf("POST /signout from the service's own page = %d (Location %q), want it to lead to /", p.status, p.header.Get("Location"))
	}
	s.checkRevoked(t)
	if again := s.get(t, "/", cookie); !strings.Contains(again.body, signInOffer) {
		t.Errorf("GET / with the old session cookie = %d with\n%s\nwant the sign-in offer", again.status, again.body)
	}
}
