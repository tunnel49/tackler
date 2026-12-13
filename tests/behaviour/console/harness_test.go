// Behaviour tests for the console, one per scenario of the console-sign-in spec
// (openspec/changes/archive/2026-12-13-console-sign-in/specs/console-sign-in/spec.md). They serve the console's
// handler in-process over TLS (httptest), as a browser would reach it, with its GitHub and Google
// base URLs pointed at the fakes: githubapi for GitHub's web flow and API, googleapi for the
// metadata server and Secret Manager.
package console_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/console"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/googleapi"
)

const (
	clientID     = "Iv23liSignInExample"
	clientSecret = "signin-client-secret-0123456789abcdef"
	secretName   = "projects/t49-seedaa/secrets/console-github-client-secret"
)

// The approver (config/gcp/org.yaml's approver_github_id) and someone else.
var (
	approver = githubapi.User{Login: "owner-login", ID: 97741965}
	stranger = githubapi.User{Login: "someone-else", ID: 1234}
)

// browser is one browser on the console: its cookies, and the console's log.
type browser struct {
	t      *testing.T
	srv    *httptest.Server
	github *githubapi.Server
	google *googleapi.Server
	client *http.Client
	log    *syncBuffer
	clock  *clock
}

// clock is the console's time, which a test moves on.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// syncBuffer is a log the console writes to from its handlers.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// setup is what a test changes from the defaults.
type setup struct {
	env      map[string]string // settings added to or replacing the defaults
	noSecret bool              // the client secret has no version yet
}

// configDir is the image's /config: the sign-in App's manifest and client ID.
func configDir(t *testing.T, clientID string) string {
	t.Helper()
	dir := t.TempDir()
	manifest := `{"name":"t49-tackler-signin","url":"https://github.com/tunnel49/tackler","public":false,"default_permissions":{"organization_administration":"read","metadata":"read"},"default_events":[],"callback_urls":["https://console.example/callback"]}`
	if err := os.WriteFile(filepath.Join(dir, "signin.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if clientID != "" {
		if err := os.WriteFile(filepath.Join(dir, "signin.client-id"), []byte(clientID+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// open starts the console with s and returns a browser on it.
func open(t *testing.T, s setup) *browser {
	t.Helper()
	b := &browser{t: t, log: &syncBuffer{}, github: githubapi.New(t), google: googleapi.New(t),
		clock: &clock{t: time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)}}
	b.github.SetOAuthApp(clientID, clientSecret)
	if !s.noSecret {
		b.google.SetSecret(secretName, clientSecret)
	}
	var h http.Handler
	b.srv = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.ServeHTTP(w, r) }))
	b.srv.StartTLS()
	t.Cleanup(b.srv.Close)
	env := map[string]string{
		"CONSOLE_URL":        b.srv.URL,
		"APPROVER_GITHUB_ID": "97741965",
		"GITHUB_ORG":         "tunnel49",
		"CLIENT_SECRET":      secretName,
		"CONFIG_DIR":         configDir(t, clientID),
		"GITHUB_URL":         b.github.URL(),
		"GITHUB_API_URL":     b.github.URL(),
		"METADATA_URL":       b.google.URL(),
		"SECRET_MANAGER_URL": b.google.URL(),
	}
	for k, v := range s.env {
		env[k] = v
	}
	var list []string
	for k, v := range env {
		list = append(list, k+"="+v)
	}
	var err error
	h, err = console.Handler(list, b.log, b.clock.now)
	if err != nil {
		t.Fatalf("console.Handler: %v", err)
	}
	jar, _ := cookiejar.New(nil)
	b.client = b.srv.Client()
	b.client.Jar = jar
	b.client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return b
}

// page is one answer, its body read.
type page struct {
	*http.Response
	body string
}

func (b *browser) do(method, path string, body io.Reader, header map[string]string) page {
	b.t.Helper()
	req, err := http.NewRequest(method, b.srv.URL+path, body)
	if err != nil {
		b.t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return page{res, string(data)}
}

func (b *browser) get(path string) page { return b.do(http.MethodGet, path, nil, nil) }

// post posts form from the console's own page.
func (b *browser) post(path string, form url.Values) page {
	return b.do(http.MethodPost, path, strings.NewReader(form.Encode()),
		map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Origin": b.srv.URL})
}
