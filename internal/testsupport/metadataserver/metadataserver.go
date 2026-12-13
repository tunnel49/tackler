// Package metadataserver is a fake of Google's metadata server for tests: it records every
// request it gets.
package metadataserver

import (
	"net/http"
	"net/http/httptest"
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
	requests []Request
}

// New starts a fake that is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the server's address (no trailing slash).
func (s *Server) URL() string { return s.srv.URL }

// Requests are the requests received so far, in order.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests = append(s.requests, Request{r.Method, r.URL.Path, r.Header.Clone()})
	s.mu.Unlock()
	http.NotFound(w, r)
}
