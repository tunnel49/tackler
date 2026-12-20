// Behaviour tests for the unit folders, one per scenario of the unit-folders spec
// (openspec/specs/unit-folders/spec.md). Each runs the scenario's .tftest.hcl in
// tests/behaviour/stages/<stage>/ with stand-in providers, as stages_test.go describes, or reads
// the stage's code.
package stages_test

import (
	"regexp"
	"strings"
	"testing"
)

// Requirement: Stage 0 makes a folder for each unit

// Scenario: Each unit gets a folder inside units
func TestEachUnitGetsAFolderInsideUnits(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Each unit gets a folder inside units",
		stage: "0-bootstrap",
		file:  "unit-folders.tftest.hcl",
		units: "weave-and-lab.project-factory",
	})
}

// Scenario: Main's unit stays
func TestMainsUnitStays(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Main's unit stays",
		stage: "0-bootstrap",
		file:  "main-unit-stays.tftest.hcl",
	})
}

// Requirement: Stage 1 makes no folder and lets its folders go

// Scenario: Stage 1 makes no folder
func TestStage1MakesNoFolder(t *testing.T) {
	t.Parallel()
	for _, b := range blocks(readStage(t, "1-resman")) {
		if b.kind == "resource" && b.typ == "google_folder" {
			t.Errorf("%s:%d: stage 1 declares the folder resource %s.%s, want none", b.file, b.line, b.typ, b.name)
		}
	}
}

// Scenario: Stage 1 forgets its folders without deleting them
// (read from the code: a removed block from google_folder.unit whose lifecycle has
// destroy = false.)
func TestStage1ForgetsItsFoldersWithoutDeletingThem(t *testing.T) {
	t.Parallel()
	removed := regexp.MustCompile(`(?s)removed\s*\{\s*from\s*=\s*google_folder\.unit\s+lifecycle\s*\{\s*destroy\s*=\s*false\s*\}\s*\}`)
	for _, f := range readStage(t, "1-resman") {
		if removed.MatchString(strings.Join(f.lines, "\n")) {
			return
		}
	}
	t.Errorf("tofu/1-resman/ has no removed block from google_folder.unit with lifecycle { destroy = false }")
}

// Requirement: Stage 1 grants nothing

// Scenario: Stage 1 grants no role
// (`tofu test` can't list every planned object, so the code is read: tofu/1-resman/ declares no
// grant resource, so no plan of it grants anything.)
func TestStage1GrantsNoRole(t *testing.T) {
	t.Parallel()
	grant := regexp.MustCompile(`^google(-beta)?_.+_iam_(member|binding|policy|audit_config)$`)
	resources := 0
	for _, b := range blocks(readStage(t, "1-resman")) {
		if b.kind != "resource" {
			continue
		}
		resources++
		if grant.MatchString(b.typ) {
			t.Errorf("%s:%d: stage 1 declares the grant %s.%s, want none", b.file, b.line, b.typ, b.name)
		}
	}
	if resources == 0 {
		t.Fatalf("tofu/1-resman/ declares no resource: the check read nothing")
	}
}

// Requirement: Stage 1 hands the unit folders on to stage 2

// Scenario: The unit folders' IDs are handed on
func TestTheUnitFoldersIDsAreHandedOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The unit folders' IDs are handed on",
		stage: "1-resman",
		file:  "unit-folders-handed-on.tftest.hcl",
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
// (Stage 0 reads its units with fileset(), so the scenario file's helper module take-lab-out/ writes
// the stage copy's config/gcp/project-factory/ between the apply and the plan; see unit-taken-out.tftest.hcl.)
func TestAUnitTakenOutOfTheConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A unit taken out of the configuration",
		stage:      "0-bootstrap",
		file:       "unit-taken-out.tftest.hcl",
		units:      "weave-and-lab.project-factory",
		failingRun: "plan_with_weave_only",
		want:       []string{`google_folder.unit["lab"]`},
	})
}
