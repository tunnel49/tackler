package githubprovider_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: Other issue types are left alone
func TestOtherIssueTypesAreLeftAlone(t *testing.T) {
	api := issueTypeAPI(t)
	bug, _ := api.IssueTypeNamed("tunnel49", "Bug")
	feature, _ := api.IssueTypeNamed("tunnel49", "Feature")
	w := newWorkDir(t, issueTypeConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-refresh=true", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")

	for _, r := range writes(api.Requests()) {
		for _, other := range []githubapi.IssueType{bug, feature} {
			if strings.Contains(r.Body, other.NodeID) || strings.Contains(r.Body, `"`+other.Name+`"`) {
				t.Errorf("the write %s %s %s names %s", r.Method, r.Path, r.Body, other.Name)
			}
		}
	}
	for _, want := range []githubapi.IssueType{bug, feature} {
		if got, _ := api.IssueTypeNamed("tunnel49", want.Name); got != want {
			t.Errorf("%s is %+v, want it unchanged, %+v", want.Name, got, want)
		}
	}
	if got := api.IssueTypeOf("tunnel49/tackler", 1); got != "Bug" {
		t.Errorf("issue 1 has the type %q, want Bug still", got)
	}
}
