package githubapi

// GitHub's user-token web flow for a GitHub App, and what the console reads with the user's
// token. The fake knows the OAuth Apps a test sets with SetOAuthApp (client ID and secret) and
// the users given to SetUser; Authorize stands in for the user consenting on github.com and
// returns the code GitHub would send back. It serves
//
//	POST   /login/oauth/access_token            (form: client_id, client_secret, code, redirect_uri, code_verifier)
//	GET    /user                                (with a user token)
//	GET    /orgs/{org}/installations            (with a user token)
//	DELETE /applications/{client_id}/token      (basic auth client_id:client_secret; JSON access_token)
//
// As GitHub does, a refused exchange is answered 200 with an error object.

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// User is a GitHub user.
type User struct {
	Login string
	ID    int64
}

// Installation is one App installed on an organization, as GET /orgs/{org}/installations lists it.
type Installation struct {
	ID                  int64  `json:"id"`
	AppSlug             string `json:"app_slug"`
	RepositorySelection string `json:"repository_selection"`
	CreatedAt           string `json:"created_at"`
}

// UserToken is one user token the fake made.
type UserToken struct {
	Value, Refresh string
	User           User
	ClientID       string
	Revoked        bool
}

type grant struct {
	clientID, redirect, challenge, method string
	user                                  User
}

type oauthState struct {
	secrets       map[string]string // client ID -> client secret
	grants        map[string]grant  // code -> grant
	tokens        []*UserToken
	installations map[string][]Installation // lower-case org -> installations
	failInstall   int
	failInstBody  string
	failUser      int
	failUserBody  string
}

func (s *Server) oauth() *oauthState {
	if s.oa == nil {
		s.oa = &oauthState{secrets: map[string]string{}, grants: map[string]grant{}, installations: map[string][]Installation{}}
	}
	return s.oa
}

// SetOAuthApp makes clientID an App whose client secret is secret.
func (s *Server) SetOAuthApp(clientID, secret string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.oauth().secrets[clientID] = secret
}

// SetInstallations makes org's installed Apps list.
func (s *Server) SetInstallations(org string, list []Installation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.oauth().installations[strings.ToLower(org)] = list
}

// FailInstallations makes the installations list answer status and body.
func (s *Server) FailInstallations(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.oauth().failInstall, s.oauth().failInstBody = status, body
}

// FailUser makes GET /user answer status and body.
func (s *Server) FailUser(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.oauth().failUser, s.oauth().failUserBody = status, body
}

// Authorize stands in for user consenting on GitHub's authorize page, whose address query is
// authorize: it checks the query as GitHub does and returns the code GitHub sends back, or why
// GitHub would refuse.
func (s *Server) Authorize(authorize url.Values, user User) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.oauth()
	id := authorize.Get("client_id")
	if _, ok := o.secrets[id]; !ok {
		return "", fmt.Errorf("no App with client ID %q", id)
	}
	if authorize.Get("redirect_uri") == "" || authorize.Get("state") == "" {
		return "", fmt.Errorf("redirect_uri and state are needed: %v", authorize)
	}
	code := fmt.Sprintf("code%d", len(o.grants)+len(o.tokens)+1)
	o.grants[code] = grant{clientID: id, redirect: authorize.Get("redirect_uri"),
		challenge: authorize.Get("code_challenge"), method: authorize.Get("code_challenge_method"), user: user}
	return code, nil
}

// UserTokens are the user tokens made so far.
func (s *Server) UserTokens() []UserToken {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []UserToken
	for _, t := range s.oauth().tokens {
		out = append(out, *t)
	}
	return out
}

var (
	installationsPath = regexp.MustCompile(`^/orgs/([^/]+)/installations$`)
	appTokenPath      = regexp.MustCompile(`^/applications/([^/]+)/token$`)
)

