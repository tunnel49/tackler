// Behaviour tests for the state-move spec (openspec/changes/stage-state-move/specs/state-move/
// spec.md), one per scenario: a stage names its state place in tofu/<stage>/state-place.json,
// Plan seals a move of its state from the old place, and Apply copies the state before it plans.
// They call stage.Main in-process with the in-process fake gcloud and tofu.
package behaviour_test

import (
	"encoding/json"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// The spec's example: stage 2-project-factory moves to the bucket labelled iac-stage-state.
const (
	pfStage   = "2-project-factory"
	pfDir     = "tofu/2-project-factory"
	placeFile = "tofu/2-project-factory/state-place.json"
	movePlace = `{"bucket": "iac-stage-state", "prefix": "2-project-factory", "accounts": "iac-pf",
 "from": {"bucket": "example-state", "prefix": "2-project-factory", "accounts": "tackler-project-factory"}}
`
)

// The example's objects, accounts and tokens.
const (
	newBucket  = "t49-stgabc"
	oldObject  = "gs://example-state/2-project-factory/default.tfstate"
	newObject  = "gs://t49-stgabc/2-project-factory/default.tfstate"
	oldGen     = "1700000000000002"
	pfOldRO    = "tackler-project-factory-ro@example-seed.iam.gserviceaccount.com"
	pfNewRO    = "iac-pf-ro@example-seed.iam.gserviceaccount.com"
	pfNewROTok = "ya29.token-iac-pf-ro"
	newMissing = "ERROR: (gcloud.storage.objects.describe) gs://t49-stgabc/2-project-factory/default.tfstate not found: 404.\n"
)

// bucketListing answers the listing of the seed project's buckets with their labels.
var bucketListing = fakecli.Prefix(fakecli.Answer{Stdout: `[{"name": "example-state", "labels": {"tackler-role": "example-state"}}, {"name": "t49-orgxyz", "labels": {"tackler-role": "iac-org-state"}}, {"name": "t49-stgabc", "labels": {"tackler-role": "iac-stage-state"}}, {"name": "t49-outabc", "labels": {"tackler-role": "iac-outputs"}}]` + "\n"},
	"gcloud", "storage", "buckets", "list")

// withPlaces adds to files the state place of each stage that has a directory in dirs or a file in
// files and names none: the bucket example-state, under the stage's name, with the accounts
// tackler-<name> (the conventions of the specs stage-plan, plan-run and stage-apply).
func withPlaces(files map[string]string, dirs ...string) {
	for name := range files {
		dirs = append(dirs, path.Dir(name))
	}
	for _, dir := range dirs {
		parent, stage := path.Split(dir)
		_, name, ok := strings.Cut(stage, "-")
		if parent != "tofu/" || !ok {
			continue
		}
		if _, named := files[dir+"/state-place.json"]; !named {
			files[dir+"/state-place.json"] = `{"bucket": "example-state", "prefix": "` + stage + `", "accounts": "tackler-` + name + `"}` + "\n"
		}
	}
}

// moveRules answer as in the example: the new place's read-only account has a token; the new
// place holds no state unless moved, and the old one holds generation oldGen.
func moveRules(moved bool) []fakecli.Rule {
	newState := fakecli.Answer{Stderr: newMissing, Exit: 1}
	if moved {
		newState = fakecli.Answer{Stdout: "1700000000000005\n"}
	}
	return []fakecli.Rule{
		bucketListing,
		fakecli.Prefix(fakecli.Answer{Stdout: pfNewROTok + "\n"}, "gcloud", impersonate(pfNewRO)...),
		fakecli.Prefix(newState, "gcloud", "storage", "objects", "describe", newObject),
		fakecli.Prefix(fakecli.Answer{Stdout: oldGen + "\n"}, "gcloud", "storage", "objects", "describe", oldObject),
	}
}

// readRecord is the sealed record of a run.
func readRecord(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("no sealed record: %v", err)
	}
	var r map[string]any
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// initIn is the tofu init call in dir.
func initIn(t *testing.T, calls []fakecli.Call, rel func(string) string, dir string) fakecli.Call {
	t.Helper()
	for _, c := range calls {
		if c.Is("tofu", "init") && rel(c.Dir) == dir {
			return c
		}
	}
	t.Fatalf("no tofu init in %s", dir)
	return fakecli.Call{}
}

// tokenOf is the access token a call hands OpenTofu.
func tokenOf(c fakecli.Call) string {
	for _, kv := range c.Env {
		if v, ok := strings.CutPrefix(kv, "GOOGLE_OAUTH_ACCESS_TOKEN="); ok {
			return v
		}
	}
	return ""
}

// --- Requirement: A stage names its state place ---

// Scenario: A malformed place stops the plan before any call
func TestAMalformedPlaceStopsThePlanBeforeAnyCall(t *testing.T) {
	res := start(t, run{
		args:  []string{"plan", pfStage},
		dirs:  []string{pfDir},
		files: map[string]string{placeFile: `{"bucket": "iac-stage-state", "accounts": "iac-pf"}`},
	})
	msg := stopped(t, res, pfDir+"/plan.tfplan")
	mentions(t, msg, placeFile)
	if len(res.Calls) != 0 {
		t.Errorf("programs were called:\n%s", callList(res))
	}
}

// Scenario: A malformed place stops the plan before any call (the same stop in Apply)
func TestAMalformedPlaceStopsApplyBeforeAnyCall(t *testing.T) {
	res := startApply(t, apply{files: map[string]string{stageDir + "/state-place.json": `{"bucket": "iac-org-state", "prefix": "2-project-factory", "accounts": "iac-org", "extra": 1}`}})
	msg := applyStopped(t, res)
	mentions(t, msg, stageDir+"/state-place.json")
	if len(res.Calls) != 0 {
		t.Errorf("programs were called:\n%s", callList(res))
	}
}

// Scenario: A stage that names no place stops the plan before any call
func TestAStageThatNamesNoPlaceStopsThePlan(t *testing.T) {
	res := start(t, run{args: []string{"plan", pfStage}, dirs: []string{pfDir}, remove: []string{placeFile}})
	mentions(t, stopped(t, res, savedPlan), placeFile)
	if len(res.Calls) != 0 {
		t.Errorf("programs were called:\n%s", callList(res))
	}
}

// Scenario: A stage that names no place stops the apply before any call
func TestAStageThatNamesNoPlaceStopsTheApply(t *testing.T) {
	res := startApply(t, apply{remove: []string{placeFile}})
	mentions(t, applyStopped(t, res), placeFile)
	if len(res.Calls) != 0 {
		t.Errorf("programs were called:\n%s", callList(res))
	}
}

// --- Requirement: Plan seals a move of the state ---

// Scenario: Plan seals a move
func TestPlanSealsAMove(t *testing.T) {
	res := sealRun(t, planRun{files: map[string]string{placeFile: movePlace}, answers: moveRules(false)})
	succeeded(t, res)
	pf := stageNamed(pfStage)
	in := initIn(t, res.Calls, res.Rel, pfDir)
	mentions(t, strings.Join(in.Args, " "), "-backend-config=bucket=example-state", "-backend-config=prefix=2-project-factory")
	if got := tokenOf(in); got != pf.token {
		t.Errorf("planned with token %q, want %s's (%s)", got, pfOldRO, pf.token)
	}
	r := readRecord(t, res.Path(sealed+"/"+record))
	if r["stage"] != pfStage || r["state_generation"] != oldGen {
		t.Errorf("sealed stage %v at generation %v, want %s at %s", r["stage"], r["state_generation"], pfStage, oldGen)
	}
	move, _ := r["move"].(map[string]any)
	if move["from"] != oldObject || move["to"] != newObject {
		t.Errorf("sealed move = %v, want from %s to %s", r["move"], oldObject, newObject)
	}
	section := sectionFrom(res.Summary, "## Stage 2-project-factory")
	mentions(t, section, "State moves from "+oldObject+" to "+newObject)
}

// Scenario: A move already done is not sealed again
func TestAMoveAlreadyDoneIsNotSealedAgain(t *testing.T) {
	res := sealRun(t, planRun{files: map[string]string{placeFile: movePlace}, answers: moveRules(true)})
	succeeded(t, res)
	in := initIn(t, res.Calls, res.Rel, pfDir)
	mentions(t, strings.Join(in.Args, " "), "-backend-config=bucket="+newBucket, "-backend-config=prefix=2-project-factory")
	if got := tokenOf(in); got != pfNewROTok {
		t.Errorf("planned with token %q, want %s's (%s)", got, pfNewRO, pfNewROTok)
	}
	if res.Exists(sealed) {
		t.Errorf("a stage was sealed:\n%s", res.Summary)
	}
	section := sectionFrom(res.Summary, "## Stage 2-project-factory")
	mentions(t, section, "Changes: none")
	if strings.Contains(section, "State moves") {
		t.Errorf("the section says the state moves:\n%s", section)
	}
}

// --- Requirement: Apply moves the state before it plans ---

const (
	pfOldRW     = "tackler-project-factory-rw@example-seed.iam.gserviceaccount.com"
	pfNewRW     = "iac-pf-rw@example-seed.iam.gserviceaccount.com"
	pfOldRWTok  = "ya29.token-pf-rw"
	pfNewRWTok  = "ya29.token-iac-pf-rw"
	stateBytes  = "{\"serial\":1,\"encrypted_data\":\"c3RhdGUgb2YgMi1wcm9qZWN0LWZhY3Rvcnk=\",\"encryption_version\":\"v0\"}"
	preFailed   = "ERROR: (gcloud.storage.cp) HTTPError 412: At least one of the pre-conditions you specified did not hold.\n"
	pfFreshPlan = "tofu/2-project-factory/fresh.tfplan"
)

// moveApply is a valid apply of the sealed move of the example, with answers tried first.
func moveApply(t *testing.T, answers ...fakecli.Rule) inproc.Result {
	t.Helper()
	env := applyEnv()
	env["MOVE_FROM"], env["MOVE_TO"], env["PLANNED_GENERATION"] = oldObject, newObject, oldGen
	files := sealedFiles(pfStage)
	files[placeFile] = movePlace
	plan := validPlan()
	fake := fakecli.InProcess(t)
	fake.Answer(t, answers...)
	fake.Answer(t,
		bucketListing,
		listing(validRing()),
		fakecli.Prefix(fakecli.Answer{Stdout: pfOldRWTok + "\n"}, "gcloud", impersonate(pfOldRW)...),
		fakecli.Prefix(fakecli.Answer{Stdout: pfNewRWTok + "\n"}, "gcloud", impersonate(pfNewRW)...),
		fakecli.Prefix(fakecli.Answer{Stdout: oldGen + "\n"}, "gcloud", "storage", "objects", "describe", oldObject),
		fakecli.Prefix(fakecli.Answer{Stdout: stateBytes}, "gcloud", "storage", "cat", oldObject+"#"+oldGen),
		fakecli.Prefix(fakecli.Answer{}, "gcloud", "storage", "cp", "-", newObject),
		fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init").In(pfDir),
		fakecli.Exact(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json", "plan.tfplan").In(pfDir),
		fakecli.Exact(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json", "fresh.tfplan").In(pfDir),
		fakecli.Prefix(fakecli.Answer{Stdout: newPlanText, Exit: 2, Files: map[string]string{"fresh.tfplan": "new plan"}}, "tofu", "plan").In(pfDir),
		fakecli.Prefix(fakecli.Answer{Stdout: applyStdout}, "tofu", "apply").In(pfDir),
	)
	fake.Answer(t, accessRules()...)
	return runStageWith(t, fake, "", nil, []string{"apply", pfStage}, inproc.Invocation{Env: env, Files: files})
}

// writesTo are the gcloud calls that write or delete object: a copy or move to it (its last
// argument that is not a flag), or any other storage call naming it but a read.
func writesTo(res inproc.Result, object string) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range calls(res, "gcloud", "storage") {
		var positional []string
		for _, a := range c.Args[1:] {
			if !strings.HasPrefix(a, "--") {
				positional = append(positional, a)
			}
		}
		switch {
		case c.Is("gcloud", "storage", "cp") || c.Is("gcloud", "storage", "mv"):
			if positional[len(positional)-1] == object {
				out = append(out, c)
			}
		case c.Is("gcloud", "storage", "objects", "describe") || c.Is("gcloud", "storage", "cat"):
		case names(c, object):
			out = append(out, c)
		}
	}
	return out
}

// Scenario: Apply moves the state, then applies
func TestApplyMovesTheStateThenApplies(t *testing.T) {
	res := moveApply(t)
	if res.Code != 0 {
		t.Fatalf("exit code = %d\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	uploads := writesTo(res, newObject)
	if len(uploads) != 1 || uploads[0].Stdin != stateBytes {
		t.Fatalf("want one write of the old state's bytes to %s, got:\n%s", newObject, callList(res))
	}
	if got := writesTo(res, oldObject); len(got) != 0 {
		t.Errorf("the old state was written: %s", got[0].Line())
	}
	var plans, applied []fakecli.Call
	for _, c := range res.Calls {
		switch {
		case c.Is("tofu", "init") || c.Is("tofu", "plan"):
			plans = append(plans, c)
		case c.Is("tofu", "apply"):
			applied = append(applied, c)
		}
	}
	if len(plans) < 3 || len(applied) != 1 {
		t.Fatalf("want a new plan and one apply, calls:\n%s", callList(res))
	}
	// The stage is initialised where its state is to read the approved plan, then at the new place.
	old := plans[0]
	if !old.Is("tofu", "init") || names(old, "-backend-config=bucket="+newBucket) || tokenOf(old) != pfOldRWTok {
		t.Errorf("%s (token %q) doesn't initialise the stage at its state's old place", old.Line(), tokenOf(old))
	}
	mentions(t, strings.Join(plans[1].Args, " "), "-lockfile=readonly", "-backend-config=bucket="+newBucket, "-backend-config=prefix=2-project-factory")
	for _, c := range append(plans[1:], applied...) {
		if tokenOf(c) != pfNewRWTok {
			t.Errorf("%s runs with token %q, want %s's", c.Line(), tokenOf(c), pfNewRW)
		}
	}
	upload := func(c fakecli.Call) bool { return c.Is("gcloud", "storage", "cp") }
	newPlan := func(c fakecli.Call) bool { return c.Is("tofu", "plan") }
	if callIndex(res, upload) > callIndex(res, newPlan) {
		t.Errorf("the state was copied after the new plan:\n%s", callList(res))
	}
}

// --- Requirement: A move that can't be done safely applies nothing ---

// moveStopped checks that a move's apply stopped with one ::error:: line, applied nothing and
// wrote nothing to the old state, and returns the line.
func moveStopped(t *testing.T, res inproc.Result) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	nothingApplied(t, res)
	if got := writesTo(res, oldObject); len(got) != 0 {
		t.Errorf("the old state was written: %s", got[0].Line())
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Fatalf("want one ::error:: line, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	return lines[0]
}

// Scenario: The state changed between Plan and Apply
func TestTheStateChangedBetweenPlanAndApply(t *testing.T) {
	res := moveApply(t, fakecli.Prefix(fakecli.Answer{Stdout: stateChanged + "\n"}, "gcloud", "storage", "objects", "describe", oldObject))
	msg := moveStopped(t, res)
	mentions(t, msg, "state of stage 2-project-factory has changed since it was planned")
	if got := writesTo(res, newObject); len(got) != 0 {
		t.Errorf("the state was copied: %s", got[0].Line())
	}
	if len(calls(res, "gcloud", "storage", "cat")) != 0 {
		t.Errorf("the old state was read for a copy:\n%s", callList(res))
	}
}

// Scenario: A failed copy applies nothing
func TestAFailedCopyAppliesNothing(t *testing.T) {
	res := moveApply(t, fakecli.Prefix(fakecli.Answer{Stderr: preFailed, Exit: 1}, "gcloud", "storage", "cp", "-", newObject))
	msg := moveStopped(t, res)
	mentions(t, msg, "HTTPError 412: At least one of the pre-conditions you specified did not hold.", "nothing was applied to stage 2-project-factory")
	if len(calls(res, "tofu", "plan")) != 0 {
		t.Errorf("a new plan was made after the failed copy:\n%s", callList(res))
	}
}

// --- Mechanics (design.md of stage-state-move) ---

// Decision 2: a label names exactly one bucket, or the run stops naming the count.
func TestALabelOnTwoBucketsStopsThePlan(t *testing.T) {
	twoBuckets := fakecli.Prefix(fakecli.Answer{Stdout: `[{"name": "t49-stgabc", "labels": {"tackler-role": "iac-stage-state"}}, {"name": "t49-stgdef", "labels": {"tackler-role": "iac-stage-state"}}]` + "\n"},
		"gcloud", "storage", "buckets", "list")
	res := start(t, run{
		args:    []string{"plan", pfStage},
		dirs:    []string{pfDir},
		files:   map[string]string{placeFile: movePlace},
		answers: append([]fakecli.Rule{twoBuckets}, moveRules(false)...),
	})
	msg := stopped(t, res, pfDir+"/plan.tfplan")
	mentions(t, msg, "2 buckets labelled tackler-role=iac-stage-state")
	if len(calls(res, "tofu")) != 0 {
		t.Errorf("OpenTofu was run:\n%s", callList(res))
	}
}

// Decision 5: Apply makes only the sealed move; a place that now resolves elsewhere stops it
// before anything is copied.
func TestASealedMoveToAnotherPlaceStopsApply(t *testing.T) {
	moved := fakecli.Prefix(fakecli.Answer{Stdout: `[{"name": "example-state", "labels": {"tackler-role": "example-state"}}, {"name": "t49-stgdef", "labels": {"tackler-role": "iac-stage-state"}}]` + "\n"},
		"gcloud", "storage", "buckets", "list")
	res := moveApply(t, moved)
	msg := moveStopped(t, res)
	mentions(t, msg, "is not the one tofu/2-project-factory/state-place.json names")
	if got := writesTo(res, "gs://t49-stgdef/2-project-factory/default.tfstate"); len(got) != 0 {
		t.Errorf("the state was copied: %s", got[0].Line())
	}
}
