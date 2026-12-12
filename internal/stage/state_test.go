package stage_test

// Unit tests of reading a state's addresses from `tofu show -json` (design.md Decision 4 of
// plan-refuses-adoption), which the scenario "An object already in the state is not adopted
// again" rests on.

import (
	"reflect"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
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
