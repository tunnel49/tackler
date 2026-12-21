// Behaviour tests for change plan-refuses-adoption (openspec/changes/archive/2026-12-12-plan-refuses-adoption/):
// Plan refuses a stage whose code would adopt an object not yet in its state, an adoption it
// can't check and a saved plan that adopts; the Plan run stops at a reached stage that would
// adopt and not at one it doesn't reach; Apply adopts nothing. One test per scenario, each
// named after it. They call stage.Main in-process with the fakes.
//
// How the fakes are used (the change's tasks.md and design.md, Decisions 1, 5 and 6): the
// stage's code is written as files under the temporary tofu/<stage>/; the fake tofu answers
// `tofu state pull` (the stage's state, as stateJSON builds it; `tofu show -json` with no plan
// file until change import-declared-state) and `tofu show -json <plan>` (a saved plan). A stage is planned when OpenTofu was asked to
// plan in its directory.
package behaviour_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

const (
	adoptMsg = "needs an approved run that reads the live objects"
	// noDescription is what Plan's stop says from change import-declared-state on.
	noDescription = "no description"
	adoptUnits    = "stage 2-project-factory would adopt google_folder.units"
	reposLoomA    = `module.repos.github_repository.repo["loom"]`
	auditAddr     = "google_folder.audit"
	unitsAddr     = "google_folder.units"
	cantCheck     = "stage 2-project-factory has an import block Plan can't check"
	ownBlock      = "its own import block"
	cantCode      = "can't read the code of stage 2-project-factory"
	cantState     = "can't read the state of stage 2-project-factory"
)

// importTF is an `import` block in native syntax.
func importTF(to, id string) string {
	return "import {\n  to = " + to + "\n  id = \"" + id + "\"\n}\n"
}

