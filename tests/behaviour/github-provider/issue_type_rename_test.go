package githubprovider_test

import (
	"slices"
	"testing"
)

// Scenario: A new name renames the issue type in place
func TestANewNameRenamesTheIssueTypeInPlace(t *testing.T) {
	api := issueTypeAPI(t)
	w := applied(newWorkDir(t, issueTypeConfiguration).at(api))
	api.TypeIssue("tunnel49/tackler", 1, "Task")
	task, _ := api.IssueTypeNamed("tunnel49", "Task")

	w.write(issueTypeFor("Chore", "gray"))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=rename", "-var=token=read-token")
	proposed := w.proposed("rename")
	if len(proposed) != 1 || proposed[0].Address != "github_issue_type.task" || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one update in place of github_issue_type.task", proposed)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "rename")
	onlyIssueTypeFields(t, writes(api.Requests()[before:]), task.NodeID, map[string]any{"name": "Chore"})
	if got := api.IssueTypeOf("tunnel49/tackler", 1); got != "Chore" {
		t.Errorf("issue 1 has the type %q, want Chore", got)
	}
	if _, ok := api.IssueTypeNamed("tunnel49", "Task"); ok {
		t.Error("tunnel49 still has an issue type Task")
	}
}
