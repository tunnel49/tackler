// Behaviour tests for stage 0's bootstrap set, one per scenario of the bootstrap-targets spec
// (openspec/specs/bootstrap-targets/spec.md), and for
// the stage-code scenarios that change adds (the seed project's APIs, folder `units`).
//
// The targeted scenarios run their .tftest.hcl like any other scenario; each file holds the
// marker `target = [terraform_data.BOOTSTRAP_TARGETS]` in its run's plan_options (valid HCL, so
// the shared `tofu init` still reads every test file), which the harness replaces with the addresses of the copied stage's bootstrap.targets (that change's design.md,
// Decision 5). "Every entry names a resource of stage 0" is a text check of
// tofu/0-bootstrap/bootstrap.targets against the stage's `resource` blocks, since a stale
// address makes a targeted plan plan nothing and still succeed.
package stages_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// bootstrapTargetsMarker is where the harness writes the bootstrap set into a scenario file.
const bootstrapTargetsMarker = "target = [terraform_data.BOOTSTRAP_TARGETS]"

// runTargetedScenario runs a scenario whose file must be limited to the bootstrap set.
func runTargetedScenario(t *testing.T, sc scenario) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(sc.stage, sc.file))
	if err != nil {
		t.Fatalf("test file tests/behaviour/stages/%s/%s: %v", sc.stage, sc.file, err)
	}
	if !strings.Contains(string(body), bootstrapTargetsMarker) {
		t.Fatalf("tests/behaviour/stages/%s/%s is not limited to the bootstrap set: no %q", sc.stage, sc.file, bootstrapTargetsMarker)
	}
	runScenario(t, sc)
}

// bootstrapTargets reads a bootstrap.targets file: one address per line, `#` comments and
// blank lines left out.
func bootstrapTargets(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the bootstrap set: %v", err)
	}
	var out []string
	for _, l := range strings.Split(string(data), "\n") {
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// readStageDir reads the .tf files of a stage directory anywhere (the repository's or a
// temporary copy), as readStage does for the repository's.
func readStageDir(t *testing.T, dir string) []codeFile {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	var files []codeFile
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".tf") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, codeFile{path: e.Name(), lines: uncommented(string(data))})
	}
	return files
}

// targetAddressRE is a resource address, `<type>.<name>`, with an optional instance key.
var targetAddressRE = regexp.MustCompile(`^([A-Za-z0-9_-]+)\.([A-Za-z0-9_-]+)(\[[^\]]*\])?$`)

// undeclaredTargets returns the addresses of the stage's bootstrap.targets that name no
// `resource` block of the stage, and the number of addresses read.
func undeclaredTargets(t *testing.T, stage string) (stale []string, n int) {
	t.Helper()
	declared := map[string]bool{}
	for _, b := range blocks(readStageDir(t, stage)) {
		if b.kind == "resource" {
			declared[b.typ+"."+b.name] = true
		}
	}
	targets := bootstrapTargets(t, filepath.Join(stage, "bootstrap.targets"))
	for _, a := range targets {
		m := targetAddressRE.FindStringSubmatch(a)
		if m == nil || !declared[m[1]+"."+m[2]] {
			stale = append(stale, a)
		}
	}
	return stale, len(targets)
}

// Requirement: Stage 0 names its bootstrap set in a committed file

// Scenario: Every entry names a resource of stage 0
func TestEveryEntryNamesAResourceOfStage0(t *testing.T) {
	t.Parallel()
	dir := stageDir(t, "0-bootstrap")
	if _, err := os.Stat(filepath.Join(dir, "bootstrap.targets")); err != nil {
		t.Fatalf("tofu/0-bootstrap/bootstrap.targets doesn't exist: stage 0 names no bootstrap set")
	}
	stale, n := undeclaredTargets(t, dir)
	if n == 0 {
		t.Errorf("tofu/0-bootstrap/bootstrap.targets holds no address")
	}
	for _, a := range stale {
		t.Errorf("tofu/0-bootstrap/bootstrap.targets: %s names no resource stage 0 declares", a)
	}
}

