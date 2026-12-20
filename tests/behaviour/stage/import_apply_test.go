// Behaviour tests for the Apply side of change import-declared-state
// (openspec/specs/stage-import/spec.md and
// openspec/specs/stage-apply/spec.md; change archived as 2026-12-14-import-declared-state): `stage apply` given the sealed objects to import (IMPORTS, as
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
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/registry"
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

// --- Requirement: Apply imports by applying its own plan ---

// serviceImportedLine is the run page's line for the imported sign-in service.
const serviceImportedLine = "- `" + serviceAddr + "` (ID `" + serviceID + "`)"

// Scenario: The objects are imported with the apply
func TestTheObjectsAreImportedWithTheApply(t *testing.T) {
	res := importApply(t, stage2{})
	wantStage2Applied(t, res)
	want := strings.ReplaceAll(encryption, stateKey, workloads.key)
	for _, c := range applies(res.Result) {
		if savedPlanArg(c) != "fresh.tfplan" {
			t.Errorf("%s does not apply the new plan", c.Line())
		}
		if got := c.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
			t.Errorf("%s got access token(s) %q, want only %s's (%q)", c.Line(), got, wlRWAccount, rwToken)
		}
		for _, other := range allTokens() {
			if where := reachesTofu(c, other); where != "" {
				t.Errorf("%s sees another Google access (%s in %s)", c.Line(), other, where)
			}
		}
		if values := c.Lookup("TF_ENCRYPTION"); len(values) != 1 || strings.TrimSuffix(values[0], "\n") != want {
			t.Errorf("%s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), values, workloads.key)
		}
	}
	for _, c := range calls(res.Result, "tofu") {
		switch c.Args[0] {
		case "import", "state", "untaint", "taint", "refresh":
			t.Errorf("a tofu call that imports or writes a state: %s", c.Line())
		}
	}
	if rs := refreshes(res.Result); len(rs) > 0 {
		t.Errorf("the state was written before the apply: %s", rs[0].Line())
	}
	sec := sectionFrom(res.Summary, wlApplied)
	if sec == "" {
		t.Fatalf("GITHUB_STEP_SUMMARY has no section %q:\n%s", wlApplied, res.Summary)
	}
	lines := strings.Split(sec, "\n")
	at := slices.Index(lines, "Imported:")
	if at < 0 || at+1 >= len(lines) || lines[at+1] != serviceImportedLine {
		t.Errorf("the section %q does not hold the line Imported: followed by %q:\n%s", wlApplied, serviceImportedLine, sec)
	}
}

// Scenario: Stage 2 imports an existing service with read credentials only
func TestStage2ImportsAnExistingServiceWithReadCredentialsOnly(t *testing.T) {
	res := importApply(t, stage2{approved: planOf(serviceNoOp()), fresh: planOf(serviceImported())})
	wantStage2Applied(t, res)
	noWriteToken(t, res)
	sec := sectionFrom(res.Summary, wlAccess)
	if !slices.Contains(strings.Split(sec, "\n"), "Write access: none") {
		t.Errorf("the section %q does not hold the line Write access: none:\n%s", wlAccess, res.Summary)
	}
	allRevoked(t, res)
}

// auditDesc is the description of google_folder.audit in stage 2-project-factory.
const auditDesc = "tofu/2-project-factory/imports/2026-12-14-audit.json"

// auditImportApply is a valid apply of stage 2-project-factory given the sealed import
// google_folder.audit, with its block and description: the approved plan proposes its valid
// change and no change to google_folder.audit, the new plan the same and imports it with
// folders/456, reading exactly the described object.
func auditImportApply(t *testing.T) inproc.Result {
	t.Helper()
	noOp := auditImport()
	noOp.Importing = nil
	return startApply(t, apply{
		env: map[string]string{importList: auditAddr},
		files: map[string]string{
			"tofu/2-project-factory/maintenance.tf": importBlock(auditAddr, "folders/456"),
			auditDesc:                               asJSON(descriptionOf(auditAddr, "folders/456", folder("Audit"))),
		},
		approved: planOf(unitsUpdate("Business units"), noOp),
		fresh:    planOf(unitsUpdate("Business units"), auditImport()),
	})
}