// importJSON is a JSON code file with one `import` block.
func importJSON(to, id string) string {
	data, err := json.Marshal(map[string]any{"import": []any{map[string]any{"to": to, "id": id}}})
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// unitsTF is google_folder.units's resource, so that its import block has a target.
const unitsTF = "resource \"google_folder\" \"units\" {\n  display_name = \"Business units\"\n  parent       = \"folders/1\"\n}\n"

// stateJSON is a state as `tofu state pull` prints it (pulledState) holding managed resources
// at the given addresses, and a data source that is not an object to adopt. No address gives a
// state with no managed resources. From change import-declared-state on, Plan reads the state
// once with `tofu state pull` (design.md Decision 2).
func stateJSON(addresses ...string) string {
	var objs []stateEntry
	for _, addr := range addresses {
		// The resource's module address is everything before its type.name[key].
		parts := splitAddress(addr)
		var module []string
		i := 0
		for i+1 < len(parts) && parts[i] == "module" {
			module = append(module, "module."+parts[i+1])
			i += 2
		}
		o := stateEntry{module: strings.Join(module, "."), typ: parts[i], name: parts[i+1]}
		if open := strings.IndexByte(o.name, '['); open >= 0 {
			o.name, o.key = o.name[:open], strings.Trim(o.name[open+1:len(o.name)-1], `"`)
		}
		objs = append(objs, o)
	}
	return pulledState(objs)
}

// splitAddress splits an address at the dots outside brackets.
func splitAddress(address string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(address); i++ {
		switch address[i] {
		case '[':
			depth++
		case ']':
			depth--
		case '.':
			if depth == 0 {
				parts = append(parts, address[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, address[start:])
}

// pullAnswer answers `tofu state pull` (the stage's state).
func pullAnswer(stdout string) fakecli.Rule {
	return fakecli.Exact(fakecli.Answer{Stdout: stdout}, "tofu", "state", "pull")
}

// noPlanCall checks that OpenTofu was not asked to plan.
func noPlanCall(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, c := range calls(res, "tofu", "plan") {
		t.Errorf("OpenTofu plans the stage: [%s] %s", res.Rel(c.Dir), c.Line())
	}
}

// adoptRun is a valid run of `stage plan 2-project-factory` with the given code files in tofu/2-project-factory/
// (name -> content) and the stage's state holding the given addresses.
func adoptRun(t *testing.T, code map[string]string, state []string, answers ...fakecli.Rule) inproc.Result {
	t.Helper()
	files := map[string]string{}
	for name, content := range code {
		files[stageDir+"/"+name] = content
	}
	return startRO(t, run{
		files:   files,
		answers: append(answers, pullAnswer(stateJSON(state...))),
	})
}

// --- stage-plan, Requirement: A stage that would adopt an object is not planned ---

// Scenario: The code adopts an object not yet in the state
func TestTheCodeAdoptsAnObjectNotYetInTheState(t *testing.T) {
	res := adoptRun(t, map[string]string{
		"main.tf":  unitsTF,
		"adopt.tf": importTF(unitsAddr, "folders/123"),
	}, []string{"google_folder.weave"})
	msg := stopped(t, res, savedPlan)
	// Change import-declared-state: the stop says a description is needed, and where.
	mentions(t, msg, adoptUnits, noDescription, "tofu/2-project-factory/imports/")
	noPlanCall(t, res)
	// Nothing is read in Google Cloud but the stage's own state.
	onlyStateRead(t, res, stageNamed(stage))
	onlyReads(t, res)
	for _, c := range calls(res, "gcloud") {
		// From change plan-finds-keys-by-label on, the key ring's listing is allowed too, and from
		// project-factory-reads-iac-outputs on the buckets' listing.
		if !c.Is("gcloud", "auth") && !c.Is("gcloud", "storage", "objects", "describe") && !isRingListing(c) && !isBucketListing(c) {
			t.Errorf("Google Cloud is asked for more than the stage's state: %s", c.Line())
		}
	}
}

// Scenario: Every object to adopt is named
func TestEveryObjectToAdoptIsNamed(t *testing.T) {
	res := adoptRun(t, map[string]string{
		"main.tf":  unitsTF,
		"adopt.tf": importTF(unitsAddr, "folders/123") + "\n" + importTF(auditAddr, "folders/456"),
		"repos.tf": importTF(reposLoomA, "loom"),
	}, []string{auditAddr})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "stage 2-project-factory would adopt google_folder.units, "+reposLoomA)
	if strings.Contains(msg, auditAddr) {
		t.Errorf("message %q names %s, which is already in the state", msg, auditAddr)
	}
	noPlanCall(t, res)
}

// Scenario: An object already in the state is not adopted again
func TestAnObjectAlreadyInTheStateIsNotAdoptedAgain(t *testing.T) {
	res := adoptRun(t, map[string]string{
		"main.tf":  unitsTF,
		"adopt.tf": importTF(unitsAddr, "folders/123"),
		"repos.tf": importTF(reposLoomA, "loom"),
	}, []string{unitsAddr, reposLoomA})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	if !res.Exists(savedPlan) {
		t.Errorf("%s does not exist afterwards", savedPlan)
	}
}

// Scenario: Import blocks in every kind of code file count
func TestImportBlocksInEveryKindOfCodeFileCount(t *testing.T) {
	for name, content := range map[string]string{
		"adopt.tf.json":   importJSON(unitsAddr, "folders/123"),
		"adopt.tofu":      importTF(unitsAddr, "folders/123"),
		"adopt.tofu.json": importJSON(unitsAddr, "folders/123"),
	} {
		t.Run(name, func(t *testing.T) {
			res := adoptRun(t, map[string]string{"main.tf": unitsTF, name: content}, nil)
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, adoptUnits)
			noPlanCall(t, res)
		})
	}
}

// Scenario: A commented-out import block does not count
func TestACommentedOutImportBlockDoesNotCount(t *testing.T) {
	main := unitsTF + `
# import {
#   to = google_folder.units
#   id = "folders/123"
# }

// import {
//   to = google_folder.units
//   id = "folders/123"
// }

/*
import {
  to = google_folder.units
  id = "folders/123"
}
*/

locals {
  note = "import { to = google_folder.units }"
}
`
	res := adoptRun(t, map[string]string{"main.tf": main}, nil)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	wantPlanned(t, res, stage)
}

// Scenario: The state can't be read for the check
func TestTheStateCantBeReadForTheCheck(t *testing.T) {
	for name, answer := range map[string]fakecli.Answer{
		"show fails": {Stderr: "Error: example state failure\n", Exit: 1},
		"not JSON":   {Stdout: "this is not JSON\n"},
	} {
		t.Run(name, func(t *testing.T) {
			res := adoptRun(t, map[string]string{
				"main.tf":  unitsTF,
				"adopt.tf": importTF(unitsAddr, "folders/123"),
			}, nil, fakecli.Exact(answer, "tofu", "state", "pull"))
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, cantState)
			noPlanCall(t, res)
		})
	}
}

// --- stage-plan, Requirement: An adoption Plan can't check is refused ---

// Scenario: An import block with for_each or a computed address
func TestAnImportBlockWithForEachOrAComputedAddress(t *testing.T) {
	blocks := map[string]string{
		"for_each": "import {\n  for_each = var.folders\n  to       = google_folder.f[each.key]\n  id       = each.value\n}\n",
		"computed": "import {\n  to = google_folder.f[local.name]\n  id = \"folders/123\"\n}\n",
	}
	states := map[string][]string{
		"empty state":          nil,
		"state holds the keys": {`google_folder.f["a"]`, `google_folder.f["b"]`},
	}
	for bname, block := range blocks {
		for sname, state := range states {
			t.Run(bname+", "+sname, func(t *testing.T) {
				res := adoptRun(t, map[string]string{"adopt.tf": block}, state)
				msg := stopped(t, res, savedPlan)
				mentions(t, msg, cantCheck, ownBlock)
				noPlanCall(t, res)
			})
		}
	}
}

// Scenario: An import block with a computed ID (change import-declared-state)
func TestAnImportBlockWithAComputedID(t *testing.T) {
	ids := map[string]string{
		"template": `"folders/${var.units_id}"`,
		"local":    "local.units_id",
	}
	states := map[string][]string{
		"empty state":          nil,
		"state holds the unit": {unitsAddr},
	}
	for iname, id := range ids {
		for sname, state := range states {
			t.Run(iname+", "+sname, func(t *testing.T) {
				block := "# 2026-12-14: adopt the units folder\nimport {\n  to = google_folder.units\n  id = " + id + "\n}\n"
				res := adoptRun(t, map[string]string{"main.tf": unitsTF, "maintenance.tf": block}, state)
				msg := stopped(t, res, savedPlan)
				mentions(t, msg, cantCheck)
				noPlanCall(t, res)
			})
		}
	}
}

// Scenario: A code file Plan can't read
func TestACodeFilePlanCantRead(t *testing.T) {
	for name, content := range map[string]string{
		"adopt.tf":      unitsTF + "\n/* this comment is never closed\nimport {\n  to = google_folder.units\n",
		"adopt.tf.json": "{\"import\": [ this is not JSON\n",
	} {
		t.Run(name, func(t *testing.T) {
			res := adoptRun(t, map[string]string{name: content}, nil)
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, cantCode, name)
			noExternalCalls(t, res)
		})
	}
}

// --- stage-plan, Requirement: A saved plan that adopts is never kept ---

// Scenario: A saved plan that adopts is not kept
func TestASavedPlanThatAdoptsIsNotKept(t *testing.T) {
	adopting := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address:   unitsAddr,
		Actions:   noOpAction,
		Before:    folder("Business units"),
		After:     folder("Business units"),
		Importing: &tofuplan.Importing{ID: "folders/123"},
	}}}
	res := startRO(t, run{
		files: map[string]string{stageDir + "/main.tf": unitsTF},
		answers: []fakecli.Rule{
			pullAnswer(stateJSON()),
			fakecli.Prefix(fakecli.Answer{Stdout: adopting.JSON()}, "tofu", "show"),
		},
	})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, adoptUnits, adoptMsg)
	// The plan must have been made, or the saved plan was never there to discard.
	wantPlanned(t, res, stage)
}

