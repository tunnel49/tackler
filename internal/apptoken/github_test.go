package apptoken_test

// Unit tests of the installation, token and revocation requests (design.md of
// apply-credentials-for-stage-2, Decisions 6 and 8).

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/apptoken"
)

const jwt = "aGVhZGVy.Y2xhaW1z.c2ln"

// seen is one request the test server got.
type seen struct {
	method, path, auth, accept, version, body string
}

type server struct {
	*httptest.Server
	mu   sync.Mutex
	reqs []seen
}

func newServer(t *testing.T, handle func(w http.ResponseWriter, r *http.Request)) *server {
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.reqs = append(s.reqs, seen{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Accept"),
			r.Header.Get("X-GitHub-Api-Version"), string(body)})
		s.mu.Unlock()
		handle(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *server) requests() []seen {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]seen{}, s.reqs...)
}

func github(s *server, masked *[]string) apptoken.GitHub {
	return apptoken.GitHub{API: s.URL + "/", Owner: "tunnel49", Mask: func(v string) { *masked = append(*masked, v) }}
}

func answer(status int, body string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func wantHeaders(t *testing.T, r seen, bearer string) {
	t.Helper()
	if r.auth != "Bearer "+bearer || r.accept != "application/vnd.github+json" || r.version != "2022-11-28" {
		t.Errorf("headers of %s %s: %+v", r.method, r.path, r)
	}
}

func TestTheInstallationIsAskedForWithTheLogin(t *testing.T) {
	s := newServer(t, answer(200, `{"id":1003,"app_slug":"t49-tackler-labels"}`))
	var masked []string
	id, err := github(s, &masked).Installation(labels, jwt)
	if err != nil || id != 1003 {
		t.Fatalf("%d, %v", id, err)
	}
	r := s.requests()
	if len(r) != 1 || r[0].method != "GET" || r[0].path != "/orgs/tunnel49/installation" || r[0].body != "" {
		t.Fatalf("%+v", r)
	}
	wantHeaders(t, r[0], jwt)
}

func TestATokenIsAskedForWithExactlyThePermissions(t *testing.T) {
	s := newServer(t, answer(201, `{"token":"ghs_new","expires_at":"2026-12-12T01:00:00Z","permissions":{"issues":"write","metadata":"read"}}`))
	var masked []string
	perms := map[string]string{"issues": "write", "metadata": "read"}
	tok, err := github(s, &masked).Token(labels, jwt, 1003, perms)
	if err != nil || tok != "ghs_new" {
		t.Fatalf("%q, %v", tok, err)
	}
	r := s.requests()
	if len(r) != 1 || r[0].method != "POST" || r[0].path != "/app/installations/1003/access_tokens" {
		t.Fatalf("%+v", r)
	}
	wantHeaders(t, r[0], jwt)
	var body map[string]map[string]string
	if err := json.Unmarshal([]byte(r[0].body), &body); err != nil || len(body) != 1 || len(body["permissions"]) != 2 ||
		body["permissions"]["issues"] != "write" || body["permissions"]["metadata"] != "read" {
		t.Errorf("body %s", r[0].body)
	}
	if len(masked) != 1 || masked[0] != "ghs_new" {
		t.Errorf("masked %q", masked)
	}
}

func TestATokenWithOtherPermissionsIsRefusedAndRevoked(t *testing.T) {
	for name, revoke := range map[string]int{"revoked": 204, "not revoked": 500} {
		t.Run(name, func(t *testing.T) {
			s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "DELETE" {
					w.WriteHeader(revoke)
					return
				}
				answer(201, `{"token":"ghs_wide","permissions":{"issues":"write","metadata":"read","contents":"write"}}`)(w, r)
			})
			var masked []string
			tok, err := github(s, &masked).Token(labels, jwt, 1003, map[string]string{"issues": "write", "metadata": "read"})
			var pe *apptoken.PermissionsError
			if tok != "" || !errors.As(err, &pe) || err.Error() != "GitHub gave other permissions than asked" {
				t.Fatalf("%q, %v", tok, err)
			}
			if (pe.Revoke != nil) != (revoke != 204) {
				t.Errorf("revocation error %v", pe.Revoke)
			}
			r := s.requests()
			if len(r) != 2 || r[1].method != "DELETE" || r[1].path != "/installation/token" {
				t.Fatalf("%+v", r)
			}
			wantHeaders(t, r[1], "ghs_wide")
			if len(masked) != 1 || masked[0] != "ghs_wide" {
				t.Errorf("masked %q", masked)
			}
		})
	}
}