// Scenario: Import in a stage without module credentials
// Scenario: A sealed import agrees with the import that makes it (stage-apply)
func TestImportInAStageWithoutModuleCredentials(t *testing.T) {
	res := auditImportApply(t)
	wantApplied(t, res)
	for _, c := range tofuCalls(t, res) {
		if got := c.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
			t.Errorf("%s got access token(s) %q, want only %s's (%q)", c.Line(), got, rwAccount, rwToken)
		}
	}
	for _, c := range res.Calls {
		if c.Is("gcloud", "auth", "print-access-token") && !names(c, rwAccount) {
			t.Errorf("%s acts as another account than %s", c.Line(), rwAccount)
		}
	}
}

// --- Requirement: Apply's new plan imports exactly the sealed objects ---

// questionAddr is a label the import apply didn't seal.
const questionAddr = `module.labels.github_label.this["tackler/question"]`

// questionImported is the new plan's import of questionAddr, with no other change.
func questionImported() tofuplan.Change {
	label := map[string]any{"repository": "tackler", "name": "question", "color": "d876e3"}
	return tofuplan.Change{Address: questionAddr, Actions: noOpAction, Before: label, After: label,
		Importing: &tofuplan.Importing{ID: "tackler:question"}}
}

// importRefused checks that an import apply stopped (importStopped) saying nothing was
// applied, and returns the ::error:: line.
func importRefused(t *testing.T, res s2result) string {
	t.Helper()
	msg := importStopped(t, res)
	mentions(t, msg, "nothing was applied to stage 2-workloads")
	return msg
}

// importStopped checks that an import apply stopped with one ::error:: line, applied nothing,
// wrote nothing to the state, made no write token and revoked every token, and returns the
// line.
func importStopped(t *testing.T, res s2result) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	nothingApplied(t, res.Result)
	if rs := refreshes(res.Result); len(rs) > 0 {
		t.Errorf("the state was written: %s", rs[0].Line())
	}
	noWriteToken(t, res)
	allRevoked(t, res)
	if res.Exists(wlFresh) {
		t.Errorf("%s left behind", wlFresh)
	}
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}

// Scenario: The new plan imports an object not sealed
func TestTheNewPlanImportsAnObjectNotSealed(t *testing.T) {
	res := importApply(t, stage2{fresh: planOf(labelsBug(), serviceImported(), questionImported())})
	msg := importRefused(t, res)
	mentions(t, msg, "would adopt "+questionAddr)
	if strings.Contains(msg, "would adopt "+serviceAddr) {
		t.Errorf("the sealed import is named as one to adopt: %s", msg)
	}
}

// Scenario: A sealed import the new plan doesn't make
func TestASealedImportTheNewPlanDoesntMake(t *testing.T) {
	for name, fresh := range map[string]*tofuplan.Plan{
		"not imported":    planOf(labelsBug(), serviceNoOp()),
		"not in the plan": planOf(labelsBug()),
		// The requirement's "a sealed object with another ID".
		"another ID": func() *tofuplan.Plan {
			c := serviceImported()
			c.Importing = &tofuplan.Importing{ID: serviceID + "-other"}
			return planOf(labelsBug(), c)
		}(),
	} {
		t.Run(name, func(t *testing.T) {
			res := importApply(t, stage2{fresh: fresh})
			msg := importRefused(t, res)
			mentions(t, msg, serviceAddr, "run Setup · Plan again")
		})
	}
}

// Scenario: The approved plan imports an object
func TestTheApprovedPlanImportsAnObject(t *testing.T) {
	res := importApply(t, stage2{approved: planOf(labelsBug(), serviceNoOp(), auditImport())})
	msg := importRefused(t, res)
	mentions(t, msg, "would adopt "+auditAddr)
}

// Scenario: Apply without objects to import refuses an import
func TestApplyWithoutObjectsToImportRefusesAnImport(t *testing.T) {
	res := startStage2(t, stage2{fresh: planOf(labelsBug(), serviceImported())})
	msg := importRefused(t, res)
	mentions(t, msg, "would adopt "+serviceAddr)
}

// --- Requirement: A live object must match its description ---

// liveValue is a value the live object holds and its description doesn't.
const liveValue = "live-value-y"

