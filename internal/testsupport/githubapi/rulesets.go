package githubapi

import (
	"encoding/json"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Ruleset is one repository ruleset as GitHub keeps it, reduced to what the fake serves: its
// rules by type only, but for the required checks.
type Ruleset struct {
	ID          int64
	Name        string
	Target      string // branch, tag or push
	Enforcement string // active, evaluate or disabled
	Include     []string
	Exclude     []string
	Rules       []string         // rule types, such as deletion or pull_request, without those below
	Checks      map[string]int64 // required checks: the check's name to its App's ID, 0 for any App
	UpToDate    bool             // the checks count only on a branch that is up to date (strict)
	MergeQueue  *MergeQueue      // the merge_queue rule's settings, nil without one
	BypassRoles []int64          // repository roles on the bypass list, never shown in an answer
}

// MergeQueue is the parameters of a merge_queue rule, all of which GitHub requires.
type MergeQueue struct {
	MergeMethod      string `json:"merge_method"`
	GroupingStrategy string `json:"grouping_strategy"`
	MaxToBuild       int    `json:"max_entries_to_build"`
	MaxToMerge       int    `json:"max_entries_to_merge"`
	MinToMerge       int    `json:"min_entries_to_merge"`
	MinWaitMinutes   int    `json:"min_entries_to_merge_wait_minutes"`
	TimeoutMinutes   int    `json:"check_response_timeout_minutes"`
}

// rulesetBody is a ruleset as GitHub's API spells it.
type rulesetBody struct {
	ID          int64              `json:"id,omitempty"`
	Name        *string            `json:"name,omitempty"`
	Target      *string            `json:"target,omitempty"`
	SourceType  string             `json:"source_type,omitempty"`
	Enforcement *string            `json:"enforcement,omitempty"`
	Bypass      *[]rulesetBypass   `json:"bypass_actors,omitempty"`
	Conditions  *rulesetConditions `json:"conditions,omitempty"`
	Rules       *[]rulesetRule     `json:"rules,omitempty"`
}

type rulesetBypass struct {
	ActorID int64 `json:"actor_id"`
}

type rulesetConditions struct {
	RefName struct {
		Include []string `json:"include"`
		Exclude []string `json:"exclude"`
	} `json:"ref_name"`
}

type rulesetRule struct {
	Type       string          `json:"type"`
	Parameters json.RawMessage `json:"parameters,omitempty"`
}

// rulesetChecks are the parameters of a required_status_checks rule.
type rulesetChecks struct {
	Strict *bool          `json:"strict_required_status_checks_policy"`
	Checks []rulesetCheck `json:"required_status_checks"`
}

type rulesetCheck struct {
	Context       string `json:"context"`
	IntegrationID int64  `json:"integration_id,omitempty"`
}

const (
	checksRule = "required_status_checks"
	queueRule  = "merge_queue"
)

var rulesetPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/rulesets(?:/([0-9]+))?$`)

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
	rs, ok := s.repoLocked(repo).rulesets[id]
	return rs, ok
}

// Rulesets are repo's rulesets now, by ID.
func (s *Server) Rulesets(repo string) []Ruleset {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	var all []Ruleset
	for _, id := range slices.Sorted(maps.Keys(r.rulesets)) {
		all = append(all, r.rulesets[id])
	}
	return all
}

// DeleteRuleset takes the ruleset id off repo, as a change made outside Tackler: no request is
// recorded.
func (s *Server) DeleteRuleset(repo string, id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.repoLocked(repo).rulesets, id)
}

// serveRulesets answers a POST that creates a ruleset, and GET, PUT and DELETE of one ruleset by
// its ID, and reports whether path was a ruleset's. As on GitHub, a PUT keeps every field its body leaves out and replaces the rules
// and the bypass list whole where the body holds them.
func (s *Server) serveRulesets(w http.ResponseWriter, r *http.Request, sent []byte) bool {
	m := rulesetPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	allowed := []string{http.MethodGet, http.MethodPut, http.MethodDelete}
	if m[2] == "" {
		allowed = []string{http.MethodPost}
	}
	if !slices.Contains(allowed, r.Method) {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		w.WriteHeader(http.StatusMethodNotAllowed)
		return true
	}
	id, _ := strconv.ParseInt(m[2], 10, 64)
	s.mu.Lock()
	defer s.mu.Unlock()
	repo, ok := s.visibleLocked(m[1])
	rs := Ruleset{Target: "branch"}
	if ok && r.Method != http.MethodPost {
		rs, ok = repo.rulesets[id]
	}
	if !ok {
		notFound(w)
		return true
	}
	status := http.StatusOK
	switch r.Method {
	case http.MethodDelete:
		delete(repo.rulesets, id)
		w.WriteHeader(http.StatusNoContent)
		return true
	case http.MethodPost:
		status = http.StatusCreated
		s.lastRuleset++
		id = 1000 + s.lastRuleset
		rs.ID = id
		fallthrough
	case http.MethodPut:
		var body rulesetBody
		if err := json.Unmarshal(sent, &body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return true
		}
		if problem := rs.take(body); problem != "" {
			unprocessable(w, problem)
			return true
		}
		if repo.rulesets == nil {
			repo.rulesets = map[int64]Ruleset{}
		}
		repo.rulesets[id] = rs
	}
	writeJSON(w, status, rs.body())
	return true
}

// take changes rs to what body holds, or says why GitHub refuses it.
func (rs *Ruleset) take(body rulesetBody) string {
	if body.Name != nil {
		rs.Name = *body.Name
	}
	if body.Target != nil {
		rs.Target = *body.Target
	}
	if body.Enforcement != nil {
		rs.Enforcement = *body.Enforcement
	}
	if body.Bypass != nil {
		rs.BypassRoles = nil
		for _, b := range *body.Bypass {
			rs.BypassRoles = append(rs.BypassRoles, b.ActorID)
		}
	}
	if body.Conditions != nil {
		rs.Include = body.Conditions.RefName.Include
		rs.Exclude = slices.Clip(append([]string(nil), body.Conditions.RefName.Exclude...))
	}
	if body.Rules == nil {
		return ""
	}
	rs.Rules, rs.Checks, rs.UpToDate, rs.MergeQueue = nil, nil, false, nil
	for _, rule := range *body.Rules {
		if rule.Type == queueRule {
			var sent map[string]any
			_ = json.Unmarshal(rule.Parameters, &sent)
			rs.MergeQueue = &MergeQueue{}
			if err := json.Unmarshal(rule.Parameters, rs.MergeQueue); err != nil || len(sent) != 7 {
				return "Invalid rule 'merge_queue': it takes its seven parameters"
			}
			continue
		}
		if rule.Type != checksRule {
			rs.Rules = append(rs.Rules, rule.Type)
			continue
		}
		var sent rulesetChecks
		if err := json.Unmarshal(rule.Parameters, &sent); err != nil || sent.Strict == nil {
			return "Invalid rule 'required_status_checks': strict_required_status_checks_policy is required"
		}
		rs.UpToDate = *sent.Strict
		rs.Checks = map[string]int64{}
		for _, c := range sent.Checks {
			rs.Checks[c.Context] = c.IntegrationID
		}
	}
	return ""
}

// body is rs as GitHub answers it to a token that may not change it: without the bypass list.
func (rs Ruleset) body() rulesetBody {
	rules := []rulesetRule{}
	for _, t := range rs.Rules {
		rules = append(rules, rulesetRule{Type: t})
	}
	if len(rs.Checks) > 0 {
		checks := &rulesetChecks{Strict: &rs.UpToDate}
		for _, name := range slices.Sorted(maps.Keys(rs.Checks)) {
			checks.Checks = append(checks.Checks, rulesetCheck{Context: name, IntegrationID: rs.Checks[name]})
		}
		rules = append(rules, rulesetRule{Type: checksRule, Parameters: raw(checks)})
	}
	if rs.MergeQueue != nil {
		rules = append(rules, rulesetRule{Type: queueRule, Parameters: raw(rs.MergeQueue)})
	}
	conditions := &rulesetConditions{}
	conditions.RefName.Include = append([]string{}, rs.Include...)
	conditions.RefName.Exclude = append([]string{}, rs.Exclude...)
	return rulesetBody{ID: rs.ID, Name: &rs.Name, Target: &rs.Target, SourceType: "Repository",
		Enforcement: &rs.Enforcement, Conditions: conditions, Rules: &rules}
}

func raw(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
