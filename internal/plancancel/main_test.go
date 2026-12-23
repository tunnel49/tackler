package plancancel_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/plancancel"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// For Scenario "Unfinished Plan runs are cancelled" (spec cancel-plans), Decision 2 of
// openspec/changes/archive/2026-12-14-apply-cancels-plan/design.md: the Plan runs are listed
// once per unfinished status, 100 a page, before each status's cancels.
func TestListsPlanRunsOncePerUnfinishedStatus(t *testing.T) {
	api := githubapi.New(t)
	api.SetRun("tunnel49/tackler", githubapi.Run{ID: 12, Path: ".github/workflows/plan.yaml", HeadBranch: "main", Status: "queued"})
	env := []string{"GITHUB_REPOSITORY=tunnel49/tackler", "GITHUB_API_URL=" + api.URL(), "GITHUB_TOKEN=ghs_example"}
	if code := plancancel.Main(nil, env, io.Discard, io.Discard); code != 0 {
		t.Fatalf("exit code %d", code)
	}
	var got []string
	for _, r := range api.Requests() {
		got = append(got, r.Method+" "+r.Path+"?"+r.Query)
	}
	list := http.MethodGet + " /repos/tunnel49/tackler/actions/workflows/plan.yaml/runs?branch=main&status="
	want := []string{
		list + "requested&per_page=100",
		list + "queued&per_page=100",
		http.MethodPost + " /repos/tunnel49/tackler/actions/runs/12/cancel?",
		list + "waiting&per_page=100",
		list + "pending&per_page=100",
		list + "in_progress&per_page=100",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("requests:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
