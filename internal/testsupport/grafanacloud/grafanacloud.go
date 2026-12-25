// Package grafanacloud is a fake of the part of Grafana Cloud's API that makes and deletes access policy
// tokens, for tests: an httptest.Server that records every request and never forwards anything.
//
// POST /tokens?region=<r> makes a token and answers its id and token; DELETE /tokens/{id}?region=<r>
// answers 204. It also makes and deletes service accounts of the stack tunnel49 and their tokens. A bearer token that isn't Token is answered 401.
package grafanacloud

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Token is the only bearer token the fake accepts, and Key the token of each key it makes.
const (
	Token = "example-tackler-grafana-key"
	Key   = "example-made-grafana-key"
	// ServiceToken is the token of each service account's token the fake makes.
	ServiceToken = "example-service-account-token"
)

// Server is a running fake. Its fields are read once the calls are done.
type Server struct {
	*httptest.Server
	Refuse       bool             // set before the calls: refuse to make a key
	RefuseDelete bool             // set before the calls: refuse to delete a key
	Made         []map[string]any // the body of each key asked for
	Regions      []string         // the region of each key asked for
	Existing     map[string]bool  // the IDs of the keys that exist
	Calls        int              // how many requests were got

	RefuseToken         bool             // set before the calls: refuse to make a service account's token
	RefuseAccountDelete bool             // set before the calls: refuse to delete a service account
	Accounts            []map[string]any // the body of each service account asked for
	Tokens              []map[string]any // the body of each service account token asked for
	LiveAccounts        map[string]bool  // the IDs of the service accounts that exist

	mu sync.Mutex
}

// New starts a fake; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{Existing: map[string]bool{}, LiveAccounts: map[string]bool{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Calls++
	refuse := func(code int, message string) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "Forbidden", "message": message})
	}
	if r.Header.Get("Authorization") != "Bearer "+Token {
		refuse(http.StatusUnauthorized, "example: not signed in")
		return
	}
	body, _ := io.ReadAll(r.Body)
	const accounts = "/instances/tunnel49/api/serviceaccounts"
	switch {
	case r.Method == "POST" && r.URL.Path == accounts:
		var in map[string]any
		_ = json.Unmarshal(body, &in)
		s.Accounts = append(s.Accounts, in)
		id := fmt.Sprint(len(s.Accounts) + 40)
		s.LiveAccounts[id] = true
		_ = json.NewEncoder(w).Encode(map[string]any{"id": len(s.Accounts) + 40})
	case r.Method == "POST" && strings.HasPrefix(r.URL.Path, accounts+"/") && strings.HasSuffix(r.URL.Path, "/tokens") && s.RefuseToken:
		refuse(http.StatusForbidden, "example: no permission to make a token")
	case r.Method == "POST" && strings.HasPrefix(r.URL.Path, accounts+"/") && strings.HasSuffix(r.URL.Path, "/tokens"):
		var in map[string]any
		_ = json.Unmarshal(body, &in)
		s.Tokens = append(s.Tokens, in)
		_ = json.NewEncoder(w).Encode(map[string]any{"key": ServiceToken})
	case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, accounts+"/") && s.RefuseAccountDelete:
		refuse(http.StatusForbidden, "example: no permission to delete a service account")
	case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, accounts+"/"):
		delete(s.LiveAccounts, strings.TrimPrefix(r.URL.Path, accounts+"/"))
		w.WriteHeader(http.StatusNoContent)
	case r.Method == "POST" && r.URL.Path == "/tokens" && s.Refuse:
		refuse(http.StatusForbidden, "example: no permission to make a key")
	case r.Method == "POST" && r.URL.Path == "/tokens":
		var in map[string]any
		_ = json.Unmarshal(body, &in)
		s.Made = append(s.Made, in)
		s.Regions = append(s.Regions, r.URL.Query().Get("region"))
		id := "key" + string(rune('0'+len(s.Made)))
		s.Existing[id] = true
		_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "token": Key})
	case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/tokens/") && s.RefuseDelete:
		refuse(http.StatusForbidden, "example: no permission to delete a key")
	case r.Method == "DELETE" && strings.HasPrefix(r.URL.Path, "/tokens/"):
		delete(s.Existing, strings.TrimPrefix(r.URL.Path, "/tokens/"))
		w.WriteHeader(http.StatusNoContent)
	default:
		refuse(http.StatusNotFound, "example: no "+r.Method+" "+r.URL.Path)
	}
}
