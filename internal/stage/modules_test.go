package stage_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func TestModulesAreTopLevelSortedUniqueAndSkipNoOpAndRead(t *testing.T) {
	got, err := stage.Modules([]byte(`{"resource_changes":[
		{"module_address":"module.repos.module.x[\"a\"]","change":{"actions":["update"]}},
		{"module_address":"module.labels[\"k\"]","change":{"actions":["delete","create"]}},
		{"module_address":"module.repos","change":{"actions":["create"]}},
		{"change":{"actions":["create"]}},
		{"module_address":"module.dns","change":{"actions":["read"]}},
		{"module_address":"module.unit","change":{"actions":["no-op"]}}
	]}`))
	if err != nil || got != "labels,repos" {
		t.Errorf("%q %v", got, err)
	}
}

func TestModulesOfAnUnreadablePlanIsAnError(t *testing.T) {
	if _, err := stage.Modules([]byte("not json")); err == nil {
		t.Error("no error")
	}
}
