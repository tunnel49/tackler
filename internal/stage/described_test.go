package stage_test

// Unit tests of Apply's comparison of a live object with its description (design.md
// Decision 5 of import-declared-state): values compared as JSON values.

import (
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// liveDiff compares the object the new plan imports, reading live, with the description's
// attributes (JSON), and returns the names that differ.
func liveDiff(t *testing.T, live map[string]any, described string) []string {
	t.Helper()
	plan := tofuplan.Plan{Changes: []tofuplan.Change{{Address: "google_cloud_run_v2_service.tackler", Actions: []string{"no-op"},
		Before: live, After: live, Importing: &tofuplan.Importing{ID: "x"}}}}
	d := serviceDescription(described)
	d.To = "google_cloud_run_v2_service.tackler"
	diffs, err := stage.LiveDifferences([]byte(plan.JSON()), []importdesc.Description{d})
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) == 0 {
		return nil
	}
	return diffs[0].Attributes
}

func TestLiveValuesAreComparedAsJSONValues(t *testing.T) {
	for name, tc := range map[string]struct {
		live      map[string]any
		described string
		want      []string
	}{
		"numbers by value":       {map[string]any{"n": 1.0}, `{"n": 1.00}`, nil},
		"another number":         {map[string]any{"n": 2}, `{"n": 1}`, []string{"n"}},
		"objects by key":         {map[string]any{"o": map[string]any{"a": "1", "b": "2"}}, `{"o": {"b": "2", "a": "1"}}`, nil},
		"lists in order":         {map[string]any{"l": []any{"a", "b"}}, `{"l": ["b", "a"]}`, []string{"l"}},
		"null and an empty list": {map[string]any{"l": []any{}}, `{"l": null}`, []string{"l"}},
		"null and an empty text": {map[string]any{"s": ""}, `{"s": null}`, []string{"s"}},
		"null and null":          {map[string]any{"s": nil}, `{"s": null}`, nil},
		"a string and a number":  {map[string]any{"s": "1"}, `{"s": 1}`, []string{"s"}},
		"names only, sorted":     {map[string]any{"b": "x", "z": "y"}, `{"a": "x", "b": "y"}`, []string{"a", "b", "z"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := liveDiff(t, tc.live, tc.described); !slices.Equal(got, tc.want) {
				t.Errorf("differences %q, want %q", got, tc.want)
			}
		})
	}
}
