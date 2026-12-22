package githubapi

import (
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The workflow run paths: a workflow's runs listed by status or conclusion and by branch, as GitHub lists
// GET /repos/{owner}/{repo}/actions/workflows/{file}/runs?status=…&branch=…; a run's cancel,
// POST /repos/{owner}/{repo}/actions/runs/{id}/cancel, answered 202 and the run completed and
// cancelled, or 409 for a run that has already completed; and a run's re-run,
// POST /repos/{owner}/{repo}/actions/runs/{id}/rerun, answered 201 and the run queued again, or
// 403 for a run that hasn't completed.
var (
	workflowRunsPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/actions/workflows/([^/]+)/runs$`)
	cancelPath       = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/actions/runs/([0-9]+)/cancel$`)
	rerunPath        = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/actions/runs/([0-9]+)/rerun$`)
)

// serveWorkflowRuns answers the workflow run paths, and reports whether r was one.
func (s *Server) serveWorkflowRuns(w http.ResponseWriter, r *http.Request) bool {
	if m := workflowRunsPath.FindStringSubmatch(r.URL.Path); m != nil {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		s.listWorkflowRuns(w, m[1], ".github/workflows/"+m[2], r.URL.Query().Get("status"), r.URL.Query().Get("branch"))
		return true
	}
	if m := cancelPath.FindStringSubmatch(r.URL.Path); m != nil {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		s.cancelRun(w, m[1]+"/"+m[2])
		return true
	}
	if m := rerunPath.FindStringSubmatch(r.URL.Path); m != nil {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		s.rerunRun(w, m[1]+"/"+m[2])
		return true
	}
	return false
}

func (s *Server) listWorkflowRuns(w http.ResponseWriter, repo, path, status, branch string) {
	s.mu.Lock()
	var runs []Run
	for key, run := range s.runs {
		if strings.HasPrefix(key, repo+"/") && !strings.Contains(strings.TrimPrefix(key, repo+"/"), "/") &&
			run.Path == path && (branch == "" || run.HeadBranch == branch) && (status == "" || run.Status == status || run.Conclusion == status) {
			runs = append(runs, run)
		}
	}
	s.mu.Unlock()
	sort.Slice(runs, func(i, j int) bool { return runs[i].ID < runs[j].ID })
	body := `{"total_count":` + strconv.Itoa(len(runs)) + `,"workflow_runs":[`
	for i, run := range runs {
		if i > 0 {
			body += ","
		}
		body += runJSON(repo, run)
	}
	body += "]}"
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(body))
}

func (s *Server) cancelRun(w http.ResponseWriter, key string) {
	s.mu.Lock()
	run, ok := s.runs[key]
	finished := run.Status == "completed"
	if ok && !finished {
		run.Status, run.Conclusion = "completed", "cancelled"
		s.runs[key] = run
	}
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch {
	case !ok:
		notFound(w)
	case finished:
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"message":"Cannot cancel a workflow run that is completed.","documentation_url":"https://docs.github.com/rest/actions/workflow-runs#cancel-a-workflow-run","status":"409"}`))
	default:
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("{}"))
	}
}

func (s *Server) rerunRun(w http.ResponseWriter, key string) {
	s.mu.Lock()
	run, ok := s.runs[key]
	finished := run.Status == "completed"
	if ok && finished {
		run.Status, run.Conclusion = "queued", ""
		s.runs[key] = run
	}
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch {
	case !ok:
		notFound(w)
	case !finished:
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"This workflow is already running","documentation_url":"https://docs.github.com/rest/actions/workflow-runs#re-run-a-workflow","status":"403"}`))
	default:
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("{}"))
	}
}
