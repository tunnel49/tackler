// Behaviour tests for change plan-refuses-adoption (openspec/changes/archive/2026-12-12-plan-refuses-adoption/):
// Plan refuses a stage whose code would adopt an object not yet in its state, an adoption it
// can't check and a saved plan that adopts; the Plan run stops at a reached stage that would
// adopt and not at one it doesn't reach; Apply adopts nothing. One test per scenario, each
// named after it. They call stage.Main in-process with the fakes.
//
// How the fakes are used (the change's tasks.md and design.md, Decisions 1, 5 and 6): the
// stage's code is written as files under the temporary tofu/<stage>/; the fake tofu answers
// `tofu show -json` with no plan file (the stage's state, as stateJSON builds it) separately
// from `tofu show -json <plan>` (a saved plan). A stage is planned when OpenTofu was asked to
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
	adoptMsg   = "needs an approved run that reads the live objects"
	adoptUnits = "stage 1-resman would adopt google_folder.units"
	reposLoomA = `module.repos.github_repository.repo["loom"]`
	auditAddr  = "google_folder.audit"
	unitsAddr  = "google_folder.units"
	cantCheck  = "stage 1-resman has an import block Plan can't check"
	ownBlock   = "its own import block"
	cantCode   = "can't read the code of stage 1-resman"
	cantState  = "can't read the state of stage 1-resman"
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

