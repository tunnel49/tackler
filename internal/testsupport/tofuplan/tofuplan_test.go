package tofuplan_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// same checks that got is the JSON document want, compared as values (key order and spacing
// don't matter).
func same(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("JSON() is not JSON: %v\n%s", err, got)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("the wanted document is not JSON: %v", err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("JSON() =\n%s\nwant\n%s", got, want)
	}
}

// An empty plan, as `tofu show -json` prints one with no changes.
func TestAnEmptyPlan(t *testing.T) {
	same(t, tofuplan.Plan{}.JSON(), `{
		"format_version": "1.2",
		"terraform_version": "1.10.6",
		"resource_changes": [],
		"output_changes": {},
		"errored": false
	}`)
}

// An update with an unknown value, written by hand after OpenTofu's JSON output format
// (https://opentofu.org/docs/internals/json-format/).
func TestAnUpdate(t *testing.T) {
	p := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address:      "google_folder.units",
		Actions:      []string{"update"},
		Before:       map[string]any{"display_name": "Units", "etag": "e1"},
		After:        map[string]any{"display_name": "Business units", "etag": "e1"},
		AfterUnknown: map[string]any{"update_time": true},
	}}}
	same(t, p.JSON(), `{
		"format_version": "1.2",
		"terraform_version": "1.10.6",
		"resource_changes": [{
			"address": "google_folder.units",
			"mode": "managed",
			"type": "google_folder",
			"name": "units",
			"provider_name": "registry.opentofu.org/hashicorp/google",
			"change": {
				"actions": ["update"],
				"before": {"display_name": "Units", "etag": "e1"},
				"after": {"display_name": "Business units", "etag": "e1"},
				"after_unknown": {"update_time": true},
				"before_sensitive": {},
				"after_sensitive": {}
			}
		}],
		"output_changes": {},
		"errored": false
	}`)
}

// A create has a null before; a delete a null after.
func TestACreateAndADelete(t *testing.T) {
	p := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: "google_folder.audit", Actions: []string{"create"}, After: map[string]any{"display_name": "Audit"}, AfterUnknown: map[string]any{"id": true}},
		{Address: "google_folder.old", Actions: []string{"delete"}, Before: map[string]any{"display_name": "Old"}},
	}}
	same(t, p.JSON(), `{
		"format_version": "1.2",
		"terraform_version": "1.10.6",
		"resource_changes": [{
			"address": "google_folder.audit",
			"mode": "managed",
			"type": "google_folder",
			"name": "audit",
			"provider_name": "registry.opentofu.org/hashicorp/google",
			"change": {
				"actions": ["create"],
				"before": null,
				"after": {"display_name": "Audit"},
				"after_unknown": {"id": true},
				"before_sensitive": false,
				"after_sensitive": {}
			}
		}, {
			"address": "google_folder.old",
			"mode": "managed",
			"type": "google_folder",
			"name": "old",
			"provider_name": "registry.opentofu.org/hashicorp/google",
			"change": {
				"actions": ["delete"],
				"before": {"display_name": "Old"},
				"after": null,
				"after_unknown": {},
				"before_sensitive": {},
				"after_sensitive": false
			}
		}],
		"output_changes": {},
		"errored": false
	}`)
}

// A resource in a module, with an index, an import, a move and a deposed object.
func TestModuleIndexImportMoveAndDeposed(t *testing.T) {
	p := tofuplan.Plan{Changes: []tofuplan.Change{
		{
			Address:         `module.repos.github_repository.repo["a"]`,
			Actions:         []string{"no-op"},
			Before:          map[string]any{"name": "a"},
			After:           map[string]any{"name": "a"},
			Importing:       &tofuplan.Importing{ID: "a"},
			PreviousAddress: `module.repos.github_repository.old["a"]`,
		},
		{
			Address: "google_folder.units",
			Deposed: "00000001",
			Actions: []string{"delete"},
			Before:  map[string]any{"display_name": "Units"},
		},
	}}
	same(t, p.JSON(), `{
		"format_version": "1.2",
		"terraform_version": "1.10.6",
		"resource_changes": [{
			"address": "module.repos.github_repository.repo[\"a\"]",
			"module_address": "module.repos",
			"mode": "managed",
			"type": "github_repository",
			"name": "repo",
			"index": "a",
			"provider_name": "registry.opentofu.org/integrations/github",
			"previous_address": "module.repos.github_repository.old[\"a\"]",
			"change": {
				"actions": ["no-op"],
				"before": {"name": "a"},
				"after": {"name": "a"},
				"after_unknown": {},
				"before_sensitive": {},
				"after_sensitive": {},
				"importing": {"id": "a"}
			}
		}, {
			"address": "google_folder.units",
			"mode": "managed",
			"type": "google_folder",
			"name": "units",
			"provider_name": "registry.opentofu.org/hashicorp/google",
			"deposed": "00000001",
			"change": {
				"actions": ["delete"],
				"before": {"display_name": "Units"},
				"after": null,
				"after_unknown": {},
				"before_sensitive": {},
				"after_sensitive": false
			}
		}],
		"output_changes": {},
		"errored": false
	}`)
}

