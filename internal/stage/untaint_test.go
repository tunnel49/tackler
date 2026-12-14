package stage_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"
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

// Untaint removes the taint of the given instances only, keeping every other field, large
// numbers exactly.
func TestUntaintClearsOnlyTheGivenInstances(t *testing.T) {
	pulled := `{"version": 4, "serial": 12345678901234567890, "lineage": "l", "outputs": {"o": {"value": "<&>"}}, "resources": [
	  {"mode": "managed", "type": "google_cloud_run_v2_service", "name": "tackler",
	   "instances": [{"status": "tainted", "attributes": {"generation": 98765432109876543210}}]},
	  {"module": "module.labels", "mode": "managed", "type": "github_label", "name": "this", "each": "map",
	   "instances": [{"index_key": "tackler/bug", "status": "tainted"}, {"index_key": "tackler/docs", "status": "tainted"}]},
	  {"mode": "data", "type": "google_cloud_run_v2_service", "name": "tackler",
	   "instances": [{"status": "tainted"}]}
	]}`
	got, err := stage.Untaint([]byte(pulled), []string{"google_cloud_run_v2_service.tackler", `module.labels.github_label.this["tackler/docs"]`})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"version": 4, "serial": 12345678901234567890, "lineage": "l", "outputs": {"o": {"value": "<&>"}}, "resources": [
	  {"mode": "managed", "type": "google_cloud_run_v2_service", "name": "tackler",
	   "instances": [{"attributes": {"generation": 98765432109876543210}}]},
	  {"module": "module.labels", "mode": "managed", "type": "github_label", "name": "this", "each": "map",
	   "instances": [{"index_key": "tackler/bug", "status": "tainted"}, {"index_key": "tackler/docs"}]},
	  {"mode": "data", "type": "google_cloud_run_v2_service", "name": "tackler",
	   "instances": [{"status": "tainted"}]}
	]}`
	if !sameJSON(t, got, []byte(want)) {
		t.Errorf("Untaint =\n%s\nwant\n%s", got, want)
	}
}

func TestUntaintOfNoState(t *testing.T) {
	for _, pulled := range []string{"", "not json", `{"resources": ["x"]}`} {
		if _, err := stage.Untaint([]byte(pulled), []string{"a.b"}); err == nil {
			t.Errorf("Untaint(%q) gave no error", pulled)
		}
	}
}

// sameJSON reports whether a and b are the same JSON document, numbers compared as written.
func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	decode := func(data []byte) any {
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("%v:\n%s", err, data)
		}
		return v
	}
	return reflect.DeepEqual(decode(a), decode(b))
}
