package githubprovider_test

import (
	"strings"
	"testing"
)

// Scenario: An issue type taken out is only forgotten
func TestAnIssueTypeTakenOutIsOnlyForgotten(t *testing.T) {
	api := issueTypeAPI(t)
	w := applied(newWorkDir(t, issueTypeConfiguration).at(api))
	task, _ := api.IssueTypeNamed("tunnel49", "Task")

	head, _, _ := strings.Cut(issueTypeConfiguration, `resource "github_issue_type"`)
	w.write(head)
	before := len(api.Requests())
	if out, code := w.tofu("apply", "-input=false", "-auto-approve", "-var=token=write-token"); code != 0 {
		t.Fatalf("the apply taking the type out exited %d, want 0:\n%s", code, out)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if got, ok := api.IssueTypeNamed("tunnel49", "Task"); !ok || got != task {
		t.Errorf("tunnel49 holds Task as %+v (found %v), want it as it was, %+v", got, ok, task)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_issue_type.task") {
		t.Errorf("the state still holds github_issue_type.task:\n%s", state)
	}
}