// Scenario: An entry that names nothing is refused
//
// The check runs on a temporary copy of stage 0 whose bootstrap.targets holds one address of a
// resource stage 0 doesn't declare (the copy's file is made when the repository has none yet).
func TestAnEntryThatNamesNothingIsRefused(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "0-bootstrap")
	copyTree(t, stageDir(t, "0-bootstrap"), dir)
	const staleAddress = "google_compute_network.not_in_stage_0"
	targets := filepath.Join(dir, "bootstrap.targets")
	var before []string
	existing, err := os.ReadFile(targets)
	if err == nil {
		before, _ = undeclaredTargets(t, dir)
	}
	planted := string(existing)
	if planted != "" && !strings.HasSuffix(planted, "\n") {
		planted += "\n"
	}
	planted += staleAddress + "\n"
	if err := os.WriteFile(targets, []byte(planted), 0o644); err != nil {
		t.Fatal(err)
	}

	stale, _ := undeclaredTargets(t, dir)
	want := append(before, staleAddress)
	if strings.Join(stale, "\n") != strings.Join(want, "\n") {
		t.Errorf("the check names %q, want %q: the planted %s (after what the repository's file already names wrongly)", stale, want, staleAddress)
	}
}

// Requirement: The bootstrap set lets Plan run stage 0

// Scenario: Plan's identities and access are in the bootstrap set
func TestPlansIdentitiesAndAccessAreInTheBootstrapSet(t *testing.T) {
	t.Parallel()
	runTargetedScenario(t, scenario{
		name:  "Plan's identities and access are in the bootstrap set",
		stage: "0-bootstrap",
		file:  "bootstrap-plan-access.tftest.hcl",
	})
}

// Scenario: Plan finds every key stage 0 names
func TestPlanFindsEveryKeyStage0Names(t *testing.T) {
	t.Parallel()
	runTargetedScenario(t, scenario{
		name:  "Plan finds every key stage 0 names",
		stage: "0-bootstrap",
		file:  "bootstrap-plan-keys.tftest.hcl",
	})
}

// Requirement: The bootstrap set lets Apply run stage 0

// Scenario: Approved Apply runs act as the read-write identities and find the keys
func TestApprovedApplyRunsActAsTheReadWriteIdentitiesAndFindTheKeys(t *testing.T) {
	t.Parallel()
	runTargetedScenario(t, scenario{
		name:  "Approved Apply runs act as the read-write identities and find the keys",
		stage: "0-bootstrap",
		file:  "bootstrap-apply-access.tftest.hcl",
	})
}

// Scenario: The bootstrap read-write identity gets its configured roles
func TestTheBootstrapReadWriteIdentityGetsItsConfiguredRoles(t *testing.T) {
	t.Parallel()
	runTargetedScenario(t, scenario{
		name:     "The bootstrap read-write identity gets its configured roles",
		stage:    "0-bootstrap",
		file:     "bootstrap-configured-roles.tftest.hcl",
		orgSetup: "bootstrap-configured-roles",
	})
}

// Requirement: The bootstrap set turns on the APIs it needs

// Scenario: The seed project's APIs are in the bootstrap set
func TestTheSeedProjectsAPIsAreInTheBootstrapSet(t *testing.T) {
	t.Parallel()
	runTargetedScenario(t, scenario{
		name:  "The seed project's APIs are in the bootstrap set",
		stage: "0-bootstrap",
		file:  "bootstrap-apis.tftest.hcl",
	})
}

// Requirement: The bootstrap set is marked as stage 0's

// Scenario: Created objects carry stage 0's labels
func TestCreatedObjectsCarryStage0sLabels(t *testing.T) {
	t.Parallel()
	runTargetedScenario(t, scenario{
		name:  "Created objects carry stage 0's labels",
		stage: "0-bootstrap",
		file:  "bootstrap-labels.tftest.hcl",
	})
}

// Requirement: The bootstrap set keeps stage 0's configuration check

