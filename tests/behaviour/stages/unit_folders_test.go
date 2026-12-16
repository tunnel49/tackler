// Behaviour tests for stage 1, one per scenario of the unit-folders spec
// (openspec/specs/unit-folders/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/1-resman/ with stand-in providers, as stages_test.go
// describes.
package stages_test

import (
	"regexp"
	"testing"
)

// Requirement: Stage 1 makes a folder for each unit

// Scenario: Each unit gets a folder inside units
func TestEachUnitGetsAFolderInsideUnits(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "Each unit gets a folder inside units",
		stage:          "1-resman",
		file:           "unit-folders.tftest.hcl",
		projectFactory: "weave-and-lab",
	})
}

// Scenario: Main's unit stays
func TestMainsUnitStays(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Main's unit stays",
		stage: "1-resman",
		file:  "main-unit-stays.tftest.hcl",
	})
}

// Requirement: Stage 2's read-write identity works inside each unit folder

// Scenario: The four roles on each unit folder
func TestTheFourRolesOnEachUnitFolder(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "The four roles on each unit folder",
		stage:          "1-resman",
		file:           "unit-folder-roles.tftest.hcl",
		projectFactory: "weave-and-lab",
	})
}

// stage1Grants are stage 1's grant resources, read by address: the unit folders' grants to
// tackler-workloads-rw, and nothing else.
var stage1Grants = map[string]bool{
	"google_folder_iam_member.unit": true,
}

// unitFolderRE is a grant's folder taken from a unit folder: google_folder.unit[<key>].name.
var unitFolderRE = regexp.MustCompile(`(?m)^\s*folder\s*=\s*google_folder\.unit\[[^\]]+\]\.name\s*$`)

// Scenario: Stage 1 grants nothing outside unit folders
// (`tofu test` can't list every planned object, so the code is read too: stage 1's only grant
// resource is google_folder_iam_member.unit, on a google_folder.unit; the plan then shows each of
// its grants on one of the two unit folders, naming tackler-workloads-rw.)
func TestStage1GrantsNothingOutsideUnitFolders(t *testing.T) {
	t.Parallel()
	files := readStage(t, "1-resman")
	grant := regexp.MustCompile(`^google(-beta)?_.+_iam_(member|binding|policy|audit_config)$`)
	grants := 0
	for _, b := range blocks(files) {
		if b.kind != "resource" || !grant.MatchString(b.typ) {
			continue
		}
		addr := b.typ + "." + b.name
		if !stage1Grants[addr] {
			t.Errorf("%s:%d: grant %s is not on a unit folder: stage 1 grants only google_folder_iam_member.unit", b.file, b.line, addr)
			continue
		}
		grants++
		if !unitFolderRE.MatchString(blockBody(files, b)) {
			t.Errorf("%s:%d: grant %s takes its folder from something other than a google_folder.unit's name", b.file, b.line, addr)
		}
	}
	if grants == 0 {
		t.Fatalf("tofu/1-resman/ declares no google_folder_iam_member.unit: the check read no grant")
	}
	runScenario(t, scenario{
		name:           "Stage 1 grants nothing outside unit folders",
		stage:          "1-resman",
		file:           "grants-only-unit-folders.tftest.hcl",
		projectFactory: "weave-and-lab",
	})
}

// Scenario: Stage 2's read-only identity gets no role on a unit folder
// (TestStage1GrantsNothingOutsideUnitFolders checks that google_folder_iam_member.unit is stage
// 1's only grant resource, so the scenario file reads every planned grant.)
func TestStage2sReadOnlyIdentityGetsNoRoleOnAUnitFolder(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "Stage 2's read-only identity gets no role on a unit folder",
		stage:          "1-resman",
		file:           "workloads-ro-no-unit-role.tftest.hcl",
		projectFactory: "weave-and-lab",
	})
}

// Requirement: Stage 1 hands the unit folders on to stage 2

