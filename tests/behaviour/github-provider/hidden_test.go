package githubprovider_test

import (
	"strings"
	"testing"
)

// Scenario: A hidden repository fails the read
func TestAHiddenRepositoryFailsTheRead(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	// GitHub answers 404 for the label as it does for a deleted one (1.10, which plans to create
	// it again); only the repository being out of sight makes this one a failure.
	api.HideRepo("tunnel49/tackler")
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan reading the live objects exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(said, "tunnel49/tackler") || !strings.Contains(said, "can't be seen") {
		t.Errorf("the plan's output doesn't name tunnel49/tackler and say it can't be seen:\n%s", out)
	}
	if state := w.must("state", "list"); !strings.Contains(state, "github_label.smoke") {
		t.Errorf("the state lists %q, want it to still hold github_label.smoke", state)
	}
}
