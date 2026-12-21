package githubprovider_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// rulesetConfiguration is the spec's "ruleset configuration".
const rulesetConfiguration = `terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "token" {
  type      = string
  ephemeral = true
}

provider "github" {
  owner = "tunnel49"
  token = var.token
}

resource "github_repository_ruleset" "main" {
  repository       = "tackler"
  name             = "main"
  target           = "branch"
  enforcement      = "active"
  include          = ["~DEFAULT_BRANCH"]
  deletion         = true
  non_fast_forward = true
}
`

// rulesetImport is the ruleset configuration with an import block taking id into
// github_repository_ruleset.main.
func rulesetImport(id string) string {
	return rulesetConfiguration + `
import {
  to = github_repository_ruleset.main
  id = "` + id + `"
}
`
}

// mainRuleset is the ruleset main with ID 42, exactly as the ruleset configuration describes it.
var mainRuleset = githubapi.Ruleset{
	ID: 42, Name: "main", Target: "branch", Enforcement: "active",
	Include: []string{"~DEFAULT_BRANCH"}, Rules: []string{"deletion", "non_fast_forward"},
}

// Scenario: A ruleset is imported with no change
func TestARulesetIsImportedWithNoChange(t *testing.T) {
	api := newAPI(t)
	api.SetRuleset("tunnel49/tackler", mainRuleset)
	w := newWorkDir(t, rulesetImport("tackler/42")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_repository_ruleset.main" ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "tackler/42" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of tackler/42 into github_repository_ruleset.main with no other change", changes)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	want := map[string]any{
		"id": "tackler/42", "repository": "tackler", "name": "main", "target": "branch",
		"enforcement": "active", "include": []any{"~DEFAULT_BRANCH"}, "exclude": []any{},
		"deletion": true, "non_fast_forward": true, "required_linear_history": false, "update": false,
	}
	if got := w.stateValues("github_repository_ruleset.main"); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records github_repository_ruleset.main as %v, want %v", got, want)
	}

	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	if changes := w.changes("again"); len(changes) != 1 || !slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Errorf("the second plan proposes %+v, want no change", changes)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

// failedPlan plans w, which must fail, and returns its output after checking that no write
// was made and the state holds no ruleset.
func failedPlan(t *testing.T, w *workDir, api *githubapi.Server) string {
	t.Helper()
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	// A failed first plan may leave no state file at all, which holds no ruleset either.
	if state, code := w.tofu("state", "list"); code == 0 && strings.Contains(state, "github_repository_ruleset") {
		t.Errorf("the state lists %q, want no github_repository_ruleset", state)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
	return out
}

// Scenario: An import of a missing ruleset fails
func TestAnImportOfAMissingRulesetFails(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, rulesetImport("tackler/7")).at(api)
	w.must("init", "-input=false")
	out := failedPlan(t, w, api)
	for _, s := range []string{"7", "tunnel49/tackler"} {
		if !strings.Contains(out, s) {
			t.Errorf("the plan's message doesn't hold %q:\n%s", s, out)
		}
	}
	if !strings.Contains(out, "doesn't exist") {
		t.Errorf("the plan's message doesn't say the ruleset doesn't exist:\n%s", out)
	}
}

// Scenario: A ruleset import id of the wrong form fails
func TestARulesetImportIDOfTheWrongFormFails(t *testing.T) {
	for _, id := range []string{"42", "tackler/main"} {
		t.Run(id, func(t *testing.T) {
			api := newAPI(t)
			api.SetRuleset("tunnel49/tackler", mainRuleset)
			w := newWorkDir(t, rulesetImport(id)).at(api)
			w.must("init", "-input=false")
			// OpenTofu wraps long messages, so the form may be split across lines.
			out := strings.Join(strings.Fields(failedPlan(t, w, api)), " ")
			if !strings.Contains(out, "<repository>/<ruleset ID>") {
				t.Errorf("the plan's message doesn't give the form <repository>/<ruleset ID>:\n%s", out)
			}
			if got := api.Requests(); len(got) != 0 {
				t.Errorf("the fake GitHub API got the requests %+v, want none", got)
			}
		})
	}
}

// Scenario: An import of a ruleset with a rule Tackler doesn't manage fails
func TestAnImportOfARulesetWithARuleTacklerDoesNotManageFails(t *testing.T) {
	api := newAPI(t)
	unmanaged := mainRuleset
	unmanaged.Rules = append(slices.Clone(mainRuleset.Rules), "required_status_checks")
	api.SetRuleset("tunnel49/tackler", unmanaged)
	w := newWorkDir(t, rulesetImport("tackler/42")).at(api)
	w.must("init", "-input=false")
	out := strings.Join(strings.Fields(failedPlan(t, w, api)), " ")
	for _, s := range []string{"required_status_checks", "ruleset main"} {
		if !strings.Contains(out, s) {
			t.Errorf("the plan's message doesn't hold %q:\n%s", s, out)
		}
	}
}
