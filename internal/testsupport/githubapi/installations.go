package githubapi

// The organization's installed Apps as a user sees them. The fake serves
//
//	GET /orgs/{org}/installations   (with the user token of the sign-in given to SetSignIn)
//	GET /apps/{app_slug}            (the same; the Apps given to SetKnownApps, others 404)
//
// for the installations given to SetInstallations, in pages as GitHub gives them: per_page
// (30 by default, at most 100) from page (1 by default), with a Link header naming the next
// page while there is one.

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

var (
	installationsPath = regexp.MustCompile(`^/orgs/([^/]+)/installations$`)
	appBySlugPath     = regexp.MustCompile(`^/apps/([^/]+)$`)
)

// SetKnownApps makes GitHub know the Apps named slugs, as GET /apps/{app_slug} answers, adding to
// any known before.
func (s *Server) SetKnownApps(slugs ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.knownApps == nil {
		s.knownApps = map[string]bool{}
	}
	for _, slug := range slugs {
		s.knownApps[strings.ToLower(slug)] = true
	}
}

// serveAppBySlug answers GET /apps/{app_slug} with the user token and reports whether path was it.
func (s *Server) serveAppBySlug(w http.ResponseWriter, r *http.Request, token string) bool {
	m := appBySlugPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	if !allow(w, r, http.MethodGet) {
		return true
	}
	s.mu.Lock()
	si, known := s.signIn, s.knownApps[strings.ToLower(m[1])]
	s.mu.Unlock()
	if si.Token == "" || token != si.Token {
		unauthorized(w)
		return true
	}
	if !known {
		notFound(w)
		return true
	}
	writeJSON(w, http.StatusOK, map[string]any{"slug": m[1], "name": m[1]})
	return true
}

// Installation is an App installed on an organization, as GitHub lists it.
type Installation struct {
	ID                  int64
	AppSlug             string
	RepositorySelection string            // all or selected
	CreatedAt           string            // as GitHub writes it, such as 2026-12-13T14:19:00Z
	Permissions         map[string]string // the installation's permissions; nil is none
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

// SetInstallationsNext makes the last page of org's installed Apps name next as its next page in
// the Link header, as a GitHub that pointed elsewhere would.
func (s *Server) SetInstallationsNext(org, next string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.installationsNext == nil {
		s.installationsNext = map[string]string{}
	}
	s.installationsNext[strings.ToLower(org)] = next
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
	elsewhere := s.installationsNext[strings.ToLower(m[1])]
	s.mu.Unlock()
	if si.Token == "" || token != si.Token {
		unauthorized(w)
		return true
	}
	if !ok {
		notFound(w)
		return true
	}
	q := r.URL.Query()
	perPage, err := strconv.Atoi(q.Get("per_page"))
	if err != nil || perPage < 1 {
		perPage = 30
	}
	perPage = min(perPage, 100)
	page, err := strconv.Atoi(q.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	from := min((page-1)*perPage, len(list))
	to := min(from+perPage, len(list))
	if to < len(list) {
		next := fmt.Sprintf("%s%s?per_page=%d&page=%d", s.srv.URL, r.URL.Path, perPage, page+1)
		w.Header().Set("Link", fmt.Sprintf(`<%s>; rel="next"`, next))
	} else if elsewhere != "" {
		w.Header().Set("Link", fmt.Sprintf(`<%s>; rel="next"`, elsewhere))
	}
	out := []map[string]any{}
	for _, in := range list[from:to] {
		out = append(out, map[string]any{
			"id":                   in.ID,
			"app_slug":             in.AppSlug,
			"repository_selection": in.RepositorySelection,
			"created_at":           in.CreatedAt,
			"permissions":          in.Permissions,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"total_count": len(list), "installations": out})
	return true
}
