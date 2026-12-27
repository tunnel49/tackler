package githubapi

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
)

// The branch and pull request paths: a repository's branches,
// GET /repos/{owner}/{repo}/branches, and its pull requests,
// GET /repos/{owner}/{repo}/pulls?state=all|open|closed, both listed a page at a time
// (per_page, at most 100, default 30; page from 1), pull requests newest first; and a branch's
// delete, DELETE /repos/{owner}/{repo}/git/refs/heads/{branch}, answered 204, or 422 and
// GitHub's "Reference does not exist" for a branch it doesn't have.
var (
	branchesPath  = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/branches$`)
	pullsPath     = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/pulls$`)
	branchRefPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/git/refs/heads/(.+)$`)
)

// Branch is one branch as GitHub lists it, reduced to the fields Tackler reads.
type Branch struct {
	Name      string
	SHA       string // commit.sha
	Protected bool
}

// Pull is one pull request as GitHub lists it, reduced to the fields Tackler reads.
type Pull struct {
	Number  int
	State   string // open or closed
	Merged  bool   // merged_at set
	Head    string // head.ref
	HeadSHA string // head.sha
	// HeadRepo is head.repo.full_name; empty means the repository the pull request is set for.
	HeadRepo string
	Base     string // base.ref; empty means main
}

// SetBranch adds or replaces a branch of repo.
func (s *Server) SetBranch(repo string, b Branch) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	for i := range r.branches {
		if r.branches[i].Name == b.Name {
			r.branches[i] = b
			return
		}
	}
	r.branches = append(r.branches, b)
}

// SetPull adds or replaces a pull request of repo.
func (s *Server) SetPull(repo string, p Pull) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	for i := range r.pulls {
		if r.pulls[i].Number == p.Number {
			r.pulls[i] = p
			return
		}
	}
	r.pulls = append(r.pulls, p)
}

// Branches are repo's branches now, by name.
func (s *Server) Branches(repo string) []Branch {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]Branch{}, s.repoLocked(repo).branches...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// serveBranches answers the branch and pull request paths, and reports whether r was one.
func (s *Server) serveBranches(w http.ResponseWriter, r *http.Request) bool {
	if m := branchesPath.FindStringSubmatch(r.URL.Path); m != nil {
		if !onlyGet(w, r) {
			return true
		}
		s.mu.Lock()
		list := append([]Branch{}, s.repoLocked(m[1]).branches...)
		s.mu.Unlock()
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
		if r.URL.Query().Get("protected") == "true" {
			list = slices.DeleteFunc(list, func(b Branch) bool { return !b.Protected })
		}
		var out []any
		for _, b := range page(r.URL.Query(), list) {
			out = append(out, map[string]any{"name": b.Name, "commit": map[string]any{"sha": b.SHA}, "protected": b.Protected})
		}
		writeJSON(w, http.StatusOK, nonNil(out))
		return true
	}
	if s.serveCodeOwners(w, r) {
		return true
	}
	if m := pullsPath.FindStringSubmatch(r.URL.Path); m != nil {
		if !onlyGet(w, r) {
			return true
		}
		state := r.URL.Query().Get("state")
		if state == "" {
			state = "open"
		}
		s.mu.Lock()
		var list []Pull
		for _, p := range s.repoLocked(m[1]).pulls {
			if state == "all" || p.State == state {
				list = append(list, p)
			}
		}
		s.mu.Unlock()
		sort.Slice(list, func(i, j int) bool { return list[i].Number > list[j].Number })
		var out []any
		for _, p := range page(r.URL.Query(), list) {
			headRepo, base := p.HeadRepo, p.Base
			if headRepo == "" {
				headRepo = m[1]
			}
			if base == "" {
				base = "main"
			}
			var merged any
			if p.Merged {
				merged = "2026-12-16T10:00:00Z"
			}
			out = append(out, map[string]any{
				"number": p.Number, "state": p.State, "merged_at": merged,
				"head": map[string]any{"ref": p.Head, "sha": p.HeadSHA, "repo": map[string]any{"full_name": headRepo}},
				"base": map[string]any{"ref": base},
			})
		}
		writeJSON(w, http.StatusOK, nonNil(out))
		return true
	}
	if m := branchRefPath.FindStringSubmatch(r.URL.Path); m != nil {
		if r.Method != http.MethodDelete {
			w.Header().Set("Allow", http.MethodDelete)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		name, err := url.PathUnescape(m[2])
		s.mu.Lock()
		repo := s.repoLocked(m[1])
		found := -1
		for i, b := range repo.branches {
			if err == nil && b.Name == name {
				found = i
			}
		}
		if found >= 0 {
			repo.branches = append(repo.branches[:found], repo.branches[found+1:]...)
		}
		s.mu.Unlock()
		if found < 0 {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
				"message": "Reference does not exist", "status": "422",
				"documentation_url": "https://docs.github.com/rest/git/refs#delete-a-reference",
			})
			return true
		}
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func onlyGet(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return false
	}
	return true
}

// page is the page of list that q's per_page and page name, as GitHub pages.
func page[T any](q url.Values, list []T) []T {
	size, err := strconv.Atoi(q.Get("per_page"))
	if err != nil || size < 1 {
		size = 30
	}
	size = min(size, 100)
	n, err := strconv.Atoi(q.Get("page"))
	if err != nil || n < 1 {
		n = 1
	}
	from := (n - 1) * size
	if from >= len(list) {
		return nil
	}
	return list[from:min(from+size, len(list))]
}

func nonNil(out []any) []any {
	if out == nil {
		return []any{}
	}
	return out
}
