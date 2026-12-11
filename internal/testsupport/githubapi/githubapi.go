// Package githubapi is a fake GitHub REST API for tests: issue labels per repository, kept in
// memory, with every write recorded with the token that made it. Tests see only what reaches
// it over HTTP.
package githubapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-github/v76/github"
)

// Server is a stateful label API that records which token each write used.
type Server struct {
	mu        sync.Mutex
	labels    map[string]*github.Label
	writes    []string // "METHOD name token"
	forbidden bool
}

// New starts the fake API for the test; its URL goes in TACKLER_API_URL.
func New(t *testing.T) (*Server, string) {
	g := &Server{labels: map[string]*github.Label{}}
	mux := http.NewServeMux()
	base := "/api/v3/repos/tunnel49/{repo}/labels"
	// Labels are kept as <repo>/<name>; writes are recorded as <name>, or <repo>/<name> outside loom.
	key := func(r *http.Request, name string) string { return r.PathValue("repo") + "/" + name }
	shown := func(r *http.Request, name string) string {
		if r.PathValue("repo") == "loom" {
			return name
		}
		return r.PathValue("repo") + "/" + name
	}
	token := func(r *http.Request) string { return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") }
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			g.mu.Lock()
			defer g.mu.Unlock()
			if g.forbidden {
				http.Error(w, `{"message":"Resource not accessible by integration"}`, http.StatusForbidden)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET "+base+"/{name}", guard(func(w http.ResponseWriter, r *http.Request) {
		l, ok := g.labels[key(r, r.PathValue("name"))]
		if !ok {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(l)
	}))
	mux.HandleFunc("POST "+base, guard(func(w http.ResponseWriter, r *http.Request) {
		var l github.Label
		_ = json.NewDecoder(r.Body).Decode(&l)
		g.labels[key(r, l.GetName())] = &l
		g.writes = append(g.writes, "POST "+shown(r, l.GetName())+" "+token(r))
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(l)
	}))
	mux.HandleFunc("PATCH "+base+"/{name}", guard(func(w http.ResponseWriter, r *http.Request) {
		l, ok := g.labels[key(r, r.PathValue("name"))]
		if !ok {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		var in struct {
			NewName     *string `json:"new_name"`
			Color       *string `json:"color"`
			Description *string `json:"description"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		l.Color, l.Description = in.Color, in.Description
		g.writes = append(g.writes, "PATCH "+shown(r, l.GetName())+" "+token(r))
		if in.NewName != nil && *in.NewName != l.GetName() {
			delete(g.labels, key(r, l.GetName()))
			l.Name = in.NewName
			g.labels[key(r, *in.NewName)] = l
		}
		_ = json.NewEncoder(w).Encode(l)
	}))
	mux.HandleFunc("DELETE "+base+"/{name}", guard(func(w http.ResponseWriter, r *http.Request) {
		delete(g.labels, key(r, r.PathValue("name")))
		g.writes = append(g.writes, "DELETE "+shown(r, r.PathValue("name"))+" "+token(r))
		w.WriteHeader(http.StatusNoContent)
	}))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return g, srv.URL
}

// repoName is "<repo>/<name>" for a name given as either that or a plain name in loom.
func repoName(name string) (string, string) {
	if repo, n, ok := strings.Cut(name, "/"); ok {
		return repo + "/" + n, n
	}
	return "loom/" + name, name
}

// Set makes a label exist with a colour, or removes it for "". label is "<name>" in loom
// or "<repo>/<name>".
func (g *Server) Set(label, color string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	k, name := repoName(label)
	if color == "" {
		delete(g.labels, k)
		return
	}
	g.labels[k] = &github.Label{Name: github.Ptr(name), Color: github.Ptr(color), Description: github.Ptr("")}
}

// Color of a label, "" if it doesn't exist.
func (g *Server) Color(label string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	k, _ := repoName(label)
	return g.labels[k].GetColor()
}

// TakeWrites returns the writes since the last call, as "METHOD <label> <token>".
func (g *Server) TakeWrites() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	w := g.writes
	g.writes = nil
	return w
}

// Forbid makes every call fail with 403, as for an App without the permission.
func (g *Server) Forbid() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.forbidden = true
}
