package stage_test

import (
	"maps"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

// A pulled state's objects are named by their addresses as OpenTofu prints them: module path,
// type and name, and the instance's key in brackets; data sources are left out.
func TestTaintedObjectsOfAPulledState(t *testing.T) {
	pulled := `{"version": 4, "serial": 3, "lineage": "l", "resources": [
	  {"mode": "managed", "type": "google_cloud_run_v2_service", "name": "tackler",
	   "instances": [{"status": "tainted", "attributes": {"name": "tackler"}}]},
	  {"module": "module.labels", "mode": "managed", "type": "github_label", "name": "this", "each": "map",
	   "instances": [{"index_key": "tackler/bug", "status": "tainted"}, {"index_key": "tackler/docs"}]},
	  {"module": "module.unit[\"weave\"].module.project[\"example\"]", "mode": "managed", "type": "google_project", "name": "this",
	   "instances": [{"attributes": {}}]},
	  {"mode": "managed", "type": "random_string", "name": "id", "each": "list",
	   "instances": [{"index_key": 0}, {"index_key": 1, "status": "tainted"}]},
	  {"mode": "data", "type": "google_storage_bucket_object_content", "name": "handed_on",
	   "instances": [{"status": "tainted"}]}
	]}`
	got, err := stage.TaintedObjects([]byte(pulled))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"google_cloud_run_v2_service.tackler":                                true,
		`module.labels.github_label.this["tackler/bug"]`:                     true,
		`module.labels.github_label.this["tackler/docs"]`:                    false,
		`module.unit["weave"].module.project["example"].google_project.this`: false,
		"random_string.id[0]":                                                false,
		"random_string.id[1]":                                                true,
	}
	if !maps.Equal(got, want) {
		t.Errorf("TaintedObjects = %v, want %v", got, want)
	}
}

func TestTaintedObjectsOfNoState(t *testing.T) {
	for _, pulled := range []string{"", "null", "not json"} {
		if _, err := stage.TaintedObjects([]byte(pulled)); err == nil {
			t.Errorf("TaintedObjects(%q) gave no error", pulled)
		}
	}
	got, err := stage.TaintedObjects([]byte(`{"version": 4, "resources": []}`))
	if err != nil || len(got) != 0 {
		t.Errorf("TaintedObjects of an empty state = %v, %v", got, err)
	}
}