// serviceLive is the new plan's import of the sign-in service reading live the description's
// attributes changed by change, with no other change.
func serviceLive(change func(attributes map[string]any)) tofuplan.Change {
	live := serviceAttributes()
	change(live)
	c := serviceImported()
	c.Before, c.After = live, live
	return c
}

// differsRefused checks that an import apply was refused because the live object differs from
// its description, and returns the ::error:: line.
func differsRefused(t *testing.T, res s2result) string {
	t.Helper()
	msg := importRefused(t, res)
	mentions(t, msg, serviceAddr, "differs from its description")
	return msg
}

// Scenario: A live object that differs from its description
func TestALiveObjectThatDiffersFromItsDescription(t *testing.T) {
	res := importApply(t, stage2{fresh: planOf(labelsBug(), serviceLive(func(a map[string]any) {
		a["labels"] = map[string]any{"managed-by": liveValue}
		a["template"] = []any{map[string]any{"containers": []any{map[string]any{"image": liveValue}}}}
	}))})
	msg := differsRefused(t, res)
	mentions(t, msg, "labels", "template")
	sec := sectionFrom(res.Summary, wlNotApplied)
	if sec == "" {
		t.Fatalf("GITHUB_STEP_SUMMARY has no section %q:\n%s", wlNotApplied, res.Summary)
	}
	mentions(t, sec, serviceAddr, "labels", "template")
	for _, v := range []string{liveValue, describedValue} {
		for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
			if strings.Contains(text, v) {
				t.Errorf("%s shows the value %s:\n%s", where, v, text)
			}
		}
	}
}

// Scenario: Untaint and import in one stage at Apply
func TestUntaintAndImportInOneStageAtApply(t *testing.T) {
	tainted := []stateEntry{{module: "module.labels", typ: "github_label", name: "this", key: "tackler/bug", tainted: true}}
	res := importApply(t, stage2{
		env: map[string]string{untaintList: bugAddr},
		answers: []fakecli.Rule{pull(tainted),
			fakecli.Prefix(fakecli.Answer{Stdout: "Resource instance has been successfully untainted.\n"}, "tofu", "untaint").In(wlDir)},
		fresh: planOf(labelsBug(), serviceLive(func(a map[string]any) { a["labels"] = map[string]any{"managed-by": liveValue} })),
	})
	if got := untaintedAddresses(res.Result, wlDir); !slices.Equal(got, []string{bugAddr}) {
		t.Fatalf("untainted %q in %s, want %s once; calls:\n%s\nstderr:\n%s", got, wlDir, bugAddr, callList(res.Result), res.Stderr)
	}
	at := callIndex(res.Result, func(c fakecli.Call) bool { return c.Is("tofu", "untaint") })
	if plan := callIndex(res.Result, func(c fakecli.Call) bool { return c.Is("tofu", "plan") }); plan < at {
		t.Errorf("untainted after the new plan was made; calls:\n%s", callList(res.Result))
	}
	msg := differsRefused(t, res)
	mentions(t, msg, "nothing was imported", bugAddr+" was untainted")
	for _, c := range calls(res.Result, "tofu", "import") {
		t.Errorf("a tofu call that imports: %s", c.Line())
	}
	noWriteToken(t, res)
	allRevoked(t, res)
}

// Scenario: An attribute the live object has and the description doesn't
func TestAnAttributeTheLiveObjectHasAndTheDescriptionDoesnt(t *testing.T) {
	res := importApply(t, stage2{fresh: planOf(labelsBug(), serviceLive(func(a map[string]any) {
		a["scaling"] = []any{}
	}))})
	mentions(t, differsRefused(t, res), "scaling")
}

// Scenario: Null and empty are different
func TestNullAndEmptyAreDifferent(t *testing.T) {
	described := serviceAttributes()
	described["labels"] = nil
	res := importApply(t, stage2{
		files: map[string]string{descPath: asJSON(descriptionOf(serviceAddr, serviceID, described))},
		fresh: planOf(labelsBug(), serviceLive(func(a map[string]any) { a["labels"] = map[string]any{} })),
	})
	mentions(t, differsRefused(t, res), "labels")
}

// Scenario: Another provider
func TestAnotherProvider(t *testing.T) {
	beta := serviceImported()
	beta.Provider = "registry.opentofu.org/hashicorp/google-beta"
	res := importApply(t, stage2{fresh: planOf(labelsBug(), beta)})
	mentions(t, differsRefused(t, res), "provider")
}

