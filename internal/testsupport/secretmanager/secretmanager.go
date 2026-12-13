// Package secretmanager is a fake Secret Manager REST API (v1) for tests: an httptest.Server,
// started per test, that records every request it gets and never forwards anything. It serves
// the sign-in service and app-import.
//
// For the sign-in service it serves the latest version of each secret set with SetLatest, as
//
//	GET /v1/<secret>/versions/latest:access   →   {"name":…,"payload":{"data":"<base64>"}}
//
// with any bearer token (the tests read the one it got from Requests), and answers a secret
// without a version (RemoveVersions) with Google's 404.
//
// For app-import it serves POST /v1/projects/{project}/secrets/{secret}:testIamPermissions for
// the secrets given to SetSecret, answering the asked permissions the caller holds, as Google
// does, and POST /v1/projects/{project}/secrets/{secret}:addVersion when the caller holds
// secretmanager.versions.add, keeping the payload (Versions) and answering the new version's
// name, numbered from 1 (with the project's ID where Google puts its number). There a request
// whose bearer token is not Token is answered 401 and an unknown secret 404.
//
// Any other path is answered 404, each answer with Google's error body. Fail makes it answer
// every request with one error, RefuseAdd only every addVersion; AnswerAddWithoutName answers
// addVersion without the new version's name; StopFailing undoes Fail.
package secretmanager

import (
	"encoding/base64"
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

// Token is the only bearer token the fake accepts for testIamPermissions and addVersion.
const Token = "ya29.fake-secret-manager-token"

// Request is one request the server got: Token is its bearer token, Header all its headers.
type Request struct {
	Method, Path, Token, Body string
	Header                    http.Header
}

// Server is a running fake.
type Server struct {
	srv *httptest.Server

	mu       sync.Mutex
	latest   map[string]string   // "projects/<p>/secrets/<s>" -> its latest version's data
	secrets  map[string][]string // "projects/<p>/secrets/<s>" -> permissions the caller holds
	versions map[string][][]byte // "projects/<p>/secrets/<s>" -> the added versions' payloads
	requests []Request
	fail     *googleError
	refuse   *googleError
	noName   bool
}

// googleError is the error member of Google's error answer.
type googleError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

// New starts a fake with no secrets; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{latest: map[string]string{}, secrets: map[string][]string{}, versions: map[string][][]byte{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the API's address (no trailing slash).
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

// SetSecret makes secret id exist in project, with the caller holding permissions on it.
func (s *Server) SetSecret(project, id string, permissions ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.secrets["projects/"+project+"/secrets/"+id] = permissions
}

// Fail makes every later request get Google's error answer with code (the HTTP status), status
// (such as PERMISSION_DENIED) and message.
func (s *Server) Fail(code int, status, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fail = &googleError{code, message, status}
}

// RefuseAdd makes every later addVersion get status and Google's error body with message, and
// add nothing.
func (s *Server) RefuseAdd(status int, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refuse = newError(status, message)
}

// AnswerAddWithoutName makes every later addVersion add the version but answer without its
// name.
func (s *Server) AnswerAddWithoutName() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.noName = true
}

// Versions are the payloads of the versions added to secret id in project, in order.
func (s *Server) Versions(project, id string) [][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([][]byte(nil), s.versions["projects/"+project+"/secrets/"+id]...)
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

var methodPath = regexp.MustCompile(`^/v1/(projects/[^/]+/secrets/[^/:]+):(testIamPermissions|addVersion)$`)

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.requests = append(s.requests, Request{Method: r.Method, Path: r.URL.Path, Token: token, Body: string(body), Header: r.Header.Clone()})
	fail := s.fail
	s.mu.Unlock()
	if fail != nil {
		writeError(w, fail)
		return
	}
	if secret, ok := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/v1/"), "/versions/latest:access"); ok && r.Method == http.MethodGet {
		s.access(w, secret)
		return
	}
	m := methodPath.FindStringSubmatch(r.URL.Path)
	if m == nil || r.Method != http.MethodPost {
		writeError(w, newError(http.StatusNotFound, "no such method: "+r.Method+" "+r.URL.Path))
		return
	}
	if token != Token {
		writeError(w, newError(http.StatusUnauthorized, "Request had invalid authentication credentials."))
		return
	}
	s.mu.Lock()
	held, ok := s.secrets[m[1]]
	s.mu.Unlock()
	if !ok {
		writeError(w, newError(http.StatusNotFound, fmt.Sprintf("Secret [%s] not found.", m[1])))
		return
	}
	if m[2] == "addVersion" {
		s.addVersion(w, m[1], held, body)
		return
	}
	s.testIamPermissions(w, held, body)
}

func (s *Server) access(w http.ResponseWriter, secret string) {
	s.mu.Lock()
	data, found := s.latest[secret]
	s.mu.Unlock()
	if !found {
		writeError(w, newError(http.StatusNotFound, "Secret Version ["+secret+"/versions/latest] not found or has no versions."))
		return
	}
	writeJSON(w, map[string]any{
		"name":    secret + "/versions/1",
		"payload": map[string]string{"data": base64.StdEncoding.EncodeToString([]byte(data))},
	})
}

func (s *Server) testIamPermissions(w http.ResponseWriter, held []string, body []byte) {
	var asked struct {
		Permissions []string `json:"permissions"`
	}
	if json.Unmarshal(body, &asked) != nil {
		writeError(w, newError(http.StatusBadRequest, "Invalid JSON payload received."))
		return
	}
	answer := map[string][]string{}
	for _, p := range asked.Permissions {
		if slices.Contains(held, p) {
			answer["permissions"] = append(answer["permissions"], p)
		}
	}
	writeJSON(w, answer)
}

func (s *Server) addVersion(w http.ResponseWriter, name string, held []string, body []byte) {
	s.mu.Lock()
	refuse := s.refuse
	s.mu.Unlock()
	if refuse != nil {
		writeError(w, refuse)
		return
	}
	if !slices.Contains(held, "secretmanager.versions.add") {
		writeError(w, newError(http.StatusForbidden, fmt.Sprintf("Permission 'secretmanager.versions.add' denied for resource '%s' (or it may not exist).", name)))
		return
	}
	var req struct {
		Payload struct {
			Data []byte `json:"data"` // base64, as Google takes it
		} `json:"payload"`
	}
	if json.Unmarshal(body, &req) != nil || req.Payload.Data == nil {
		writeError(w, newError(http.StatusBadRequest, "Invalid JSON payload received."))
		return
	}
	s.mu.Lock()
	s.versions[name] = append(s.versions[name], req.Payload.Data)
	n := len(s.versions[name])
	noName := s.noName
	s.mu.Unlock()
	if noName {
		writeJSON(w, map[string]string{"state": "ENABLED"})
		return
	}
	writeJSON(w, map[string]string{"name": fmt.Sprintf("%s/versions/%d", name, n), "state": "ENABLED"})
}

// newError is Google's error for code, with the status Google gives that code.
func newError(code int, message string) *googleError {
	status := map[int]string{400: "INVALID_ARGUMENT", 401: "UNAUTHENTICATED", 403: "PERMISSION_DENIED", 404: "NOT_FOUND"}[code]
	return &googleError{code, message, status}
}

// writeError writes Google's error body: {"error": {"code", "message", "status"}}.
func writeError(w http.ResponseWriter, e *googleError) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(e.Code)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": e})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	_ = json.NewEncoder(w).Encode(v)
}
