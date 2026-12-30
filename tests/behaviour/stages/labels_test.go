// Behaviour tests for stage 2's labels, one per scenario of the github-labels spec
// (openspec/specs/github-labels/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/2-github/ with stand-in providers, as
// stages_test.go describes; Tackler's provider is served in the test process (withProvider). The rename
// scenario runs on a liveStage instead, with the fake GitHub API (stages_test.go says why).
package stages_test

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// stage2Inputs are the test inputs, as liveStage passes them: owner tunnel49, the placeholder
// token none for every module, seed project t49-seedaa (number 123456789012) and the image
// digest sha256: followed by 64 a, and the key ring t49-ringaa.
var stage2Inputs = []string{"-var=owner=tunnel49", "-var=token_labels=none", "-var=token_repos=none", "-var=token_planning=none",
	"-var=seed_project=t49-seedaa", "-var=seed_project_number=123456789012",
	"-var=kms_key_ring=projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa", "-var=signin_image=sha256:" + strings.Repeat("a", 64)}

// Requirement: Stage 2 plans the configured labels

// Scenario: Main's smoke label stays
func TestMainsSmokeLabelStays(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Main's smoke label stays",
		stage: "2-github",
		file:  "main-smoke-label-stays.tftest.hcl",
	})
}

// Scenario: Weave has loom's labels for ideas, outdated issues, the focus and waiting designs
func TestWeaveHasLoomsLabels(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Weave has loom's labels for ideas, outdated issues, the focus and waiting designs",
		stage: "2-github",
		file:  "weave-labels.tftest.hcl",
	})
}

// Scenario: Each configured label is planned
func TestEachConfiguredLabelIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "Each configured label is planned",
		stage:  "2-github",
		file:   "configured-labels.tftest.hcl",
		labels: "tackler-and-loom.labels.yaml",
	})
}

// Scenario: A label without a description gets an empty one
func TestALabelWithoutADescriptionGetsAnEmptyOne(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "A label without a description gets an empty one",
		stage:  "2-github",
		file:   "empty-description.tftest.hcl",
		labels: "tackler-and-loom.labels.yaml",
	})
}

// Requirement: A changed label is corrected in place

// Scenario: A new colour updates the label in place
// (Stage 2 reads its labels with file(), so the scenario file's helper module set-labels/
// writes the stage copy's labels.yaml between the apply and the plan; see new-colour.tftest.hcl.
// The plan is read as `tofu test -verbose` prints it: an update in place of tackler:smoke that
// keeps its ID and changes its colour only (repository and description hidden as unchanged),
// and nothing else.)
func TestANewColourUpdatesTheLabelInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A new colour updates the label in place",
		stage:   "2-github",
		file:    "new-colour.tftest.hcl",
		labels:  "tackler-and-loom.labels.yaml",
		planRun: "plan_with_the_new_colour",
		want: []string{
			`# module.labels.github_label.this["tackler/tackler:smoke"] will be updated in-place
			~ resource "github_label" "this" {
			    ~ color = "0e8a16" -> "ff0000"
			      id    = "1"
			      name  = "tackler:smoke"
			      # (2 unchanged attributes hidden)
			  }`,
			"Plan: 0 to add, 1 to change, 0 to destroy.",
		},
	})
}

// Requirement: Only a label taken out of the configuration is deleted

// Scenario: A label taken out is deleted, the others kept
// (As "A new colour updates the label in place": the helper module set-labels/ writes the
// stage copy's labels.yaml without loom:test between the apply and the plan, and the plan is
// read as `tofu test -verbose` prints it; see label-taken-out.tftest.hcl.)
func TestALabelTakenOutIsDeletedTheOthersKept(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A label taken out is deleted, the others kept",
		stage:   "2-github",
		file:    "label-taken-out.tftest.hcl",
		labels:  "tackler-and-loom.labels.yaml",
		planRun: "plan_without_loom_test",
		want: []string{
			`# module.labels.github_label.this["loom/loom:test"] will be destroyed`,
			"Plan: 0 to add, 0 to change, 1 to destroy.",
		},
	})
}

// Requirement: A label is renamed in place with a rename note

