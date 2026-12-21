package githubapi

import (
	"net/http"
	"regexp"
	"strconv"
)

// Ruleset is one repository ruleset as GitHub keeps it, reduced to what the fake serves: its
// rules by type only, without parameters.
type Ruleset struct {
	ID          int64
	Name        string
	Target      string // branch or tag
	Enforcement string // active, evaluate or disabled
	Include     []string
	Exclude     []string
	Rules       []string // rule types, such as deletion or pull_request
}

var rulesetPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/rulesets/([0-9]+)$`)

// SetRuleset gives repo ("<owner>/<name>"), which it makes exist, the ruleset rs, replacing
// any with its ID, without a request.
func (s *Server) SetRuleset(repo string, rs Ruleset) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	if r.rulesets == nil {
		r.rulesets = map[int64]Ruleset{}
	}
	r.rulesets[rs.ID] = rs
}

// Ruleset is repo's ruleset with id now, and whether it exists.
func (s *Server) Ruleset(repo string, id int64) (Ruleset, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	rs, ok := r.rulesets[id]
	return rs, ok
}

// serveRulesets answers GET of one ruleset by its ID, and reports whether path was a
// ruleset's.
func (s *Server) serveRulesets(w http.ResponseWriter, r *http.Request) bool {
	m := rulesetPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return true
	}
	id, _ := strconv.ParseInt(m[2], 10, 64)
	s.mu.Lock()
	repo, ok := s.visibleLocked(m[1])
	var rs Ruleset
	if ok {
		rs, ok = repo.rulesets[id]
	}
	s.mu.Unlock()
	if !ok {
		notFound(w)
		return true
	}
	writeJSON(w, http.StatusOK, rulesetJSON(rs))
	return true
}

func rulesetJSON(rs Ruleset) map[string]any {
	rules := []map[string]any{}
	for _, t := range rs.Rules {
		rules = append(rules, map[string]any{"type": t})
	}
	include, exclude := rs.Include, rs.Exclude
	if include == nil {
		include = []string{}
	}
	if exclude == nil {
		exclude = []string{}
	}
	return map[string]any{
		"id":          rs.ID,
		"name":        rs.Name,
		"target":      rs.Target,
		"source_type": "Repository",
		"enforcement": rs.Enforcement,
		"conditions":  map[string]any{"ref_name": map[string]any{"include": include, "exclude": exclude}},
		"rules":       rules,
	}
}