// --- Requirement: A sealed import agrees with the new plan's import ---

// serviceUpdate updates the sign-in service, described as described, by change; importing,
// the new plan's import of it with the block's ID.
func serviceUpdate(importing bool, described map[string]any, change func(attributes map[string]any)) tofuplan.Change {
	after := map[string]any{}
	for k, v := range described {
		after[k] = v
	}
	change(after)
	c := tofuplan.Change{Address: serviceAddr, Actions: updateAction, Before: described, After: after}
	if importing {
		c.Importing = &tofuplan.Importing{ID: serviceID}
	}
	return c
}

// Scenario: Import with a change the approver saw
func TestImportWithAChangeTheApproverSaw(t *testing.T) {
	// The service's image is the built sign-in image, which Apply pushes for a plan that
	// updates the service.
	described := serviceAttributes()
	described["template"] = []any{map[string]any{"containers": []any{map[string]any{
		"image": signinRegistry + "/" + signinRepository + "@" + builtImage(t).digest}}}}
	otherLabels := func(a map[string]any) { a["labels"] = map[string]any{"managed-by": "tackler", "role": "signin"} }
	res := importApply(t, stage2{
		files:    map[string]string{descPath: asJSON(descriptionOf(serviceAddr, serviceID, described))},
		approved: planOf(labelsBug(), serviceUpdate(false, described, otherLabels)),
		fresh:    planOf(labelsBug(), serviceUpdate(true, described, otherLabels)),
		registry: func(reg *registry.Server) { reg.AcceptPushes(rwToken) },
	})
	wantStage2Applied(t, res)
}

// Scenario: Import with a change the approver didn't see
func TestImportWithAChangeTheApproverDidntSee(t *testing.T) {
	res := importApply(t, stage2{fresh: planOf(labelsBug(), serviceUpdate(true, serviceAttributes(), func(a map[string]any) {
		a["template"] = []any{map[string]any{"containers": []any{map[string]any{"image": "other"}}}}
	}))})
	stage2Refused(t, res)
	row := rowFor(sectionFrom(res.Summary, wlNotApplied), serviceAddr)
	if row == "" {
		t.Fatalf("the section %q has no row for %s:\n%s", wlNotApplied, serviceAddr, res.Summary)
	}
	mentions(t, row, "template")
}

// --- Requirement: OpenTofu's own error reaches the log during an import ---

// Scenario: The object to import doesn't exist
func TestTheObjectToImportDoesntExist(t *testing.T) {
	const missing = "Error: Cannot import non-existent remote object"
	res := importApply(t, stage2{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: missing + "\n", Exit: 1}, "tofu", "plan").In(wlDir),
	}})
	msg := importStopped(t, res)
	mentions(t, msg, "tofu plan failed for stage 2-workloads", "Cannot import non-existent remote object")
}

// Scenario: The apply that imports fails
func TestTheApplyThatImportsFails(t *testing.T) {
	res := importApply(t, stage2{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "apply").In(wlDir),
	}})
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Fatalf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	mentions(t, lines[0], "tofu apply failed for stage 2-workloads", "the state records what was done", "Error: example failure")
	allRevoked(t, res)
}

// --- Requirement: Descriptions and the state are never shown ---

// Scenario: Values are not shown by Apply
func TestValuesAreNotShownByApply(t *testing.T) {
	for name, fresh := range map[string]*tofuplan.Plan{
		"a run that succeeds": nil,
		"a live object that differs": planOf(labelsBug(), serviceLive(func(a map[string]any) {
			a["labels"] = map[string]any{"managed-by": liveValue}
			a["name"] = liveValue
		})),
	} {
		t.Run(name, func(t *testing.T) {
			res := importApply(t, stage2{fresh: fresh})
			if fresh == nil {
				wantStage2Applied(t, res)
			} else {
				differsRefused(t, res)
			}
			for _, v := range []string{describedValue, liveValue, "managed-by"} {
				for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
					if strings.Contains(text, v) {
						t.Errorf("%s shows the value %s:\n%s", where, v, text)
					}
				}
			}
		})
	}
}
