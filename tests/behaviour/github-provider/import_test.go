package githubprovider_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"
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
