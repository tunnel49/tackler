// Package grafanainstance is a fake of the provisioning API of a stack's own Grafana, for tests: an
// httptest.Server that keeps repositories and records every request.
package grafanainstance

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Path is where the repositories of the stack with ID 1978734 are.
const Path = "/apis/provisioning.grafana.app/v0alpha1/namespaces/stacks-1978734/repositories"

// Server is a running fake. Its fields are read once the calls are done.
type Server struct {
	*httptest.Server
	Token        string // the only bearer token accepted
	Refuse       bool   // set before the calls: refuse every repository with a 422
	NeverRead    bool   // set before the calls: never observe a generation
	Unhealthy    []string
	SyncState    string // the state a read repository ends in; success when ""
	SyncMessage  []string
	Repositories map[string]map[string]any // the bodies, merged
	Methods      []string                  // method of each request
	Types        []string                  // content type of each request
	Auth         []string                  // authorization of each request

	mu         sync.Mutex
	generation map[string]int
	gets       map[string]int
}

// New starts a fake that accepts token; it is closed when the test ends.
func New(t testing.TB, token string) *Server {
	t.Helper()
	s := &Server{Token: token, Repositories: map[string]map[string]any{}, generation: map[string]int{}, gets: map[string]int{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

func merge(into, from map[string]any) {
	for k, v := range from {
		if m, ok := v.(map[string]any); ok {
			if old, ok := into[k].(map[string]any); ok {
				merge(old, m)
				continue
			}
		}
		into[k] = v
	}
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Methods = append(s.Methods, r.Method)
	s.Types = append(s.Types, r.Header.Get("Content-Type"))
	s.Auth = append(s.Auth, r.Header.Get("Authorization"))
	reply := func(code int, v any) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	if r.Header.Get("Authorization") != "Bearer "+s.Token {
		reply(http.StatusUnauthorized, map[string]any{"message": "example: not signed in"})
		return
	}
	body, _ := io.ReadAll(r.Body)
	var in map[string]any
	_ = json.Unmarshal(body, &in)
	name, named := strings.CutPrefix(r.URL.Path, Path+"/")
	if r.URL.Path == Path {
		name = ""
	} else if !named || name == "" {
		reply(http.StatusNotFound, map[string]any{"message": "example: no " + r.URL.Path})
		return
	}
	_, exists := s.Repositories[name]
	switch {
	case r.Method == "POST" && s.Refuse:
		reply(http.StatusUnprocessableEntity, map[string]any{"message": "example: repository refused"})
	case r.Method == "POST" && name == "":
		n, _ := in["metadata"].(map[string]any)["name"].(string)
		if _, ok := s.Repositories[n]; ok {
			reply(http.StatusConflict, map[string]any{"message": "example: already exists"})
			return
		}
		s.Repositories[n] = in
		s.generation[n] = 1
		reply(http.StatusCreated, in)
	case r.Method == "PATCH" && exists && r.Header.Get("Content-Type") == "application/merge-patch+json":
		merge(s.Repositories[name], in)
		s.generation[name]++
		reply(http.StatusOK, s.Repositories[name])
	case r.Method == "GET" && exists:
		s.gets[name]++
		gen := s.generation[name]
		observed := gen
		if s.NeverRead || s.gets[name] == 1 { // the first look is before Grafana has got to it
			observed = gen - 1
		}
		status := map[string]any{"observedGeneration": observed, "health": map[string]any{"healthy": true}, "sync": map[string]any{"state": "success"}}
		if s.Unhealthy != nil {
			status["health"] = map[string]any{"healthy": false, "message": s.Unhealthy}
		}
		if s.SyncState != "" {
			status["sync"] = map[string]any{"state": s.SyncState, "message": s.SyncMessage}
		}
		reply(http.StatusOK, map[string]any{"metadata": map[string]any{"name": name, "generation": gen}, "status": status})
	default:
		reply(http.StatusMethodNotAllowed, map[string]any{"message": "example: no " + r.Method + " " + r.URL.Path})
	}
}
