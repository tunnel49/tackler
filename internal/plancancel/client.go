package plancancel

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Timeout bounds each request to GitHub.
const Timeout = 30 * time.Second

// unfinished are the statuses of a run that hasn't finished.
var unfinished = []string{"requested", "queued", "waiting", "pending", "in_progress"}

// client calls GitHub's REST API at api for repo with token.
type client struct {
	api, repo, token string
	http             *http.Client
}

func newClient(api, repo, token string) client {
	return client{
		api: strings.TrimSuffix(api, "/"), repo: repo, token: token,
		http: &http.Client{
			Timeout:       Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// run is one workflow run, reduced to what the command reads.
type run struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
}

// planRuns lists the Plan runs whose status is status.
func (c client) planRuns(status string) ([]run, error) {
	resp, err := c.do(http.MethodGet, "/repos/"+c.repo+"/actions/workflows/plan.yaml/runs?status="+url.QueryEscape(status)+"&per_page=100")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var answer struct {
		WorkflowRuns []run `json:"workflow_runs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return nil, err
	}
	return answer.WorkflowRuns, nil
}

// cancel asks GitHub to cancel run id, and reports whether the run had already finished
// (GitHub's 409).
func (c client) cancel(id int64) (finished bool, err error) {
	resp, err := c.do(http.MethodPost, "/repos/"+c.repo+"/actions/runs/"+strconv.FormatInt(id, 10)+"/cancel")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusConflict, nil
}

func (c client) do(method, path string) (*http.Response, error) {
	req, err := http.NewRequest(method, c.api+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	return c.http.Do(req)
}
