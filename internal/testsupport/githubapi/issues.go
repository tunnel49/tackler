package githubapi

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Issue is one issue of a repository, as GitHub keeps it. Its labels are kept with the
// repository's other issue labels (IssueLabels).
type Issue struct {
	Number      int
	Title       string
	Body        string
	User        string // the login of whoever opened it
	State       string // "open" (the default) or "closed"
	StateReason string // "completed", "not_planned" or ""
	Labels      []string
}

// issueAuthor is the login of the job's token, who opens the issues created through the API.
const issueAuthor = "github-actions[bot]"

var (
	issuesPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/issues$`)
	issuePath  = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/issues/([0-9]+)$`)
)

// SetIssue puts i in repo ("<owner>/<name>"), which it makes exist, replacing the issue with its
// number; as a change made outside the command, no request is recorded.
func (s *Server) SetIssue(repo string, i Issue) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	if i.State == "" {
		i.State = "open"
	}
	s.putIssueLocked(r, i)
}

func (s *Server) putIssueLocked(r *repository, i Issue) {
	if r.full == nil {
		r.full = map[int]Issue{}
	}
	if r.issues == nil {
		r.issues = map[int][]string{}
	}
	r.issues[i.Number] = append([]string{}, i.Labels...)
	i.Labels = nil
	r.full[i.Number] = i
}

// Issues are repo's issues, by number, with their labels.
func (s *Server) Issues(repo string) []Issue {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.repos[strings.ToLower(repo)]
	if !ok {
		return nil
	}
	var out []Issue
	for _, i := range r.full {
		out = append(out, r.withLabels(i))
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Number < out[b].Number })
	return out
}

func (r *repository) withLabels(i Issue) Issue {
	i.Labels = append([]string(nil), r.issues[i.Number]...)
	sort.Strings(i.Labels)
	return i
}

func (r *repository) issueJSON(repo string, i Issue) map[string]any {
	i = r.withLabels(i)
	labels := []map[string]any{}
	for _, n := range i.Labels {
		labels = append(labels, map[string]any{"name": n})
	}
	var reason any
	if i.StateReason != "" {
		reason = i.StateReason
	}
	return map[string]any{
		"number": i.Number, "title": i.Title, "body": i.Body, "state": i.State, "state_reason": reason,
		"user":     map[string]any{"login": i.User},
		"labels":   labels,
		"html_url": "https://github.com/" + repo + "/issues/" + strconv.Itoa(i.Number),
	}
}

// serveIssues answers the issue paths (GET the list, filtered by state and creator and paged
// by per_page and page; POST a new issue; GET or PATCH one issue) and reports whether path was
// one of them. Labels named on a new or edited issue that the repository lacks are created, as
// GitHub does.
func (s *Server) serveIssues(w http.ResponseWriter, r *http.Request, body []byte) bool {
	if m := issuesPath.FindStringSubmatch(r.URL.Path); m != nil {
		switch r.Method {
		case http.MethodGet:
			s.listIssues(w, r, m[1])
		case http.MethodPost:
			s.createIssue(w, m[1], body)
		default:
			w.Header().Set("Allow", "GET, POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return true
	}
	if m := issuePath.FindStringSubmatch(r.URL.Path); m != nil {
		n, _ := strconv.Atoi(m[2])
		switch r.Method {
		case http.MethodGet:
			s.getIssue(w, m[1], n)
		case http.MethodPatch:
			s.editIssue(w, m[1], n, body)
		default:
			w.Header().Set("Allow", "GET, PATCH")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return true
	}
	return false
}

func (s *Server) listIssues(w http.ResponseWriter, r *http.Request, repo string) {
	q := r.URL.Query()
	state := q.Get("state")
	if state == "" {
		state = "open"
	}
	perPage, page := 30, 1
	if v, err := strconv.Atoi(q.Get("per_page")); err == nil && v > 0 {
		perPage = min(v, 100)
	}
	if v, err := strconv.Atoi(q.Get("page")); err == nil && v > 0 {
		page = v
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rp, ok := s.visibleLocked(repo)
	if !ok {
		notFound(w)
		return
	}
	var numbers []int
	for n, i := range rp.full {
		if (state == "all" || i.State == state) && (q.Get("creator") == "" || q.Get("creator") == i.User) {
			numbers = append(numbers, n)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(numbers))) // newest first, as GitHub sorts
	out := []map[string]any{}
	for k := (page - 1) * perPage; k < len(numbers) && k < page*perPage; k++ {
		out = append(out, rp.issueJSON(repo, rp.full[numbers[k]]))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getIssue(w http.ResponseWriter, repo string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rp, ok := s.visibleLocked(repo)
	i, found := rp.issueLocked(ok, n)
	if !found {
		notFound(w)
		return
	}
	writeJSON(w, http.StatusOK, rp.issueJSON(repo, i))
}

func (r *repository) issueLocked(visible bool, n int) (Issue, bool) {
	if !visible {
		return Issue{}, false
	}
	i, ok := r.full[n]
	return i, ok
}

// ensureLabelsLocked creates the labels of names the repository lacks, as GitHub does when an
// issue names them.
func (r *repository) ensureLabelsLocked(names []string) []string {
	var out []string
	for _, n := range names {
		if k := r.find(n); k >= 0 {
			out = append(out, r.labels[k].Name)
			continue
		}
		r.labels = append(r.labels, Label{Name: n, Color: "ededed"})
		out = append(out, n)
	}
	return out
}

func (s *Server) createIssue(w http.ResponseWriter, repo string, body []byte) {
	var req struct {
		Title  string   `json:"title"`
		Body   string   `json:"body"`
		Labels []string `json:"labels"`
	}
	if err := json.Unmarshal(body, &req); err != nil || req.Title == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": "Validation Failed"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rp, ok := s.visibleLocked(repo)
	if !ok {
		notFound(w)
		return
	}
	n := 1
	for k := range rp.full {
		n = max(n, k+1)
	}
	for k := range rp.issues {
		n = max(n, k+1)
	}
	i := Issue{Number: n, Title: req.Title, Body: req.Body, User: issueAuthor, State: "open", Labels: rp.ensureLabelsLocked(req.Labels)}
	s.putIssueLocked(rp, i)
	writeJSON(w, http.StatusCreated, rp.issueJSON(repo, rp.full[n]))
}

func (s *Server) editIssue(w http.ResponseWriter, repo string, n int, body []byte) {
	var req struct {
		Title       *string   `json:"title"`
		Body        *string   `json:"body"`
		State       *string   `json:"state"`
		StateReason *string   `json:"state_reason"`
		Labels      *[]string `json:"labels"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"message": "Problems parsing JSON"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rp, ok := s.visibleLocked(repo)
	i, found := rp.issueLocked(ok, n)
	if !found {
		notFound(w)
		return
	}
	i = rp.withLabels(i)
	if req.Title != nil {
		i.Title = *req.Title
	}
	if req.Body != nil {
		i.Body = *req.Body
	}
	if req.State != nil {
		i.State = *req.State
		if i.State == "open" {
			i.StateReason = ""
		}
	}
	if req.StateReason != nil {
		i.StateReason = *req.StateReason
	}
	if req.Labels != nil {
		i.Labels = rp.ensureLabelsLocked(*req.Labels)
	}
	s.putIssueLocked(rp, i)
	writeJSON(w, http.StatusOK, rp.issueJSON(repo, rp.full[n]))
}