// Scenario: A rename with its note renames in place
func TestARenameWithItsNoteRenamesInPlace(t *testing.T) {
	t.Parallel()
	// The note can't be in the code from the first run (see liveStage), so this scenario runs
	// on plain tofu with Tackler's provider and the fake GitHub API as the stand-in.
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	api.SetRepo("tunnel49/loom")
	s := newLiveStage(t, "2-github", api, "")
	testInputs := append([]string{"-input=false"}, stage2Inputs...)

	// Applied with the test inputs and the test labels.
	s.plant("2-github", "tackler-and-loom.labels.yaml", "config/github/labels.yaml")
	s.must(append([]string{"apply", "-auto-approve", "-target=module.labels"}, testInputs...)...)

	// Planned again with tackler:smoke renamed to tackler:proof and the rename note.
	s.plant("2-github", "tackler-proof-and-loom.labels.yaml", "config/github/labels.yaml")
	s.plant("2-github", "rename-smoke-to-proof.moved.tf", "tofu/2-github/maintenance.tf")
	s.must(append([]string{"plan", "-out=rename"}, testInputs...)...)

	const (
		from = `module.labels.github_label.this["tackler/tackler:smoke"]`
		to   = `module.labels.github_label.this["tackler/tackler:proof"]`
	)
	var renamed *planChange
	changes := s.changes("rename")
	for i, c := range changes {
		switch {
		case c.Address == to:
			renamed = &changes[i]
		case c.Address == signinService || listedSettings[c.Address] || createdRepositories[c.Address] || listedProjects[c.Address] || listedIssues[c.Address] || strings.HasPrefix(c.Address, rulesetAddresses) || strings.HasPrefix(c.Address, environmentAddresses): // not applied: the first apply targets module.labels
		case !slices.Equal(c.Change.Actions, []string{"no-op"}):
			t.Errorf("the plan proposes %v for %s, want no change but the rename", c.Change.Actions, c.Address)
		}
	}
	if renamed == nil {
		t.Fatalf("the plan has no change for %s, want the label renamed in place: %+v", to, changes)
	}
	if renamed.PreviousAddress != from || !slices.Equal(renamed.Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %v for %s (previous address %q), want an in-place update of the label at %s, not a delete and a create",
			renamed.Change.Actions, to, renamed.PreviousAddress, from)
	}
	if renamed.Change.Before["name"] != "tackler:smoke" || renamed.Change.After["name"] != "tackler:proof" {
		t.Errorf("the update changes the name from %v to %v, want tackler:smoke to tackler:proof", renamed.Change.Before["name"], renamed.Change.After["name"])
	}
	// Its name only: the ID, which the provider computes, is left out.
	for _, k := range []string{"repository", "color", "description"} {
		if !reflect.DeepEqual(renamed.Change.Before[k], renamed.Change.After[k]) {
			t.Errorf("the update changes %s from %v to %v, want the name changed only", k, renamed.Change.Before[k], renamed.Change.After[k])
		}
	}
}

// Scenario: The configuration says how to rename
// (Read as text, comments joined into one line. The file it names in tofu/2-github/ must
// exist and hold a commented example of the note, as main's moved.tf, now maintenance.tf: design.md, Decision 3.)
func TestTheConfigurationSaysHowToRename(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(root, "config", "github", "labels.yaml"))
	if err != nil {
		t.Fatalf("config/github/labels.yaml: %v", err)
	}
	var comments []string
	for _, l := range strings.Split(string(data), "\n") {
		if c, ok := strings.CutPrefix(strings.TrimSpace(l), "#"); ok {
			comments = append(comments, c)
		}
	}
	text := strings.Join(strings.Fields(strings.Join(comments, " ")), " ")
	for _, want := range []*regexp.Regexp{
		regexp.MustCompile(`(?i)renam\w* a label`),
		regexp.MustCompile(`moved block`),
		regexp.MustCompile(`(?i)same (PR|change|pull request)`),
		regexp.MustCompile(`(?i)deleted and created again`),
		regexp.MustCompile(`(?i)comes off every issue`),
	} {
		if !want.MatchString(text) {
			t.Errorf("config/github/labels.yaml's comments say nothing matching %s: %q", want, text)
		}
	}
	named := regexp.MustCompile(`tofu/2-github/([\w.-]+\.tf)`).FindStringSubmatch(text)
	if named == nil {
		t.Fatalf("config/github/labels.yaml names no file in tofu/2-github/ for the moved block: %q", text)
	}
	example, err := os.ReadFile(filepath.Join(root, "tofu", "2-github", named[1]))
	if err != nil {
		t.Fatalf("config/github/labels.yaml names tofu/2-github/%s for the moved block: %v", named[1], err)
	}
	if !regexp.MustCompile(`(?m)^#\s*moved\s*\{`).Match(example) {
		t.Errorf("tofu/2-github/%s holds no commented example of a moved block (`# moved {`)", named[1])
	}
}

// Requirement: loom's label for the focus is adopted

// Scenario: loom's label for the focus is taken over as it is
func TestLoomsLabelForTheFocusIsTakenOverAsItIs(t *testing.T) {
	t.Parallel()
	takenOverAsTheyAre(t, `module.labels.github_label.this["loom/⭐focus"]`)
}

// Requirement: The live labels for waiting designs are adopted

