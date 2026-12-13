// Package secretmanager is a fake Secret Manager REST API (v1) for tests: an httptest.Server,
// started per test, that records every request it gets and never forwards anything.
//
// It serves POST /v1/projects/{project}/secrets/{secret}:testIamPermissions for the secrets
// given to SetSecret, answering the asked permissions the caller holds, as Google does, and
// POST /v1/projects/{project}/secrets/{secret}:addVersion when the caller holds
// secretmanager.versions.add, keeping the payload (Versions) and answering the new version's
// name, numbered from 1 (with the project's ID where Google puts its number). A
// request whose bearer token is not Token is answered 401, an unknown secret 404, and any other
// path 404, each with Google's error body. Fail makes it answer every request with one status
// and message, RefuseAdd only every addVersion.
package secretmanager

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Token is the only bearer token the fake accepts.
const Token = "ya29.fake-secret-manager-token"

// Request is one request the server got.
type Request struct {
	Method, Path, Token, Body string
}

// Server is a running fake.
type Server struct {
	srv *httptest.Server

	mu       sync.Mutex
	secrets  map[string][]string // "projects/<p>/secrets/<s>" -> permissions the caller holds
	versions map[string][][]byte // "projects/<p>/secrets/<s>" -> the versions' payloads
	requests []Request
	failCode int
	failMsg  string
	addCode  int
	addMsg   string
}

// New starts a fake with no secrets; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{secrets: map[string][]string{}, versions: map[string][][]byte{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the API's address (no trailing slash).
func (s *Server) URL() string { return s.srv.URL }

// SetSecret makes secret id exist in project, with the caller holding permissions on it.
func (s *Server) SetSecret(project, id string, permissions ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.secrets["projects/"+project+"/secrets/"+id] = permissions
}

// Fail makes every later request get status and Google's error body with message.
func (s *Server) Fail(status int, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failCode, s.failMsg = status, message
}

// RefuseAdd makes every later addVersion get status and Google's error body with message, and
// add nothing.
func (s *Server) RefuseAdd(status int, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.addCode, s.addMsg = status, message
}

// Versions are the payloads of the versions added to secret id in project, in order.
func (s *Server) Versions(project, id string) [][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([][]byte(nil), s.versions["projects/"+project+"/secrets/"+id]...)
}

// Requests are the requests received so far, in order.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

var methodPath = regexp.MustCompile(`^/v1/(projects/[^/]+/secrets/[^/:]+):(testIamPermissions|addVersion)$`)

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.requests = append(s.requests, Request{Method: r.Method, Path: r.URL.Path, Token: token, Body: string(body)})
	failCode, failMsg := s.failCode, s.failMsg
	s.mu.Unlock()
	if failCode != 0 {
		googleError(w, failCode, failMsg)
		return
	}
	if token != Token {
		googleError(w, http.StatusUnauthorized, "Request had invalid authentication credentials.")
		return
	}
	m := methodPath.FindStringSubmatch(r.URL.Path)
	if m == nil || r.Method != http.MethodPost {
		googleError(w, http.StatusNotFound, "no such method: "+r.Method+" "+r.URL.Path)
		return
	}
	s.mu.Lock()
	held, ok := s.secrets[m[1]]
	s.mu.Unlock()
	if !ok {
		googleError(w, http.StatusNotFound, fmt.Sprintf("Secret [%s] not found.", m[1]))
		return
	}
	if m[2] == "addVersion" {
		s.addVersion(w, m[1], held, body)
		return
	}
	var asked struct {
		Permissions []string `json:"permissions"`
	}
	if json.Unmarshal(body, &asked) != nil {
		googleError(w, http.StatusBadRequest, "Invalid JSON payload received.")
		return
	}
	answer := map[string][]string{}
	for _, p := range asked.Permissions {
		if slices.Contains(held, p) {
			answer["permissions"] = append(answer["permissions"], p)
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	_ = json.NewEncoder(w).Encode(answer)
}

func (s *Server) addVersion(w http.ResponseWriter, name string, held []string, body []byte) {
	s.mu.Lock()
	addCode, addMsg := s.addCode, s.addMsg
	s.mu.Unlock()
	if addCode != 0 {
		googleError(w, addCode, addMsg)
		return
	}
	if !slices.Contains(held, "secretmanager.versions.add") {
		googleError(w, http.StatusForbidden, fmt.Sprintf("Permission 'secretmanager.versions.add' denied for resource '%s' (or it may not exist).", name))
		return
	}
	var req struct {
		Payload struct {
			Data []byte `json:"data"` // base64, as Google takes it
		} `json:"payload"`
	}
	if json.Unmarshal(body, &req) != nil || req.Payload.Data == nil {
		googleError(w, http.StatusBadRequest, "Invalid JSON payload received.")
		return
	}
	s.mu.Lock()
	s.versions[name] = append(s.versions[name], req.Payload.Data)
	n := len(s.versions[name])
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	_ = json.NewEncoder(w).Encode(map[string]string{"name": fmt.Sprintf("%s/versions/%d", name, n), "state": "ENABLED"})
}

// googleError writes Google's error body: {"error": {"code", "message", "status"}}.
func googleError(w http.ResponseWriter, code int, message string) {
	status := map[int]string{400: "INVALID_ARGUMENT", 401: "UNAUTHENTICATED", 403: "PERMISSION_DENIED", 404: "NOT_FOUND"}[code]
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": code, "message": message, "status": status}})
}
