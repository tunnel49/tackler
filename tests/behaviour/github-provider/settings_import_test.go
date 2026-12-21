package githubprovider_test

import (
	"reflect"
	"slices"
	"testing"
)

// settingsImport is the settings configuration with an import block taking tackler into
// github_repository_settings.tackler.
var settingsImport = settingsConfiguration + `
import {
  to = github_repository_settings.tackler
  id = "tackler"
}
`

// Scenario: Repository settings are imported with no change
func TestRepositorySettingsAreImportedWithNoChange(t *testing.T) {
	api := settingsAPI(t)
	api.SetRepoSettings("tunnel49/tackler", settingsOn)
	w := newWorkDir(t, settingsImport).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_repository_settings.tackler" ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "tackler" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of tackler into github_repository_settings.tackler with no other change", changes)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	want := map[string]any{"id": "tackler", "repository": "tackler", "delete_branch_on_merge": true}
	if got := w.stateValues("github_repository_settings.tackler"); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records github_repository_settings.tackler as %v, want %v", got, want)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

