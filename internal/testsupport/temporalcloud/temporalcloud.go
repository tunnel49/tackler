// Package temporalcloud is a fake of the part of Temporal's Cloud Ops API that makes API keys, for tests:
// an httptest.Server that records every request and never forwards anything.
//
// POST /cloud/api-keys makes a key and answers its ID, its token and an operation that is pending, which
// GET /cloud/operations/{id} then says is fulfilled. GET and DELETE /cloud/api-keys/{id} read and delete
// a key; a delete must name the version the read gave. A bearer token that isn't Token is answered 401.
package temporalcloud

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Token is the only bearer token the fake accepts, and Key the token of the key it makes.
const (
	Token = "example-tackler-key"
	Key   = "example-made-key"
)

// Server is a running fake. Its fields are read once the calls are done.
type Server struct {
	*httptest.Server
	Refuse  bool             // set before the calls: refuse to make a key
	Outcome string           // set before the calls: how the operation ends, instead of fulfilled
	Snake   bool             // set before the calls: answer with key_id rather than keyId
	Made    []map[string]any // the spec of each key made
	Deleted []string         // the IDs of the keys deleted

	mu sync.Mutex
}

// New starts a fake; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{Outcome: "STATE_FULFILLED"}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	refuse := func(code int, message string) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 7, "message": message})
	}
	name := func(camel, snake string) string {
		if s.Snake {
			return snake
		}
		return camel
	}
	if r.Header.Get("Authorization") != "Bearer "+Token {
		refuse(http.StatusUnauthorized, "example: not signed in")
		return
	}
	body, _ := io.ReadAll(r.Body)
	switch call := r.Method + " " + r.URL.Path; {
	case call == "POST /cloud/api-keys" && s.Refuse:
		refuse(http.StatusForbidden, "example: no permission to make a key")
	case call == "POST /cloud/api-keys":
		var in struct{ Spec map[string]any }
		_ = json.Unmarshal(body, &in)
		s.Made = append(s.Made, in.Spec)
		_ = json.NewEncoder(w).Encode(map[string]any{name("keyId", "key_id"): "key1", "token": Key,
			name("asyncOperation", "async_operation"): map[string]any{"id": "op1", "state": "STATE_PENDING"}})
	case call == "GET /cloud/operations/op1":
		_ = json.NewEncoder(w).Encode(map[string]any{name("asyncOperation", "async_operation"): map[string]any{
			"id": "op1", "state": s.Outcome, name("failureReason", "failure_reason"): "example-reason"}})
	case call == "GET /cloud/api-keys/key1":
		_ = json.NewEncoder(w).Encode(map[string]any{name("apiKey", "api_key"): map[string]any{
			"id": "key1", name("resourceVersion", "resource_version"): "v7"}})
	case call == "DELETE /cloud/api-keys/key1" && r.URL.Query().Get("resourceVersion") == "v7":
		s.Deleted = append(s.Deleted, strings.TrimPrefix(r.URL.Path, "/cloud/api-keys/"))
		_, _ = w.Write([]byte("{}"))
	default:
		refuse(http.StatusNotFound, "example: no "+call)
	}
}
