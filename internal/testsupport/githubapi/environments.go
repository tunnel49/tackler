package githubapi

import (
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Environment is one environment of a repository as GitHub keeps it, reduced to what Tackler's
// provider reads and writes. A reviewer is a person's login.
type Environment struct {
	Name              string
	Reviewers         []string // people who must approve a run
	Teams             []string // teams (slugs) who must approve a run
	PreventSelfReview bool     // only shown while there is a reviewer
	AdminsCanBypass   bool
	WaitTimer         int      // minutes
	Custom            bool     // deployment branches: those of Branches and Tags only
	ProtectedOnly     bool     // deployment branches: protected branches only
	Branches          []string // branch policies, with Custom
	Tags              []string // tag policies, with Custom
	OtherRules        []string // protection rules of other types
}

// AllBranches reports whether every branch may use the environment.
func (e Environment) AllBranches() bool { return !e.Custom && !e.ProtectedOnly }

// envState is an environment with the IDs its branch policies got.
type envState struct {
	Environment
	policies []envPolicy
}

type envPolicy struct {
	id   int64
	name string
	kind string // branch or tag
}

var (
	environmentPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/environments/([^/]+)$`)
	policiesPath    = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/environments/([^/]+)/deployment-branch-policies(?:/([0-9]+))?$`)
	userPath        = regexp.MustCompile(`^/users/([^/]+)$`)
)

// SetUsers makes GitHub know these people, by login, without a request.
func (s *Server) SetUsers(logins ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.users == nil {
		s.users = map[string]int64{}
	}
	for _, l := range logins {
		if _, ok := s.users[strings.ToLower(l)]; !ok {
			s.users[strings.ToLower(l)] = int64(5000 + len(s.users))
		}
	}
}

// IgnoreAdminsCanBypass makes every later write of an environment leave its can_admins_bypass as
// it is, while GitHub answers as if it took it.
func (s *Server) IgnoreAdminsCanBypass() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ignoreBypass = true
}

// OmitAdminsCanBypass makes every later answer about an environment leave out can_admins_bypass,
// as GitHub does when it doesn't say.
func (s *Server) OmitAdminsCanBypass() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.omitBypass = true
}

// RefuseBranch makes every later creation of the branch policy name answer 422.
func (s *Server) RefuseBranch(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusedBranches = append(s.refusedBranches, name)
}

func (s *Server) envJSON(st *envState) map[string]any {
	j := st.json()
	if s.omitBypass {
		delete(j, "can_admins_bypass")
	}
	return j
}

func envKey(name string) string { return strings.ToLower(name) }

// SetEnvironment gives repo ("<owner>/<name>"), which it makes exist, the environment e,
// replacing any of that name, without a request.
func (s *Server) SetEnvironment(repo string, e Environment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	if r.envs == nil {
		r.envs = map[string]*envState{}
	}
	st := &envState{Environment: e}
	for _, b := range e.Branches {
		st.addPolicy(s, b, "branch")
	}
	for _, t := range e.Tags {
		st.addPolicy(s, t, "tag")
	}
	r.envs[envKey(e.Name)] = st
}

func (st *envState) addPolicy(s *Server, name, kind string) {
	s.policiesMade++
	st.policies = append(st.policies, envPolicy{id: int64(300 + s.policiesMade), name: name, kind: kind})
}

// view is the environment with its branch policies as the lists they are.
func (st *envState) view() Environment {
	e := st.Environment
	e.Reviewers = append([]string(nil), e.Reviewers...)
	e.Teams = append([]string(nil), e.Teams...)
	e.OtherRules = append([]string(nil), e.OtherRules...)
	e.Branches, e.Tags = nil, nil
	for _, p := range st.policies {
		if p.kind == "tag" {
			e.Tags = append(e.Tags, p.name)
		} else {
			e.Branches = append(e.Branches, p.name)
		}
	}
	return e
}

// Environment is repo's environment name now, and whether it exists.
func (s *Server) Environment(repo, name string) (Environment, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.repoLocked(repo).envs[envKey(name)]
	if !ok {
		return Environment{}, false
	}
	return st.view(), true
}

// DeleteEnvironment takes the environment off repo, as a change made outside Tackler: no request
// is recorded.
func (s *Server) DeleteEnvironment(repo, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.repoLocked(repo).envs, envKey(name))
}

