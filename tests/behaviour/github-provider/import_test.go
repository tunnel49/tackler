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

// importConfiguration is the label configuration with github_label.smoke made the label name
// with colour color and no description, and an import block taking id into it.
func importConfiguration(t *testing.T, id, name, color string) string {
	t.Helper()
	resource := `resource "github_label" "smoke" {
  repository  = "tackler"
  name        = "tackler:smoke"
  color       = "0e8a16"
  description = "Proves the path"
}`
	imported := `import {
  to = github_label.smoke
  id = "` + id + `"
}

resource "github_label" "smoke" {
  repository = "tackler"
  name       = "` + name + `"
  color      = "` + color + `"
}`
	configuration := strings.Replace(labelConfiguration, resource, imported, 1)
	if configuration == labelConfiguration {
		t.Fatal("the label configuration has no smoke resource to replace")
	}
	return configuration
}

// Scenario: A label is imported with no change
func TestALabelIsImportedWithNoChange(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, importConfiguration(t, "tackler/bug", "bug", "d73a4a")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_label.smoke" ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "tackler/bug" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of tackler/bug into github_label.smoke with no other change", changes)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	want := map[string]any{"id": "tackler/bug", "repository": "tackler", "name": "bug", "color": "d73a4a", "description": ""}
	if got := w.stateValues("github_label.smoke"); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records github_label.smoke as %v, want %v", got, want)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

// Scenario: An imported label that differs is updated in place
func TestAnImportedLabelThatDiffersIsUpdatedInPlace(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, importConfiguration(t, "tackler/bug", "bug", "0e8a16")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_label.smoke" ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "tackler/bug" ||
		!slices.Equal(changes[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want an import of tackler/bug into github_label.smoke and an update in place", changes)
	}
	if got := changes[0].changed(); !slices.Equal(got, []string{"color"}) {
		t.Errorf("the update changes %v, want color only", got)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	written := writes(api.Requests())
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(written[0].Body), &fields); err != nil {
		t.Fatalf("the write's body %q is not a JSON object: %v", written[0].Body, err)
	}
	if written[0].Method != http.MethodPatch || written[0].Path != "/repos/tunnel49/tackler/labels/bug" || !reflect.DeepEqual(fields, map[string]any{"color": "0e8a16"}) {
		t.Errorf("the write was %s %s %s, want a PATCH of bug holding the colour 0e8a16 and no other attribute", written[0].Method, written[0].Path, written[0].Body)
	}
}

// failedImport plans configuration, which imports into github_label.smoke, against api and
// checks that the plan fails with a message holding each of want, the state holds no
// github_label, and no write was made.
func failedImport(t *testing.T, api *githubapi.Server, configuration string, want ...string) {
	t.Helper()
	w := newWorkDir(t, configuration).at(api)
	w.must("init", "-input=false")
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan with an import block exited 0, want a failure:\n%s", out)
	}
	for _, s := range want {
		if !strings.Contains(out, s) {
			t.Errorf("the plan's message doesn't hold %q:\n%s", s, out)
		}
	}
	// A failed first plan may leave no state file at all, which holds no github_label either.
	state, code := w.tofu("state", "list")
	if code != 0 && !strings.Contains(state, "No state file was found") {
		t.Fatalf("tofu state list exited %d:\n%s", code, state)
	}
	if code == 0 && strings.Contains(state, "github_label") {
		t.Errorf("the state lists %q, want no github_label", state)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

// Scenario: An import of a missing label fails
func TestAnImportOfAMissingLabelFails(t *testing.T) {
	failedImport(t, newAPI(t), importConfiguration(t, "tackler/nothing", "nothing", "d73a4a"),
		"nothing", "tunnel49/tackler")
}

// Scenario: An import from a hidden repository fails
func TestAnImportFromAHiddenRepositoryFails(t *testing.T) {
	api := newAPI(t)
	api.HideRepo("tunnel49/tackler")
	failedImport(t, api, importConfiguration(t, "tackler/bug", "bug", "d73a4a"),
		"tunnel49/tackler", "can't be seen")
}

// Scenario: An import id without a repository fails
func TestAnImportIDWithoutARepositoryFails(t *testing.T) {
	api := newAPI(t)
	failedImport(t, api, importConfiguration(t, "bug", "bug", "d73a4a"), "<repository>/<name>")
	if got := api.Requests(); len(got) != 0 {
		t.Errorf("the fake GitHub API got the requests %+v, want none", got)
	}
}
