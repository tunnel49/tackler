package bootstrap_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// Scenario: A program-made object outside main's state is imported
func TestPlannedChangesAreClassified(t *testing.T) {
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: `google_folder.units`, Actions: []string{"create"}, After: map[string]any{"display_name": "units"}},
		{Address: `google_storage_bucket.state`, Actions: []string{"update"}, Before: map[string]any{}, After: map[string]any{}},
		{Address: `google_storage_bucket_iam_member.state["resman-rw"]`, Actions: []string{"delete", "create"}, Before: map[string]any{}, After: map[string]any{}},
		{Address: `google_kms_crypto_key.state["resman"]`, Actions: []string{"no-op"}, Before: map[string]any{}, After: map[string]any{}},
	}}
	got, err := bootstrap.PlannedChanges([]byte(plan.JSON()))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{bootstrap.Create, bootstrap.Update, bootstrap.Replace}
	if len(got) != len(want) || got[0].Type != "google_folder" || got[0].After["display_name"] != "units" {
		t.Fatalf("PlannedChanges = %+v, want the create, the update and the replacement, no no-op", got)
	}
	for i, k := range want {
		if got[i].Kind != k {
			t.Errorf("%s: kind %q, want %q", got[i].Address, got[i].Kind, k)
		}
	}
}