// EnvironmentHistory is what the environment was after each request that wrote it (a PUT, a
// POST or a DELETE of it or its branch policies), in order; nil is missing.
func (s *Server) EnvironmentHistory(repo, name string) []*Environment {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.repoLocked(repo).envHistory[envKey(name)])
}

// remember adds the environment, as it is now, to the history. The caller holds the lock.
func (r *repository) remember(name string) {
	if r.envHistory == nil {
		r.envHistory = map[string][]*Environment{}
	}
	var snapshot *Environment
	if st, ok := r.envs[envKey(name)]; ok {
		v := st.view()
		snapshot = &v
	}
	r.envHistory[envKey(name)] = append(r.envHistory[envKey(name)], snapshot)
}

// serveEnvironments answers GET /users/{login}, and an environment's GET, PUT and DELETE and its
// branch policies' GET, POST and DELETE, and reports whether the path was one of them. As on
// GitHub, a PUT replaces the reviewers, the wait timer and the bypass setting, and keeps the
// branch policies unless it turns them off.
func (s *Server) serveEnvironments(w http.ResponseWriter, r *http.Request, sent []byte) bool {
	if m := userPath.FindStringSubmatch(r.URL.Path); m != nil {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		s.mu.Lock()
		id, ok := s.users[strings.ToLower(m[1])]
		s.mu.Unlock()
		if !ok {
			notFound(w)
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"login": m[1], "id": id, "type": "User"})
		return true
	}
	if m := policiesPath.FindStringSubmatch(r.URL.Path); m != nil {
		s.serveEnvPolicies(w, r, sent, m[1], m[2], m[3])
		return true
	}
	m := environmentPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	repo, ok := s.visibleLocked(m[1])
	if !ok {
		notFound(w)
		return true
	}
	name := m[2]
	st, exists := repo.envs[envKey(name)]
	switch r.Method {
	case http.MethodGet:
		if !exists {
			notFound(w)
			return true
		}
		writeJSON(w, http.StatusOK, s.envJSON(st))
	case http.MethodPut:
		var body struct {
			Reviewers []struct {
				Type string `json:"type"`
				ID   int64  `json:"id"`
			} `json:"reviewers"`
			WaitTimer         int   `json:"wait_timer"`
			CanAdminsBypass   *bool `json:"can_admins_bypass"`
			PreventSelfReview *bool `json:"prevent_self_review"`
			Policy            *struct {
				Protected *bool `json:"protected_branches"`
				Custom    *bool `json:"custom_branch_policies"`
			} `json:"deployment_branch_policy"`
		}
		if json.Unmarshal(sent, &body) != nil {
			w.WriteHeader(http.StatusBadRequest)
			return true
		}
		var logins []string
		for _, rv := range body.Reviewers {
			login := ""
			for l, id := range s.users {
				if id == rv.ID && rv.Type == "User" {
					login = l
				}
			}
			if login == "" {
				unprocessable(w, "Validation Failed: reviewer "+strconv.FormatInt(rv.ID, 10)+" is not a user")
				return true
			}
			logins = append(logins, login)
		}
		if body.Policy != nil && body.Policy.Protected != nil && body.Policy.Custom != nil && *body.Policy.Protected == *body.Policy.Custom {
			unprocessable(w, "Validation Failed: protected_branches and custom_branch_policies must differ")
			return true
		}
		if !exists {
			st = &envState{Environment: Environment{Name: name, AdminsCanBypass: true}}
			if repo.envs == nil {
				repo.envs = map[string]*envState{}
			}
			repo.envs[envKey(name)] = st
		}
		st.Reviewers, st.WaitTimer = logins, body.WaitTimer
		if body.CanAdminsBypass != nil && !s.ignoreBypass {
			st.AdminsCanBypass = *body.CanAdminsBypass
		}
		if body.PreventSelfReview != nil {
			st.PreventSelfReview = *body.PreventSelfReview
		}
		st.Custom, st.ProtectedOnly = false, false
		switch {
		case body.Policy == nil:
			st.policies = nil
		case body.Policy.Custom != nil && *body.Policy.Custom:
			st.Custom = true
		case body.Policy.Protected != nil && *body.Policy.Protected:
			st.ProtectedOnly, st.policies = true, nil
		default:
			st.policies = nil
		}
		repo.remember(name)
		writeJSON(w, http.StatusOK, s.envJSON(st))
	case http.MethodDelete:
		if !exists {
			notFound(w)
			return true
		}
		delete(repo.envs, envKey(name))
		repo.remember(name)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
	return true
}

