package stage_test

// Unit tests of reading the objects a saved plan imports (design.md Decision 5 of
// plan-refuses-adoption). A state's objects are read from `tofu state pull` by TaintedObjects
// (untaint_test.go) from change import-declared-state on.

import (
	"reflect"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// Scenario: A saved plan that adopts is not kept
func TestImportingListsTheObjectsAPlanImports(t *testing.T) {
	p := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: "google_folder.z", Actions: []string{"no-op"}, Before: map[string]any{"a": 1}, After: map[string]any{"a": 1},
			Importing: &tofuplan.Importing{ID: "folders/1"}},
		{Address: "google_folder.units", Actions: []string{"update"}, Before: map[string]any{"a": 1}, After: map[string]any{"a": 2}},
		{Address: "google_folder.a", Actions: []string{"update"}, Before: map[string]any{"a": 1}, After: map[string]any{"a": 2},
			Importing: &tofuplan.Importing{ID: "folders/2"}},
	}}
	got, err := stage.Importing([]byte(p.JSON()))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"google_folder.a", "google_folder.z"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, err := stage.Importing([]byte(`{"resource_changes":[{"address":"x.y","change":{"importing":null}}]}`)); err != nil || len(got) != 0 {
		t.Errorf("a null importing: %v, %v", got, err)
	}
	if _, err := stage.Importing([]byte("not JSON")); err == nil {
		t.Error("a plan that is not JSON: no error")
	}
}
