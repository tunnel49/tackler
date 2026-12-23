package planrequeue_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planrequeue"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// For Scenario "The Plan runs that arrived after the Apply started are re-run" (spec
// requeue-plans), Decision 2 of openspec/changes/archive/2026-12-20-rerun-late-plans/design.md: the Apply run is read once,
// the finished Plan runs listed once, 100 a page, then each late one re-run.
func TestReadsTheApplyRunThenListsTheFinishedPlanRuns(t *testing.T) {
	api := githubapi.New(t)
	api.SetRun("tunnel49/tackler", githubapi.Run{ID: 17, Path: ".github/workflows/apply.yaml", Status: "in_progress", StartedAt: "2026-12-20T10:00:00Z"})
	api.SetRun("tunnel49/tackler", githubapi.Run{ID: 14, Path: ".github/workflows/plan.yaml", HeadBranch: "main", Status: "completed", Conclusion: "cancelled", CreatedAt: "2026-12-20T10:00:40Z"})
	env := []string{"GITHUB_REPOSITORY=tunnel49/tackler", "GITHUB_API_URL=" + api.URL(), "GITHUB_TOKEN=ghs_example", "GITHUB_RUN_ID=17"}
	if code := planrequeue.Main(nil, env, io.Discard, io.Discard); code != 0 {
		t.Fatalf("exit code %d", code)
	}
	var got []string
	for _, r := range api.Requests() {
		got = append(got, r.Method+" "+r.Path+"?"+r.Query)
	}
	want := []string{
		http.MethodGet + " /repos/tunnel49/tackler/actions/runs/17?",
		http.MethodGet + " /repos/tunnel49/tackler/actions/workflows/plan.yaml/runs?branch=main&status=completed&per_page=100",
		http.MethodPost + " /repos/tunnel49/tackler/actions/runs/14/rerun?",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("requests:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