// --- plan-run, Requirement: A stage that can't be planned fails the run (modified) ---

// Scenario: A reached stage would adopt an object
func TestAReachedStageWouldAdoptAnObject(t *testing.T) {
	r := planRun{
		files: map[string]string{
			factory.dir() + "/main.tf":  unitsTF,
			factory.dir() + "/adopt.tf": importTF(unitsAddr, "folders/123"),
			sealed + "/" + record:       "{}\n",
		},
		answers: []fakecli.Rule{pullAnswer(stateJSON("google_folder.weave")).In(factory.dir())},
	}
	res := sealRun(t, r)
	msg := runStopped(t, res)
	mentions(t, msg, adoptUnits, noDescription)
	wantPlanned(t, res, bootstrap.name)
	notUsed(t, res, workloads, keyOf(r, workloads))
	if res.Exists(sealed) {
		t.Errorf("%s/ exists after the run; it holds %q", sealed, files(t, res.Path(sealed)))
	}
}

// --- plan-run, Requirement: An adoption in a stage not reached does not stop the run ---

// Scenario: A later stage's adoption waits for that stage
func TestALaterStagesAdoptionWaitsForThatStage(t *testing.T) {
	r := planRun{
		changes: bootstrap.name,
		files: map[string]string{
			factory.dir() + "/main.tf":  unitsTF,
			factory.dir() + "/adopt.tf": importTF(unitsAddr, "folders/123"),
		},
		answers: []fakecli.Rule{pullAnswer(stateJSON()).In(factory.dir())},
	}
	res := sealRun(t, r)
	succeeded(t, res)
	if !hasLine(res.Output, "stage=0-org-setup") {
		t.Errorf("GITHUB_OUTPUT has no line stage=0-org-setup:\n%s", res.Output)
	}
	if !res.Exists(sealed + "/" + record) {
		t.Errorf("%s/%s does not exist after the run", sealed, record)
	}
	if !res.Exists(sealed + "/" + bootstrap.name + "/plan.tfplan") {
		t.Errorf("%s/%s/plan.tfplan does not exist after the run (stage %s not sealed)", sealed, bootstrap.name, bootstrap.name)
	}
	notUsed(t, res, factory, keyOf(r, factory))
}