func TestRefusalsCarryGitHubsOwnMessage(t *testing.T) {
	body := `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest"}`
	s := newServer(t, answer(422, body))
	var masked []string
	g := github(s, &masked)
	why := "422: Resource not accessible by integration (https://docs.github.com/rest)"
	_, err := g.Installation(labels, jwt)
	if want := "GitHub answered " + why + " for the installation of t49-tackler-labels"; err == nil || err.Error() != want {
		t.Errorf("installation: %v, want %s", err, want)
	}
	_, err = g.Token(labels, jwt, 1003, map[string]string{"issues": "write"})
	if want := "GitHub answered " + why + " for a token of t49-tackler-labels"; err == nil || err.Error() != want {
		t.Errorf("token: %v, want %s", err, want)
	}
	err = g.Revoke("ghs_secret")
	if want := "GitHub answered " + why; err == nil || err.Error() != want {
		t.Errorf("revoke: %v, want %s", err, want)
	}
}

func TestAnAnswerWithoutATokenIsAnError(t *testing.T) {
	for _, body := range []string{`not json`, `{"permissions":{"issues":"write"}}`} {
		s := newServer(t, answer(201, body))
		var masked []string
		_, err := github(s, &masked).Token(labels, jwt, 1003, map[string]string{"issues": "write"})
		if want := "GitHub answered 201 without a token for t49-tackler-labels"; err == nil || err.Error() != want {
			t.Errorf("%s: %v, want %s", body, err, want)
		}
	}
}

func TestAnUnreachableGitHubIsAnErrorWithTheReasonButNoToken(t *testing.T) {
	s := newServer(t, answer(200, `{}`))
	url := s.URL
	s.Close()
	var masked []string
	g := apptoken.GitHub{API: url, Owner: "tunnel49", Mask: func(v string) { masked = append(masked, v) }}
	_, err := g.Installation(labels, jwt)
	if err == nil || !strings.HasPrefix(err.Error(), "GitHub can't be reached for t49-tackler-labels: ") || !strings.Contains(err.Error(), "connection refused") || strings.Contains(err.Error(), jwt) {
		t.Errorf("%v, want why GitHub can't be reached, without the login", err)
	}
	if err := g.Revoke("ghs_secret"); err == nil || strings.Contains(err.Error(), "ghs_secret") || !strings.Contains(err.Error(), "connection refused") {
		t.Errorf("revoke: %v, want why, without the token", err)
	}
}

func TestRevocationSendsTheTokenItself(t *testing.T) {
	s := newServer(t, answer(204, ""))
	var masked []string
	if err := github(s, &masked).Revoke("ghs_old"); err != nil {
		t.Fatal(err)
	}
	r := s.requests()
	if len(r) != 1 || r[0].method != "DELETE" || r[0].path != "/installation/token" {
		t.Fatalf("%+v", r)
	}
	wantHeaders(t, r[0], "ghs_old")
}

func TestNoRedirectIsFollowed(t *testing.T) {
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			answer(200, `{"id":1}`)(w, r)
			return
		}
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	})
	var masked []string
	_, err := github(s, &masked).Installation(labels, jwt)
	if want := "GitHub answered 302"; err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("%v, want %s", err, want)
	}
	if len(s.requests()) != 1 {
		t.Errorf("the redirect was followed: %+v", s.requests())
	}
}

func TestRequestsTimeOut(t *testing.T) {
	if apptoken.Timeout != 30*time.Second {
		t.Errorf("Timeout = %v, want 30s", apptoken.Timeout)
	}
	release := make(chan struct{})
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) { <-release })
	defer close(release)
	g := apptoken.GitHub{API: s.URL, Owner: "tunnel49", Timeout: 50 * time.Millisecond, Mask: func(string) {}}
	if _, err := g.Installation(labels, jwt); err == nil {
		t.Error("no timeout")
	}
}
