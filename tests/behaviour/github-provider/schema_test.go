package githubprovider_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

// providerSchema is one provider's part of `tofu providers schema -json`.
type providerSchema struct {
	ResourceSchemas map[string]struct {
		Block struct {
			Attributes map[string]json.RawMessage `json:"attributes"`
		} `json:"block"`
	} `json:"resource_schemas"`
	DataSourceSchemas map[string]json.RawMessage `json:"data_source_schemas"`
}

// Scenario: The provider offers labels only
func TestTheProviderOffersLabelsOnly(t *testing.T) {
	w := newWorkDir(t, labelConfiguration)
	if out, code := w.tofu("init", "-input=false"); code != 0 {
		t.Fatalf("tofu init exited %d, want 0:\n%s", code, out)
	}
	out, code := w.tofu("providers", "schema", "-json")
	if code != 0 {
		t.Fatalf("tofu providers schema exited %d, want 0:\n%s", code, out)
	}

	var doc struct {
		ProviderSchemas map[string]providerSchema `json:"provider_schemas"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("tofu providers schema -json isn't JSON: %v\n%s", err, out)
	}
	schema, ok := doc.ProviderSchemas[source]
	if !ok {
		t.Fatalf("the schema holds no provider %s, only %v", source, slices.Sorted(maps.Keys(doc.ProviderSchemas)))
	}

	if got := slices.Sorted(maps.Keys(schema.ResourceSchemas)); !slices.Equal(got, []string{"github_label"}) {
		t.Errorf("resource types %v, want exactly [github_label]", got)
	}
	if label, ok := schema.ResourceSchemas["github_label"]; ok {
		got := slices.Sorted(maps.Keys(label.Block.Attributes))
		if want := []string{"color", "description", "id", "name", "repository"}; !slices.Equal(got, want) {
			t.Errorf("github_label's attributes %v, want %v", got, want)
		}
	}
	if len(schema.DataSourceSchemas) != 0 {
		t.Errorf("the provider offers data sources %v, want none", slices.Sorted(maps.Keys(schema.DataSourceSchemas)))
	}
}
