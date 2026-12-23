package githubprovider_test

import (
	"slices"
	"testing"
)

// Scenario: A new name renames the repository in place
func TestANewNameRenamesTheRepositoryInPlace(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
	w.write(repositoryFor("warp", "public", ""))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	changes := w.proposed("tfplan")
	if len(changes) != 1 || !slices.Equal(changes[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want an update in place of github_repository.weft", changes)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	onlyFields(t, writes(api.Requests()[before:]), "tunnel49/weft", map[string]any{"name": "warp"})
	if _, ok := api.Repository("tunnel49/weft"); ok {
		t.Error("tunnel49/weft still exists, want it renamed")
	}
	if _, ok := api.Repository("tunnel49/warp"); !ok {
		t.Error("tunnel49/warp doesn't exist, want tunnel49/weft renamed to it")
	}
	if id := w.stateValues("github_repository.weft")["id"]; id != "warp" {
		t.Errorf("the state records the id as %v, want warp", id)
	}
}
