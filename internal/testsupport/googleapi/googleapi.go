// Package googleapi is a fake of the two Google endpoints the console calls, for tests: the
// metadata server's access token for the service's identity, and Secret Manager's access to a
// secret's latest version. One httptest.Server serves both; it records every request and never
// forwards anything.
//
//	GET /computeMetadata/v1/instance/service-accounts/default/token   (header Metadata-Flavor: Google)
//	GET /v1/projects/{project}/secrets/{secret}/versions/latest:access (bearer: the metadata token)
package googleapi

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
	"testing"
)

// Token is the access token the fake metadata server hands out.
const Token = "ya29.fake-console-token"

// Request is one request the fake got.
type Request struct {
	Method, Path, Authorization, MetadataFlavor string
}

// Server is a running fake.
type Server struct {
	srv *httptest.Server

	mu       sync.Mutex
	secrets  map[string]string // "projects/<p>/secrets/<s>" -> latest value
	requests []Request
	failCode int
	failBody string
}

// New starts a fake with no secret; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{secrets: map[string]string{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the fake's address, for both the metadata server and Secret Manager.
func (s *Server) URL() string { return s.srv.URL }

// SetSecret gives the secret name ("projects/<p>/secrets/<s>") a latest version holding value.
func (s *Server) SetSecret(name, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.secrets[name] = value
}

// FailSecrets makes every later Secret Manager request get status and body.
func (s *Server) FailSecrets(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failCode, s.failBody = status, body
}

// Requests are the requests received so far, in order.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

var accessPath = regexp.MustCompile(`^/v1/(projects/[^/]+/secrets/[^/]+)/versions/latest:access$`)

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests = append(s.requests, Request{Method: r.Method, Path: r.URL.Path,
		Authorization: r.Header.Get("Authorization"), MetadataFlavor: r.Header.Get("Metadata-Flavor")})
	failCode, failBody := s.failCode, s.failBody
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.URL.Path == "/computeMetadata/v1/instance/service-accounts/default/token" {
		if r.Method != http.MethodGet || r.Header.Get("Metadata-Flavor") != "Google" {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `Missing required header "Metadata-Flavor": "Google"`)
			return
		}
		fmt.Fprintf(w, `{"access_token":%q,"expires_in":3599,"token_type":"Bearer"}`, Token)
		return
	}
	m := accessPath.FindStringSubmatch(r.URL.Path)
	if m == nil || r.Method != http.MethodGet {
		googleError(w, http.StatusNotFound, "NOT_FOUND", "The requested URL was not found on this server.")
		return
	}
	if failCode != 0 {
		w.WriteHeader(failCode)
		fmt.Fprint(w, failBody)
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+Token {
		googleError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Request had invalid authentication credentials.")
		return
	}
	s.mu.Lock()
	value, ok := s.secrets[m[1]]
	s.mu.Unlock()
	if !ok {
		googleError(w, http.StatusNotFound, "NOT_FOUND", "Secret ["+m[1]+"] not found or has no versions.")
		return
	}
	data, _ := json.Marshal(map[string]any{"name": m[1] + "/versions/1",
		"payload": map[string]string{"data": base64.StdEncoding.EncodeToString([]byte(value))}})
	_, _ = w.Write(data)
}

// googleError answers as Google's APIs do.
func googleError(w http.ResponseWriter, status int, code, message string) {
	data, _ := json.Marshal(map[string]any{"error": map[string]any{"code": status, "message": message, "status": code}})
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