// Scenario: The labels for waiting designs are taken over as they are
func TestTheLabelsForWaitingDesignsAreTakenOverAsTheyAre(t *testing.T) {
	t.Parallel()
	takenOverAsTheyAre(t, `module.labels.github_label.this["loom/needs-approval"]`, `module.labels.github_label.this["dialekt/needs-approval"]`)
}

// takenOverAsTheyAre checks that each label has a description, and that the plan changes nothing in a label that is as described.
func takenOverAsTheyAre(t *testing.T, labels ...string) {
	t.Helper()
	described, problems, err := importdesc.Read(root, "tofu/2-github")
	if err != nil || len(problems) > 0 {
		t.Fatalf("stage 2's descriptions: %v %v", err, problems)
	}
	descs := map[string]importdesc.Description{}
	for _, d := range described {
		if slices.Contains(labels, d.To) {
			descs[d.To] = d
		}
	}
	if len(descs) != len(labels) {
		t.Fatalf("tofu/2-github/imports/ describes %d of the labels %v", len(descs), labels)
	}
	_, changes := seededPlan(t, "module.labels", []string{"-target=module.labels"}, descs)
	for _, label := range labels {
		if got := changes[label].Change.Actions; !slices.Equal(got, []string{"no-op"}) {
			t.Errorf("the plan proposes %v for %s, want no change", got, label)
		}
	}
}

// Requirement: Stage 2 is planned without GitHub

// Scenario: Stage 2 is planned with Tackler's provider and no network
func TestStage2IsPlannedWithTacklersProviderAndNoNetwork(t *testing.T) {
	t.Parallel()
	// Tackler's provider served in the test process from this repository's code (newLiveStage
	// attaches the copy to it), a stand-in Google handing on weave, on an empty local state, with the repository's
	// config/github/labels.yaml as copied, the proxies at a closed port and GITHUB_API_URL
	// naming the fake, which serves no repository: any request would be recorded.
	api := githubapi.New(t)
	s := newLiveStage(t, "2-github", api, "")
	s.must(append([]string{"plan", "-refresh=false", "-input=false", "-out=plan"}, stage2Inputs...)...)

	// The repository's labels: each created in its own repository, and nothing else proposed.
	want := map[string][2]string{
		`module.labels.github_label.this["tackler/tackler:smoke"]`:  {"tackler", "tackler:smoke"},
		`module.labels.github_label.this["tackler/tackler:manual"]`: {"tackler", "tackler:manual"},
		`module.labels.github_label.this["weave/idea"]`:             {"weave", "idea"},
		`module.labels.github_label.this["loom/loom:active"]`:       {"loom", "loom:active"},
		`module.labels.github_label.this["weave/outdated"]`:         {"weave", "outdated"},
		`module.labels.github_label.this["weave/⭐focus"]`:           {"weave", "⭐focus"},
		`module.labels.github_label.this["tackler/⭐focus"]`:         {"tackler", "⭐focus"},
		`module.labels.github_label.this["loom/⭐focus"]`:            {"loom", "⭐focus"},
		`module.labels.github_label.this["tackler/needs-approval"]`: {"tackler", "needs-approval"},
		`module.labels.github_label.this["weave/needs-approval"]`:   {"weave", "needs-approval"},
		`module.labels.github_label.this["loom/needs-approval"]`:    {"loom", "needs-approval"},
		`module.labels.github_label.this["dialekt/needs-approval"]`: {"dialekt", "needs-approval"},
	}
	created := map[string]bool{}
	for _, c := range s.changes("plan") {
		label, ok := want[c.Address]
		switch {
		case ok && slices.Equal(c.Change.Actions, []string{"create"}):
			created[c.Address] = true
			if c.Change.After["repository"] != label[0] || c.Change.After["name"] != label[1] {
				t.Errorf("the plan creates %v in %v, want %s in %s", c.Change.After["name"], c.Change.After["repository"], label[1], label[0])
			}
		case c.Address == signinService: // Google's, outside this scenario
		case (listedSettings[c.Address] || createdRepositories[c.Address]) && slices.Equal(c.Change.Actions, []string{"create"}): // config/github/repos.yaml's
		case listedProjects[c.Address]: // config/github/projects.yaml's, spec github-projects
		case listedIssues[c.Address] && slices.Equal(c.Change.Actions, []string{"create"}): // config/github/issues.yaml's, spec github-issues
		case strings.HasPrefix(c.Address, rulesetAddresses): // config/github/rulesets.yaml's, spec github-rulesets
		case strings.HasPrefix(c.Address, environmentAddresses): // config/github/environments.yaml's, spec github-environments
		default:
			t.Errorf("the plan proposes %v for %s, want only the configured labels and the listed repositories and settings created", c.Change.Actions, c.Address)
		}
	}
	for address := range want {
		if !created[address] {
			t.Errorf("the plan does not create %s", address)
		}
	}
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("the fake GitHub API received %d requests, want none: %+v", len(reqs), reqs)
	}
}
