package stage_test

// Unit tests of the check of a description against the providers' schema (design.md
// Decision 3 of import-declared-state).

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
)

// serviceSchemas is a schema whose google_cloud_run_v2_service has the attributes name and
// labels and the nested block template, version 0.
const serviceSchemas = `{"format_version": "1.0", "provider_schemas": {
  "registry.opentofu.org/hashicorp/google": {"resource_schemas": {
    "google_cloud_run_v2_service": {"version": 0, "block": {
      "attributes": {"name": {"type": "string"}, "labels": {"type": ["map", "string"]}},
      "block_types": {"template": {"nesting_mode": "list", "block": {"attributes": {"image": {"type": "string"}}}}}}}}}}}`

func serviceDescription(attributes string) importdesc.Description {
	var attrs map[string]json.RawMessage
	if err := json.Unmarshal([]byte(attributes), &attrs); err != nil {
		panic(err)
	}
	return importdesc.Description{Path: "tofu/2-workloads/imports/2026-12-14-s.json", To: "module.m[\"a.b\"].google_cloud_run_v2_service.tackler",
		ID: "x", Provider: `provider["registry.opentofu.org/hashicorp/google"]`, Attributes: attrs}
}

func checkWith(t *testing.T, schemas string, d importdesc.Description) error {
	t.Helper()
	s, err := stage.ParseSchemas([]byte(schemas))
	if err != nil {
		t.Fatal(err)
	}
	return s.Check(d)
}

// Scenario: A missing or unknown attribute (a nested block counts as an attribute)
func TestASchemasBlockTypesAreAttributes(t *testing.T) {
	if err := checkWith(t, serviceSchemas, serviceDescription(`{"name": "n", "labels": {}, "template": [{"image": "value-1"}]}`)); err != nil {
		t.Errorf("a complete description: %v", err)
	}
	err := checkWith(t, serviceSchemas, serviceDescription(`{"name": "value-1", "colour": "value-2"}`))
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"tofu/2-workloads/imports/2026-12-14-s.json", "google_cloud_run_v2_service.tackler", "labels, template", "colour"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q does not contain %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "value-") {
		t.Errorf("%q shows a value", err)
	}
}

// Scenario: OpenTofu's error reaches Plan's log during an import (what is read is not a schema)
func TestASchemaThatIsNotOneIsAnError(t *testing.T) {
	for _, s := range []string{"not JSON", "null", "{}", "[]"} {
		if _, err := stage.ParseSchemas([]byte(s)); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
}

// Scenario: A type with a sensitive attribute is refused (nested attributes and blocks too)
func TestASensitiveAttributeAnywhereInTheTypeIsRefused(t *testing.T) {
	schemas := `{"provider_schemas": {"registry.opentofu.org/hashicorp/google": {"resource_schemas": {
	  "google_cloud_run_v2_service": {"version": 0, "block": {
	    "attributes": {"name": {"type": "string"},
	      "env": {"nested_type": {"nesting_mode": "list", "attributes": {"value": {"type": "string", "sensitive": true}}}}},
	    "block_types": {"template": {"block": {"attributes": {"image": {"type": "string", "sensitive": true}}}}}}}}}}}`
	err := checkWith(t, schemas, serviceDescription(`{"name": "value-1", "env": [{"value": "value-2"}], "template": [{"image": "value-3"}]}`))
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"google_cloud_run_v2_service.tackler", "env.value, template.image", "sensitive"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q does not contain %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "value-") {
		t.Errorf("%q shows a value", err)
	}
}
