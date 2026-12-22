package planrequeue

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/ghanswer"
)

// Timeout bounds each request to GitHub.
const Timeout = 30 * time.Second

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
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	StartedAt time.Time `json:"run_started_at"`
}

// started is when the latest attempt of run id started.
func (c client) started(id string) (time.Time, error) {
	what := "can't read when Setup · Apply run " + id + " started"
	resp, err := c.do(http.MethodGet, "/repos/"+c.repo+"/actions/runs/"+id)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: %w", what, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return time.Time{}, refused(what, resp)
	}
	var r run
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return time.Time{}, fmt.Errorf("%s: GitHub's answer can't be read: %w", what, err)
	}
	if r.StartedAt.IsZero() {
		return time.Time{}, fmt.Errorf("%s: GitHub's answer has no run_started_at", what)
	}
	return r.StartedAt, nil
}

// finishedPlans lists main's Plan runs that have finished, whatever their conclusion. A run on
// another branch is a pull request's check, which an Apply leaves alone.
func (c client) finishedPlans() ([]run, error) {
	what := "can't list the finished Setup · Plan runs"
	resp, err := c.do(http.MethodGet, "/repos/"+c.repo+"/actions/workflows/plan.yaml/runs?branch=main&status=completed&per_page=100")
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

// rerun asks GitHub to re-run run id with the commit and inputs it had.
func (c client) rerun(id int64) error {
	what := "can't re-run Setup · Plan run " + strconv.FormatInt(id, 10)
	resp, err := c.do(http.MethodPost, "/repos/"+c.repo+"/actions/runs/"+strconv.FormatInt(id, 10)+"/rerun")
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return refused(what, resp)
	}
	return nil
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
