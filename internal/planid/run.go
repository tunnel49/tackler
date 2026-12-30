package planid

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/tunnel49/tackler/internal/ghanswer"
	"io"
	"net/http"
	"strings"
	"time"
)

// Timeout bounds the read of a run.
const Timeout = 30 * time.Second

// planWorkflow is the Plan workflow's path, as GitHub names a run's workflow.
const planWorkflow = ".github/workflows/plan.yaml"

// Run is a workflow run as GitHub's REST API returns it, reduced to what the check reads.
type Run struct {
	ID         json.Number `json:"id"`
	Path       string      `json:"path"`
	HeadBranch string      `json:"head_branch"`
	Event      string      `json:"event"`
	Status     string      `json:"status"`
	Conclusion string      `json:"conclusion"`
	// HeadCommit is the commit the run is of. GitHub names its tree, so a run can't claim another.
	HeadCommit struct {
		TreeID string `json:"tree_id"`
	} `json:"head_commit"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

// CheckRun checks that r, as GitHub returned it, is the acceptable Plan run of repo that id names
// and that it planned the files of the git tree, on whatever branch, and refuses at the first check that
// fails. A pull_request run is refused: its workflow comes from a merge commit with the pull
// request's base, which GitHub's record of the run doesn't name. A merge_group run is of the very
// commit that the merge queue makes main.
func CheckRun(r Run, id ID, repo, tree string) error {
	n := id.Run
	switch {
	case r.Repository.FullName != repo:
		return fmt.Errorf("run %s is of %s, not %s", n, r.Repository.FullName, repo)
	case r.Path != planWorkflow:
		return fmt.Errorf("run %s is not a Plan run (%s)", n, r.Path)
	case r.Event != "push" && r.Event != "merge_group" && r.Event != "workflow_dispatch":
		return fmt.Errorf("run %s was not started by a push, the merge queue or by hand (%s)", n, r.Event)
	case r.HeadBranch != id.Branch:
		return fmt.Errorf("plan run %s is of branch %s, not %s: give the plan ID as the Plan run's page shows it", n, r.HeadBranch, id.Branch)
	case r.Status != "completed":
		return fmt.Errorf("run %s has not finished (%s)", n, r.Status)
	case r.Conclusion != "success":
		return fmt.Errorf("run %s did not succeed (%s)", n, r.Conclusion)
	case r.HeadCommit.TreeID == "":
		return fmt.Errorf("can't read plan run %s (the answer names no tree for its commit)", n)
	case r.HeadCommit.TreeID != tree && r.HeadBranch != "main":
		return fmt.Errorf("main has other files than plan run %s planned on branch %s (planned %s, main now has %s): merge the branch first, or start Setup · Plan on main and apply its plan ID",
			n, r.HeadBranch, Short(r.HeadCommit.TreeID), Short(tree))
	case r.HeadCommit.TreeID != tree:
		return fmt.Errorf("main has other files than plan run %s planned (planned %s, main now has %s): run Setup · Plan again and apply its new plan ID",
			n, Short(r.HeadCommit.TreeID), Short(tree))
	}
	return nil
}

// Client reads runs from GitHub's REST API at APIURL with Token.
type Client struct {
	APIURL, Token string
	// Timeout bounds the request; zero means the package's Timeout.
	Timeout time.Duration
}

// Run reads run n of repo. It follows no redirect, and its errors carry the status or the
// cause, never the answer's body.
func (c Client) Run(repo, n string) (Run, error) {
	cantRead := func(cause string) (Run, error) {
		return Run{}, fmt.Errorf("can't read plan run %s (%s)", n, cause)
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = Timeout
	}
	client := &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequest(http.MethodGet, strings.TrimSuffix(c.APIURL, "/")+"/repos/"+repo+"/actions/runs/"+n, nil)
	if err != nil {
		return cantRead(oneLine(err))
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := client.Do(req)
	if err != nil {
		return cantRead(oneLine(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Run{}, fmt.Errorf("plan run %s not found in %s", n, repo)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return cantRead("GitHub answered " + ghanswer.Message(resp.StatusCode, body))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return cantRead(oneLine(err))
	}
	var r Run
	if err := json.Unmarshal(body, &r); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			return cantRead("not JSON")
		}
		return cantRead("the answer is not run " + n)
	}
	if r.ID.String() != n {
		return cantRead("the answer is not run " + n)
	}
	return r, nil
}

// oneLine is err's message on one line.
func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}
