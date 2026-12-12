package githubprovider_test

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: A label taken out of the configuration is deleted
func TestALabelTakenOutOfTheConfigurationIsDeleted(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	withoutSmoke, _, found := strings.Cut(labelConfiguration, `resource "github_label" "smoke"`)
	if !found {
		t.Fatal("the label configuration holds no github_label.smoke to take out")
	}
	w.write(withoutSmoke)
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=removal", "-var=token=read-token")
	proposed := w.proposed("removal")
	if len(proposed) != 1 || proposed[0].Address != "github_label.smoke" || !slices.Equal(proposed[0].Change.Actions, []string{"delete"}) {
		t.Fatalf("the plan proposes %+v, want to delete github_label.smoke", proposed)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "removal")

	written := writes(api.Requests()[before:])
	if len(written) != 1 {
		t.Fatalf("%d writes taking the label out, want exactly one deletion: %+v", len(written), written)
	}
	if d := written[0]; d.Method != http.MethodDelete || d.Path != "/repos/tunnel49/tackler/labels/tackler:smoke" || d.Token != "write-token" {
		t.Errorf("the write was %s %s with token %q, want a DELETE of tackler:smoke in tunnel49/tackler with the apply's token", d.Method, d.Path, d.Token)
	}

	want := []githubapi.Label{{Name: "bug", Color: "d73a4a"}, {Name: "loom:working", Color: "fbca04"}}
	if got := api.Labels("tunnel49/tackler"); !reflect.DeepEqual(got, want) {
		t.Errorf("tunnel49/tackler holds %+v, want %+v: tackler:smoke gone, bug and loom:working unchanged", got, want)
	}
	if got, want := api.IssueLabels("tunnel49/tackler", 1), []string{"bug"}; !reflect.DeepEqual(got, want) {
		t.Errorf("issue 1 carries %v, want %v", got, want)
	}
}
