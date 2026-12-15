package signin

// The callback: GitHub's return after the user signed in (design.md Decisions 5 and 8).

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// signInStart is a sign-in GitHub hasn't sent back yet.
type signInStart struct {
	state, verifier string
	at              time.Time
}

// stateLife is how long a sign-in's state may be used.
const stateLife = 10 * time.Minute

// preSignInCookie binds a browser to its sign-in's state.
const preSignInCookie = "__Host-signin"

// sessionCookie holds a session's ID.
const sessionCookie = "__Host-session"

// callback is GitHub's return: GET /callback.
func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(preSignInCookie)
	if err != nil {
		fmt.Fprintln(s.cfg.Log, "sign-in: a state was refused: no pre-sign-in cookie")
		s.refuseState(w)
		return
	}
	start, err := s.open(preSignInCookie, c.Value)
	sameState := err == nil && subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("state")), []byte(start.state)) == 1
	if !sameState || s.cfg.Now().Sub(start.at) > stateLife || !s.use(start) {
		fmt.Fprintln(s.cfg.Log, "sign-in: a state was refused")
		s.refuseState(w)
		return
	}
	a, err := s.readApp(context.Background())
	if err != nil {
		s.failSignIn(w, "The sign-in App's secret couldn't be read: "+err.Error())
		return
	}
	token, err := s.exchange(a, r.URL.Query().Get("code"), start.verifier)
	if err != nil {
		s.failSignIn(w, "GitHub didn't sign the user in: "+err.Error())
		return
	}
	u, err := s.user(token)
	if err != nil {
		s.revoke(context.Background(), a, token)
		s.failSignIn(w, "GitHub didn't say who signed in: "+err.Error())
		return
	}
	if strconv.FormatInt(u.ID, 10) != s.approver {
		fmt.Fprintf(s.cfg.Log, "sign-in: user %d refused: not the approver\n", u.ID)
		s.revoke(context.Background(), a, token)
		writeProblem(w, http.StatusForbidden, problem{Message: "Only the approver may sign in."})
		return
	}
	id, err := s.randomID()
	if err != nil {
		s.revoke(context.Background(), a, token)
		s.unavailable(w, http.StatusInternalServerError, notAvailable, "No random value could be made: "+err.Error())
		return
	}
	now := s.cfg.Now()
	s.mu.Lock()
	stopping := s.stopping
	if !stopping {
		s.sessions[sha256.Sum256([]byte(id))] = &session{token: token, login: u.Login, clientID: a.ClientID, created: now, lastUsed: now}
	}
	s.mu.Unlock()
	if stopping {
		fmt.Fprintf(s.cfg.Log, "sign-in: user %d refused: the service is stopping\n", u.ID)
		s.revoke(context.Background(), a, token)
		writeProblem(w, http.StatusServiceUnavailable, problem{Message: "The service is stopping: sign in again in a moment."})
		return
	}
	fmt.Fprintf(s.cfg.Log, "sign-in: user %d signed in\n", u.ID)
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

// use marks start's state used, once, until it expires, and reports whether it wasn't used yet.
func (s *Service) use(start signInStart) bool {
	key := sha256.Sum256([]byte(start.state))
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, used := s.used[key]; used {
		return false
	}
	s.used[key] = start.at.Add(stateLife)
	return true
}

// failSignIn answers a callback that failed upstream, logging it in one line with the reason.
func (s *Service) failSignIn(w http.ResponseWriter, reason string) {
	s.unavailable(w, http.StatusBadGateway, notAvailable, reason)
}

// refuseState answers a callback without its valid state, offering to sign in again.
func (s *Service) refuseState(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	io.WriteString(w, refusedStatePage)
}

const signedInPage = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler</title>
<meta http-equiv="refresh" content="0; url=/"></head>
<body>
<header><h1>Tackler</h1></header>
<p>Signed in. <a href="/">Continue</a></p>
</body>
</html>
`

const refusedStatePage = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler</title></head>
<body>
<header><h1>Tackler</h1></header>
<p>This sign-in can't be finished: it didn't come back from GitHub with its own state.</p>
<p><a href="/signin">Sign in with GitHub</a></p>
</body>
</html>
`
