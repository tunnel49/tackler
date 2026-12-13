// Package secretmanager is a fake of Google Secret Manager for tests: it serves the latest
// version of each secret set with SetLatest, as
//
//	GET /v1/<secret>/versions/latest:access   →   {"name":…,"payload":{"data":"<base64>"}}
//
// answers a secret without a version with Google's 404, and records every request it gets.
package secretmanager

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Request is one request the server got.
type Request struct {
	Method, Path string
	Header       http.Header
}

// Server is the fake; New starts it.
type Server struct {
	srv      *httptest.Server
	mu       sync.Mutex
	latest   map[string]string // secret's full name -> its latest version's data
	fail     *googleError
	requests []Request
}

// New starts a fake with no secrets; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{latest: map[string]string{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the server's address (no trailing slash).
func (s *Server) URL() string { return s.srv.URL }

// SetLatest makes data the latest version of secret ("projects/<p>/secrets/<name>").
func (s *Server) SetLatest(secret, data string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest[secret] = data
}

// RemoveVersions leaves secret without a version, as a secret just created.
func (s *Server) RemoveVersions(secret string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.latest, secret)
}

// googleError is the error member of Google's error answer.
type googleError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

// Fail makes every later request get Google's error answer with code (the HTTP status), status
// (such as PERMISSION_DENIED) and message.
func (s *Server) Fail(code int, status, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = &googleError{code, message, status}
}

// StopFailing undoes Fail: later requests are answered as before it.
func (s *Server) StopFailing() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = nil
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
	secret, ok := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/v1/"), "/versions/latest:access")
	data, found := s.latest[secret]
	fail := s.fail
	s.mu.Unlock()
	if fail == nil && (r.Method != "GET" || !ok || !found) {
		fail = &googleError{http.StatusNotFound,
			"Secret Version [" + secret + "/versions/latest] not found or has no versions.", "NOT_FOUND"}
	}
	w.Header().Set("Content-Type", "application/json")
	if fail != nil {
		w.WriteHeader(fail.Code)
		json.NewEncoder(w).Encode(map[string]any{"error": fail})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{
		"name":    secret + "/versions/1",
		"payload": map[string]string{"data": base64.StdEncoding.EncodeToString([]byte(data))},
	})
}
