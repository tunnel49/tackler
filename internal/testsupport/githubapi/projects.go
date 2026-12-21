package githubapi

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Project is one GitHub Project (v2) of an organization, as GitHub keeps it, reduced to what
// Tackler reads.
type Project struct {
	// NodeID is GitHub's global ID of the project, given by the fake; a value given to
	// SetProject is ignored.
	NodeID           string
	Number           int
	Title            string
	ShortDescription string
}

var projectPath = regexp.MustCompile(`^/orgs/([^/]+)/projectsV2/([0-9]+)$`)

// SetProject puts p in org, replacing the project of the same number but keeping its node ID,
// as a change made outside Tackler: no request is recorded.
func (s *Server) SetProject(org string, p Project) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.projects == nil {
		s.projects = map[string]map[int]*Project{}
	}
	key := strings.ToLower(org)
	if s.projects[key] == nil {
		s.projects[key] = map[int]*Project{}
	}
	if old, ok := s.projects[key][p.Number]; ok {
		p.NodeID = old.NodeID
	} else {
		s.projectsMade++
		p.NodeID = fmt.Sprintf("PVT_kwfake%04d", s.projectsMade)
	}
	s.projects[key][p.Number] = &p
}

// ProjectNumbered is org's project number now, and whether it exists.
func (s *Server) ProjectNumbered(org string, number int) (Project, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.projects[strings.ToLower(org)][number]; ok {
		return *p, true
	}
	return Project{}, false
}

// serveProjects serves GET /orgs/{org}/projectsV2/{number} for a project given to SetProject,
// and reports whether the path was one.
func (s *Server) serveProjects(w http.ResponseWriter, r *http.Request) bool {
	m := projectPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return true
	}
	number, _ := strconv.Atoi(m[2])
	s.mu.Lock()
	p, ok := s.projects[strings.ToLower(m[1])][number]
	var answer map[string]any
	if ok {
		answer = map[string]any{
			"id": 5000 + number, "node_id": p.NodeID, "number": p.Number, "title": p.Title,
			"short_description": p.ShortDescription, "public": false, "closed_at": nil,
		}
	}
	s.mu.Unlock()
	if !ok {
		notFound(w)
		return true
	}
	writeJSON(w, http.StatusOK, answer)
	return true
}

// updateProjectLocked carries out updateProjectV2 with input, changing only the fields it holds; s.mu
// must be held.
func (s *Server) updateProjectLocked(w http.ResponseWriter, input map[string]any) {
	id, _ := input["projectId"].(string)
	for _, projects := range s.projects {
		for _, p := range projects {
			if p.NodeID != id {
				continue
			}
			if v, ok := input["title"].(string); ok {
				p.Title = v
			}
			if v, ok := input["shortDescription"].(string); ok {
				p.ShortDescription = v
			}
			writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"updateProjectV2": map[string]any{
				"projectV2": map[string]any{"id": p.NodeID},
			}}})
			return
		}
	}
	graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+id+"'")
}
