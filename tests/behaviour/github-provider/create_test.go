package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: A missing label is created
func TestAMissingLabelIsCreated(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	want := githubapi.Label{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"}
	if got := api.Labels("tunnel49/tackler"); !slices.Contains(got, want) {
		t.Errorf("tunnel49/tackler holds %+v, want %+v among them", got, want)
	}
	written := writes(api.Requests())
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var created struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal([]byte(written[0].Body), &created)
	if written[0].Method != http.MethodPost || written[0].Path != "/repos/tunnel49/tackler/labels" || created.Name != "tackler:smoke" {
		t.Errorf("the write was %s %s %s, want the creation of tackler:smoke in tunnel49/tackler", written[0].Method, written[0].Path, written[0].Body)
	}
}
