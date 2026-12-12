package githubprovider_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: Other labels are left alone
func TestOtherLabelsAreLeftAlone(t *testing.T) {
	api := newAPI(t)
	// A label sharing the configured label's prefix is no more Tackler's than bug is.
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "tackler:other", Color: "000000", Description: "Not configured"})
	others := []githubapi.Label{
		{Name: "bug", Color: "d73a4a"},
		{Name: "loom:working", Color: "fbca04"},
		{Name: "tackler:other", Color: "000000", Description: "Not configured"},
	}
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-refresh=true", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token")
	if code != 0 {
		t.Errorf("the second plan reading the live objects exited %d, want 0 (no change):\n%s", code, out)
	}

	for _, r := range api.Requests() {
		for _, l := range others {
			if names(r, l.Name) {
				t.Errorf("%s %s?%s %s names %s, want no request naming a label outside the configuration", r.Method, r.Path, r.Query, r.Body, l.Name)
			}
		}
	}
	got := api.Labels("tunnel49/tackler")
	for _, l := range others {
		if !slices.Contains(got, l) {
			t.Errorf("tunnel49/tackler holds %+v, want %+v unchanged among them", got, l)
		}
	}
	if !slices.Contains(got, githubapi.Label{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"}) {
		t.Errorf("tunnel49/tackler holds %+v, want tackler:smoke as configured among them", got)
	}
	if got, want := api.IssueLabels("tunnel49/tackler", 1), []string{"bug"}; !reflect.DeepEqual(got, want) {
		t.Errorf("issue 1 carries %v, want %v", got, want)
	}
}

// names reports whether the request names the label: as a segment of its path, or in its
// query or body. Names are compared without case, as GitHub does.
func names(r githubapi.Request, label string) bool {
	for _, seg := range strings.Split(r.Path, "/") {
		if strings.EqualFold(seg, label) {
			return true
		}
	}
	label = strings.ToLower(label)
	return strings.Contains(strings.ToLower(r.Query), label) ||
		strings.Contains(strings.ToLower(r.Body), label)
}
