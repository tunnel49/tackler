// Plan's seeding with real OpenTofu (spec stage-import of change import-declared-state): a
// described object, added to a copy of the state as Plan adds it (stage.Seed), must plan as
// the object OpenTofu itself recorded, so that what Apply imports is what Plan showed.
package stages_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Requirement: Plan shows the described objects as in the state

// Scenario: A seeded label plans as the created one
func TestASeededLabelPlansAsTheCreatedOne(t *testing.T) {
	t.Parallel()
	const smoke = `module.labels.github_label.this["tackler/tackler:smoke"]`
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	api.SetRepo("tunnel49/weave")
	api.SetRepo("tunnel49/loom")
	api.SetRepo("tunnel49/dialekt")
	s := newLiveStage(t, "2-github", api, "")
	inputs := append([]string{"-input=false"}, stage2Inputs...)

	// Stage 2's labels applied with real OpenTofu: tackler:smoke is one of
	// those in the repository's labels.yaml.
	s.must(append([]string{"apply", "-auto-approve", "-target=module.labels"}, inputs...)...)

	// The plan against the recorded state.
	s.must(append([]string{"plan", "-refresh=false", "-out=recorded"}, inputs...)...)
	recorded := labelChange(t, s.changes("recorded"), smoke)

	// The recorded instance written as a description, and the state without it.
	pulled := []byte(s.must("state", "pull"))
	desc, without := cutDescription(t, pulled, smoke)

	// The state seeded as Plan seeds it, in place of the recorded one.
	seeded, err := stage.Seed(without, []importdesc.Description{desc})
	if err != nil {
		t.Fatalf("stage.Seed: %v", err)
	}
	f := filepath.Join(t.TempDir(), "seeded.tfstate")
	if err := os.WriteFile(f, seeded, 0o600); err != nil {
		t.Fatal(err)
	}
	s.must("state", "push", f)

	s.must(append([]string{"plan", "-refresh=false", "-out=seeded"}, inputs...)...)
	changes := s.changes("seeded")
	got := labelChange(t, changes, smoke)
	if !slices.Equal(got.Change.Actions, []string{"no-op"}) || !slices.Equal(got.Change.Actions, recorded.Change.Actions) {
		t.Errorf("the plan against the seeded state proposes %v for %s, want no change, as against the recorded state (%v)",
			got.Change.Actions, smoke, recorded.Change.Actions)
	}
	for _, c := range changes {
		if len(c.Change.Importing) > 0 && string(c.Change.Importing) != "null" {
			t.Errorf("the plan against the seeded state imports %s, want nothing imported", c.Address)
		}
	}
}

// labelChange is the change for address among changes; the test fails when there is none.
func labelChange(t *testing.T, changes []planChange, address string) planChange {
	t.Helper()
	for _, c := range changes {
		if c.Address == address {
			return c
		}
	}
	t.Fatalf("the plan has no change for %s: %+v", address, changes)
	return planChange{}
}

// cutDescription cuts the instance of the label at address (module.labels.github_label.this,
// keyed) out of the pulled state: it returns the instance as a description (its attributes,
// schema version and the resource's provider, the ID its attribute id) and the state without
// it, a resource left with no instance taken out as OpenTofu does.
func cutDescription(t *testing.T, pulled []byte, address string) (importdesc.Description, []byte) {
	t.Helper()
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(pulled, &doc); err != nil {
		t.Fatalf("tofu state pull printed no state: %v", err)
	}
	type instance struct {
		IndexKey      json.RawMessage            `json:"index_key"`
		SchemaVersion int                        `json:"schema_version"`
		Attributes    map[string]json.RawMessage `json:"attributes"`
	}
	var resources []map[string]json.RawMessage
	if err := json.Unmarshal(doc["resources"], &resources); err != nil {
		t.Fatalf("the state's resources: %v", err)
	}
	var desc *importdesc.Description
	var kept []map[string]json.RawMessage
	for _, r := range resources {
		var module, typ, name, provider string
		json.Unmarshal(r["module"], &module)
		json.Unmarshal(r["type"], &typ)
		json.Unmarshal(r["name"], &name)
		json.Unmarshal(r["provider"], &provider)
		if module != "module.labels" || typ != "github_label" || name != "this" {
			kept = append(kept, r)
			continue
		}
		var raw []json.RawMessage
		if err := json.Unmarshal(r["instances"], &raw); err != nil {
			t.Fatalf("the labels' instances: %v", err)
		}
		var others []json.RawMessage
		for _, ri := range raw {
			var in instance
			if err := json.Unmarshal(ri, &in); err != nil {
				t.Fatalf("a label's instance: %v", err)
			}
			if string(in.IndexKey) != `"tackler/tackler:smoke"` {
				others = append(others, ri)
				continue
			}
			var id string
			if err := json.Unmarshal(in.Attributes["id"], &id); err != nil {
				t.Fatalf("the recorded label's id is not a string: %v", err)
			}
			desc = &importdesc.Description{To: address, ID: id, Provider: provider, SchemaVersion: in.SchemaVersion, Attributes: in.Attributes}
		}
		if len(others) == 0 {
			continue
		}
		instances, err := json.Marshal(others)
		if err != nil {
			t.Fatal(err)
		}
		r["instances"] = instances
		kept = append(kept, r)
	}
	if desc == nil {
		t.Fatalf("the state records no instance at %s", address)
	}
	if kept == nil {
		kept = []map[string]json.RawMessage{}
	}
	res, err := json.Marshal(kept)
	if err != nil {
		t.Fatal(err)
	}
	doc["resources"] = res
	without, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return *desc, without
}
