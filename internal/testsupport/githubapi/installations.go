package githubapi

// The organization's installed Apps as a user sees them. The fake serves
//
//	GET /orgs/{org}/installations   (with the user token of the sign-in given to SetSignIn)
//
// for the installations given to SetInstallations.

import (
	"net/http"
	"regexp"
	"strings"
)

var installationsPath = regexp.MustCompile(`^/orgs/([^/]+)/installations$`)

// Installation is an App installed on an organization, as GitHub lists it.
type Installation struct {
	ID                  int64
	AppSlug             string
	RepositorySelection string // all or selected
	CreatedAt           string // as GitHub writes it, such as 2026-12-13T14:19:00Z
}

// SetInstallations makes org's installed Apps list, replacing any earlier one.
func (s *Server) SetInstallations(org string, list []Installation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.installations == nil {
		s.installations = map[string][]Installation{}
	}
	s.installations[strings.ToLower(org)] = append([]Installation(nil), list...)
}

// serveInstallations answers GET /orgs/{org}/installations and reports whether path was it.
func (s *Server) serveInstallations(w http.ResponseWriter, r *http.Request, token string) bool {
	m := installationsPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	if !allow(w, r, http.MethodGet) {
		return true
	}
	s.mu.Lock()
	si := s.signIn
	list, ok := s.installations[strings.ToLower(m[1])]
	s.mu.Unlock()
	if si.Token == "" || token != si.Token {
		unauthorized(w)
		return true
	}
	if !ok {
		notFound(w)
		return true
	}
	out := []map[string]any{}
	for _, in := range list {
		out = append(out, map[string]any{
			"id":                   in.ID,
			"app_slug":             in.AppSlug,
			"repository_selection": in.RepositorySelection,
			"created_at":           in.CreatedAt,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"total_count": len(list), "installations": out})
	return true
}