func (s *Server) serveOAuth(w http.ResponseWriter, r *http.Request, token string, sent []byte) bool {
	switch {
	case r.URL.Path == "/login/oauth/access_token":
		if allow(w, r, http.MethodPost) {
			s.exchange(w, string(sent))
		}
	case r.URL.Path == "/user":
		if allow(w, r, http.MethodGet) {
			s.user(w, token)
		}
	case installationsPath.MatchString(r.URL.Path):
		if allow(w, r, http.MethodGet) {
			s.installationsOf(w, token, installationsPath.FindStringSubmatch(r.URL.Path)[1])
		}
	case appTokenPath.MatchString(r.URL.Path):
		if allow(w, r, http.MethodDelete) {
			s.revokeUserToken(w, r, appTokenPath.FindStringSubmatch(r.URL.Path)[1], sent)
		}
	default:
		return false
	}
	return true
}

func (s *Server) exchange(w http.ResponseWriter, body string) {
	form, _ := url.ParseQuery(body)
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.oauth()
	refuse := func(code, desc string) {
		writeJSON(w, http.StatusOK, map[string]string{"error": code, "error_description": desc,
			"error_uri": "https://docs.github.com/apps/managing-oauth-apps/troubleshooting-oauth-app-access-token-request-errors/#" + code})
	}
	id := form.Get("client_id")
	if secret, ok := o.secrets[id]; !ok || secret != form.Get("client_secret") {
		refuse("incorrect_client_credentials", "The client_id and/or client_secret passed are incorrect.")
		return
	}
	g, ok := o.grants[form.Get("code")]
	if !ok || g.clientID != id {
		refuse("bad_verification_code", "The code passed is incorrect or expired.")
		return
	}
	delete(o.grants, form.Get("code"))
	if g.redirect != form.Get("redirect_uri") {
		refuse("redirect_uri_mismatch", "The redirect_uri MUST match the registered callback URL for this application.")
		return
	}
	if g.challenge != "" {
		sum := sha256.Sum256([]byte(form.Get("code_verifier")))
		if g.method != "S256" || base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
			refuse("invalid_grant", "The code_verifier does not match the code_challenge.")
			return
		}
	}
	n := len(o.tokens) + 1
	t := &UserToken{Value: fmt.Sprintf("ghu_user%d", n), Refresh: fmt.Sprintf("ghr_refresh%d", n), User: g.user, ClientID: id}
	o.tokens = append(o.tokens, t)
	writeJSON(w, http.StatusOK, map[string]any{"access_token": t.Value, "token_type": "bearer", "scope": "",
		"expires_in": 28800, "refresh_token": t.Refresh, "refresh_token_expires_in": 15724800})
}

// userOf is the live token value, or nil.
func (o *oauthState) userOf(token string) *UserToken {
	for _, t := range o.tokens {
		if t.Value == token && token != "" && !t.Revoked {
			return t
		}
	}
	return nil
}

func (s *Server) user(w http.ResponseWriter, token string) {
	s.mu.Lock()
	o := s.oauth()
	t := o.userOf(token)
	fail, body := o.failUser, o.failUserBody
	s.mu.Unlock()
	if fail != 0 {
		w.WriteHeader(fail)
		_, _ = w.Write([]byte(body))
		return
	}
	if t == nil {
		unauthorized(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"login": t.User.Login, "id": t.User.ID})
}

func (s *Server) installationsOf(w http.ResponseWriter, token, org string) {
	s.mu.Lock()
	o := s.oauth()
	t := o.userOf(token)
	list := o.installations[strings.ToLower(org)]
	fail, body := o.failInstall, o.failInstBody
	s.mu.Unlock()
	if fail != 0 {
		w.WriteHeader(fail)
		_, _ = w.Write([]byte(body))
		return
	}
	if t == nil {
		unauthorized(w)
		return
	}
	if list == nil {
		list = []Installation{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"total_count": len(list), "installations": list})
}

func (s *Server) revokeUserToken(w http.ResponseWriter, r *http.Request, clientID string, sent []byte) {
	user, pass, ok := r.BasicAuth()
	var body struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(sent, &body)
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.oauth()
	if !ok || user != clientID || o.secrets[clientID] == "" || o.secrets[clientID] != pass {
		unauthorized(w)
		return
	}
	t := o.userOf(body.AccessToken)
	if t == nil || t.ClientID != clientID {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Not Found"}`))
		return
	}
	t.Revoked = true
	w.WriteHeader(http.StatusNoContent)
}
