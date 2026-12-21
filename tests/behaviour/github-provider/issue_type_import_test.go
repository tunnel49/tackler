package githubprovider_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// issueTypeImport is the issue type configuration with an import block taking the type named
// name into github_issue_type.task.
func issueTypeImport(name string) string {
	return issueTypeConfiguration + `
import {
  to = github_issue_type.task
  id = "` + name + `"
}
`
}

// Scenario: An issue type is imported with no change
func TestAnIssueTypeIsImportedWithNoChange(t *testing.T) {
	api := issueTypeAPI(t)
	api.SetIssueType("tunnel49", githubapi.IssueType{Name: "Task", Color: "gray", Description: "A unit of work", Enabled: true})
	task, _ := api.IssueTypeNamed("tunnel49", "Task")
	w := newWorkDir(t, issueTypeImport("Task")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_issue_type.task" ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "Task" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of Task into github_issue_type.task with no other change", changes)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	want := map[string]any{"id": task.NodeID, "name": "Task", "color": "gray", "description": "A unit of work", "enabled": true}
	if got := w.stateValues("github_issue_type.task"); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records github_issue_type.task as %v, want %v", got, want)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

// Scenario: An import of a missing issue type fails
func TestAnImportOfAMissingIssueTypeFails(t *testing.T) {
	api := issueTypeAPI(t)
	w := newWorkDir(t, issueTypeImport("Task")).at(api)
	w.must("init", "-input=false")
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want it to fail:\n%s", out)
	}
	flat := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(flat, "Task") || !strings.Contains(flat, "tunnel49") {
		t.Errorf("the plan's output doesn't name Task and tunnel49:\n%s", out)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_issue_type") {
		t.Errorf("the state holds a github_issue_type:\n%s", state)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}
