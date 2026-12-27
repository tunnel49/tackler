package githubapi

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

// Repository is what the fake keeps about a repository itself, beside its labels and settings.
type Repository struct {
	Visibility    string // public or private; empty is public
	IsTemplate    bool
	DefaultBranch string // default_branch; empty is main
	Readme        bool   // it was created with a README (auto_init)
	GeneratedFrom string // "<owner>/<name>" of the template it was generated from, if any
}

var (
	orgReposPath = regexp.MustCompile(`^/orgs/([^/]+)/repos$`)
	generatePath = regexp.MustCompile(`^/repos/([^/]+)/([^/]+)/generate$`)
)

// SetRepository makes repo ("<owner>/<name>") exist as given, keeping its labels and settings
// if it exists, without a request.
func (s *Server) SetRepository(repo string, given Repository) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repoLocked(repo).repository = given
}

// Repository is repo now, hidden or not, and whether it exists.
func (s *Server) Repository(repo string) (Repository, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.repos[strings.ToLower(repo)]
	if !ok {
		return Repository{}, false
	}
	out := r.repository
	if out.Visibility == "" {
		out.Visibility = "public"
	}
	return out, true
}

// serveRepositories answers POST /orgs/{org}/repos and POST /repos/{owner}/{template}/generate
// and reports whether the request was one of them.
func (s *Server) serveRepositories(w http.ResponseWriter, r *http.Request, body []byte) bool {
	if m := orgReposPath.FindStringSubmatch(r.URL.Path); m != nil && r.Method == http.MethodPost {
		var req struct {
			Name       string `json:"name"`
			Visibility string `json:"visibility"`
			Private    *bool  `json:"private"`
			AutoInit   bool   `json:"auto_init"`
		}
		if json.Unmarshal(body, &req) != nil || req.Name == "" {
			validationFailed(w, "missing_field", "name")
			return true
		}
		s.createRepository(w, m[1], req.Name, visibility(req.Visibility, req.Private), Repository{Readme: req.AutoInit})
		return true
	}
	if m := generatePath.FindStringSubmatch(r.URL.Path); m != nil && r.Method == http.MethodPost {
		var req struct {
			Owner   string `json:"owner"`
			Name    string `json:"name"`
			Private *bool  `json:"private"`
		}
		if json.Unmarshal(body, &req) != nil || req.Name == "" || req.Owner == "" {
			validationFailed(w, "missing_field", "name")
			return true
		}
		template := m[1] + "/" + m[2]
		s.mu.Lock()
		t, ok := s.visibleLocked(template)
		usable := ok && t.repository.IsTemplate
		s.mu.Unlock()
		if !usable {
			// GitHub answers a bare 404 for a template that doesn't exist or isn't a template.
			notFound(w)
			return true
		}
		s.createRepository(w, req.Owner, req.Name, visibility("", req.Private), Repository{GeneratedFrom: template})
		return true
	}
	return false
}

// visibility is the visibility a creation asks for: visibility if given, else private's.
func visibility(given string, private *bool) string {
	switch {
	case given != "":
		return given
	case private != nil && *private:
		return "private"
	}
	return "public"
}

func (s *Server) createRepository(w http.ResponseWriter, owner, name, vis string, made Repository) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.repos[strings.ToLower(owner+"/"+name)]; exists {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"message": "Repository creation failed.",
			"errors": []map[string]string{{"resource": "Repository", "code": "custom", "field": "name",
				"message": "name already exists on this account"}},
		})
		return
	}
	made.Visibility = vis
	r := s.repoLocked(owner + "/" + name)
	r.repository = made
	writeJSON(w, http.StatusCreated, repoJSON(owner, name, r))
}
