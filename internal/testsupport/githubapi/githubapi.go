// Package githubapi is a fake GitHub REST API for tests: repositories and their issue labels,
// kept in memory, with every write recorded with the token that made it. Tests see only what reaches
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
	bodies    []string // fields each PATCH sent, e.g. "color,new_name"
	forbidden bool
	hidden    map[string]bool // repos the token can't see: every call on them is a 404
}

// New starts the fake API for the test; its URL goes in TACKLER_API_URL.
func New(t *testing.T) (*Server, string) {
	g := &Server{labels: map[string]*github.Label{}, hidden: map[string]bool{}}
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
			if g.hidden[r.PathValue("repo")] {
				http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /api/v3/repos/tunnel49/{repo}", guard(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"name": r.PathValue("repo")})
	}))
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
		if in.Color != nil {
			l.Color = in.Color
		}
		if in.Description != nil {
			l.Description = in.Description
		}
		g.writes = append(g.writes, "PATCH "+shown(r, l.GetName())+" "+token(r))
		g.bodies = append(g.bodies, fields(in.NewName != nil, in.Color != nil, in.Description != nil))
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

func fields(name, color, desc bool) string {
	var f []string
	if color {
		f = append(f, "color")
	}
	if desc {
		f = append(f, "description")
	}
	if name {
		f = append(f, "new_name")
	}
	return strings.Join(f, ",")
}

// TakePatches returns the fields each PATCH since the last call sent, e.g. "color,new_name".
func (g *Server) TakePatches() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	b := g.bodies
	g.bodies = nil
	return b
}

// Hide makes a repository invisible, as when the App isn't installed on it or it was renamed:
// the repository and its labels answer 404.
func (g *Server) Hide(repo string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.hidden[repo] = true
}
