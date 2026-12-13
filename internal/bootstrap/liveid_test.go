package bootstrap_test

import (
	"encoding/json"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: A baseline object outside main's state is imported
//
// random 3.9.1 imports a random_string with upper and special true, which stage 0's code sets
// false: both force a new string, so the logs project's ID would change. The imported entry
// takes the settings of the rehearsal's planned create instead.
func TestImportedRandomStringTakesStage0sSettings(t *testing.T) {
	const imported = `{"version": 4, "serial": 9, "lineage": "l", "resources": [
  {"mode": "managed", "type": "random_string", "name": "logs", "provider": "provider[\"registry.opentofu.org/hashicorp/random\"]",
   "instances": [{"schema_version": 2, "attributes": {"id": "ab12cd", "result": "ab12cd", "length": 6, "upper": true, "special": true,
     "lower": true, "numeric": true, "number": true, "min_upper": 0, "keepers": null}}]},
  {"mode": "managed", "type": "google_folder", "name": "foundation", "instances": [{"attributes": {"upper": true}}]}
]}`
	planned := []bootstrap.PlannedChange{
		{Address: "random_string.logs", Type: "random_string", Kind: bootstrap.Create,
			After: map[string]any{"length": 6.0, "upper": false, "special": false, "lower": true, "numeric": true}},
		{Address: "google_folder.foundation", Type: "google_folder", Kind: bootstrap.Create, After: map[string]any{"upper": false}},
	}
	out, err := bootstrap.ImportedSettings(imported, planned)
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Serial    int
		Lineage   string
		Resources []struct {
			Type      string
			Instances []struct{ Attributes map[string]any }
		}
	}
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		t.Fatalf("not a state: %v\n%s", err, out)
	}
	if s.Serial != 9 || s.Lineage != "l" || len(s.Resources) != 2 {
		t.Fatalf("the state's serial, lineage or resources changed:\n%s", out)
	}
	a := s.Resources[0].Instances[0].Attributes
	for k, want := range map[string]any{"upper": false, "special": false, "lower": true, "numeric": true, "result": "ab12cd", "id": "ab12cd", "length": 6.0} {
		if a[k] != want {
			t.Errorf("random_string.logs %s = %v, want %v", k, a[k], want)
		}
	}
	if s.Resources[1].Instances[0].Attributes["upper"] != true {
		t.Errorf("changed an entry other than a random_string: %s", out)
	}
}
