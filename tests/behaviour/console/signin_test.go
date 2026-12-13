package console_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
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