// serveEnvPolicies answers an environment's deployment branch policies: GET the list, POST one,
// DELETE one by its ID.
func (s *Server) serveEnvPolicies(w http.ResponseWriter, r *http.Request, sent []byte, repoName, name, id string) {
	allowed := []string{http.MethodGet, http.MethodPost}
	if id != "" {
		allowed = []string{http.MethodDelete}
	}
	if !slices.Contains(allowed, r.Method) {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	repo, ok := s.visibleLocked(repoName)
	var st *envState
	if ok {
		st, ok = repo.envs[envKey(name)]
	}
	if !ok {
		notFound(w)
		return
	}
	policy := func(p envPolicy) map[string]any {
		return map[string]any{"id": p.id, "name": p.name, "type": p.kind}
	}
	switch r.Method {
	case http.MethodGet:
		list := []map[string]any{}
		for _, p := range st.policies {
			list = append(list, policy(p))
		}
		writeJSON(w, http.StatusOK, map[string]any{"total_count": len(list), "branch_policies": list})
	case http.MethodPost:
		var body struct {
			Name string `json:"name"`
			Type string `json:"type"`
		}
		if json.Unmarshal(sent, &body) != nil || body.Name == "" || (body.Type != "" && body.Type != "branch" && body.Type != "tag") {
			unprocessable(w, "Validation Failed: a name and the type branch or tag")
			return
		}
		if slices.Contains(s.refusedBranches, body.Name) {
			unprocessable(w, "Validation Failed: the branch "+body.Name+" is refused")
			return
		}
		if !st.Custom {
			unprocessable(w, "Validation Failed: the environment doesn't allow custom branch policies")
			return
		}
		if body.Type == "" {
			body.Type = "branch"
		}
		if slices.ContainsFunc(st.policies, func(p envPolicy) bool { return p.name == body.Name && p.kind == body.Type }) {
			writeJSON(w, http.StatusConflict, map[string]string{"message": "Deployment branch policy already exists", "status": "409"})
			return
		}
		st.addPolicy(s, body.Name, body.Type)
		repo.remember(name)
		writeJSON(w, http.StatusOK, policy(st.policies[len(st.policies)-1]))
	case http.MethodDelete:
		n, _ := strconv.ParseInt(id, 10, 64)
		i := slices.IndexFunc(st.policies, func(p envPolicy) bool { return p.id == n })
		if i < 0 {
			notFound(w)
			return
		}
		st.policies = slices.Delete(st.policies, i, i+1)
		repo.remember(name)
		w.WriteHeader(http.StatusNoContent)
	}
}

// json is the environment as GitHub's API answers it.
func (st *envState) json() map[string]any {
	rules := []map[string]any{}
	if len(st.Reviewers)+len(st.Teams) > 0 {
		var who []map[string]any
		for _, l := range st.Reviewers {
			who = append(who, map[string]any{"type": "User", "reviewer": map[string]any{"login": l, "type": "User"}})
		}
		for _, t := range st.Teams {
			who = append(who, map[string]any{"type": "Team", "reviewer": map[string]any{"slug": t, "name": t}})
		}
		rules = append(rules, map[string]any{"type": "required_reviewers", "prevent_self_review": st.PreventSelfReview, "reviewers": who})
	}
	if st.WaitTimer > 0 {
		rules = append(rules, map[string]any{"type": "wait_timer", "wait_timer": st.WaitTimer})
	}
	var policy any
	if !st.AllBranches() {
		rules = append(rules, map[string]any{"type": "branch_policy"})
		policy = map[string]any{"protected_branches": st.ProtectedOnly, "custom_branch_policies": st.Custom}
	}
	for _, t := range st.OtherRules {
		rules = append(rules, map[string]any{"type": t})
	}
	return map[string]any{
		"name": st.Name, "can_admins_bypass": st.AdminsCanBypass,
		"protection_rules": rules, "deployment_branch_policy": policy,
	}
}
