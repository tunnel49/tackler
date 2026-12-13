package githubapi

// GitHub's web flow for a GitHub App's user access token, and the user it signs in. The fake
// serves
//
//	GET  /login/oauth/authorize       (a browser's: sent back to redirect_uri with the code and state)
//	POST /login/oauth/access_token    (the code's exchange, answered as GitHub does: 200 with JSON)
//	GET  /user                        (with a user token)
//	DELETE /applications/{client_id}/token  (a user token's revocation: 204)
//
// for the sign-in given to SetSignIn; without one they are unknown paths (404). Every request is
// recorded as any other.

import (
	"net/http"
	"net/url"
	"regexp"
)

var revocationPath = regexp.MustCompile(`^/applications/[^/]+/token$`)

// User is a GitHub user.
type User struct {
	ID    int64
	Login string
}

// SignIn is what the web flow gives: the code the authorize address sends the browser back
// with, the user token its exchange answers and the user that token belongs to. Refused makes
// the exchange answer bad_verification_code, as GitHub does for an incorrect or expired code.
type SignIn struct {
	Code    string
	Token   string
	User    User
	Refused bool
}

// SetSignIn makes the web flow sign in as si, replacing any earlier sign-in.
func (s *Server) SetSignIn(si SignIn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.signIn = si
}

// FailRevocation makes every later revocation of a user token get status and body.
func (s *Server) FailRevocation(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revocationFail = &failure{status, body}
}

// serveWebFlow answers the web flow's paths and GET /user, and reports whether path was one
// of them.
func (s *Server) serveWebFlow(w http.ResponseWriter, r *http.Request, token string) bool {
	s.mu.Lock()
	si := s.signIn
	s.mu.Unlock()
	if si == (SignIn{}) {
		return false
	}
	switch {
	case revocationPath.MatchString(r.URL.Path):
		if !allow(w, r, http.MethodDelete) {
			return true
		}
		s.mu.Lock()
		fail := s.revocationFail
		s.mu.Unlock()
		if fail != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(fail.status)
			_, _ = w.Write([]byte(fail.body))
			return true
		}
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	switch r.URL.Path {
	case "/login/oauth/authorize":
		if !allow(w, r, http.MethodGet) {
			return true
		}
		q := r.URL.Query()
		back := q.Get("redirect_uri") + "?" + url.Values{"code": {si.Code}, "state": {q.Get("state")}}.Encode()
		http.Redirect(w, r, back, http.StatusFound)
	case "/login/oauth/access_token":
		if !allow(w, r, http.MethodPost) {
			return true
		}
		if si.Refused || r.ParseForm() != nil || r.PostForm.Get("code") != si.Code {
			writeJSON(w, http.StatusOK, map[string]string{
				"error":             "bad_verification_code",
				"error_description": "The code passed is incorrect or expired.",
				"error_uri":         "https://docs.github.com/apps/managing-oauth-apps/troubleshooting-oauth-app-access-token-request-errors/#bad-verification-code",
			})
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"access_token": si.Token,
			"expires_in":   28800,
			"token_type":   "bearer",
			"scope":        "",
		})
	case "/user":
		if !allow(w, r, http.MethodGet) {
			return true
		}
		if token != si.Token {
			unauthorized(w)
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"login": si.User.Login, "id": si.User.ID})
	default:
		return false
	}
	return true
}
