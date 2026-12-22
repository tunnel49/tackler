// Behaviour tests for stage 2's GitHub Projects, one per scenario of the github-projects spec
// (openspec/specs/github-projects/spec.md), run as labels_test.go runs the labels' scenarios.
package stages_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// weaveProject is the Weave project's address in stage 2.
const weaveProject = `module.planning.github_project.this["weave"]`

// Requirement: Stage 2 plans the configured projects

// Scenario: Each configured project is planned
func TestEachConfiguredProjectIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:     "Each configured project is planned",
		stage:    "2-workloads",
		file:     "configured-projects.tftest.hcl",
		projects: "board-and-plain.projects.yaml",
	})
}

// Scenario: The Weave project is configured
func TestTheWeaveProjectIsConfigured(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The Weave project is configured",
		stage: "2-workloads",
		file:  "weave-project-configured.tftest.hcl",
	})
}

// Requirement: A changed project is corrected in place

// Scenario: A new title updates in place
// (As "A turned-off setting updates in place", with the helper module set-projects/.)
func TestANewTitleUpdatesInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:     "A new title updates in place",
		stage:    "2-workloads",
		file:     "new-project-title.tftest.hcl",
		projects: "board-and-plain.projects.yaml",
		planRun:  "plan_with_the_new_title",
		want: []string{
			`# module.planning.github_project.this["board"] will be updated in-place
			~ resource "github_project" "this" {
			      id                = "1"
			    ~ title             = "Board" -> "Roadmap"
			      # (2 unchanged attributes hidden)
			  }`,
			"Plan: 0 to add, 1 to change, 0 to destroy.",
		},
	})
}

// Requirement: A project taken out of the configuration is left as it is

// Scenario: A project taken out is left untouched on GitHub
// (On a liveStage, as "A repository taken out is left untouched on GitHub".)
func TestAProjectTakenOutIsLeftUntouchedOnGitHub(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	api.SetProject("tunnel49", githubapi.Project{Number: 7, Title: "Old"})
	api.SetProject("tunnel49", githubapi.Project{Number: 8, Title: "Old"})
	s := newLiveStage(t, "2-workloads", api, "")
	apply := append([]string{"apply", "-input=false", "-auto-approve", "-target=module.planning"}, stage2Inputs...)

	s.plant("2-workloads", "board-and-plain.projects.yaml", "config/github/projects.yaml")
	s.must(apply...)
	if p, _ := api.ProjectNumbered("tunnel49", 8); p.Title != "Plain" {
		t.Fatalf("after the first apply project 8 is titled %q, want Plain", p.Title)
	}

	s.plant("2-workloads", "board-only.projects.yaml", "config/github/projects.yaml")
	before := len(api.Requests())
	s.must(apply...)

	noWrite(t, api.Requests()[before:])
	if p, _ := api.ProjectNumbered("tunnel49", 8); p.Title != "Plain" {
		t.Errorf("project 8 is titled %q, want it kept as it was, Plain", p.Title)
	}
	if state := s.must("state", "list"); strings.Contains(state, `github_project.this["plain"]`) {
		t.Errorf("the state still holds plain:\n%s", state)
	}
}

// noWrite fails the test for each request that isn't a GET.
func noWrite(t *testing.T, requests []githubapi.Request) {
	t.Helper()
	for _, r := range requests {
		if r.Method != http.MethodGet {
			t.Errorf("sent %s %s %s, want no write", r.Method, r.Path, r.Body)
		}
	}
}

// Requirement: Stage 2 plans projects without GitHub

// Scenario: Projects are planned with no request to GitHub
func TestProjectsArePlannedWithNoRequestToGitHub(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	s := newLiveStage(t, "2-workloads", api, "")
	s.must(append([]string{"plan", "-refresh=false", "-input=false", "-out=plan"}, stage2Inputs...)...)

	got := labelChange(t, s.changes("plan"), weaveProject).Change
	if !slices.Equal(got.Actions, []string{"create"}) || got.After["number"] != 2.0 || got.After["title"] != "Weave" {
		t.Errorf("the plan proposes %v of %v, want project 2 titled Weave created", got.Actions, got.After)
	}
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("the fake GitHub API received %d requests, want none: %+v", len(reqs), reqs)
	}
}

// Requirement: The live Weave project is adopted unchanged

