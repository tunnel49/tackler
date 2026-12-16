package githubprovider_test

import (
	"strings"
	"testing"
)

// Scenario: A hidden repository fails the settings' read
func TestAHiddenRepositoryFailsTheSettingsRead(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	api.HideRepo("tunnel49/tackler")
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan reading the live objects exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(said, "tunnel49/tackler") || !strings.Contains(said, "can't be seen") {
		t.Errorf("the plan's output doesn't name tunnel49/tackler and say it can't be seen:\n%s", out)
	}
	if state := w.must("state", "list"); !strings.Contains(state, "github_repository_settings.tackler") {
		t.Errorf("the state lists %q, want it to still hold github_repository_settings.tackler", state)
	}
}