// Scenario: A role for a read-only identity is refused in a limited plan
func TestARoleForAReadOnlyIdentityIsRefusedInALimitedPlan(t *testing.T) {
	t.Parallel()
	runTargetedScenario(t, scenario{
		name:       "A role for a read-only identity is refused in a limited plan",
		stage:      "0-bootstrap",
		file:       "bootstrap-refuse-read-only-role.tftest.hcl",
		orgSetup:   "refuse-read-only-role",
		failingRun: "read_only_role_is_refused_in_a_limited_plan",
		want:       []string{"config/gcp/org-setup/projects/core/iac-0.yaml gives tackler-bootstrap-ro a role"},
	})
}

// Requirement: Stage 0 turns on the seed project's APIs its objects use
// (openspec/specs/stage-code/spec.md)

// Scenario: The APIs stage 0 uses are turned on in the seed project
func TestTheAPIsStage0UsesAreTurnedOnInTheSeedProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The APIs stage 0 uses are turned on in the seed project",
		stage: "0-bootstrap",
		file:  "apis-turned-on.tftest.hcl",
	})
}

// Scenario: An API stage 0 stops managing stays on
func TestAnAPIStage0StopsManagingStaysOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "An API stage 0 stops managing stays on",
		stage: "0-bootstrap",
		file:  "apis-stay-on.tftest.hcl",
	})
}

// Requirement: Stage 0 makes the `units` folder

// Scenario: The units folder is made under the organization
func TestTheUnitsFolderIsMadeUnderTheOrganization(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The units folder is made under the organization",
		stage: "0-bootstrap",
		file:  "units-folder-made.tftest.hcl",
	})
}

// Scenario: Stage 0 needs no units folder input
func TestStage0NeedsNoUnitsFolderInput(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 0 needs no units folder input",
		stage: "0-bootstrap",
		file:  "no-units-folder-input.tftest.hcl",
	})
}

// Scenario: Another name for the units folder is refused
// (openspec/changes/config-fast-dataset/specs/stage-code/spec.md.)
func TestAnotherNameForTheUnitsFolderIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "Another name for the units folder is refused",
		stage:      "0-bootstrap",
		file:       "refuse-units-folder-name.tftest.hcl",
		orgSetup:   "units-folder-named-teams",
		failingRun: "units_folder_name_is_refused",
		want:       []string{"config/gcp/org-setup/folders/units/.config.yaml names the folder Teams"},
	})
}

// Requirement: The bootstrap set holds none of the organization baseline

// Scenario: The first run makes none of the baseline
// (The state the run leaves, as `tofu test -verbose` prints it, holds no object of the
// organization baseline, baselineAddresses in baseline_test.go.)
func TestTheFirstRunMakesNoneOfTheBaseline(t *testing.T) {
	t.Parallel()
	name := "The first run makes none of the baseline"
	runTargetedScenario(t, scenario{
		name:    name,
		stage:   "0-bootstrap",
		file:    "bootstrap-no-baseline.tftest.hcl",
		planRun: "first_run_makes_none_of_the_baseline",
		check: func(t *testing.T, state string) {
			objects := stateObject.FindAllStringSubmatch(state, -1)
			if len(objects) == 0 {
				t.Fatalf("Scenario %q: the run left no object:\n%s", name, state)
			}
			for _, m := range objects {
				if baselineAddresses[strings.SplitN(m[1], "[", 2)[0]] {
					t.Errorf("Scenario %q: the first run made %s, an object of the organization baseline", name, m[1])
				}
			}
		},
	})
}

// Scenario: The first run needs no alert address
func TestTheFirstRunNeedsNoAlertAddress(t *testing.T) {
	t.Parallel()
	runTargetedScenario(t, scenario{
		name:  "The first run needs no alert address",
		stage: "0-bootstrap",
		file:  "bootstrap-no-alert-address.tftest.hcl",
	})
}

// stateObject finds an object in the state `tofu test -verbose` prints: its address on a line
// `# <address>:`.
var stateObject = regexp.MustCompile(`(?m)^\s*# ([\w.]+(?:\[.*\])?):\s*$`)
