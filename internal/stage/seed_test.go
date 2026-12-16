package stage_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
)

// Seed adds each described object as design.md Decision 2 of import-declared-state builds it:
// a new resource at the root or in a module, an instance joining a resource the state has, a
// number key, the lineage kept and the serial raised by one.
func TestSeedAddsTheDescribedObjects(t *testing.T) {
	pulled := `{"version": 4, "serial": 7, "lineage": "l", "resources": [
	  {"module": "module.labels", "mode": "managed", "type": "github_label", "name": "this", "each": "map", "provider": "p",
	   "instances": [{"index_key": "tackler/bug", "attributes": {"name": "bug"}}]}
	]}`
	desc := func(to string) importdesc.Description {
		return importdesc.Description{To: to, ID: "x", Provider: `provider["registry.opentofu.org/hashicorp/google"]`, SchemaVersion: 2,
			Attributes: map[string]json.RawMessage{"name": json.RawMessage(`"n"`), "labels": json.RawMessage(`null`)}}
	}
	got, err := stage.Seed([]byte(pulled), []importdesc.Description{
		desc("google_cloud_run_v2_service.tackler"),
		desc(`module.unit["weave"].module.project["example"].google_project.this`),
		desc(`module.labels.github_label.this["tackler/question"]`),
		desc("random_string.id[1]"),
	})
	if err != nil {
		t.Fatal(err)
	}
	instance := func(key any) map[string]any {
		in := map[string]any{"schema_version": 2.0, "attributes": map[string]any{"name": "n", "labels": nil}, "sensitive_attributes": []any{}}
		if key != nil {
			in["index_key"] = key
		}
		return in
	}
	provider := `provider["registry.opentofu.org/hashicorp/google"]`
	want := map[string]any{"version": 4.0, "serial": 8.0, "lineage": "l", "resources": []any{
		map[string]any{"module": "module.labels", "mode": "managed", "type": "github_label", "name": "this", "each": "map", "provider": "p",
			"instances": []any{map[string]any{"index_key": "tackler/bug", "attributes": map[string]any{"name": "bug"}}, instance("tackler/question")}},
		map[string]any{"mode": "managed", "type": "google_cloud_run_v2_service", "name": "tackler", "provider": provider, "instances": []any{instance(nil)}},
		map[string]any{"module": `module.unit["weave"].module.project["example"]`, "mode": "managed", "type": "google_project", "name": "this",
			"provider": provider, "instances": []any{instance(nil)}},
		map[string]any{"mode": "managed", "type": "random_string", "name": "id", "provider": provider, "instances": []any{instance(1.0)}},
	}}
	var g any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, want) {
		t.Errorf("Seed =\n%s\nwant\n%v", got, want)
	}
}

// A serial too large for a float stays exact.
func TestSeedRaisesALargeSerialExactly(t *testing.T) {
	got, err := stage.Seed([]byte(`{"version": 4, "serial": 9007199254740993, "lineage": "l", "resources": []}`),
		[]importdesc.Description{{To: "google_folder.audit", Attributes: map[string]json.RawMessage{}}})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Serial json.Number `json:"serial"`
	}
	if err := json.Unmarshal(got, &doc); err != nil || doc.Serial != "9007199254740994" {
		t.Errorf("serial = %s (%v), want 9007199254740994", doc.Serial, err)
	}
}

func TestSeedRefusesWhatIsNotAState(t *testing.T) {
	for _, pulled := range []string{"", "null", "not json", `{"serial": "x"}`} {
		if _, err := stage.Seed([]byte(pulled), nil); err == nil {
			t.Errorf("Seed(%q) gave no error", pulled)
		}
	}
}
