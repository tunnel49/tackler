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

// Scenario: A new repository replaces the label
func TestANewRepositoryReplacesTheLabel(t *testing.T) {
	api := newAPI(t)
	api.SetRepo("tunnel49/loom")
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	w.write(strings.Replace(labelConfiguration, `repository  = "tackler"`, `repository  = "loom"`, 1))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=move", "-var=token=read-token")

	smoke := w.proposed("move")
	if len(smoke) != 1 || smoke[0].Address != "github_label.smoke" || !slices.Equal(smoke[0].Change.Actions, []string{"delete", "create"}) {
		t.Fatalf("the plan proposes %+v, want one replacement of github_label.smoke", smoke)
	}
	if got, want := smoke[0].Change.ReplacePaths, [][]any{{"repository"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("the replacement is forced by %v, want %v", got, want)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "move")

	written := writes(api.Requests()[before:])
	if len(written) != 2 {
		t.Fatalf("%d writes moving the label, want a deletion and a creation: %+v", len(written), written)
	}
	if d := written[0]; d.Method != http.MethodDelete || d.Path != "/repos/tunnel49/tackler/labels/tackler:smoke" || d.Token != "write-token" {
		t.Errorf("the first write was %s %s with token %q, want a DELETE of tackler:smoke in tunnel49/tackler with the apply's token", d.Method, d.Path, d.Token)
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(written[1].Body), &fields); err != nil {
		t.Fatalf("the second write's body %q is not a JSON object: %v", written[1].Body, err)
	}
	if c := written[1]; c.Method != http.MethodPost || c.Path != "/repos/tunnel49/loom/labels" || c.Token != "write-token" || fields["name"] != "tackler:smoke" {
		t.Errorf("the second write was %s %s %s with token %q, want a POST of tackler:smoke to tunnel49/loom with the apply's token", c.Method, c.Path, c.Body, c.Token)
	}

	for _, l := range api.Labels("tunnel49/tackler") {
		if strings.EqualFold(l.Name, "tackler:smoke") {
			t.Errorf("tunnel49/tackler still holds %+v, want no label tackler:smoke", l)
		}
	}
	want := []githubapi.Label{{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"}}
	if got := api.Labels("tunnel49/loom"); !reflect.DeepEqual(got, want) {
		t.Errorf("tunnel49/loom holds %+v, want %+v", got, want)
	}
}
