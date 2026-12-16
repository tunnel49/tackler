// Package signin is the sign-in web service: the approver signs in with GitHub and sees the
// organization's installed Apps (openspec web-sign-in).
package signin

import (
	"context"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Config is what the service depends on.
type Config struct {
	// Env holds the settings, as os.Environ gives them.
	Env []string
	// Base URLs of GitHub's web flow, GitHub's API, the metadata server and Secret Manager.
	GitHubURL, GitHubAPIURL, MetadataURL, SecretManagerURL string
	// CloudKMSURL is the base URL of Cloud KMS's API.
	CloudKMSURL string
	// Log is where log lines go: the service's standard error.
	Log io.Writer
	// Random is the source of the state, the PKCE verifier and the cookie values; nil is
	// crypto/rand.
	Random io.Reader
	// Now is the clock; nil is time.Now.
	Now func() time.Time
	// CallTimeout is how long a call to GitHub, the metadata server or Secret Manager may take;
	// 0 is 10 seconds.
	CallTimeout time.Duration
	// StopWithin is how long Stop may take; 0 is 4 seconds, so that it fits in Cloud Run's
	// 10 seconds after the 5 the command gives requests under way.
	StopWithin time.Duration
}

// Service is the sign-in web service, an http.Handler.
type Service struct {
	cfg      Config
	client   *http.Client      // every outgoing call, given up after cfg.CallTimeout
	secret   string            // the sign-in secret's full name
	address  string            // the service's own address, SERVICE_URL
	approver string            // the approver's GitHub user ID, APPROVER_GITHUB_ID
	org      string            // the organization, GITHUB_ORG
	manifest string            // the sign-in App's manifest, SIGNIN_MANIFEST with its redirect_url, indented
	appName  string            // the sign-in App's name, from its manifest
	apps     []map[string]any  // the other Apps' manifests, APP_MANIFESTS
	keyring  string            // the key ring of the Apps' keys, KEYRING
	appKeys  map[string]string // each other App's name -> its key's tackler-role label, APP_KEYS
	importAt string            // the page of the workflow that imports an App's key, APP_IMPORT_URL

	mu        sync.Mutex
	sealer    cipher.AEAD            // seals the sign-in under way in its cookie, under a key made at start
	used      map[[32]byte]time.Time // SHA-256 of each state a callback used -> when that state expires
	sessions  map[[32]byte]*session  // SHA-256 of the session cookie's value -> its session
	unrevoked []*session             // ended sessions whose token couldn't be revoked yet
	stopping  bool                   // Stop was called: no new session
	failures  int                    // failures shown with a reference so far
}

// settings the service needs to start.
var required = []string{"APPROVER_GITHUB_ID", "GITHUB_ORG", "SERVICE_URL", "SIGNIN_SECRET", "SIGNIN_MANIFEST", "APP_MANIFESTS",
	"KEYRING", "APP_KEYS", "APP_IMPORT_URL"}

// New makes the service from cfg, or stops with an error, logged, when a setting is missing.
func New(cfg Config) (*Service, error) {
	get := lookup(cfg.Env)
	var missing []string
	for _, name := range required {
		if get(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		err := errors.New("missing settings: " + strings.Join(missing, ", "))
		fmt.Fprintln(cfg.Log, err)
		return nil, err
	}
	manifest, appName, err := readManifest(get("SIGNIN_MANIFEST"), get("SERVICE_URL"))
	if err != nil {
		fmt.Fprintln(cfg.Log, err)
		return nil, err
	}
	apps, err := readAppManifests(get("APP_MANIFESTS"), appName)
	if err != nil {
		fmt.Fprintln(cfg.Log, err)
		return nil, err
	}
	appKeys, err := readAppKeys(get("APP_KEYS"), apps)
	if err != nil {
		fmt.Fprintln(cfg.Log, err)
		return nil, err
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Random == nil {
		cfg.Random = rand.Reader
	}
	if cfg.CallTimeout == 0 {
		cfg.CallTimeout = 10 * time.Second
	}
	if cfg.StopWithin == 0 {
		cfg.StopWithin = 4 * time.Second
	}
	sealer, err := newSealer(cfg.Random)
	if err != nil {
		fmt.Fprintln(cfg.Log, "No key could be made for the pre-sign-in cookie:", err)
		return nil, err
	}
	return &Service{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.CallTimeout,
			// A redirect is answered as it is, and fails the call's status check: Go would send
			// a 307's or 308's body (a secret, the verifier, a token) again to the new address.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		secret:   get("SIGNIN_SECRET"),
		address:  get("SERVICE_URL"),
		approver: get("APPROVER_GITHUB_ID"),
		org:      get("GITHUB_ORG"),
		manifest: manifest,
		appName:  appName,
		apps:     apps,
		keyring:  get("KEYRING"),
		appKeys:  appKeys,
		importAt: get("APP_IMPORT_URL"),
		sealer:   sealer,
		used:     map[[32]byte]time.Time{},
		sessions: map[[32]byte]*session{},
	}, nil
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for name, value := range securityHeaders {
		w.Header().Set(name, value)
	}
	switch r.URL.Path {
	case "/":
		s.root(w, r)
	case "/signin":
		s.signIn(w, r)
	case "/callback":
		s.callback(w, r)
	case "/signout":
		s.signOut(w, r)
	case "/style.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Write(styleSheet)
	case "/setup":
		// The Create form posts to GitHub: only that origin joins form-action, here only.
		w.Header().Set("Content-Security-Policy", strings.Replace(securityHeaders["Content-Security-Policy"],
			"form-action 'self'", "form-action "+s.cfg.GitHubURL, 1))
		s.setup(w, r)
	default:
		http.NotFound(w, r)
	}
}

// root is GET /: the signed-in page, or the sign-in offer without a session.
func (s *Service) root(w http.ResponseWriter, r *http.Request) {
	if se := s.session(r); se != nil {
		s.home(w, r, se)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, signInPage)
}

// signIn starts a sign-in: GET /signin.
func (s *Service) signIn(w http.ResponseWriter, r *http.Request) {
	a, err := s.readApp(context.Background())
	switch {
	case errors.Is(err, errNotSetUp):
		s.unavailableWith(w, http.StatusServiceUnavailable, problem{
			Message: "The sign-in App isn't set up: its secret has no version yet. Create the App, then run the workflow \"Setup · Import an App key\" to import it.",
			Setup:   s.appName,
		}, err.Error())
	case errors.Is(err, errUnreadable):
		s.unavailable(w, http.StatusInternalServerError,
			"The sign-in secret can't be read: its latest version isn't JSON with a client_id and a client_secret.", err.Error())
	case err != nil:
		s.unavailable(w, http.StatusBadGateway, notAvailable, "The sign-in App's secret couldn't be read: "+err.Error())
	default:
		s.redirectToGitHub(w, r, a)
	}
}

// redirectToGitHub sends the browser to GitHub's authorize address for a with a new state and
// PKCE challenge, bound to the browser by a new pre-sign-in cookie.
func (s *Service) redirectToGitHub(w http.ResponseWriter, r *http.Request, a app) {
	var state, verifier string
	for _, v := range []*string{&state, &verifier} {
		id, err := s.randomID()
		if err != nil {
			s.unavailable(w, http.StatusInternalServerError, notAvailable, "No random value could be made: "+err.Error())
			return
		}
		*v = id
	}
	sealed, err := s.seal(preSignInCookie, signInStart{state, verifier, s.cfg.Now()})
	if err != nil {
		s.unavailable(w, http.StatusInternalServerError, notAvailable, "No random value could be made: "+err.Error())
		return
	}
	challenge := sha256.Sum256([]byte(verifier))
	http.SetCookie(w, &http.Cookie{
		Name: preSignInCookie, Value: sealed, Path: "/", MaxAge: 600,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
	q := url.Values{
		"client_id":             {a.ClientID},
		"redirect_uri":          {s.address + "/callback"},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
	}
	http.Redirect(w, r, s.cfg.GitHubURL+"/login/oauth/authorize?"+q.Encode(), http.StatusFound)
}

// randomID is 32 bytes from the random source, base64url.
func (s *Service) randomID() (string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(s.cfg.Random, b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// securityHeaders go on every answer.
var securityHeaders = map[string]string{
	"Content-Security-Policy":    "default-src 'none'; style-src 'self'; img-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'",
	"Cross-Origin-Opener-Policy": "same-origin",
	"Referrer-Policy":            "no-referrer",
	"X-Content-Type-Options":     "nosniff",
	"Cache-Control":              "no-store",
}

// problem is a page that says what went wrong, with a reference to the log line that says why,
// and with Setup (an App's name) a link to that App's setup page.
type problem struct {
	Message, Reference, Setup string
}

var problemPage = template.Must(template.New("problem").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler</title></head>
<body>
<header><h1>Tackler</h1></header>
<p>{{.Message}}</p>
{{if .Setup}}<p><a href="/setup?app={{.Setup}}">Create the sign-in App</a></p>
{{end}}{{if .Reference}}<p>Reference: {{.Reference}}</p>
{{end}}</body>
</html>
`))

// notAvailable is what a visitor without a session is told when an upstream call failed.
const notAvailable = "Sign-in isn't available right now. Give the reference below to whoever runs the service: the service's log says why."

// unavailable answers a visitor without a session with message and a new reference, and logs
// upstream, the reason, with that reference: the reason stays out of the page.
func (s *Service) unavailable(w http.ResponseWriter, status int, message, upstream string) {
	s.unavailableWith(w, status, problem{Message: message}, upstream)
}

// unavailableWith is unavailable with the page p, given its reference.
func (s *Service) unavailableWith(w http.ResponseWriter, status int, p problem, upstream string) {
	p.Reference = s.reference()
	fmt.Fprintf(s.cfg.Log, "sign-in: failed (reference %s): %q\n", p.Reference, upstream)
	writeProblem(w, status, p)
}

// reference names one failure in the log: the time to the second and a count, no random value.
func (s *Service) reference() string {
	s.mu.Lock()
	s.failures++
	n := s.failures
	s.mu.Unlock()
	return fmt.Sprintf("%s #%d", s.cfg.Now().UTC().Format(time.RFC3339), n)
}

// writeProblem answers status with p's page.
func writeProblem(w http.ResponseWriter, status int, p problem) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	problemPage.Execute(w, p)
}

const signInPage = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler</title></head>
<body>
<header><h1>Tackler</h1></header>
<p>Sign in as the approver to see each of Tackler's Apps and its next step.</p>
<p class="cta"><a href="/signin">Sign in with GitHub</a></p>
</body>
</html>
`

// lookup returns the value of a variable in env, the last one winning as in exec.
func lookup(env []string) func(string) string {
	m := map[string]string{}
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[k] = v
		}
	}
	return func(name string) string { return m[name] }
}

// maxAnswer is as much of an upstream answer as the service reads.
const maxAnswer = 1 << 20

// limited is resp's body, cut at maxAnswer.
func limited(resp *http.Response) io.Reader { return io.LimitReader(resp.Body, maxAnswer) }

// styleSheet is the service's one stylesheet, /style.css (change pages-look).
//
//go:embed style.css
var styleSheet []byte
