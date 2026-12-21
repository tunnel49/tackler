package githubprovider_test

import "testing"

// Scenario: A matching issue type is left as it is
func TestAMatchingIssueTypeIsLeftAsItIs(t *testing.T) {
	api := issueTypeAPI(t)
	w := applied(newWorkDir(t, issueTypeConfiguration).at(api))

	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	if proposed := w.proposed("again"); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
}
