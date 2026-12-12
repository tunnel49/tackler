package stage_test

// Unit tests of reading a state's addresses from `tofu show -json` (design.md Decision 4 of
// plan-refuses-adoption), which the scenario "An object already in the state is not adopted
// again" rests on.

import (
	"reflect"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// Scenario: An object already in the state is not adopted again
func TestStateAddressesAreTheManagedResources(t *testing.T) {
	state := `{"format_version":"1.0","values":{"root_module":{
		"resources":[
			{"address":"google_folder.units","mode":"managed"},
			{"address":"data.google_project.seed","mode":"data"}],
		"child_modules":[{"address":"module.repos","resources":[
			{"address":"module.repos.github_repository.repo[\"loom\"]","mode":"managed"}],
			"child_modules":[{"address":"module.repos.module.x","resources":[
				{"address":"module.repos.module.x.t.n[0]","mode":"managed"}]}]}]}}}`
	got, err := stage.StateAddresses([]byte(state))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"google_folder.units": true, `module.repos.github_repository.repo["loom"]`: true, "module.repos.module.x.t.n[0]": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Scenario: The code adopts an object not yet in the state
func TestAnEmptyStateHasNoAddresses(t *testing.T) {
	got, err := stage.StateAddresses([]byte(`{"format_version":"1.0"}`))
	if err != nil || len(got) != 0 {
		t.Errorf("got %v, %v", got, err)
	}
}

// Scenario: The state can't be read for the check
func TestAStateThatIsNotJSONIsAnError(t *testing.T) {
	for _, s := range []string{"this is not JSON", "", "[]", `{"values": 5}`} {
		if _, err := stage.StateAddresses([]byte(s)); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
}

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
