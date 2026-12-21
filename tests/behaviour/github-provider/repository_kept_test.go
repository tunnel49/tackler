package githubprovider_test

import (
	"strings"
	"testing"
)

// Scenario: A repository that can't be seen fails the read
func TestARepositoryThatCantBeSeenFailsTheRead(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
	api.HideRepo("tunnel49/weft")
	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan reading the live objects exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(said, "tunnel49/weft") || !strings.Contains(said, "can't be seen") {
		t.Errorf("the plan's output doesn't name tunnel49/weft and say it can't be seen:\n%s", out)
	}
	if state := w.must("state", "list"); !strings.Contains(state, "github_repository.weft") {
		t.Errorf("the state lists %q, want it to still hold github_repository.weft", state)
	}
	if got := writes(api.Requests()[before:]); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}