// Scenario: The unit folders' IDs are handed on
func TestTheUnitFoldersIDsAreHandedOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "The unit folders' IDs are handed on",
		stage:          "1-resman",
		file:           "unit-folders-handed-on.tftest.hcl",
		projectFactory: "weave-and-lab",
	})
}

// Scenario: Stage 1 hands on nothing else
// (read from the code, as TestStage0HandsOnNothingElse is, since `tofu test` can't list every
// planned object: each google_storage_bucket_object stage 1 declares is one planned object, named
// by its `name`; stage 1 writes to no bucket but the state bucket, so its only object must be
// outputs/1-resman.json, and a check that finds no handed-on object at all fails, so it can't rot
// into reading nothing.)
func TestStage1HandsOnNothingElse(t *testing.T) {
	t.Parallel()
	files := readStage(t, "1-resman")
	handedOn := 0
	for _, b := range blocks(files) {
		if b.kind != "resource" || b.typ != "google_storage_bucket_object" {
			continue
		}
		body := blockBody(files, b)
		if regexp.MustCompile(`(?m)^\s*(count|for_each)\s*=`).MatchString(body) {
			t.Errorf("%s:%d: resource %q %q plans more than one object (count or for_each): stage 1 hands on one object", b.file, b.line, b.typ, b.name)
			continue
		}
		m := regexp.MustCompile(`(?m)^\s*name\s*=\s*"([^"$]*)"\s*$`).FindStringSubmatch(body)
		if m == nil {
			t.Errorf("%s:%d: resource %q %q names its object with no fixed name: can't tell it is outputs/1-resman.json", b.file, b.line, b.typ, b.name)
			continue
		}
		if m[1] != "outputs/1-resman.json" {
			t.Errorf("%s:%d: resource %q %q plans %s: stage 1 plans no object but outputs/1-resman.json in the state bucket", b.file, b.line, b.typ, b.name, m[1])
			continue
		}
		handedOn++
	}
	if handedOn != 1 {
		t.Errorf("stage 1 plans %d objects outputs/1-resman.json, want exactly 1", handedOn)
	}
}

// Requirement: A plan never deletes a unit folder

// Scenario: A unit taken out of the configuration
// (Stage 1 reads its units with file(), so the scenario file's helper module remove-unit/ removes
// the stage copy's folders/lab/ between the apply and the plan; see unit-taken-out.tftest.hcl.)
func TestAUnitTakenOutOfTheConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A unit taken out of the configuration",
		stage:          "1-resman",
		file:           "unit-taken-out.tftest.hcl",
		projectFactory: "weave-and-lab",
		failingRun:     "plan_with_weave_only",
		want:           []string{`google_folder.unit["lab"]`},
	})
}

// Requirement: A unit folder's file names its own folder inside `units`
// (openspec/changes/config-fast-dataset/specs/unit-folders/spec.md.)

// Scenario: A unit file with another name is refused
func TestAUnitFileWithAnotherNameIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A unit file with another name is refused",
		stage:          "1-resman",
		file:           "refuse-unit-name.tftest.hcl",
		projectFactory: "lab-named-Lab",
		failingRun:     "unit_name_is_refused",
		want:           []string{"config/gcp/project-factory/folders/lab/.config.yaml"},
	})
}

// Scenario: A unit file with another parent is refused
func TestAUnitFileWithAnotherParentIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A unit file with another parent is refused",
		stage:          "1-resman",
		file:           "refuse-unit-parent.tftest.hcl",
		projectFactory: "lab-inside-weave",
		failingRun:     "unit_parent_is_refused",
		want:           []string{"config/gcp/project-factory/folders/lab/.config.yaml"},
	})
}

// Scenario: A folder inside a unit is refused
func TestAFolderInsideAUnitIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A folder inside a unit is refused",
		stage:          "1-resman",
		file:           "refuse-folder-in-unit.tftest.hcl",
		projectFactory: "folder-in-lab",
		failingRun:     "folder_in_unit_is_refused",
		want:           []string{"config/gcp/project-factory/folders/lab/dev/.config.yaml"},
	})
}
