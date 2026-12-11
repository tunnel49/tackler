package stage_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

// Scenario: Modules are listed once, top level only, sorted
func TestChangedModules(t *testing.T) {
	var p stage.PlanJSON
	err := json.Unmarshal([]byte(`{"resource_changes":[
		{"module_address":"module.unit[\"b\"].module.x","change":{"actions":["update"]}},
		{"module_address":"module.labels","change":{"actions":["delete","create"]}},
		{"module_address":"module.unit[\"a\"]","change":{"actions":["create"]}},
		{"change":{"actions":["create"]}},
		{"module_address":"module.dns","change":{"actions":["read"]}},
		{"module_address":"module.planning","change":{"actions":["no-op"]}}
	]}`), &p)
	if err != nil {
		t.Fatal(err)
	}
	if got := stage.ChangedModules(p); !slices.Equal(got, []string{"labels", "unit"}) {
		t.Errorf("%v", got)
	}
}

func TestNoChangedModulesIsAnEmptyList(t *testing.T) {
	got := stage.ChangedModules(stage.PlanJSON{})
	if b, _ := json.Marshal(got); string(b) != "[]" {
		t.Errorf("%s", b)
	}
}
