package githubprovider_test

import (
	"strings"
	"testing"
)

// applyFails plans and applies w's configuration, and fails the test unless the apply fails
// with a message naming repo and holding GitHub's Not Found, leaving no settings in the state.
func applyFails(t *testing.T, w *workDir, repo string) {
	t.Helper()
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(said, repo) || !strings.Contains(said, "Not Found") {
		t.Errorf("the apply's output doesn't name %s and hold GitHub's Not Found:\n%s", repo, out)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_repository_settings") {
		t.Errorf("the state lists %q, want no github_repository_settings", state)
	}
}

// Scenario: A missing repository is not created
func TestAMissingRepositoryIsNotCreated(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsFor("nowhere", true)).at(api)
	applyFails(t, w, "tunnel49/nowhere")
	for _, r := range writes(api.Requests()) {
		if r.Method == "POST" {
			t.Errorf("the apply sent %s %s, want no repository created", r.Method, r.Path)
		}
	}
	if api.RepoSettings("tunnel49/nowhere").DeleteBranchOnMerge {
		t.Error("tunnel49/nowhere has settings, want no such repository")
	}
}

// Scenario: A hidden repository fails the apply
func TestAHiddenRepositoryFailsTheApply(t *testing.T) {
	api := settingsAPI(t)
	api.HideRepo("tunnel49/tackler")
	w := newWorkDir(t, settingsConfiguration).at(api)
	applyFails(t, w, "tunnel49/tackler")
}
