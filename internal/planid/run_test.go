package planid_test

// Unit tests of the run check and of the request that reads the run (design.md Decision 6;
// tasks.md 2.4).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/planid"
)

const (
	commit    = "aaaabbbbccccddddeeeeffff0000111122223333"
	otherTree = "2222333344445555666677778888999900001111"
)

func goodRun() planid.Run {
	r := planid.Run{ID: "555", Path: ".github/workflows/plan.yaml", HeadBranch: "main",
		Event: "push", Status: "completed", Conclusion: "success"}
	r.Repository.FullName = "tunnel49/tackler"
	r.HeadCommit.TreeID = tree1
	return r
}

// Scenario: An acceptable run is accepted; A run started by hand is accepted
func TestCheckRunAcceptsAMergeOrAHandStartedRun(t *testing.T) {
	for _, event := range []string{"push", "workflow_dispatch"} {
		r := goodRun()
		r.Event = event
		if err := planid.CheckRun(r, planid.ID{Branch: r.HeadBranch, Run: "555"}, "tunnel49/tackler", tree1); err != nil {
			t.Errorf("%s: %v", event, err)
		}
	}
}

// Scenario: The plan ID names another branch than the run's
func TestCheckRunRefusesAnotherBranch(t *testing.T) {
	r := goodRun()
	r.Status = "in_progress" // a later check
	err := planid.CheckRun(r, planid.ID{Branch: "feature", Run: "555"}, "tunnel49/tackler", tree1)
	if want := "plan run 555 is of branch main, not feature: give the plan ID as the Plan run's page shows it"; err == nil || err.Error() != want {
		t.Errorf("got %v, want %s", err, want)
	}
}

// Scenarios of "Each way a Plan run is unacceptable is refused with its own message"
func TestCheckRunRefusesInOrder(t *testing.T) {
	// Each step breaks one more field, so the message must be the first broken check's.
	steps := []struct {
		breakIt func(*planid.Run)
		want    string
	}{
		{func(r *planid.Run) { r.HeadBranch, r.HeadCommit.TreeID = "feature", otherTree },
			"main has other files than plan run 555 planned on branch feature (planned 222233334444, main now has bbbbccccdddd): merge the branch first, or start Setup · Plan on main and apply its plan ID"},
		{func(r *planid.Run) { r.HeadBranch = "main" },
			"main has other files than plan run 555 planned (planned 222233334444, main now has bbbbccccdddd): run Setup · Plan again and apply its new plan ID"},
		{func(r *planid.Run) { r.HeadCommit.TreeID = "" }, "can't read plan run 555 (the answer names no tree for its commit)"},
		{func(r *planid.Run) { r.Conclusion = "failure" }, "run 555 did not succeed (failure)"},
		{func(r *planid.Run) { r.Status = "in_progress" }, "run 555 has not finished (in_progress)"},
		{func(r *planid.Run) { r.Event = "schedule" }, "run 555 was not started by a push, the merge queue or by hand (schedule)"},
		{func(r *planid.Run) { r.Path = ".github/workflows/apply.yaml" }, "run 555 is not a Plan run (.github/workflows/apply.yaml)"},
		{func(r *planid.Run) { r.Repository.FullName = "tunnel49/other" }, "run 555 is of tunnel49/other, not tunnel49/tackler"},
	}
	r := goodRun()
	for _, s := range steps {
		s.breakIt(&r)
		err := planid.CheckRun(r, planid.ID{Branch: r.HeadBranch, Run: "555"}, "tunnel49/tackler", tree1)
		if err == nil || err.Error() != s.want {
			t.Errorf("got %v, want %s", err, s.want)
		}
	}
}

// Scenario: Only the plan ID's run is read
func TestFetchRunRequest(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		_, _ = w.Write([]byte(`{"id":555,"path":".github/workflows/plan.yaml","head_branch":"main","head_sha":"` + commit +
			`","head_commit":{"id":"` + commit + `","tree_id":"` + tree1 + `"},"event":"push","status":"completed","conclusion":"success","repository":{"full_name":"tunnel49/tackler"}}`))
	}))
	defer srv.Close()
	run, err := planid.Client{APIURL: srv.URL, Token: "ghs_example"}.Run("tunnel49/tackler", "555")
	if err != nil {
		t.Fatal(err)
	}
	if run != goodRun() {
		t.Errorf("run %+v", run)
	}
	if got.Method != http.MethodGet || got.URL.Path != "/repos/tunnel49/tackler/actions/runs/555" || got.URL.RawQuery != "" {
		t.Errorf("request %s %s", got.Method, got.URL)
	}
	for h, want := range map[string]string{
		"Authorization":        "Bearer ghs_example",
		"Accept":               "application/vnd.github+json",
		"X-Github-Api-Version": "2022-11-28",
	} {
		if v := got.Header.Get(h); v != want {
			t.Errorf("%s: %q, want %q", h, v, want)
		}
	}
}

// Scenario: The run is not found; GitHub can't be read
func TestFetchRunAnswers(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		want   string
	}{
		"not found":     {404, `{"message":"Not Found"}`, "plan run 555 not found in tunnel49/tackler"},
		"server error":  {500, `{"message":"Server Error"}`, "can't read plan run 555 (GitHub answered 500: Server Error)"},
		"forbidden":     {403, ``, "can't read plan run 555 (GitHub answered 403 with an empty body)"},
		"not JSON":      {200, `<html>`, "can't read plan run 555 (not JSON)"},
		"not a run":     {200, `{"message":"hello"}`, "can't read plan run 555 (the answer is not run 555)"},
		"another run":   {200, `{"id":556}`, "can't read plan run 555 (the answer is not run 555)"},
		"trailing junk": {200, `{"id":555} x`, "can't read plan run 555 (not JSON)"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			_, err := planid.Client{APIURL: srv.URL, Token: "t"}.Run("tunnel49/tackler", "555")
			if err == nil || err.Error() != tc.want {
				t.Errorf("got %v, want %s", err, tc.want)
			}
		})
	}
}

// Scenario: Only the plan ID's run is read (a redirect could send the token elsewhere)
func TestFetchRunFollowsNoRedirect(t *testing.T) {
	followed := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { followed = true }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+r.URL.Path, http.StatusFound)
	}))
	defer srv.Close()
	_, err := planid.Client{APIURL: srv.URL, Token: "t"}.Run("tunnel49/tackler", "555")
	if followed || err == nil || !strings.HasPrefix(err.Error(), "can't read plan run 555 (GitHub answered 302") {
		t.Errorf("followed %v, err %v", followed, err)
	}
}

// Scenario: GitHub can't be read
func TestFetchRunTimesOut(t *testing.T) {
	if planid.Timeout != 30*time.Second {
		t.Errorf("Timeout = %v, want 30s", planid.Timeout)
	}
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	start := time.Now()
	_, err := planid.Client{APIURL: srv.URL, Token: "t", Timeout: 100 * time.Millisecond}.Run("tunnel49/tackler", "555")
	if err == nil || !strings.HasPrefix(err.Error(), "can't read plan run 555 (") || time.Since(start) > 5*time.Second {
		t.Errorf("err %v after %v", err, time.Since(start))
	}
	if strings.Contains(err.Error(), "\n") {
		t.Errorf("message has a line break: %q", err)
	}
}
