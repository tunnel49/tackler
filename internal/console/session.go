package console

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// A session ends this long after sign-in, or after this long without a request.
const (
	sessionMax  = 8 * time.Hour
	sessionIdle = time.Hour
)

// sessionCookie names the browser's session. Strict: no other site's request carries it.
const sessionCookie = "__Host-session"

// session is one signed-in browser. The token lives here only, in the server's memory.
type session struct {
	user          user
	token         string
	created, seen time.Time
}

type sessions struct {
	mu sync.Mutex
	m  map[string]*session
}

func (c *console) callback(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(signinCookie)
	if err != nil {
		c.problem(w, http.StatusBadRequest, "This sign-in wasn't started in this browser, or took too long. Sign in again.")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: signinCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	fl, ok := c.signins.take(cookie.Value, c.now())
	if !ok || r.URL.Query().Get("state") == "" || r.URL.Query().Get("state") != fl.state {
		c.problem(w, http.StatusBadRequest, "This sign-in wasn't started in this browser, or took too long. Sign in again.")
		return
	}
	secret, err := c.clientSecret()
	if err != nil {
		c.failed(w, http.StatusServiceUnavailable, "sign-in failed", err)
		return
	}
	token, err := c.exchange(r.URL.Query().Get("code"), fl.verifier, secret)
	if err != nil {
		c.failed(w, http.StatusBadGateway, "sign-in failed", err)
		return
	}
	u, err := c.user(token)
	if err != nil {
		c.failed(w, http.StatusBadGateway, "sign-in failed", err)
		return
	}
	if strconv.FormatInt(u.ID, 10) != c.s.approver {
		msg := fmt.Sprintf("sign-in: GitHub user %d (%s) refused: not the approver", u.ID, u.Login)
		if err := c.revoke(token); err != nil {
			msg += "; the token could not be revoked: " + err.Error()
		}
		fmt.Fprintln(c.log, msg)
		c.problem(w, http.StatusForbidden, "Only Tackler's approver may sign in here. Your sign-in was refused, and its token revoked.")
		return
	}
	id := random()
	now := c.now()
	c.sessions.mu.Lock()
	if c.sessions.m == nil {
		c.sessions.m = map[string]*session{}
	}
	c.sessions.m[id] = &session{user: u, token: token, created: now, seen: now}
	c.sessions.mu.Unlock()
	fmt.Fprintf(c.log, "sign-in: GitHub user %d (%s) signed in\n", u.ID, u.Login)
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: id, Path: "/", MaxAge: int(sessionMax.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	render(w, http.StatusOK, "continue", nil)
}

// current is the browser's live session, or nil. Every session past its time ends here, its
// token revoked.
func (c *console) current(r *http.Request) *session {
	now := c.now()
	var ended []*session
	c.sessions.mu.Lock()
	for id, s := range c.sessions.m {
		if now.Sub(s.created) > sessionMax || now.Sub(s.seen) > sessionIdle {
			ended = append(ended, s)
			delete(c.sessions.m, id)
		}
	}
	var live *session
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if live = c.sessions.m[cookie.Value]; live != nil {
			live.seen = now
		}
	}
	c.sessions.mu.Unlock()
	for _, s := range ended {
		c.end(s, "its time is up")
	}
	return live
}

// end revokes an ended session's token, and logs it.
func (c *console) end(s *session, why string) {
	msg := fmt.Sprintf("session of GitHub user %d (%s) ended: %s; token revoked", s.user.ID, s.user.Login, why)
	if err := c.revoke(s.token); err != nil {
		msg = fmt.Sprintf("session of GitHub user %d (%s) ended: %s; the token could not be revoked: %v", s.user.ID, s.user.Login, why, err)
	}
	fmt.Fprintln(c.log, msg)
}

// problem shows a page that says what went wrong and what to do.
func (c *console) problem(w http.ResponseWriter, status int, msg string) {
	render(w, status, "problem", msg)
}

// failed shows and logs an upstream error, in its own words.
func (c *console) failed(w http.ResponseWriter, status int, what string, err error) {
	fmt.Fprintf(c.log, "%s: %v\n", what, err)
	c.problem(w, status, err.Error())
}

// signout ends the browser's session and revokes its token. Only the console's own page may post
// it: the Origin must be the console's.
func (c *console) signout(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != c.s.url {
		c.problem(w, http.StatusForbidden, "Sign out from the console's own page.")
		return
	}
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		c.sessions.mu.Lock()
		s := c.sessions.m[cookie.Value]
		delete(c.sessions.m, cookie.Value)
		c.sessions.mu.Unlock()
		if s != nil {
			c.end(s, "signed out")
		}
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
