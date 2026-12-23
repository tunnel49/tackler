package githubapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// listed are the IDs in a list of workflow runs.
func listed(t *testing.T, body string) []int64 {
	t.Helper()
	var got struct {
		TotalCount   int `json:"total_count"`
		WorkflowRuns []struct {
			ID     int64  `json:"id"`
			Status string `json:"status"`
		} `json:"workflow_runs"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("body is not JSON: %v\n%s", err, body)
	}
	if got.TotalCount != len(got.WorkflowRuns) {
		t.Errorf("total_count %d for %d runs", got.TotalCount, len(got.WorkflowRuns))
	}
	var ids []int64
	for _, r := range got.WorkflowRuns {
		ids = append(ids, r.ID)
	}
	return ids
}

// For Scenario "Unfinished Plan runs are cancelled" (spec cancel-plans): a workflow's runs are
// listed by status, and a run is cancelled once.
func TestListsAWorkflowsRunsByStatusAndCancelsOne(t *testing.T) {
	api := githubapi.New(t)
	const repo = "tunnel49/tackler"
	plan := func(id int64, status string) githubapi.Run {
		return githubapi.Run{ID: id, Path: ".github/workflows/plan.yaml", Status: status}
	}
	api.SetRun(repo, plan(12, "queued"))
	api.SetRun(repo, plan(13, "queued"))
	api.SetRun(repo, plan(15, "in_progress"))
	api.SetRun(repo, plan(16, "completed"))
	api.SetRun(repo, githubapi.Run{ID: 17, Path: ".github/workflows/apply.yaml", Status: "queued"})
	api.SetRun("tunnel49/other", plan(18, "queued"))

	list := api.URL() + "/repos/tunnel49/tackler/actions/workflows/plan.yaml/runs?status="
	code, body := get(t, list+"queued&per_page=100", "ghs_example")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	if got := listed(t, body); len(got) != 2 || got[0] != 12 || got[1] != 13 {
		t.Errorf("queued Plan runs = %v, want [12 13]", got)
	}

	// For Scenario "Another branch's Plan run is left alone": and by branch.
	branch := plan(19, "in_progress")
	branch.HeadBranch = "feature"
	api.SetRun(repo, branch)
	if _, body = get(t, list+"in_progress&branch=feature", ""); len(listed(t, body)) != 1 || listed(t, body)[0] != 19 {
		t.Errorf("Plan runs in progress on branch feature: %s; want 19 only", body)
	}

	code, body = post(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/12/cancel", "ghs_example", "")
	if code != http.StatusAccepted {
		t.Fatalf("cancel: status = %d, body %s", code, body)
	}
	if _, body = get(t, list+"queued", ""); len(listed(t, body)) != 1 {
		t.Errorf("after the cancel, queued Plan runs: %s", body)
	}
	if _, body = get(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/12", ""); !strings.Contains(body, `"conclusion":"cancelled"`) {
		t.Errorf("run 12 after the cancel: %s", body)
	}
	if code, body = post(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/16/cancel", "ghs_example", ""); code != http.StatusConflict || !strings.Contains(body, "Cannot cancel a workflow run that is completed.") {
		t.Errorf("cancel of a completed run: status %d, body %s; want 409", code, body)
	}
	if code, _ = post(t, api.URL()+"/repos/tunnel49/tackler/actions/runs/99/cancel", "ghs_example", ""); code != http.StatusNotFound {
		t.Errorf("cancel of an unknown run: status %d, want 404", code)
	}
}
