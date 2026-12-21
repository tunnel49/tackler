package githubprovider_test

import (
	"slices"
	"testing"
)

// Scenario: An issue type deleted outside Tackler is created again
func TestAnIssueTypeDeletedOutsideTacklerIsCreatedAgain(t *testing.T) {
	api := issueTypeAPI(t)
	w := applied(newWorkDir(t, issueTypeConfiguration).at(api))
	api.DeleteIssueType("tunnel49", "Task")

	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	proposed := w.proposed("again")
	if len(proposed) != 1 || proposed[0].Address != "github_issue_type.task" || !slices.Equal(proposed[0].Change.Actions, []string{"create"}) {
		t.Fatalf("the plan proposes %+v, want to create github_issue_type.task", proposed)
	}
}
