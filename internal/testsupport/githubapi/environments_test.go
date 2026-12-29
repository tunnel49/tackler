package githubapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

func TestServesAndChangesAnEnvironment(t *testing.T) {
	api := githubapi.New(t)
	api.SetUsers("Example-Owner")
	api.SetEnvironment("tunnel49/tackler", githubapi.Environment{Name: "approve", Reviewers: []string{"example-owner"}, Custom: true, Branches: []string{"main"}})
	env := api.URL() + "/repos/tunnel49/tackler/environments/approve"

	code, body := get(t, env, "t")
	if code != http.StatusOK || !strings.Contains(body, `"custom_branch_policies":true`) || !strings.Contains(body, `"login":"example-owner"`) {
		t.Errorf("%d %s, want the environment with its reviewer and custom branches", code, body)
	}
	if code, _ := get(t, api.URL()+"/users/example-owner", "t"); code != http.StatusOK {
		t.Errorf("a known user answered %d, want 200", code)
	}
	if code, _ := get(t, api.URL()+"/users/nobody", "t"); code != http.StatusNotFound {
		t.Errorf("an unknown user answered %d, want 404", code)
	}
	if code, _ := get(t, api.URL()+"/repos/tunnel49/tackler/environments/other", "t"); code != http.StatusNotFound {
		t.Errorf("a missing environment answered %d, want 404", code)
	}

	// A PUT keeps the branch policies while they stay custom, and a reviewer must be a user.
	if code, body := do(t, http.MethodPut, env, "t", `{"reviewers":[{"type":"User","id":1}],"can_admins_bypass":true,"deployment_branch_policy":{"protected_branches":false,"custom_branch_policies":true}}`); code != http.StatusUnprocessableEntity {
		t.Errorf("a reviewer that is no user answered %d %s, want 422", code, body)
	}
	if code, body := do(t, http.MethodPut, env, "t", `{"reviewers":null,"can_admins_bypass":true,"deployment_branch_policy":{"protected_branches":false,"custom_branch_policies":true}}`); code != http.StatusOK {
		t.Fatalf("%d %s, want the environment changed", code, body)
	}
	got, _ := api.Environment("tunnel49/tackler", "approve")
	if len(got.Reviewers) != 0 || !got.AdminsCanBypass || !slices.Equal(got.Branches, []string{"main"}) || !got.Custom {
		t.Errorf("the environment is %+v, want no reviewer, bypass allowed and main kept", got)
	}

	// Branch policies: added and deleted one at a time, by ID.
	if code, _ := do(t, http.MethodPost, env+"/deployment-branch-policies", "t", `{"name":"release/*","type":"branch"}`); code != http.StatusOK {
		t.Errorf("adding a branch answered %d, want 200", code)
	}
	if code, _ := do(t, http.MethodPost, env+"/deployment-branch-policies", "t", `{"name":"release/*","type":"branch"}`); code != http.StatusConflict {
		t.Errorf("adding a branch twice answered %d, want 409", code)
	}
	_, list := get(t, env+"/deployment-branch-policies", "t")
	if !strings.Contains(list, `"total_count":2`) || !strings.Contains(list, `"release/*"`) {
		t.Errorf("the branches are %s, want main and release/*", list)
	}
	if code, _ := do(t, http.MethodPut, env, "t", `{"deployment_branch_policy":null}`); code != http.StatusOK {
		t.Errorf("opening it to every branch answered %d, want 200", code)
	}
	if code, _ := do(t, http.MethodPost, env+"/deployment-branch-policies", "t", `{"name":"x"}`); code != http.StatusUnprocessableEntity {
		t.Errorf("adding a branch to an environment open to all answered %d, want 422", code)
	}

	// Every write is in the history, and a delete makes it missing.
	if code, _ := do(t, http.MethodDelete, env, "t", ""); code != http.StatusNoContent {
		t.Errorf("deleting answered %d, want 204", code)
	}
	history := api.EnvironmentHistory("tunnel49/tackler", "approve")
	if len(history) != 4 || history[3] != nil || history[1] == nil || !slices.Equal(history[1].Branches, []string{"main", "release/*"}) {
		t.Errorf("the history is %v, want four entries: changed, one branch added, opened to all, missing", history)
	}

	api.SetEnvironment("tunnel49/tackler", githubapi.Environment{Name: "approve"})
	api.IgnoreAdminsCanBypass()
	do(t, http.MethodPut, env, "t", `{"can_admins_bypass":true}`)
	if got, _ := api.Environment("tunnel49/tackler", "approve"); got.AdminsCanBypass {
		t.Errorf("the environment lets administrators bypass it, want the write ignored")
	}
	api.HideRepo("tunnel49/tackler")
	if code, _ := get(t, env, "t"); code != http.StatusNotFound {
		t.Errorf("a hidden repository answered %d, want 404", code)
	}
}