// A data source is read; its mode is data. A numeric index is a number.
func TestADataSourceAndANumericIndex(t *testing.T) {
	p := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: "data.google_project.seed", Actions: []string{"read"}, After: map[string]any{"project_id": "p"}},
		{Address: "module.labels[0].google_folder.f[2]", Actions: []string{"no-op"}},
	}}
	same(t, p.JSON(), `{
		"format_version": "1.2",
		"terraform_version": "1.10.6",
		"resource_changes": [{
			"address": "data.google_project.seed",
			"mode": "data",
			"type": "google_project",
			"name": "seed",
			"provider_name": "registry.opentofu.org/hashicorp/google",
			"change": {
				"actions": ["read"],
				"before": null,
				"after": {"project_id": "p"},
				"after_unknown": {},
				"before_sensitive": false,
				"after_sensitive": {}
			}
		}, {
			"address": "module.labels[0].google_folder.f[2]",
			"module_address": "module.labels[0]",
			"mode": "managed",
			"type": "google_folder",
			"name": "f",
			"index": 2,
			"provider_name": "registry.opentofu.org/hashicorp/google",
			"change": {
				"actions": ["no-op"],
				"before": null,
				"after": null,
				"after_unknown": {},
				"before_sensitive": false,
				"after_sensitive": false
			}
		}],
		"output_changes": {},
		"errored": false
	}`)
}

// Outputs, a sensitive one, an unknown one, and drift, which OpenTofu reports apart.
func TestOutputsAndDrift(t *testing.T) {
	p := tofuplan.Plan{
		Outputs: map[string]tofuplan.Output{
			"folders": {Actions: []string{"update"}, Before: "a", After: "b"},
			"secret":  {Actions: []string{"create"}, After: "s", Sensitive: true},
			"later":   {Actions: []string{"create"}, AfterUnknown: true},
		},
		Drift: []tofuplan.Change{{
			Address: "google_folder.units",
			Actions: []string{"update"},
			Before:  map[string]any{"etag": "e1"},
			After:   map[string]any{"etag": "e2"},
		}},
	}
	same(t, p.JSON(), `{
		"format_version": "1.2",
		"terraform_version": "1.10.6",
		"resource_drift": [{
			"address": "google_folder.units",
			"mode": "managed",
			"type": "google_folder",
			"name": "units",
			"provider_name": "registry.opentofu.org/hashicorp/google",
			"change": {
				"actions": ["update"],
				"before": {"etag": "e1"},
				"after": {"etag": "e2"},
				"after_unknown": {},
				"before_sensitive": {},
				"after_sensitive": {}
			}
		}],
		"resource_changes": [],
		"output_changes": {
			"folders": {"actions": ["update"], "before": "a", "after": "b", "after_unknown": false, "before_sensitive": false, "after_sensitive": false},
			"secret": {"actions": ["create"], "before": null, "after": "s", "after_unknown": false, "before_sensitive": true, "after_sensitive": true},
			"later": {"actions": ["create"], "before": null, "after": null, "after_unknown": true, "before_sensitive": false, "after_sensitive": false}
		},
		"errored": false
	}`)
}

// Sensitive attributes are given as OpenTofu marks them.
func TestSensitiveAttributes(t *testing.T) {
	p := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address:         "google_folder.units",
		Actions:         []string{"update"},
		Before:          map[string]any{"display_name": "a"},
		After:           map[string]any{"display_name": "b"},
		BeforeSensitive: map[string]any{"display_name": true},
		AfterSensitive:  map[string]any{"display_name": true},
	}}}
	same(t, p.JSON(), `{
		"format_version": "1.2",
		"terraform_version": "1.10.6",
		"resource_changes": [{
			"address": "google_folder.units",
			"mode": "managed",
			"type": "google_folder",
			"name": "units",
			"provider_name": "registry.opentofu.org/hashicorp/google",
			"change": {
				"actions": ["update"],
				"before": {"display_name": "a"},
				"after": {"display_name": "b"},
				"after_unknown": {},
				"before_sensitive": {"display_name": true},
				"after_sensitive": {"display_name": true}
			}
		}],
		"output_changes": {},
		"errored": false
	}`)
}

// The document ends with a newline, as OpenTofu prints it, and is one line.
func TestOneLineWithANewline(t *testing.T) {
	s := tofuplan.Plan{Changes: []tofuplan.Change{{Address: "google_folder.units", Actions: []string{"update"}}}}.JSON()
	if len(s) == 0 || s[len(s)-1] != '\n' {
		t.Errorf("JSON() does not end with a newline: %q", s)
	}
	for _, r := range s[:len(s)-1] {
		if r == '\n' {
			t.Errorf("JSON() is more than one line: %q", s)
			break
		}
	}
}

// A state, as `tofu show -json` prints it with no plan file, and as a plan's prior_state: managed
// resources nested by module, a tainted one marked.
func TestAStateAndAPlansPriorState(t *testing.T) {
	state := tofuplan.State{Resources: []tofuplan.Resource{
		{Address: "google_folder.units", Tainted: true},
		{Address: `module.repos.github_repository.repo["loom"]`},
	}}
	values := `{"root_module": {
		"resources": [{"address": "google_folder.units", "mode": "managed", "type": "google_folder", "name": "units",
			"provider_name": "registry.opentofu.org/hashicorp/google", "values": {}, "sensitive_values": {}, "tainted": true}],
		"child_modules": [{"address": "module.repos", "resources": [{"address": "module.repos.github_repository.repo[\"loom\"]",
			"mode": "managed", "type": "github_repository", "name": "repo", "index": "loom",
			"provider_name": "registry.opentofu.org/integrations/github", "values": {}, "sensitive_values": {}}]}]
	}}`
	same(t, state.JSON(), `{"format_version": "1.0", "terraform_version": "1.10.6", "values": `+values+`}`)
	same(t, tofuplan.Plan{Prior: &state}.JSON(), `{
		"format_version": "1.2",
		"terraform_version": "1.10.6",
		"prior_state": {"format_version": "1.0", "terraform_version": "1.10.6", "values": `+values+`},
		"resource_changes": [],
		"output_changes": {},
		"errored": false
	}`)
}
