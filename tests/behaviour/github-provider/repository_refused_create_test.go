package githubprovider_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// applyRefused plans and applies w's configuration, and fails the test unless the apply fails
// with a message holding every one of want, leaving no github_repository in the state.
func applyRefused(t *testing.T, w *workDir, want ...string) {
	t.Helper()
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	for _, s := range want {
		if !strings.Contains(said, s) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", s, out)
		}
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_repository.") {
		t.Errorf("the state lists %q, want no github_repository", state)
	}
}

// Scenario: A template that can't be used fails the apply
func TestATemplateThatCantBeUsedFailsTheApply(t *testing.T) {
	api := repositoryAPI(t)
	w := newWorkDir(t, repositoryFor("weft", "public", "tackler")).at(api)
	applyRefused(t, w, "template tunnel49/tackler", "Not Found")
	if _, ok := api.Repository("tunnel49/weft"); ok {
		t.Error("tunnel49/weft exists, want it not created")
	}
}

// Scenario: A repository that already exists is not changed
func TestARepositoryThatAlreadyExistsIsNotChanged(t *testing.T) {
	api := repositoryAPI(t)
	api.SetRepository("tunnel49/weft", githubapi.Repository{Visibility: "private"})
	w := newWorkDir(t, repositoryConfiguration).at(api)
	applyRefused(t, w, "name already exists", "import")
	if got, _ := api.Repository("tunnel49/weft"); got.Visibility != "private" {
		t.Errorf("tunnel49/weft is %+v, want it still private", got)
	}
}
