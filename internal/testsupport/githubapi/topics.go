package githubapi

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

var topicsPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/topics$`)

// SetTopics gives repo ("<owner>/<name>"), which it makes exist, exactly these topics, in this
// order, without a request.
func (s *Server) SetTopics(repo string, topics ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repoLocked(repo).topics = topics
}

// Topics are repo's topics now, in the order it got them; nil for a repository that doesn't exist.
func (s *Server) Topics(repo string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.repos[strings.ToLower(repo)]; ok {
		return append([]string{}, r.topics...)
	}
	return nil
}

// putTopics replaces all of repo's topics with the names the body holds, in lower case, as
// GitHub's PUT does: it has no call for one topic.
func (s *Server) putTopics(w http.ResponseWriter, repo string, body []byte) {
	var in map[string][]string
	err := json.Unmarshal(body, &in)
	names := in["names"]
	if err != nil || names == nil || len(in) != 1 {
		validationFailed(w, "invalid", "names")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.visibleLocked(repo)
	if !ok {
		notFound(w)
		return
	}
	r.topics = []string{}
	for _, name := range names {
		r.topics = append(r.topics, strings.ToLower(name))
	}
	writeJSON(w, http.StatusOK, map[string]any{"names": r.topics})
}
