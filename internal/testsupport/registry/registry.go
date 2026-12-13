// Package registry is a stand-in container registry for tests: an httptest.Server speaking the
// read side of the OCI distribution API, as a public registry such as gcr.io serves it. It
// challenges every request under /v2/ without its anonymous bearer token, hands that token out
// to anyone who asks, keeps the manifests and blobs given to it by digest, and records every
// request.
//
//	GET  /token?service=<service>&scope=repository:<name>:pull   -> {"token": ...}
//	GET  /v2/{name}/manifests/{reference}
//	HEAD /v2/{name}/manifests/{reference}
//	GET  /v2/{name}/blobs/{digest}
//	HEAD /v2/{name}/blobs/{digest}
package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// Service is the service the token endpoint is named for, and AnonymousToken the token it
// hands out.
const (
	Service        = "registry.test"
	AnonymousToken = "anonymous-pull-token"
)

// Request is one request the stand-in got.
type Request struct {
	Method, Path, Query, Authorization string
}

// Server is a running stand-in registry.
type Server struct {
	srv *httptest.Server

	mu        sync.Mutex
	manifests map[string][]byte // "<name>@<digest>" -> content
	blobs     map[string][]byte // "<name>@<digest>" -> content
	served    map[string][]byte // digest -> bytes served in its place
	failCode  int
	failBody  string
	requests  []Request
}

// New starts an empty stand-in; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{manifests: map[string][]byte{}, blobs: map[string][]byte{}, served: map[string][]byte{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the registry's address, standing in for https://<host>.
func (s *Server) URL() string { return s.srv.URL }

// AddManifest keeps a manifest of repository name and returns its digest.
func (s *Server) AddManifest(name string, content []byte) string {
	return s.add(s.manifests, name, content)
}

// AddBlob keeps a blob of repository name and returns its digest.
func (s *Server) AddBlob(name string, content []byte) string {
	return s.add(s.blobs, name, content)
}

func (s *Server) add(m map[string][]byte, name string, content []byte) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := Digest(content)
	m[name+"@"+d] = content
	return d
}

// Serve makes the stand-in answer a request for digest (a manifest or a blob) with content
// instead of what it holds.
func (s *Server) Serve(digest string, content []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.served[digest] = content
}

// FailManifests makes every later manifest request get status and body.
func (s *Server) FailManifests(status int, body string) {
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

var (
	manifestPath = regexp.MustCompile(`^/v2/(.+)/manifests/([^/]+)$`)
	blobPath     = regexp.MustCompile(`^/v2/(.+)/blobs/([^/]+)$`)
)

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	s.mu.Lock()
	s.requests = append(s.requests, Request{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Authorization")})
	s.mu.Unlock()

	if r.URL.Path == "/token" {
		scope := r.URL.Query().Get("scope")
		if r.Method != http.MethodGet || r.URL.Query().Get("service") != Service ||
			!strings.HasPrefix(scope, "repository:") || !strings.HasSuffix(scope, ":pull") {
			answer(w, http.StatusBadRequest, "DENIED", "the token endpoint hands out anonymous pull tokens only")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"token": AnonymousToken})
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		answer(w, http.StatusMethodNotAllowed, "UNSUPPORTED", "this registry is read-only")
		return
	}
	var kind map[string][]byte
	var m []string
	switch {
	case manifestPath.MatchString(r.URL.Path):
		kind, m = s.manifests, manifestPath.FindStringSubmatch(r.URL.Path)
	case blobPath.MatchString(r.URL.Path):
		kind, m = s.blobs, blobPath.FindStringSubmatch(r.URL.Path)
	default:
		answer(w, http.StatusNotFound, "NAME_UNKNOWN", "repository name not known to registry")
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+AnonymousToken {
		w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm=%q,service=%q,scope="repository:%s:pull"`, s.srv.URL+"/token", Service, m[1]))
		answer(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	s.mu.Lock()
	failCode, failBody := s.failCode, s.failBody
	content, ok := kind[m[1]+"@"+m[2]]
	if other, replaced := s.served[m[2]]; replaced && ok {
		content = other
	}
	isManifest := manifestPath.MatchString(r.URL.Path)
	s.mu.Unlock()
	if isManifest && failCode != 0 {
		w.WriteHeader(failCode)
		_, _ = io.WriteString(w, failBody)
		return
	}
	if !ok {
		answer(w, http.StatusNotFound, "MANIFEST_UNKNOWN", "unknown "+m[2])
		return
	}
	if isManifest {
		var mt struct {
			MediaType string `json:"mediaType"`
		}
		_ = json.Unmarshal(content, &mt)
		w.Header().Set("Content-Type", mt.MediaType)
	}
	w.Header().Set("Docker-Content-Digest", m[2])
	w.Header().Set("Content-Length", fmt.Sprint(len(content)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(content)
	}
}

func answer(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"errors":[{"code":%q,"message":%q}]}`, code, message)
}

// Digest is content's digest, sha256:<hex>.
func Digest(content []byte) string {
	s := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(s[:])
}