// stateJSON is `tofu show -json` of a state holding managed resources at the given addresses
// (module addresses nested in child_modules, as OpenTofu shows them), and a data source that is
// not an object to adopt. No address gives a state with no resources.
func stateJSON(addresses ...string) string {
	type resource struct {
		Address string         `json:"address"`
		Mode    string         `json:"mode"`
		Type    string         `json:"type"`
		Name    string         `json:"name"`
		Index   any            `json:"index,omitempty"`
		Values  map[string]any `json:"values"`
	}
	type module struct {
		Address      string     `json:"address,omitempty"`
		Resources    []resource `json:"resources,omitempty"`
		ChildModules []*module  `json:"child_modules,omitempty"`
	}
	root := &module{Resources: []resource{{
		Address: "data.google_project.seed", Mode: "data", Type: "google_project", Name: "seed",
		Values: map[string]any{"project_id": seed},
	}}}
	for _, addr := range addresses {
		// The resource's module address is everything before its type.name[key].
		parts := splitAddress(addr)
		m := root
		path := ""
		i := 0
		for i+1 < len(parts) && parts[i] == "module" {
			if path != "" {
				path += "."
			}
			path += "module." + parts[i+1]
			var child *module
			for _, c := range m.ChildModules {
				if c.Address == path {
					child = c
				}
			}
			if child == nil {
				child = &module{Address: path}
				m.ChildModules = append(m.ChildModules, child)
			}
			m = child
			i += 2
		}
		typ, name := parts[i], parts[i+1]
		var index any
		if open := strings.IndexByte(name, '['); open >= 0 {
			key := strings.Trim(name[open+1:len(name)-1], `"`)
			name, index = name[:open], key
		}
		m.Resources = append(m.Resources, resource{
			Address: addr, Mode: "managed", Type: typ, Name: name, Index: index,
			Values: map[string]any{"id": "example-" + name},
		})
	}
	doc := map[string]any{
		"format_version":    "1.0",
		"terraform_version": tofuplan.TofuVersion,
		"values":            map[string]any{"root_module": root},
	}
	data, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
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

// showState answers `tofu show -json` with no plan file (the stage's state).
func showState(stdout string) fakecli.Rule {
	return fakecli.Exact(fakecli.Answer{Stdout: stdout}, "tofu", "show", "-json")
}

// noPlanCall checks that OpenTofu was not asked to plan.
func noPlanCall(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, c := range calls(res, "tofu", "plan") {
		t.Errorf("OpenTofu plans the stage: [%s] %s", res.Rel(c.Dir), c.Line())
	}
}

// adoptRun is a valid run of `stage plan 1-resman` with the given code files in tofu/1-resman/
// (name -> content) and the stage's state holding the given addresses.
func adoptRun(t *testing.T, code map[string]string, state []string, answers ...fakecli.Rule) inproc.Result {
	t.Helper()
	files := map[string]string{}
	for name, content := range code {
		files[stageDir+"/"+name] = content
	}
	return startRO(t, run{
		files:   files,
		answers: append(answers, showState(stateJSON(state...))),
	})
}

// --- stage-plan, Requirement: A stage that would adopt an object is not planned ---

// Scenario: The code adopts an object not yet in the state (as modified by change
// sealed-maintenance-operations: the message names the import operation)
func TestTheCodeAdoptsAnObjectNotYetInTheState(t *testing.T) {
	res := adoptRun(t, map[string]string{
		"main.tf":  unitsTF,
		"adopt.tf": importTF(unitsAddr, "folders/123"),
	}, []string{"google_folder.weave"})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, adoptUnits, adoptMsg, "an import operation of Setup · Plan")
	noPlanCall(t, res)
	// Nothing is read in Google Cloud but the stage's own state.
	onlyStateRead(t, res, stageNamed(stage))
	onlyReads(t, res)
	for _, c := range calls(res, "gcloud") {
		// From change plan-finds-keys-by-label on, the key ring's listing is allowed too.
		if !c.Is("gcloud", "auth") && !c.Is("gcloud", "storage", "objects", "describe") && !isRingListing(c) {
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
	mentions(t, msg, "stage 1-resman would adopt google_folder.units, "+reposLoomA, adoptMsg)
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
			}, nil, fakecli.Exact(answer, "tofu", "show", "-json"))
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
			showState(stateJSON()),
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
			resman.dir() + "/main.tf":  unitsTF,
			resman.dir() + "/adopt.tf": importTF(unitsAddr, "folders/123"),
			sealed + "/" + record:      "{}\n",
		},
		answers: []fakecli.Rule{showState(stateJSON("google_folder.weave")).In(resman.dir())},
	}
	res := sealRun(t, r)
	msg := runStopped(t, res)
	mentions(t, msg, adoptUnits, adoptMsg)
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
			resman.dir() + "/main.tf":  unitsTF,
			resman.dir() + "/adopt.tf": importTF(unitsAddr, "folders/123"),
		},
		answers: []fakecli.Rule{showState(stateJSON()).In(resman.dir())},
	}
	res := sealRun(t, r)
	succeeded(t, res)
	if !hasLine(res.Output, "stage=0-bootstrap") {
		t.Errorf("GITHUB_OUTPUT has no line stage=0-bootstrap:\n%s", res.Output)
	}
	if !res.Exists(sealed + "/" + record) {
		t.Errorf("%s/%s does not exist after the run", sealed, record)
	}
	if !res.Exists(sealed + "/" + bootstrap.name + "/plan.tfplan") {
		t.Errorf("%s/%s/plan.tfplan does not exist after the run (stage %s not sealed)", sealed, bootstrap.name, bootstrap.name)
	}
	notUsed(t, res, resman, keyOf(r, resman))
}

// --- stage-apply, Requirement: Apply adopts nothing ---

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

// Scenario: The new plan adopts an object (as modified by change sealed-maintenance-operations:
// the message names the import operation)
func TestTheNewPlanAdoptsAnObject(t *testing.T) {
	res := startApply(t, apply{fresh: planOf(unitsUpdate("Business units"), auditImport())})
	msg := applyStopped(t, res)
	mentions(t, msg, "nothing was applied to stage 1-resman", "would adopt google_folder.audit", adoptMsg, "an import operation of Setup · Plan")
}

// Scenario: The approved plan adopts an object
func TestTheApprovedPlanAdoptsAnObject(t *testing.T) {
	both := planOf(unitsUpdate("Business units"), auditImport())
	res := startApply(t, apply{approved: both, fresh: both})
	msg := applyStopped(t, res)
	mentions(t, msg, "nothing was applied to stage 1-resman", "would adopt google_folder.audit")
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
