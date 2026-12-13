package console

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// flowTTL is how long a sign-in (or an App creation) may take on GitHub.
const flowTTL = 10 * time.Minute

// flow is one sign-in or App creation under way: what GitHub must send back, kept on the server
// under a random ID that the browser's short-lived cookie holds.
type flow struct {
	state, verifier string
	expires         time.Time
}

// flows are the flows under way, by cookie value; each is taken once.
type flows struct {
	mu sync.Mutex
	m  map[string]flow
}

func (f *flows) put(id string, fl flow) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.m == nil {
		f.m = map[string]flow{}
	}
	f.m[id] = fl
}

// take removes and returns the flow of id, if it is still open at now.
func (f *flows) take(id string, now time.Time) (flow, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fl, ok := f.m[id]
	delete(f.m, id)
	for k, v := range f.m {
		if now.After(v.expires) {
			delete(f.m, k)
		}
	}
	return fl, ok && !now.After(fl.expires)
}

// random is 32 random bytes, base64url.
func random() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// challenge is PKCE's S256 challenge of verifier.
func challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// signinCookie names the browser's sign-in under way. Lax: GitHub sends the browser back with a
// cross-site top-level GET (design.md, Decision 2).
const signinCookie = "__Host-signin"

func (c *console) signin(w http.ResponseWriter, r *http.Request) {
	if c.s.clientID == "" {
		c.problem(w, http.StatusServiceUnavailable, "Sign-in isn't set up yet: the image holds no client ID of the sign-in App (config/github/apps/signin.client-id). Create the App at /setup, import its code, and commit its client ID.")
		return
	}
	if _, err := c.clientSecret(); err != nil {
		fmt.Fprintf(c.log, "sign-in isn't set up yet: %v\n", err)
		c.problem(w, http.StatusServiceUnavailable, "Sign-in isn't set up yet: the sign-in App's client secret can't be read. "+err.Error())
		return
	}
	id, fl := random(), flow{state: random(), verifier: random(), expires: c.now().Add(flowTTL)}
	c.signins.put(id, fl)
	http.SetCookie(w, &http.Cookie{Name: signinCookie, Value: id, Path: "/", MaxAge: int(flowTTL.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	q := url.Values{"client_id": {c.s.clientID}, "redirect_uri": {c.s.url + "/callback"}, "state": {fl.state},
		"code_challenge": {challenge(fl.verifier)}, "code_challenge_method": {"S256"}, "allow_signup": {"false"}}
	http.Redirect(w, r, c.s.github+"/login/oauth/authorize?"+q.Encode(), http.StatusSeeOther)
}
