// Package metadataserver is a fake of Google's metadata server for tests: it gives the token
// set with SetToken for the service's own identity, as the real one does, only to a request
// with `Metadata-Flavor: Google`, and records every request it gets.
package metadataserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// TokenPath is where the default service account's access token is asked for.
const TokenPath = "/computeMetadata/v1/instance/service-accounts/default/token"

// Request is one request the server got.
type Request struct {
	Method, Path string
	Header       http.Header
}

// Server is the fake; New starts it.
type Server struct {
	srv      *httptest.Server
	mu       sync.Mutex
	token    string
	failCode int
	failBody string
	requests []Request
}

// New starts a fake with no token; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the server's address (no trailing slash).
func (s *Server) URL() string { return s.srv.URL }

// SetToken makes the server give token for the default service account.
func (s *Server) SetToken(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
}

// Fail makes every later request get status and body (plain text, as the metadata server
// writes its errors) instead of a token.
func (s *Server) Fail(status int, body string) {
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

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests = append(s.requests, Request{r.Method, r.URL.Path, r.Header.Clone()})
	token := s.token
	failCode, failBody := s.failCode, s.failBody
	s.mu.Unlock()
	switch {
	case failCode != 0:
		http.Error(w, failBody, failCode)
	case r.Header.Get("Metadata-Flavor") != "Google":
		http.Error(w, "Missing Metadata-Flavor:Google header.", http.StatusForbidden)
	case r.Method != "GET" || r.URL.Path != TokenPath || token == "":
		http.NotFound(w, r)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"access_token": token, "expires_in": 3599, "token_type": "Bearer"})
	}
}
