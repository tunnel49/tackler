package githubprovider_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: A matching label is left as it is
func TestAMatchingLabelIsLeftAsItIs(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token")
	if code != 0 {
		t.Errorf("the plan reading the live objects exited %d, want 0 (no change):\n%s", code, out)
	}
	during := api.Requests()[before:]
	read := func(r githubapi.Request) bool {
		return r.Method == http.MethodGet && r.Path == "/repos/tunnel49/tackler/labels/tackler:smoke"
	}
	if !slices.ContainsFunc(during, read) {
		t.Errorf("the plan didn't read tackler:smoke from GitHub, want a GET of the label: %+v", during)
	}
	if written := writes(during); len(written) != 0 {
		t.Errorf("%d writes after the apply, want none: %+v", len(written), written)
	}
}

// Scenario: A matching label is left as it is
func TestAMatchingLabelIsLeftAsItIsWithNoDescription(t *testing.T) {
	api := newAPI(t)
	configuration := strings.Replace(labelConfiguration, "  description = \"Proves the path\"\n", "", 1)
	if configuration == labelConfiguration {
		t.Fatal("the label configuration holds no description line to take out")
	}
	w := newWorkDir(t, configuration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	if got := api.Labels("tunnel49/tackler"); !slices.Contains(got, githubapi.Label{Name: "tackler:smoke", Color: "0e8a16"}) {
		t.Fatalf("tunnel49/tackler holds %+v, want tackler:smoke with no description among them", got)
	}

	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token")
	if code != 0 {
		t.Errorf("the plan reading the live objects of a label with no description exited %d, want 0 (no change):\n%s", code, out)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes after the apply, want none: %+v", len(written), written)
	}
}