// describedWeave is the repository's description of the Weave project.
func describedWeave(t *testing.T) importdesc.Description {
	t.Helper()
	descs, problems, err := importdesc.Read(root, "tofu/2-workloads")
	if err != nil || len(problems) > 0 {
		t.Fatalf("stage 2's descriptions: %v %v", err, problems)
	}
	for _, d := range descs {
		if d.To == weaveProject {
			return d
		}
	}
	t.Fatalf("tofu/2-workloads/imports/ holds no description of %s", weaveProject)
	return importdesc.Description{}
}

// Scenario: The described Weave project plans no change
// (The state seeded as Plan seeds it, stage.Seed.)
func TestTheDescribedWeaveProjectPlansNoChange(t *testing.T) {
	t.Parallel()
	desc := describedWeave(t)
	s := newLiveStage(t, "2-workloads", githubapi.New(t), "")
	empty := `{"version":4,"terraform_version":"1.13.0","serial":1,"lineage":"weave-project-test","outputs":{},"resources":[]}`
	seeded, err := stage.Seed([]byte(empty), []importdesc.Description{desc})
	if err != nil {
		t.Fatalf("stage.Seed: %v", err)
	}
	f := filepath.Join(t.TempDir(), "seeded.tfstate")
	if err := os.WriteFile(f, seeded, 0o600); err != nil {
		t.Fatal(err)
	}
	s.must("state", "push", f)
	s.must(append([]string{"plan", "-refresh=false", "-input=false", "-out=plan"}, stage2Inputs...)...)

	if got := labelChange(t, s.changes("plan"), weaveProject).Change; !slices.Equal(got.Actions, []string{"no-op"}) {
		t.Errorf("the plan proposes %v, from %v to %v, want no change", got.Actions, got.Before, got.After)
	}
}

// Scenario: The Weave project is imported without a write
// (With the repository's own maintenance.tf, whose import blocks the harness takes out of the
// stage's copy; what the plan reads is compared as Apply compares it, stage.LiveDifferences.)
func TestTheWeaveProjectIsImportedWithoutAWrite(t *testing.T) {
	t.Parallel()
	desc := describedWeave(t)
	text := func(name string) string {
		var v string
		if err := json.Unmarshal(desc.Attributes[name], &v); err != nil {
			t.Fatalf("the description's %s: %v", name, err)
		}
		return v
	}
	api := githubapi.New(t)
	api.SetProject("tunnel49", githubapi.Project{Number: 2, Title: text("title"), ShortDescription: text("short_description")})
	live, _ := api.ProjectNumbered("tunnel49", 2)
	id, err := json.Marshal(live.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	desc.Attributes["id"] = id

	s := newLiveStage(t, "2-workloads", api, "")
	maintenance, err := os.ReadFile(filepath.Join(root, "tofu", "2-workloads", "maintenance.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "maintenance.tf"), maintenance, 0o644); err != nil {
		t.Fatal(err)
	}
	s.must(append([]string{"plan", "-input=false", "-target=module.planning", "-out=plan"}, stage2Inputs...)...)

	got := labelChange(t, s.changes("plan"), weaveProject).Change
	if len(got.Importing) == 0 || !slices.Equal(got.Actions, []string{"no-op"}) {
		t.Errorf("the plan proposes %v, importing %s, want an import with no change", got.Actions, got.Importing)
	}
	differ, err := stage.LiveDifferences([]byte(s.must("show", "-json", "plan")), []importdesc.Description{desc})
	if err != nil || len(differ) != 0 {
		t.Errorf("the imported project differs from its description: %+v (%v)", differ, err)
	}

	// The saved plan holds every input but the ephemeral tokens.
	s.must("apply", "-input=false", "-var=token_labels=none", "-var=token_repos=none", "-var=token_planning=none", "plan")
	noWrite(t, api.Requests())
	if state := s.must("state", "list"); !strings.Contains(state, weaveProject) {
		t.Errorf("the state doesn't hold %s:\n%s", weaveProject, state)
	}
	// The description names the provider configuration as the state writes it.
	provider, err := json.Marshal(desc.Provider)
	if err != nil {
		t.Fatal(err)
	}
	if state := s.must("state", "pull"); !strings.Contains(state, `"provider":`+string(provider)) {
		t.Errorf("the state doesn't record the described provider %s:\n%s", provider, state)
	}
}
