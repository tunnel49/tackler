package githubprovider_test

import (
	"reflect"
	"slices"
	"strings"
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
	want := map[string]any{"id": "tackler", "repository": "tackler", "delete_branch_on_merge": true, "pull_request_creation_policy": nil,
		"squash_merge_commit_title": nil, "squash_merge_commit_message": nil, "merge_commit_title": nil, "merge_commit_message": nil,
		"has_wiki": nil, "allow_squash_merge": nil, "allow_merge_commit": nil, "allow_rebase_merge": nil, "allow_auto_merge": nil, "issue_creation_policy": nil, "topics": nil}
	if got := w.stateValues("github_repository_settings.tackler"); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records github_repository_settings.tackler as %v, want %v", got, want)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

// Scenario: A setting GitHub doesn't show fails the import
func TestASettingGitHubDoesNotShowFailsTheImport(t *testing.T) {
	api := settingsAPI(t)
	api.SetRepoSettings("tunnel49/tackler", settingsOn)
	api.HideMergeSettings("tunnel49/tackler")
	w := newWorkDir(t, settingsImport).at(api)
	w.must("init", "-input=false")
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan with an import block exited 0, want a failure:\n%s", out)
	}
	for _, s := range []string{"delete_branch_on_merge", "tunnel49/tackler"} {
		if !strings.Contains(out, s) {
			t.Errorf("the plan's message doesn't hold %q:\n%s", s, out)
		}
	}
	// A failed first plan may leave no state file at all, which holds no settings either.
	state, code := w.tofu("state", "list")
	if code != 0 && !strings.Contains(state, "No state file was found") {
		t.Fatalf("tofu state list exited %d:\n%s", code, state)
	}
	if code == 0 && strings.Contains(state, "github_repository_settings") {
		t.Errorf("the state lists %q, want no github_repository_settings", state)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}