// --- stage-apply, Requirement: Apply adopts only the sealed imports (change
// import-declared-state) ---

// auditImport imports google_folder.audit with id folders/456, with no other change to it.
func auditImport() tofuplan.Change {
	return tofuplan.Change{
		Address:   auditAddr,
		Actions:   noOpAction,
		Before:    folder("Audit"),
		After:     folder("Audit"),
		Importing: &tofuplan.Importing{ID: "folders/456"},
	}
}

// Scenario: The new plan adopts an object
func TestTheNewPlanAdoptsAnObject(t *testing.T) {
	res := startApply(t, apply{fresh: planOf(unitsUpdate("Business units"), auditImport())})
	msg := applyStopped(t, res)
	mentions(t, msg, "nothing was applied to stage 2-project-factory", "would adopt google_folder.audit", "needs a description")
}

// Scenario: The approved plan adopts an object
func TestTheApprovedPlanAdoptsAnObject(t *testing.T) {
	both := planOf(unitsUpdate("Business units"), auditImport())
	res := startApply(t, apply{approved: both, fresh: both})
	msg := applyStopped(t, res)
	mentions(t, msg, "nothing was applied to stage 2-project-factory", "would adopt google_folder.audit")
}

// Scenario: Stage 2 gets no write access for a plan that adopts
func TestStage2GetsNoWriteAccessForAPlanThatAdopts(t *testing.T) {
	repo := tofuplan.Change{
		Address:   reposLoomA,
		Actions:   noOpAction,
		Before:    map[string]any{"name": "loom", "description": "Loom"},
		After:     map[string]any{"name": "loom", "description": "Loom"},
		Importing: &tofuplan.Importing{ID: "loom"},
	}
	res := startStage2(t, stage2{fresh: planOf(labelsBug(), repo)})
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	for _, l := range lines {
		mentions(t, l, "nothing was applied to stage 2-workloads", "would adopt "+reposLoomA)
	}
	noWriteToken(t, res)
	nothingApplied(t, res.Result)
	allRevoked(t, res)
}
