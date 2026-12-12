package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: A new name renames the label in place
func TestANewNameRenamesTheLabelInPlace(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	api.LabelIssue("tunnel49/tackler", 1, "tackler:smoke")
	// Only the name changes: the resource keeps its address, so no moved block is involved.
	w.write(strings.Replace(labelConfiguration, `name        = "tackler:smoke"`, `name        = "tackler:proof"`, 1))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=rename", "-var=token=read-token")

	smoke := w.proposed("rename")
	if len(smoke) != 1 || smoke[0].Address != "github_label.smoke" || !slices.Equal(smoke[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one in-place update of github_label.smoke, not a replacement", smoke)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "rename")

	written := writes(api.Requests()[before:])
	if len(written) != 1 {
		t.Fatalf("%d writes renaming the label, want exactly one: %+v", len(written), written)
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(written[0].Body), &fields); err != nil {
		t.Fatalf("the write's body %q is not a JSON object: %v", written[0].Body, err)
	}
	if written[0].Method != http.MethodPatch || written[0].Path != "/repos/tunnel49/tackler/labels/tackler:smoke" || !reflect.DeepEqual(fields, map[string]any{"new_name": "tackler:proof"}) {
		t.Errorf("the write was %s %s %s, want a PATCH of tackler:smoke holding new_name tackler:proof and no other attribute", written[0].Method, written[0].Path, written[0].Body)
	}
	if got, want := api.IssueLabels("tunnel49/tackler", 1), []string{"bug", "tackler:proof"}; !reflect.DeepEqual(got, want) {
		t.Errorf("issue 1 carries %v, want %v", got, want)
	}
	want := githubapi.Label{Name: "tackler:proof", Color: "0e8a16", Description: "Proves the path"}
	got := api.Labels("tunnel49/tackler")
	if !slices.Contains(got, want) {
		t.Errorf("tunnel49/tackler holds %+v, want %+v among them", got, want)
	}
	for _, l := range got {
		if strings.EqualFold(l.Name, "tackler:smoke") {
			t.Errorf("tunnel49/tackler still holds %+v, want no label tackler:smoke", l)
		}
	}
}
