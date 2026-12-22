package plancancel

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/ghanswer"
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

// planRuns lists main's Plan runs whose status is status. A run on another branch is a pull
// request's check, which an Apply leaves alone.
func (c client) planRuns(status string) ([]run, error) {
	what := "can't list the Setup · Plan runs that are " + status
	resp, err := c.do(http.MethodGet, "/repos/"+c.repo+"/actions/workflows/plan.yaml/runs?branch=main&status="+url.QueryEscape(status)+"&per_page=100")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, refused(what, resp)
	}
	var answer struct {
		WorkflowRuns []run `json:"workflow_runs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return nil, fmt.Errorf("%s: GitHub's answer can't be read: %w", what, err)
	}
	return answer.WorkflowRuns, nil
}

// cancel asks GitHub to cancel run id, and reports whether the run had already finished
// (GitHub's 409).
func (c client) cancel(id int64) (finished bool, err error) {
	what := "can't cancel Setup · Plan run " + strconv.FormatInt(id, 10)
	resp, err := c.do(http.MethodPost, "/repos/"+c.repo+"/actions/runs/"+strconv.FormatInt(id, 10)+"/cancel")
	if err != nil {
		return false, fmt.Errorf("%s: %w", what, err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusAccepted:
		return false, nil
	case http.StatusConflict:
		return true, nil
	}
	return false, refused(what, resp)
}

// refused is GitHub's error answer resp, with what couldn't be done.
func refused(what string, resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	return fmt.Errorf("%s: GitHub answered %s", what, ghanswer.Message(resp.StatusCode, body))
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
