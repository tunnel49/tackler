// Behaviour tests for the Apply side of change import-declared-state
// (openspec/changes/import-declared-state/specs/stage-import/spec.md and its
// specs/stage-apply/spec.md): `stage apply` given the sealed objects to import (IMPORTS, as
// design.md Decision 4 names it), the value `plan-id open` hands on. They call stage.Main
// in-process with the in-process fakes, as untaint_apply_test.go does.
//
// "An import apply" is a valid stage 2 apply (credentials_test.go) given
// google_cloud_run_v2_service.tackler, in a checkout whose tofu/2-workloads/ holds the import
// block and the description (import_test.go); the approved plan proposes the valid stage 2
// change and no change to the service, and the new plan the same and imports the service with
// the block's ID, reading exactly the description's attributes.
package behaviour_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// importList is Apply's setting for the sealed objects to import (design.md Decision 4).
const importList = "IMPORTS"

// serviceNoOp is the sign-in service with no change, as the approved plan, made against the
// seeded copy, shows it.
func serviceNoOp() tofuplan.Change {
	return tofuplan.Change{Address: serviceAddr, Actions: noOpAction, Before: serviceAttributes(), After: serviceAttributes()}
}

// serviceImported is the new plan's import of the sign-in service with the block's ID, reading
// live exactly the described attributes, with no other change.
func serviceImported() tofuplan.Change {
	c := serviceNoOp()
	c.Importing = &tofuplan.Importing{ID: serviceID}
	return c
}

// importApply is an import apply changed by s: s's env, files and plans win.
func importApply(t *testing.T, s stage2) s2result {
	t.Helper()
	env := map[string]string{importList: serviceAddr}
	for k, v := range s.env {
		env[k] = v
	}
	s.env = env
	files := map[string]string{
		wlDir + "/maintenance.tf": importBlock(serviceAddr, serviceID),
		descPath:                  asJSON(descriptionOf(serviceAddr, serviceID, serviceAttributes())),
	}
	for k, v := range s.files {
		files[k] = v
	}
	s.files = files
	if s.approved == nil {
		s.approved = planOf(labelsBug(), serviceNoOp())
	}
	if s.fresh == nil {
		s.fresh = planOf(labelsBug(), serviceImported())
	}
	return startStage2(t, s)
}

// --- Requirement: Apply checks the sealed imports before calling anything ---

// Scenario: Apply's import list is malformed
func TestApplysImportListIsMalformed(t *testing.T) {
	for name, addresses := range map[string]string{
		"a data source":    "data.google_folder.units",
		"a flag":           "-lock=false",
		"an address twice": serviceAddr + " " + serviceAddr,
	} {
		t.Run(name, func(t *testing.T) {
			res := importApply(t, stage2{env: map[string]string{importList: addresses}})
			msg := stopped(t, res.Result, wlFresh)
			nothingApplied(t, res.Result)
			mentions(t, msg, importList, strings.Fields(addresses)[0])
			noExternalCalls(t, res.Result)
			noRequests(t, res.api)
		})
	}
}

// Scenario: An object to import without its block or description
func TestAnObjectToImportWithoutItsBlockOrDescription(t *testing.T) {
	for name, tc := range map[string]struct {
		remove  string
		missing string
	}{
		"the description missing":  {descPath, "no description"},
		"the import block missing": {wlDir + "/maintenance.tf", "no import block"},
	} {
		t.Run(name, func(t *testing.T) {
			res := importApply(t, stage2{remove: []string{tc.remove}})
			msg := stopped(t, res.Result, wlFresh)
			nothingApplied(t, res.Result)
			mentions(t, msg, serviceAddr, tc.missing)
			noExternalCalls(t, res.Result)
		})
	}
}

// --- Requirements: A live object must match its description; A sealed import agrees with the
// new plan's import ---

// Scenario: A live object that matches is imported
// Scenario: Import only, no other change
func TestALiveObjectThatMatchesIsImported(t *testing.T) {
	res := importApply(t, stage2{})
	wantStage2Applied(t, res)
	if sectionFrom(res.Summary, wlNotApplied) != "" {
		t.Errorf("the run page says the stage was not applied:\n%s", res.Summary)
	}
}
