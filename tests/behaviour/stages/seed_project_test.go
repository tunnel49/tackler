// The seed project taken into stage 0 (spec stage-code, change seed-project-in-stage-0), planned
// with real OpenTofu and the real google provider against a state seeded as Plan seeds an
// import (stage.Seed), so the plan shows what the live import will change.
package stages_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
)

// Requirement: Stage 0 holds the seed project and gives it FAST's display name

// Scenario: The seed project stays where it is
// (No refresh, a placeholder token that is no credential, and every proxy at a closed port: no
// request can leave.)
func TestTheSeedProjectStaysWhereItIs(t *testing.T) {
	t.Parallel()
	s := newLiveStage(t, "0-bootstrap", nil, "")
	s.env = append(s.env, "GOOGLE_OAUTH_ACCESS_TOKEN=not-a-token")
	if err := os.WriteFile(filepath.Join(s.dir, "inputs.tfvars"), []byte(importInputs), 0o644); err != nil {
		t.Fatal(err)
	}

	labels := map[string]string{
		"managed-by": "tackler", "tackler-stage": "0-bootstrap",
		"tackler-role": "seed", "integrity-tier": "control", "data-class": "confidential",
	}
	attrs := map[string]any{
		"auto_create_network": true,
		"billing_account":     "AAAAAA-BBBBBB-DDDDDD",
		"deletion_policy":     "PREVENT",
		"effective_labels":    labels,
		"folder_id":           "123456789012",
		"id":                  "projects/t49-seedaa",
		"labels":              map[string]string{"tackler-role": "seed", "integrity-tier": "control", "data-class": "confidential"},
		"name":                "t49-seed",
		"number":              "123456789012",
		"org_id":              "",
		"project_id":          "t49-seedaa",
		"tags":                nil,
		"terraform_labels":    labels,
		"timeouts":            nil,
	}
	raw := map[string]json.RawMessage{}
	for k, v := range attrs {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		raw[k] = b
	}
	desc := importdesc.Description{
		To: "google_project.seed", ID: "t49-seedaa", SchemaVersion: 1, Attributes: raw,
		Provider: `provider["registry.opentofu.org/hashicorp/google"]`,
	}
	empty := []byte(`{"version":4,"terraform_version":"1.13.11","serial":1,"lineage":"seed-project-test","outputs":{},"resources":[],"check_results":null}`)
	seeded, err := stage.Seed(empty, []importdesc.Description{desc})
	if err != nil {
		t.Fatalf("stage.Seed: %v", err)
	}
	f := filepath.Join(t.TempDir(), "seeded.tfstate")
	if err := os.WriteFile(f, seeded, 0o600); err != nil {
		t.Fatal(err)
	}
	s.must("state", "push", f)

	s.must("plan", "-input=false", "-refresh=false", "-var-file=inputs.tfvars", "-out=seeded")
	changes := s.changes("seeded")
	got := labelChange(t, changes, "google_project.seed")
	if !slices.Equal(got.Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %v for google_project.seed, want an update in place", got.Change.Actions)
	}
	if got.Change.Before["name"] != "t49-seed" || got.Change.After["name"] != "t49-prod-iac-core-0" {
		t.Errorf("the plan changes the seed project's display name from %v to %v, want t49-seed to t49-prod-iac-core-0",
			got.Change.Before["name"], got.Change.After["name"])
	}
	for k, before := range got.Change.Before {
		if k != "name" && !reflect.DeepEqual(before, got.Change.After[k]) {
			t.Errorf("the plan changes the seed project's %s, want only its display name changed", k)
		}
	}
	for _, c := range changes {
		if slices.Contains(c.Change.Actions, "delete") {
			t.Errorf("the plan destroys %s", c.Address)
		}
	}
}
