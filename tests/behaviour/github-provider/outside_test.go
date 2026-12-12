package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"sort"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// changed are the attributes a change sets to another or an unknown value, sorted.
func (c planChange) changed() []string {
	var names []string
	for name, after := range c.Change.After {
		if !reflect.DeepEqual(c.Change.Before[name], after) {
			names = append(names, name)
		}
	}
	for name, before := range c.Change.Before {
		if _, ok := c.Change.After[name]; !ok && before != nil {
			names = append(names, name)
		}
	}
	for name, unknown := range c.Change.AfterUnknown {
		if unknown == true && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// Scenario: A label changed outside Tackler is set back
func TestALabelChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "tackler:smoke", Color: "ff0000", Description: "Proves the path"})
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")

	var smoke []planChange
	for _, c := range w.changes("drift") {
		if !slices.Equal(c.Change.Actions, []string{"no-op"}) {
			smoke = append(smoke, c)
		}
	}
	if len(smoke) != 1 || smoke[0].Address != "github_label.smoke" || !slices.Equal(smoke[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one in-place update of github_label.smoke", smoke)
	}
	if got := smoke[0].changed(); !slices.Equal(got, []string{"color"}) {
		t.Errorf("the update changes %v, want color only (before %v, after %v)", got, smoke[0].Change.Before, smoke[0].Change.After)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "drift")

	written := writes(api.Requests()[before:])
	if len(written) != 1 {
		t.Fatalf("%d writes setting the label back, want exactly one: %+v", len(written), written)
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(written[0].Body), &fields); err != nil {
		t.Fatalf("the write's body %q is not a JSON object: %v", written[0].Body, err)
	}
	if written[0].Method != http.MethodPatch || written[0].Path != "/repos/tunnel49/tackler/labels/tackler:smoke" || !reflect.DeepEqual(fields, map[string]any{"color": "0e8a16"}) {
		t.Errorf("the write was %s %s %s, want a PATCH of tackler:smoke holding the colour 0e8a16 and no other attribute", written[0].Method, written[0].Path, written[0].Body)
	}
	want := githubapi.Label{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"}
	if got := api.Labels("tunnel49/tackler"); !slices.Contains(got, want) {
		t.Errorf("tunnel49/tackler holds %+v, want %+v among them", got, want)
	}
}

// Scenario: A label changed outside Tackler is set back
func TestALabelChangedOutsideTacklerIsSetBackDescription(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "tackler:smoke", Color: "0e8a16", Description: "Changed by hand"})
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")

	var smoke []planChange
	for _, c := range w.changes("drift") {
		if !slices.Equal(c.Change.Actions, []string{"no-op"}) {
			smoke = append(smoke, c)
		}
	}
	if len(smoke) != 1 || smoke[0].Address != "github_label.smoke" || !slices.Equal(smoke[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one in-place update of github_label.smoke", smoke)
	}
	if got := smoke[0].changed(); !slices.Equal(got, []string{"description"}) {
		t.Errorf("the update changes %v, want description only (before %v, after %v)", got, smoke[0].Change.Before, smoke[0].Change.After)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "drift")

	written := writes(api.Requests()[before:])
	if len(written) != 1 {
		t.Fatalf("%d writes setting the label back, want exactly one: %+v", len(written), written)
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(written[0].Body), &fields); err != nil {
		t.Fatalf("the write's body %q is not a JSON object: %v", written[0].Body, err)
	}
	if written[0].Method != http.MethodPatch || written[0].Path != "/repos/tunnel49/tackler/labels/tackler:smoke" || !reflect.DeepEqual(fields, map[string]any{"description": "Proves the path"}) {
		t.Errorf("the write was %s %s %s, want a PATCH of tackler:smoke holding the description %q and no other attribute", written[0].Method, written[0].Path, written[0].Body, "Proves the path")
	}
	want := githubapi.Label{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"}
	if got := api.Labels("tunnel49/tackler"); !slices.Contains(got, want) {
		t.Errorf("tunnel49/tackler holds %+v, want %+v among them", got, want)
	}
}
