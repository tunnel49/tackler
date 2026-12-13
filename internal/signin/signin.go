// Package signin is the sign-in web service: the approver signs in with GitHub and sees the
// organization's installed Apps (openspec web-sign-in).
package signin

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strconv"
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
	// Log is where log lines go: the service's standard error.
	Log io.Writer
	// Random is the source of the state, the PKCE verifier and the cookie values; nil is
	// crypto/rand.
	Random io.Reader
	// Now is the clock; nil is time.Now.
	Now func() time.Time
}

// Service is the sign-in web service, an http.Handler.
type Service struct {
	cfg      Config
	secret   string // the sign-in secret's full name
	address  string // the service's own address, SERVICE_URL
	approver string // the approver's GitHub user ID, APPROVER_GITHUB_ID

	mu      sync.Mutex
	pending map[string]signInStart // pre-sign-in cookie value -> its sign-in
}

// signInStart is a sign-in GitHub hasn't sent back yet.
type signInStart struct {
	state, verifier string
	at              time.Time
}

// stateLife is how long a sign-in's state may be used.
const stateLife = 10 * time.Minute

// settings the service needs to start.
var required = []string{"APPROVER_GITHUB_ID", "GITHUB_ORG", "SERVICE_URL", "SIGNIN_SECRET"}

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
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Random == nil {
		cfg.Random = rand.Reader
	}
	return &Service{cfg: cfg, secret: get("SIGNIN_SECRET"), address: get("SERVICE_URL"), approver: get("APPROVER_GITHUB_ID"), pending: map[string]signInStart{}}, nil
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for name, value := range securityHeaders {
		w.Header().Set(name, value)
	}
	switch r.URL.Path {
	case "/signin":
		s.signIn(w, r)
		return
	case "/callback":
		s.callback(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, signInPage)
}

// signIn starts a sign-in: GET /signin.
func (s *Service) signIn(w http.ResponseWriter, r *http.Request) {
	a, err := s.readApp()
	switch {
	case errors.Is(err, errNotSetUp):
		s.showProblem(w, http.StatusServiceUnavailable, problem{
			"The sign-in App isn't set up: its secret has no version yet. Run the workflow \"Setup · Import an App key\" to import it.",
			err.Error(),
		})
	case errors.Is(err, errUnreadable):
		s.showProblem(w, http.StatusInternalServerError, problem{
			"The sign-in secret can't be read: its latest version isn't JSON with a client_id and a client_secret.", "",
		})
	case err != nil:
		s.showProblem(w, http.StatusBadGateway, problem{"The sign-in App's secret couldn't be read.", err.Error()})
	default:
		s.redirectToGitHub(w, r, a)
	}
}

// redirectToGitHub sends the browser to GitHub's authorize address for a with a new state and
// PKCE challenge, bound to the browser by a new pre-sign-in cookie.
func (s *Service) redirectToGitHub(w http.ResponseWriter, r *http.Request, a app) {
	var state, verifier, pending string
	for _, v := range []*string{&state, &verifier, &pending} {
		id, err := s.randomID()
		if err != nil {
			s.showProblem(w, http.StatusInternalServerError, problem{"No random value could be made.", err.Error()})
			return
		}
		*v = id
	}
	s.mu.Lock()
	s.pending[pending] = signInStart{state, verifier, s.cfg.Now()}
	s.mu.Unlock()
	challenge := sha256.Sum256([]byte(verifier))
	http.SetCookie(w, &http.Cookie{
		Name: preSignInCookie, Value: pending, Path: "/", MaxAge: 600,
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

// preSignInCookie binds a browser to its sign-in's state.
const preSignInCookie = "__Host-signin"

// sessionCookie holds a session's ID.
const sessionCookie = "__Host-session"

// callback is GitHub's return: GET /callback.
func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(preSignInCookie)
	if err != nil {
		s.refuseState(w)
		return
	}
	s.mu.Lock()
	start, known := s.pending[c.Value]
	delete(s.pending, c.Value) // used once, whatever happens next
	s.mu.Unlock()
	if !known || r.URL.Query().Get("state") != start.state || s.cfg.Now().Sub(start.at) > stateLife {
		s.refuseState(w)
		return
	}
	a, err := s.readApp()
	if err != nil {
		s.showProblem(w, http.StatusBadGateway, problem{"The sign-in App's secret couldn't be read.", err.Error()})
		return
	}
	token, err := s.exchange(a, r.URL.Query().Get("code"), start.verifier)
	if err != nil {
		s.showProblem(w, http.StatusBadGateway, problem{"GitHub didn't sign you in.", err.Error()})
		return
	}
	u, err := s.user(token)
	if err != nil {
		s.showProblem(w, http.StatusBadGateway, problem{"GitHub didn't say who signed in.", err.Error()})
		return
	}
	if strconv.FormatInt(u.ID, 10) != s.approver {
		s.revoke(a, token)
		s.showProblem(w, http.StatusForbidden, problem{"Only the approver may sign in.", ""})
		return
	}
	id, err := s.randomID()
	if err != nil {
		s.showProblem(w, http.StatusInternalServerError, problem{"No random value could be made.", err.Error()})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: preSignInCookie, Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: id, Path: "/",
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, signedInPage)
}

// refuseState answers a callback without its valid state, offering to sign in again.
func (s *Service) refuseState(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	io.WriteString(w, refusedStatePage)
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

// problem is a page that says what went wrong, with the upstream's own words.
type problem struct{ Message, Upstream string }

var problemPage = template.Must(template.New("problem").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Tackler</title></head>
<body>
<p>{{.Message}}</p>
<p>{{.Upstream}}</p>
</body>
</html>
`))

// showProblem answers with a page that shows p, and logs p's upstream reason.
func (s *Service) showProblem(w http.ResponseWriter, status int, p problem) {
	if p.Upstream != "" {
		fmt.Fprintln(s.cfg.Log, p.Upstream)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	problemPage.Execute(w, p)
}

const signInPage = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Tackler</title></head>
<body>
<p><a href="/signin">Sign in with GitHub</a></p>
</body>
</html>
`

const signedInPage = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Tackler</title>
<meta http-equiv="refresh" content="0; url=/"></head>
<body>
<p>Signed in. <a href="/">Continue</a></p>
</body>
</html>
`

const refusedStatePage = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Tackler</title></head>
<body>
<p>This sign-in can't be finished: it didn't come back from GitHub with its own state.</p>
<p><a href="/signin">Sign in with GitHub</a></p>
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
