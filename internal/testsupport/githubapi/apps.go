package githubapi

// GitHub Apps: the fake knows the Apps a test sets with SetApp, accepts an App's login (a JWT)
// only when it carries the App's client ID and the signature Cloud KMS would make with the
// App's key, and makes installation tokens only for permissions the App has. It serves
//
//	GET    /orgs/{org}/installation                 (with an App's login)
//	POST   /app/installations/{id}/access_tokens    (with an App's login)
//	DELETE /installation/token                      (with the token itself)
//
// and lists every token it made with Tokens (design.md of apply-credentials-for-stage-2,
// Decision 12).

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// App is a GitHub App installed on one organization.
type App struct {
	Role           string // readonly, repos, labels, planning
	Name           string // tunnel49-tackler-<role>
	ClientID       string // the login's iss
	Owner          string // the organization it is installed on
	InstallationID int64
	// Permissions are the App's, such as {"issues": "write", "metadata": "read"}.
	Permissions map[string]string
	// Signature is the signature (raw bytes) a login must carry: what the fake Cloud KMS
	// writes when it signs with the App's key.
	Signature string
}

// Token is one installation token the fake made.
type Token struct {
	Value       string // ghs_<role>_<n>
	App         string // the App's Name
	Role        string
	Permissions map[string]string
	// Signature is the signature (raw bytes) of the login it was asked for with.
	Signature string
	// Revoked counts the revocation requests made with the token, whatever they were answered.
	Revoked int
}

type refusal struct {
	app         string
	permissions map[string]string
	status      int
	body        string
}

var tokensPath = regexp.MustCompile(`^/app/installations/([0-9]+)/access_tokens$`)
var installationPath = regexp.MustCompile(`^/orgs/([^/]+)/installation$`)

// levels orders permission levels.
var levels = map[string]int{"read": 1, "write": 2, "admin": 3}

// SetApp knows app, replacing any earlier App with the same client ID.
func (s *Server) SetApp(app App) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.apps == nil {
		s.apps = map[string]App{}
	}
	s.apps[app.ClientID] = app
}

// RefuseToken makes every token request of the App named app that asks for exactly
// permissions get status and body.
func (s *Server) RefuseToken(app string, permissions map[string]string, status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals = append(s.refusals, refusal{app, copyMap(permissions), status, body})
}

// FailRevoke makes every revocation request get status (it is still counted in Token.Revoked).
func (s *Server) FailRevoke(status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revokeFail = status
}

// Tokens are the tokens made so far, in order.
func (s *Server) Tokens() []Token {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Token, len(s.tokens))
	for i, t := range s.tokens {
		out[i] = *t
		out[i].Permissions = copyMap(t.Permissions)
	}
	return out
}

// serveApps answers the App paths and reports whether path was one of them.
func (s *Server) serveApps(w http.ResponseWriter, r *http.Request, token string) bool {
	switch {
	case r.URL.Path == "/installation/token":
		if !allow(w, r, http.MethodDelete) {
			return true
		}
		s.revoke(w, token)
	case installationPath.MatchString(r.URL.Path):
		if !allow(w, r, http.MethodGet) {
			return true
		}
		app, ok := s.appOf(token)
		if !ok {
			unauthorized(w)
			return true
		}
		org := installationPath.FindStringSubmatch(r.URL.Path)[1]
		if !strings.EqualFold(org, app.Owner) {
			notFound(w)
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id":       app.InstallationID,
			"app_slug": app.Name,
			"account":  map[string]string{"login": app.Owner},
		})
	case tokensPath.MatchString(r.URL.Path):
		if !allow(w, r, http.MethodPost) {
			return true
		}
		id, _ := strconv.ParseInt(tokensPath.FindStringSubmatch(r.URL.Path)[1], 10, 64)
		s.mint(w, r, token, id)
	default:
		return false
	}
	return true
}

func (s *Server) mint(w http.ResponseWriter, r *http.Request, jwt string, id int64) {
	app, ok := s.appOf(jwt)
	if !ok {
		unauthorized(w)
		return
	}
	if id != app.InstallationID {
		notFound(w)
		return
	}
	var body struct {
		Permissions map[string]string `json:"permissions"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Problems parsing JSON"})
			return
		}
	}
	asked := body.Permissions
	s.mu.Lock()
	for _, rf := range s.refusals {
		if rf.app == app.Name && sameMap(rf.permissions, asked) {
			s.mu.Unlock()
			w.WriteHeader(rf.status)
			_, _ = w.Write([]byte(rf.body))
			return
		}
	}
	s.mu.Unlock()
	if len(asked) == 0 {
		asked = app.Permissions
	}
	for name, level := range asked {
		have, want := levels[app.Permissions[name]], levels[level]
		if want == 0 || have < want {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
				"message": fmt.Sprintf("The permissions requested are not granted to this installation (%s: %s).", name, level),
			})
			return
		}
	}
	s.mu.Lock()
	s.made++
	tok := &Token{
		Value:       fmt.Sprintf("ghs_%s_%d", app.Role, s.made),
		App:         app.Name,
		Role:        app.Role,
		Permissions: copyMap(asked),
		Signature:   app.Signature,
	}
	s.tokens = append(s.tokens, tok)
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, map[string]any{
		"token":       tok.Value,
		"expires_at":  time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
		"permissions": tok.Permissions,
	})
}

func (s *Server) revoke(w http.ResponseWriter, token string) {
	s.mu.Lock()
	var tok *Token
	for _, t := range s.tokens {
		if t.Value == token && token != "" {
			tok = t
		}
	}
	if tok == nil {
		s.mu.Unlock()
		unauthorized(w)
		return
	}
	tok.Revoked++
	fail, first := s.revokeFail, !s.revoked[token]
	if fail == 0 && first {
		if s.revoked == nil {
			s.revoked = map[string]bool{}
		}
		s.revoked[token] = true
	}
	s.mu.Unlock()
	switch {
	case fail != 0:
		w.WriteHeader(fail)
	case !first:
		unauthorized(w)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// appOf is the App whose login jwt is, if the fake accepts it.
func (s *Server) appOf(jwt string) (App, bool) {
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return App{}, false
	}
	var raw [3][]byte
	for i, p := range parts {
		b, err := base64.RawURLEncoding.DecodeString(p)
		if err != nil {
			return App{}, false
		}
		raw[i] = b
	}
	var header struct {
		Alg string `json:"alg"`
	}
	var claims struct {
		Iss string `json:"iss"`
		Iat *int64 `json:"iat"`
		Exp *int64 `json:"exp"`
	}
	if json.Unmarshal(raw[0], &header) != nil || header.Alg != "RS256" {
		return App{}, false
	}
	if json.Unmarshal(raw[1], &claims) != nil || claims.Iat == nil || claims.Exp == nil {
		return App{}, false
	}
	if d := *claims.Exp - *claims.Iat; d <= 0 || d > 600 {
		return App{}, false
	}
	s.mu.Lock()
	app, ok := s.apps[claims.Iss]
	s.mu.Unlock()
	if !ok || app.Signature == "" || string(raw[2]) != app.Signature {
		return App{}, false
	}
	return app, true
}

func allow(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}
	w.Header().Set("Allow", method)
	w.WriteHeader(http.StatusMethodNotAllowed)
	return false
}

func unauthorized(w http.ResponseWriter) {
	writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Bad credentials"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func copyMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func sameMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}
