package githubprovider_test

import (
	"slices"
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

// Scenario: Planning a repository from the state alone makes no request
func TestPlanningARepositoryFromTheStateAloneMakesNoRequest(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
	w.write(repositoryFor("weft", "private", ""))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=tfplan", "-var=token=none")
	changes := w.proposed("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_repository.weft" || !slices.Equal(changes[0].Change.Actions, []string{"update"}) {
		t.Errorf("the plan proposes %+v, want an update in place of github_repository.weft", changes)
	}
	if got := api.Requests()[before:]; len(got) != 0 {
		t.Errorf("the fake GitHub API got %+v during the plan, want no request", got)
	}
}

// Scenario: A repository taken out is only forgotten
func TestARepositoryTakenOutIsOnlyForgotten(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	w.write(head)
	before := len(api.Requests())
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	if got := writes(api.Requests()[before:]); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
	if _, ok := api.Repository("tunnel49/weft"); !ok {
		t.Error("tunnel49/weft is gone, want it kept")
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_repository.weft") {
		t.Errorf("the state lists %q, want github_repository.weft forgotten", state)
	}
}
