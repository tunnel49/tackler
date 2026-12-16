// Package cloudkms is a fake of Cloud KMS's REST API (v1) for tests: an httptest.Server, started
// per test, that records every request it gets. It serves what the sign-in service reads (openspec
// change app-key-readiness, design.md Decision 4):
//
//	GET /v1/<key ring>/cryptoKeys?filter=labels.tackler-role=<label>   →  {"cryptoKeys":[{"name":…,"labels":…}]}
//	GET /v1/<key>/cryptoKeyVersions?filter=state=ENABLED               →  {"cryptoKeyVersions":[…]}
//
// with any bearer token (the tests read the one it got from Requests). Keys are set with SetKey;
// any other request is answered 404, each answer with Google's error body. Fail makes it answer
// every request with one error.
package cloudkms

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Request is one request the server got: Token is its bearer token.
type Request struct {
	Method, Path, Query, Token string
}

type key struct {
	label  string
	states []string
}

// Server is a running fake.
type Server struct {
	srv *httptest.Server

	mu       sync.Mutex
	keys     map[string]key // full key name -> its label and versions' states
	requests []Request
	fail     *googleError
}

type googleError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

// New starts a fake with no keys; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{keys: map[string]key{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the API's address (no trailing slash).
func (s *Server) URL() string { return s.srv.URL }

// SetKey makes name (projects/…/keyRings/<ring>/cryptoKeys/<key>) a key labelled
// tackler-role=label, with a version in each of states (ENABLED, DISABLED, …), replacing any key
// of that name.
func (s *Server) SetKey(name, label string, states ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[name] = key{label, states}
}

// Fail makes the fake answer every request with code, status and message.
func (s *Server) Fail(code int, status, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = &googleError{code, message, status}
}

// Requests are the requests the fake got, in order.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, Request{r.Method, r.URL.Path, r.URL.RawQuery,
		strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")})
	if s.fail != nil {
		writeError(w, s.fail)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/v1/")
	filter := r.URL.Query().Get("filter")
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/cryptoKeys"):
		ring := strings.TrimSuffix(path, "/cryptoKeys")
		label, ok := strings.CutPrefix(filter, "labels.tackler-role=")
		type listed struct {
			Name   string            `json:"name"`
			Labels map[string]string `json:"labels"`
		}
		var found []listed
		for name, k := range s.keys {
			if strings.HasPrefix(name, ring+"/cryptoKeys/") && (!ok || k.label == label) {
				found = append(found, listed{name, map[string]string{"tackler-role": k.label}})
			}
		}
		writeJSON(w, map[string]any{"cryptoKeys": found, "totalSize": len(found)})
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/cryptoKeyVersions"):
		k, ok := s.keys[strings.TrimSuffix(path, "/cryptoKeyVersions")]
		if !ok {
			writeError(w, &googleError{404, "key not found", "NOT_FOUND"})
			return
		}
		state, filtered := strings.CutPrefix(filter, "state=")
		var found []map[string]string
		for i, st := range k.states {
			if !filtered || st == state {
				found = append(found, map[string]string{"name": strings.TrimSuffix(path, "/cryptoKeyVersions") + "/cryptoKeyVersions/" + string(rune('1'+i)), "state": st})
			}
		}
		writeJSON(w, map[string]any{"cryptoKeyVersions": found, "totalSize": len(found)})
	default:
		writeError(w, &googleError{404, "not found", "NOT_FOUND"})
	}
}

func writeError(w http.ResponseWriter, e *googleError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.Code)
	json.NewEncoder(w).Encode(map[string]any{"error": e})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
