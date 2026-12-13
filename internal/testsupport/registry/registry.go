// Package registry is a fake container registry (the OCI distribution API, as Artifact Registry
// serves it) for tests: an httptest.Server that keeps the blobs and manifests pushed to it and
// records every request. It accepts only requests with basic auth oauth2accesstoken:<Token>.
//
//	HEAD /v2/{name}/blobs/{digest}
//	POST /v2/{name}/blobs/uploads/               -> 202, Location of the upload
//	PUT  /v2/{name}/blobs/uploads/{id}?digest=   (the whole blob; checked against the digest)
//	PUT  /v2/{name}/manifests/{reference}
package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
	"testing"
)

// Request is one request the fake got.
type Request struct {
	Method, Path, Query, Authorization string
}

// Server is a running fake.
type Server struct {
	srv   *httptest.Server
	token string

	mu        sync.Mutex
	blobs     map[string][]byte // "<name>@<digest>" -> content
	manifests map[string][]byte // "<name>:<reference>" -> content
	requests  []Request
	uploads   int
	failCode  int
	failBody  string
}

// New starts an empty fake that accepts token; it is closed when the test ends.
func New(t testing.TB, token string) *Server {
	t.Helper()
	s := &Server{token: token, blobs: map[string][]byte{}, manifests: map[string][]byte{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

// URL is the registry's address, standing in for https://<host>.
func (s *Server) URL() string { return s.srv.URL }

// Refuse makes every later write (POST, PUT) get status and body.
func (s *Server) Refuse(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failCode, s.failBody = status, body
}

// PutBlob stores a blob, as an earlier push would have.
func (s *Server) PutBlob(name string, content []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blobs[name+"@"+digest(content)] = content
}

// Blob is the blob of name with digest, if the registry holds it.
func (s *Server) Blob(name, d string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.blobs[name+"@"+d]
	return b, ok
}

// Manifests are the manifests of name, by reference (a digest or a tag).
func (s *Server) Manifests(name string) map[string][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string][]byte{}
	prefix := name + ":"
	for k, v := range s.manifests {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			out[k[len(prefix):]] = v
		}
	}
	return out
}

// Requests are the requests received so far, in order.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

var (
	blobPath     = regexp.MustCompile(`^/v2/(.+)/blobs/(sha256:[0-9a-f]{64})$`)
	uploadsPath  = regexp.MustCompile(`^/v2/(.+)/blobs/uploads/$`)
	uploadPath   = regexp.MustCompile(`^/v2/(.+)/blobs/uploads/([0-9]+)$`)
	manifestPath = regexp.MustCompile(`^/v2/(.+)/manifests/([^/]+)$`)
)

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.requests = append(s.requests, Request{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Authorization")})
	failCode, failBody := s.failCode, s.failBody
	s.mu.Unlock()
	if user, pass, ok := r.BasicAuth(); !ok || user != "oauth2accesstoken" || pass != s.token {
		answer(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if failCode != 0 && r.Method != http.MethodHead && r.Method != http.MethodGet {
		w.WriteHeader(failCode)
		_, _ = w.Write([]byte(failBody))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case r.Method == http.MethodHead && blobPath.MatchString(r.URL.Path):
		m := blobPath.FindStringSubmatch(r.URL.Path)
		if b, ok := s.blobs[m[1]+"@"+m[2]]; ok {
			w.Header().Set("Content-Length", fmt.Sprint(len(b)))
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	case r.Method == http.MethodPost && uploadsPath.MatchString(r.URL.Path):
		s.uploads++
		w.Header().Set("Location", fmt.Sprintf("/v2/%s/blobs/uploads/%d", uploadsPath.FindStringSubmatch(r.URL.Path)[1], s.uploads))
		w.WriteHeader(http.StatusAccepted)
	case r.Method == http.MethodPut && uploadPath.MatchString(r.URL.Path):
		name, d := uploadPath.FindStringSubmatch(r.URL.Path)[1], r.URL.Query().Get("digest")
		if digest(body) != d {
			answer(w, http.StatusBadRequest, "DIGEST_INVALID", "provided digest did not match uploaded content")
			return
		}
		s.blobs[name+"@"+d] = body
		w.WriteHeader(http.StatusCreated)
	case r.Method == http.MethodPut && manifestPath.MatchString(r.URL.Path):
		m := manifestPath.FindStringSubmatch(r.URL.Path)
		if regexp.MustCompile(`^sha256:`).MatchString(m[2]) && digest(body) != m[2] {
			answer(w, http.StatusBadRequest, "DIGEST_INVALID", "manifest digest did not match")
			return
		}
		s.manifests[m[1]+":"+m[2]] = body
		w.WriteHeader(http.StatusCreated)
	default:
		answer(w, http.StatusNotFound, "NAME_UNKNOWN", "repository name not known to registry")
	}
}

func answer(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"errors":[{"code":%q,"message":%q}]}`, code, message)
}

func digest(b []byte) string {
	s := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(s[:])
}
