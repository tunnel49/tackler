package githubprovider_test

import (
	"strings"
	"testing"
)

// Scenario: An import of repository settings fails
func TestAnImportOfRepositorySettingsFails(t *testing.T) {
	// With the setting already on, an import that worked would plan no change, so only the
	// provider's refusal fails the plan.
	api := settingsAPI(t)
	api.SetRepoSettings("tunnel49/tackler", settingsOn)
	configuration := settingsConfiguration + `
import {
  to = github_repository_settings.tackler
  id = "tackler"
}
`
	w := newWorkDir(t, configuration).at(api)
	w.must("init", "-input=false")
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan with an import block exited 0, want a failure:\n%s", out)
	}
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
