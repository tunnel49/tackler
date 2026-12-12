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

// Scenario: A label carries no mark of Tackler
func TestALabelCarriesNoMarkOfTackler(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	want := githubapi.Label{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"}
	var found []githubapi.Label
	for _, l := range api.Labels("tunnel49/tackler") {
		if strings.EqualFold(l.Name, want.Name) {
			found = append(found, l)
		}
	}
	if len(found) != 1 || found[0] != want {
		t.Errorf("tunnel49/tackler holds %+v for tackler:smoke, want exactly %+v", found, want)
	}

	var creations []githubapi.Request
	for _, r := range writes(api.Requests()) {
		if r.Method == http.MethodPost && r.Path == "/repos/tunnel49/tackler/labels" {
			creations = append(creations, r)
		}
	}
	if len(creations) != 1 {
		t.Fatalf("%d requests created a label, want exactly one: %+v", len(creations), creations)
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(creations[0].Body), &fields); err != nil {
		t.Fatalf("the creating request's body %q is not a JSON object: %v", creations[0].Body, err)
	}
	wantFields := map[string]any{"name": want.Name, "color": want.Color, "description": want.Description}
	if !reflect.DeepEqual(fields, wantFields) {
		t.Errorf("the creating request held %v, want exactly %v", fields, wantFields)
	}
}
