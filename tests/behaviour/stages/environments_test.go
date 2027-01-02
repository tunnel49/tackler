// Behaviour tests for the environments stage 2 manages, one per scenario of the github-environments
// spec (openspec/specs/github-environments/spec.md), run as labels_test.go runs the labels' scenarios.
package stages_test

import (
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// environmentAddresses starts the address of every environment of stage 2.
const environmentAddresses = "module.repos.github_repository_environment.this["

// Requirement: Stage 2 manages the environments in its configuration

// Scenario: The repositories' environments are configured
func TestTheRepositoriesEnvironmentsAreConfigured(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The repositories' environments are configured",
		stage: "2-github",
		file:  "environments-configured.tftest.hcl",
	})
}

// Scenario: An environment with a setting left out is refused
func TestAnEnvironmentWithASettingLeftOutIsRefused(t *testing.T) {
	t.Parallel()
	settings := []string{"reviewers: []", "prevent_self_review: false", "admins_can_bypass: false", "branches: [main]"}
	s := newLiveStage(t, "2-github", githubapi.New(t), "")
	config := filepath.Join(s.dir, "..", "..", "config", "github", "environments.yaml")
	for i, left := range settings {
		rest := slices.Delete(slices.Clone(settings), i, i+1)
		if err := os.WriteFile(config, []byte("tackler:\n  example: {"+strings.Join(rest, ", ")+"}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, code := tofu(t, s.dir, s.env, append([]string{"plan", "-refresh=false", "-input=false"}, stage2Inputs...)...)
		name, _, _ := strings.Cut(left, ":")
		if code == 0 || !strings.Contains(out, `"`+name+`" is required`) {
			t.Errorf("without %s the plan exited %d, want a failure that names it:\n%s", name, code, out)
		}
	}
}

// Requirement: Live environments are imported

// liveEnvironments gives api every environment stage 2 describes, as its description has it, and
// returns the descriptions by their address.
func liveEnvironments(t *testing.T, api *githubapi.Server) map[string]importdesc.Description {
	t.Helper()
	descs, problems, err := importdesc.Read(root, "tofu/2-github")
	if err != nil || len(problems) > 0 {
		t.Fatalf("stage 2's descriptions: %v %v", err, problems)
	}
	described := map[string]importdesc.Description{}
	for _, d := range descs {
		if !strings.HasPrefix(d.To, environmentAddresses) {
			continue
		}
		var a struct {
			Repository        string   `json:"repository"`
			Name              string   `json:"name"`
			Reviewers         []string `json:"reviewers"`
			PreventSelfReview bool     `json:"prevent_self_review"`
			AdminsCanBypass   bool     `json:"admins_can_bypass"`
			Branches          []string `json:"branches"`
		}
		attributes(t, d, &a)
		api.SetUsers(a.Reviewers...)
		api.SetEnvironment("tunnel49/"+a.Repository, githubapi.Environment{
			Name: a.Name, Reviewers: a.Reviewers, PreventSelfReview: a.PreventSelfReview,
			AdminsCanBypass: a.AdminsCanBypass, Custom: a.Branches != nil, Branches: a.Branches,
		})
		described[d.To] = d
	}
	return described
}

// Scenario: The live environments are imported unchanged
// Scenario: Loom's open environments are limited to main
// (As "The live rulesets are imported and left with their configuration", for the environments alone.)
func TestTheLiveEnvironmentsAreImportedUnchanged(t *testing.T) {
	t.Parallel()
	const target = "-target=module.repos.github_repository_environment.this"
	api := githubapi.New(t)
	for _, name := range []string{"tackler", "loom"} { // the ones the stage creates are created on the way
		api.SetRepository("tunnel49/"+name, githubapi.Repository{Visibility: "public", Readme: true})
	}
	described := liveEnvironments(t, api)
	if len(described) != 11 {
		t.Fatalf("stage 2 describes %d environments, want tackler's 3 and loom's 8", len(described))
	}
	ids := map[string]string{}
	for to, d := range described {
		ids[to] = d.ID
	}
	sealed, _ := seededPlan(t, "module.repos", []string{target}, described)

	s := newLiveStage(t, "2-github", api, "")
	maintenance, err := os.ReadFile(filepath.Join(root, "tofu", "2-github", "maintenance.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "maintenance.tf"), maintenance, 0o644); err != nil {
		t.Fatal(err)
	}
	s.must(append([]string{"plan", "-input=false", target, "-out=plan"}, stage2Inputs...)...)
	fresh := []byte(s.must("show", "-json", "plan"))
	changes := moduleChanges(s, "module.repos", "plan")
	limited := map[string]bool{"loom/prepare": true, "loom/act": true, "loom/finalize": true, "loom/build": true}
	for to, d := range described {
		c, actions := changes[to].Change, []string{"no-op"}
		if limited[d.ID] {
			actions = []string{"update"}
		}
		if len(c.Importing) == 0 || !slices.Equal(c.Actions, actions) {
			t.Errorf("the plan proposes %v for %s, importing %s, want an import with %v", c.Actions, to, c.Importing, actions)
		}
		for name, after := range c.After {
			if name != "branches" && !reflect.DeepEqual(c.Before[name], after) {
				t.Errorf("the plan changes %s of %s from %v to %v, want at most its branches changed", name, to, c.Before[name], after)
			}
		}
	}
	if differ, err := stage.LiveDifferences(fresh, slices.Collect(maps.Values(described))); err != nil || len(differ) != 0 {
		t.Errorf("the imported environments differ from their descriptions: %+v (%v)", differ, err)
	}
	if differ, err := stage.CompareImporting(sealed, fresh, ids); err != nil || len(differ) != 0 {
		t.Errorf("the plan differs from the sealed one: %+v (%v)", differ, err)
	}

	s.must("apply", "-input=false", "-var=token_labels=none", "-var=token_repos=none", "-var=token_planning=none", "plan")
	for _, r := range api.Requests() {
		_, environment, found := strings.Cut(r.Path, "/environments/")
		environment, _, _ = strings.Cut(environment, "/")
		if found && r.Method != http.MethodGet && !(strings.Contains(r.Path, "/loom/") && limited["loom/"+environment]) {
			t.Errorf("the apply sent %s %s, want no write to this environment", r.Method, r.Path)
		}
	}
	for id := range limited {
		_, name, _ := strings.Cut(id, "/")
		want := githubapi.Environment{Name: name, AdminsCanBypass: true, Custom: true, Branches: []string{"main"}}
		if got, ok := api.Environment("tunnel49/loom", name); !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s is %+v, want %+v", id, got, want)
		}
	}
}
