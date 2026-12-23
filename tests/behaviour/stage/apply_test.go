// Behaviour tests for `stage apply <stage>`, one per command scenario of the stage-apply spec
// (openspec/specs/stage-apply/spec.md, as changed by
// openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-apply/spec.md and
// openspec/changes/archive/2026-12-14-apply-records-live-state/specs/stage-apply/spec.md; the workflow's
// scenarios are in tests/behaviour/workflows/apply_test.go). They call stage.Main in-process,
// with the in-process fake gcloud and tofu, and check outcomes: whether the stage was applied, with
// whose access, what is refused and why, and what the run page and the log show.
//
// How the fakes are used (design.md, Decision 12): the stage directory is made as `plan-id
// open` leaves it; the fake gcloud gives a token only when the command acts as the stage's
// read-write account (ya29.token-rw), each read-only account's token as access_test.go does,
// and refuses any other account; "the approved plan" and "the new plan" are tofuplan documents
// that answer `tofu show -json plan.tfplan` and `tofu show -json fresh.tfplan`, the two plans
// the design names. The stage was applied when OpenTofu was asked to apply a saved plan in
// tofu/2-project-factory/.
package behaviour_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// "A valid apply", as the stage-apply spec's conventions define it.
const (
	freshPlan    = "tofu/2-project-factory/fresh.tfplan"
	rwAccount    = "tackler-project-factory-rw@example-seed.iam.gserviceaccount.com"
	rwToken      = "ya29.token-rw"
	plannedGen   = "1700000000000002"
	stateObject  = "gs://example-state/2-project-factory/default.tfstate"
	applyStdout  = "Apply complete! Resources: 0 added, 1 changed, 0 destroyed.\n"
	newPlanText  = "OpenTofu will perform the following actions:\n  # google_folder.units will be updated in-place\nPlan: 0 to add, 1 to change, 0 to destroy.\n"
	newPlanNone  = "No changes. Your infrastructure matches the configuration.\n"
	stateChanged = "1700000000000009"
	stateGone    = "ERROR: (gcloud.storage.objects.describe) The following URLs matched no objects or files:\n-gs://example-state/2-project-factory/default.tfstate\n"
	stateDenied  = "ERROR: (gcloud.storage.objects.describe) HTTPError 403: tackler-project-factory-rw@example-seed.iam.gserviceaccount.com does not have storage.objects.get access\n"
	applyMainTF  = "resource \"google_folder\" \"units\" {\n  display_name = \"Business units\"\n  parent       = \"folders/1\"\n}\n"
)

// The other stages' read-write accounts, which Apply of 2-project-factory must never act as.
var otherRWAccounts = []string{
	"tackler-org-setup-rw@example-seed.iam.gserviceaccount.com",
	"tackler-github-rw@example-seed.iam.gserviceaccount.com",
}

// sealedFiles are the stage's checked-out code and dependency lock with what `plan-id open`
// lays over them (the saved plan).
func sealedFiles(stageName string) map[string]string {
	dir := "tofu/" + stageName + "/"
	return map[string]string{
		dir + "main.tf":     applyMainTF,
		dir + "plan.tfplan": "approved plan of " + stageName,
		dir + lockFile:      "lock of " + stageName,
	}
}

var (
	updateAction  = []string{"update"}
	createAction  = []string{"create"}
	noOpAction    = []string{"no-op"}
	replaceAction = []string{"delete", "create"}
)

// folder is a google_folder object's attributes.
func folder(displayName string, more ...any) map[string]any {
	o := map[string]any{"display_name": displayName, "parent": "folders/1"}
	for i := 0; i+1 < len(more); i += 2 {
		o[more[i].(string)] = more[i+1]
	}
	return o
}

// unitsUpdate updates google_folder.units by changing its display_name to to.
func unitsUpdate(to string) tofuplan.Change {
	return tofuplan.Change{
		Address: "google_folder.units",
		Actions: updateAction,
		Before:  folder("Units"),
		After:   folder(to),
	}
}

// validPlan is the approved plan of a valid apply, and the new plan that agrees with it.
func validPlan() tofuplan.Plan {
	return tofuplan.Plan{Changes: []tofuplan.Change{unitsUpdate("Business units")}}
}

// apply describes one run: a valid apply of `stage apply 2-project-factory` unless changed.
type apply struct {
	args    []string          // default: apply 2-project-factory
	env     map[string]string // added to (or replacing) the valid settings
	unset   []string
	files   map[string]string // added to (or replacing) sealedFiles("2-project-factory")
	remove  []string          // files of the valid apply left out
	summary string
	// approved and fresh are the approved plan and the new plan; nil is validPlan().
	approved, fresh *tofuplan.Plan
	// planText is what the new plan's `tofu plan` prints; "" is newPlanText.
	planText string
	answers  []fakecli.Rule // tried before the defaults
	// registry is the stand-in registry's URL ("" is none).
	registry string
}

func applyEnv() map[string]string {
	return map[string]string{
		"SEED_PROJECT":       seed,
		"STATE_BUCKET":       bucket,
		"KEYRING":            keyring,
		"PLANNED_GENERATION": plannedGen,
	}
}

// applyRules answer as in a valid apply.
func applyRules(a apply) []fakecli.Rule {
	approved, fresh := validPlan(), validPlan()
	if a.approved != nil {
		approved = *a.approved
	}
	if a.fresh != nil {
		fresh = *a.fresh
	}
	text := a.planText
	if text == "" {
		text = newPlanText
	}
	rules := []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: rwToken + "\n"}, "gcloud", impersonate(rwAccount)...),
		fakecli.Prefix(fakecli.Answer{Stdout: plannedGen + "\n"}, "gcloud", "storage", "objects", "describe"),
		fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init").In(stageDir),
		fakecli.Exact(fakecli.Answer{Stdout: approved.JSON()}, "tofu", "show", "-json", "plan.tfplan").In(stageDir),
		fakecli.Exact(fakecli.Answer{Stdout: fresh.JSON()}, "tofu", "show", "-json", "fresh.tfplan").In(stageDir),
		fakecli.Prefix(fakecli.Answer{Stdout: text, Exit: 2, Files: map[string]string{"fresh.tfplan": "new plan of 2-project-factory"}}, "tofu", "plan").In(stageDir),
		fakecli.Prefix(fakecli.Answer{Stdout: applyStdout}, "tofu", "apply").In(stageDir),
		listing(validRing()),
		bucketListing,
	}
	return append(rules, accessRules()...)
}

func startApply(t *testing.T, a apply) inproc.Result {
	t.Helper()
	if a.args == nil {
		a.args = []string{"apply", stage}
	}
	env := applyEnv()
	for k, v := range a.env {
		env[k] = v
	}
	files := sealedFiles(stage)
	for k, v := range a.files {
		files[k] = v
	}
	withPlaces(files)
	for _, f := range a.remove {
		delete(files, f)
	}
	fake := fakecli.InProcess(t)
	fake.Answer(t, a.answers...)
	fake.Answer(t, applyRules(a)...)
	return runStageWith(t, fake, a.registry, nil, a.args, inproc.Invocation{
		Env:     env,
		Unset:   a.unset,
		Files:   files,
		Summary: a.summary,
	})
}

// applies are the calls that ask OpenTofu to apply a plan, wherever they run; the refresh-only
// apply that records the live objects in the state applies no plan (refreshes).
func applies(res inproc.Result) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range calls(res, "tofu", "apply") {
		if !isRefresh(c) {
			out = append(out, c)
		}
	}
	return out
}

// refreshes are the calls that record the live objects in the state: a refresh-only apply
// (design.md, Decision 1 of apply-records-live-state).
func refreshes(res inproc.Result) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range calls(res, "tofu", "apply") {
		if isRefresh(c) {
			out = append(out, c)
		}
	}
	return out
}

func isRefresh(c fakecli.Call) bool {
	for _, a := range c.Args {
		if a == "-refresh-only" {
			return true
		}
	}
	return false
}

// savedPlanArg is the argument of an apply call that names a saved plan, or "".
func savedPlanArg(c fakecli.Call) string {
	for _, a := range c.Args[1:] {
		if strings.HasSuffix(a, ".tfplan") {
			return a
		}
	}
	return ""
}

// wantApplied checks that the command exited 0 and the stage was applied exactly once.
func wantApplied(t *testing.T, res inproc.Result) {
	t.Helper()
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	as := applies(res)
	if len(as) != 1 {
		t.Errorf("OpenTofu applied %d times, want once; calls:\n%s", len(as), callList(res))
	}
	for _, c := range as {
		if res.Rel(c.Dir) != stageDir {
			t.Errorf("%s runs in %s, want %s", c.Line(), res.Rel(c.Dir), stageDir)
		}
		if savedPlanArg(c) == "" {
			t.Errorf("%s applies no saved plan", c.Line())
		}
	}
}

// nothingApplied checks that OpenTofu was never asked to apply.
func nothingApplied(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, c := range applies(res) {
		t.Errorf("OpenTofu was asked to apply: %s", c.Line())
	}
}

// applyStopped checks "Stops" as the stage-apply spec defines it and returns the ::error::
// line.
func applyStopped(t *testing.T, res inproc.Result) string {
	t.Helper()
	msg := stopped(t, res, freshPlan)
	nothingApplied(t, res)
	return msg
}

const notApplied = "## Stage 2-project-factory: not applied"

// refusedForDifference checks "Refused for a difference" as the spec defines it and returns
// the ::error:: line.
func refusedForDifference(t *testing.T, res inproc.Result) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (refused)\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	nothingApplied(t, res)
	if sectionFrom(res.Summary, notApplied) == "" {
		t.Errorf("GITHUB_STEP_SUMMARY has no section %q:\n%s", notApplied, res.Summary)
	}
	if res.Exists(freshPlan) {
		t.Errorf("%s left behind", freshPlan)
	}
	if len(lines) == 0 {
		return ""
	}
	mentions(t, lines[0], "nothing was applied to stage 2-project-factory")
	return lines[0]
}

// tofuSees reports whether a tofu call sees a variable whose name starts with prefix.
func tofuSees(c fakecli.Call, prefix string) bool {
	for _, kv := range c.Env {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// rowFor is the first line of text that contains s, or "".
func rowFor(text, s string) string {
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, s) {
			return l
		}
	}
	return ""
}

// --- Requirement: Apply one stage with `stage apply <stage>` ---

// Scenario: Plans that agree are applied
func TestPlansThatAgreeAreApplied(t *testing.T) {
	res := startApply(t, apply{})
	wantApplied(t, res)
}

// Scenario: Wrong arguments to apply
func TestWrongArgumentsToApply(t *testing.T) {
	for name, args := range map[string][]string{
		"no stage":        {"apply"},
		"two stages":      {"apply", stage, "2-github"},
		"a flag":          {"apply", "-auto-approve"},
		"a flag as stage": {"apply", "--stage=2-project-factory"},
	} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, apply{args: args})
			if res.Code != 2 {
				t.Errorf("exit code = %d, want 2\nstderr:\n%s", res.Code, res.Stderr)
			}
			found := false
			for _, l := range strings.Split(res.Stderr, "\n") {
				found = found || strings.TrimSpace(l) == "usage: stage apply <stage>"
			}
			if !found {
				t.Errorf("stderr has no line `usage: stage apply <stage>`:\n%s", res.Stderr)
			}
			noExternalCalls(t, res)
			if res.Summary != "" {
				t.Errorf("GITHUB_STEP_SUMMARY written: %q", res.Summary)
			}
		})
	}
}

// --- Requirement: Settings, the key ring among them, and the approved plan are checked before
// anything is called (openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-apply/spec.md,
// replacing "Settings and the approved plan are checked before anything is called") ---

// Scenario: Apply settings are missing
func TestApplySettingsAreMissing(t *testing.T) {
	res := startApply(t, apply{unset: []string{"KEYRING", "PLANNED_GENERATION"}})
	msg := applyStopped(t, res)
	mentions(t, msg, "KEYRING", "PLANNED_GENERATION")
	noExternalCalls(t, res)
}

// Scenario: An apply setting is malformed
func TestAnApplySettingIsMalformed(t *testing.T) {
	for setting, value := range map[string]string{
		"PLANNED_GENERATION": "latest",
		"KEYRING":            "example-ring",
		"STATE_BUCKET":       "gs://example-state",
	} {
		t.Run(setting, func(t *testing.T) {
			res := startApply(t, apply{env: map[string]string{setting: value}})
			msg := applyStopped(t, res)
			mentions(t, msg, setting)
			noExternalCalls(t, res)
		})
	}
}

// Scenario: Main's state key settings have no effect on Apply
func TestMainsStateKeySettingsHaveNoEffectOnApply(t *testing.T) {
	shape := func(res inproc.Result) []string {
		var out []string
		for _, c := range res.Calls {
			out = append(out, res.Rel(c.Dir)+" "+c.Line())
		}
		return out
	}
	other := "projects/x/locations/y/keyRings/z/cryptoKeys/other"
	settings := []string{"STATE_KEY_0_BOOTSTRAP", "STATE_KEY_1_RESMAN", "STATE_KEY_2_GITHUB"}
	without := startApply(t, apply{})
	// The apply without them must be a valid apply, or comparing proves nothing.
	wantApplied(t, without)
	env := map[string]string{}
	for _, name := range settings {
		env[name] = other
	}
	with := startApply(t, apply{env: env})
	wantApplied(t, with)
	if a, b := strings.Join(shape(without), "\n"), strings.Join(shape(with), "\n"); a != b {
		t.Errorf("external calls differ\nwithout:\n%s\nwith the state key settings:\n%s", a, b)
	}
	for _, c := range with.Calls {
		for _, name := range settings {
			if _, ok := c.Getenv(name); ok {
				t.Errorf("%s sees %s", c.Line(), name)
			}
		}
		if where := reachesTofu(c, other); where != "" {
			t.Errorf("%s sees the caller's key (in %s)", c.Line(), where)
		}
	}
}

// Scenario: Unknown stage to apply
func TestUnknownStageToApply(t *testing.T) {
	for _, name := range []string{"3-nothing", "resman"} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, apply{args: []string{"apply", name}})
			msg := applyStopped(t, res)
			mentions(t, msg, "unknown stage "+name)
			noExternalCalls(t, res)
		})
	}
}

// Scenario: No approved plan in the stage
func TestNoApprovedPlanInTheStage(t *testing.T) {
	res := startApply(t, apply{remove: []string{savedPlan}})
	msg := applyStopped(t, res)
	mentions(t, msg, "no approved plan for stage 2-project-factory", "plan-id open")
	noExternalCalls(t, res)
}

// --- Requirement: Apply uses only the stage's read-write access ---

// Scenario: The stage is applied with its read-write access
func TestTheStageIsAppliedWithItsReadWriteAccess(t *testing.T) {
	res := startApply(t, apply{})
	wantApplied(t, res)

	reads := calls(res, "gcloud", "storage", "objects")
	if len(reads) == 0 {
		t.Errorf("the state of stage 2-project-factory was not read; calls:\n%s", callList(res))
	}
	for _, c := range reads {
		if !names(c, stateObject) {
			t.Errorf("a storage call that does not read %s: %s", stateObject, c.Line())
		}
		if !names(c, rwAccount) {
			t.Errorf("the state is not read as %s: %s", rwAccount, c.Line())
		}
	}
	for _, c := range res.Calls {
		for _, s := range roStages {
			if names(c, s.account) {
				t.Errorf("%s acts as the read-only account %s", c.Line(), s.account)
			}
		}
		for _, other := range otherRWAccounts {
			if names(c, other) {
				t.Errorf("%s acts as another stage's account %s", c.Line(), other)
			}
		}
	}
	for _, c := range tofuCalls(t, res) {
		if got := c.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
			t.Errorf("%s got access token(s) %q, want only %s's (%q)", c.Line(), got, rwAccount, rwToken)
		}
		for _, other := range allTokens() {
			if where := reachesTofu(c, other); where != "" {
				t.Errorf("%s sees another access (%s in %s)", c.Line(), other, where)
			}
		}
	}
}

// Scenario: The job's own credentials don't reach OpenTofu during Apply
func TestTheJobsOwnCredentialsDontReachOpenTofuDuringApply(t *testing.T) {
	ambient := map[string]string{
		"GOOGLE_APPLICATION_CREDENTIALS": "/tmp/job-creds.json",
		"GOOGLE_OAUTH_ACCESS_TOKEN":      "ya29.ambient",
		"ACTIONS_ID_TOKEN_REQUEST_URL":   "https://token.example/request",
		"ACTIONS_ID_TOKEN_REQUEST_TOKEN": "example-request-token",
		"GITHUB_TOKEN":                   "ghs_ambient",
		"TF_VAR_token_repos":             "ghs_example",
		"GANDI_PERSONAL_ACCESS_TOKEN":    "example-pat",
	}
	res := startApply(t, apply{env: ambient})
	wantApplied(t, res)
	for _, c := range tofuCalls(t, res) {
		placeholdersSet(t, c)
		for _, secret := range []string{"job-creds.json", "ya29.ambient", "token.example", "example-request-token", "ghs_ambient", "ghs_example", "example-pat"} {
			if where := reachesTofu(c, secret); where != "" {
				t.Errorf("%s: %s reaches OpenTofu (in %s)", c.Line(), secret, where)
			}
		}
	}
}

// Scenario: The read-write token is masked and not shown
//
// OpenTofu's stdout is passed through only when it applies, so the order is seen against
// apply's output: the mask line must come before it (and before any other output).
func TestTheReadWriteTokenIsMaskedAndNotShown(t *testing.T) {
	res := startApply(t, apply{})
	tofuCalls(t, res)
	mask := "::add-mask::" + rwToken
	if !hasLine(res.Stdout, mask) {
		t.Fatalf("stdout has no line %q:\n%s", mask, res.Stdout)
	}
	maskAt := strings.Index(res.Stdout, mask)
	if applyAt := strings.Index(res.Stdout, applyStdout); applyAt >= 0 && maskAt > applyAt {
		t.Errorf("the mask line comes after OpenTofu's output (mask at %d, apply output at %d)", maskAt, applyAt)
	}
	if n := strings.Count(res.Stdout, rwToken); n != 1 {
		t.Errorf("the token appears %d times in stdout, want once (in the mask line)", n)
	}
	for name, text := range map[string]string{"stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
		if strings.Contains(text, rwToken) {
			t.Errorf("the token appears in %s", name)
		}
	}
	for _, c := range res.Calls {
		if names(c, rwToken) {
			t.Errorf("the token appears in an argument of %s", c.Line())
		}
	}
}

// Scenario: Only the approver's own first run can act as the stage
func TestOnlyTheApproversOwnFirstRunCanActAsTheStage(t *testing.T) {
	for name, empty := range map[string]bool{"refused": false, "no credential": true} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, apply{answers: []fakecli.Rule{refuse(rwAccount, empty)}})
			msg := applyStopped(t, res)
			mentions(t, msg, "can't act as "+rwAccount, "only the approver's own first attempt of Setup · Apply")
			for _, c := range calls(res, "gcloud", "storage", "objects") {
				t.Errorf("the state is read: %s", c.Line())
			}
			noTofu(t, res)
		})
	}
}

// --- Requirement: Apply goes on only from the state version that was planned ---

// Scenario: The state has changed since the plan
func TestTheStateHasChangedSinceThePlan(t *testing.T) {
	res := startApply(t, apply{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: stateChanged + "\n"}, "gcloud", "storage", "objects", "describe"),
	}})
	msg := applyStopped(t, res)
	mentions(t, msg, "the state of stage 2-project-factory has changed since it was planned", "run Setup · Plan again")
	noTofu(t, res)
}

// Scenario: The state is gone
func TestTheStateIsGone(t *testing.T) {
	res := startApply(t, apply{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: stateGone, Exit: 1}, "gcloud", "storage", "objects", "describe"),
	}})
	msg := applyStopped(t, res)
	mentions(t, msg, "stage 2-project-factory has no state")
	noTofu(t, res)
}

// Scenario: The state's version can't be read
func TestTheStatesVersionCantBeRead(t *testing.T) {
	for name, answer := range map[string]fakecli.Answer{
		"denied":         {Stderr: stateDenied, Exit: 1},
		"not a number":   {Stdout: "latest\n"},
		"a fraction":     {Stdout: "1700000000000002.5\n"},
		"nothing at all": {Stdout: "\n"},
	} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, apply{answers: []fakecli.Rule{
				fakecli.Prefix(answer, "gcloud", "storage", "objects", "describe"),
			}})
			msg := applyStopped(t, res)
			mentions(t, msg, "can't read the state of stage 2-project-factory")
			noTofu(t, res)
		})
	}
}

// --- Requirement: Apply plans again against the live objects with providers it fetches itself ---

// Scenario: The new plan reads the live objects
func TestTheNewPlanReadsTheLiveObjects(t *testing.T) {
	res := startApply(t, apply{env: map[string]string{
		"TF_CLI_ARGS":      "-refresh=false",
		"TF_CLI_ARGS_plan": "-refresh-only",
	}})
	plans := calls(res, "tofu", "plan")
	if len(plans) == 0 {
		t.Fatalf("no tofu plan call; calls:\n%s\nstderr:\n%s", callList(res), res.Stderr)
	}
	for _, c := range plans {
		for _, a := range c.Args {
			if a == "-refresh=false" || a == "-refresh-only" {
				t.Errorf("%s: the new plan does not read the live objects (%s)", c.Line(), a)
			}
		}
	}
	for _, c := range tofuCalls(t, res) {
		if tofuSees(c, "TF_CLI_ARGS") {
			t.Errorf("%s sees a TF_CLI_ARGS variable", c.Line())
		}
	}
}

// Scenario: Apply fetches the providers the committed lock names
func TestApplyFetchesTheProvidersTheCommittedLockNames(t *testing.T) {
	res := startApply(t, apply{})
	inits := calls(res, "tofu", "init")
	if len(inits) != 1 {
		t.Fatalf("want one tofu init, calls:\n%s", callList(res))
	}
	for _, a := range []string{"-lockfile=readonly", "-backend-config=bucket=" + bucket, "-backend-config=prefix=" + stage} {
		if !names(inits[0], a) {
			t.Errorf("%s lacks %s", inits[0].Line(), a)
		}
	}
	if first := tofuCalls(t, res)[0]; !first.Is("tofu", "init") {
		t.Errorf("%s runs before the stage is initialised", first.Line())
	}
	for _, c := range tofuCalls(t, res) {
		if res.Rel(c.Dir) != stageDir {
			t.Errorf("%s runs in %s, want %s", c.Line(), res.Rel(c.Dir), stageDir)
		}
	}
	sealed := sealedFiles(stage)
	got := readFiles(t, res.Path(stageDir))[lockFile]
	if got != sealed[stageDir+"/"+lockFile] {
		t.Errorf("the dependency lock is %q afterwards, want it unchanged", got)
	}
}

func sameMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// Scenario: A provider the committed lock doesn't name stops Apply
func TestAProviderTheCommittedLockDoesntNameStopsApply(t *testing.T) {
	res := startApply(t, apply{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: Provider dependency changes detected\n", Exit: 1}, "tofu", "init"),
	}})
	msg := applyStopped(t, res)
	mentions(t, msg, "nothing was applied to stage 2-project-factory", "Error: Provider dependency changes detected")
	if len(tofuCalls(t, res)) != 1 {
		t.Errorf("OpenTofu ran after its failed init:\n%s", callList(res))
	}
}

// Scenario: The new plan fails
func TestTheNewPlanFails(t *testing.T) {
	res := startApply(t, apply{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: example plan failure\n", Exit: 1}, "tofu", "plan"),
	}})
	msg := applyStopped(t, res)
	mentions(t, msg, "tofu plan failed for stage 2-project-factory")
}

// Scenario: A plan can't be read
func TestAPlanCantBeRead(t *testing.T) {
	for name, rule := range map[string]fakecli.Rule{
		"approved plan, show fails":   fakecli.Exact(fakecli.Answer{Stderr: "Error: example show failure\n", Exit: 1}, "tofu", "show", "-json", "plan.tfplan"),
		"approved plan, not JSON":     fakecli.Exact(fakecli.Answer{Stdout: "approved plan as text\n"}, "tofu", "show", "-json", "plan.tfplan"),
		"new plan, show fails":        fakecli.Exact(fakecli.Answer{Stderr: "Error: example show failure\n", Exit: 1}, "tofu", "show", "-json", "fresh.tfplan"),
		"new plan, not JSON":          fakecli.Exact(fakecli.Answer{Stdout: "new plan as text\n"}, "tofu", "show", "-json", "fresh.tfplan"),
		"approved plan, JSON garbage": fakecli.Exact(fakecli.Answer{Stdout: "{\"resource_changes\": \n"}, "tofu", "show", "-json", "plan.tfplan"),
	} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, apply{answers: []fakecli.Rule{rule}})
			msg := applyStopped(t, res)
			mentions(t, msg, "can't read the plan of stage 2-project-factory")
		})
	}
}

// --- Requirement: Plans that propose the same changes agree ---

// Scenario: Changes outside Tackler to what the code doesn't set are ignored
func TestChangesOutsideTacklerToWhatTheCodeDoesntSetAreIgnored(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{
		{
			Address: "google_folder.units", Actions: updateAction,
			Before: folder("Units", "etag", "etag-state", "update_time", "2026-01-01T00:00:00Z"),
			After:  folder("Business units", "etag", "etag-state", "update_time", "2026-01-01T00:00:00Z"),
		},
		{
			Address: "google_folder.weave", Actions: noOpAction,
			Before: folder("Weave", "labels", map[string]any{"team": "core"}),
			After:  folder("Weave", "labels", map[string]any{"team": "core"}),
		},
	}}
	fresh := tofuplan.Plan{
		Changes: []tofuplan.Change{
			{
				Address: "google_folder.units", Actions: updateAction,
				Before: folder("Units", "etag", "etag-live", "update_time", "2026-06-01T00:00:00Z"),
				After:  folder("Business units", "etag", "etag-live", "update_time", "2026-06-01T00:00:00Z"),
			},
			{
				Address: "google_folder.weave", Actions: noOpAction,
				Before: folder("Weave", "labels", map[string]any{"team": "other", "cost": "x"}),
				After:  folder("Weave", "labels", map[string]any{"team": "other", "cost": "x"}),
			},
		},
		Drift: []tofuplan.Change{
			{
				Address: "google_folder.units", Actions: updateAction,
				Before: folder("Units", "etag", "etag-state", "update_time", "2026-01-01T00:00:00Z"),
				After:  folder("Units", "etag", "etag-live", "update_time", "2026-06-01T00:00:00Z"),
			},
			{
				Address: "google_folder.weave", Actions: updateAction,
				Before: folder("Weave", "labels", map[string]any{"team": "core"}),
				After:  folder("Weave", "labels", map[string]any{"team": "other", "cost": "x"}),
			},
		},
	}
	res := startApply(t, apply{approved: &approved, fresh: &fresh})
	wantApplied(t, res)
}

// Scenario: An empty map where the state had none is ignored
//
// Issue 35: the state has no labels for google_folder.units, the live object has an empty map,
// and the code doesn't set labels, so neither plan changes them.
func TestAnEmptyMapWhereTheStateHadNoneIsIgnored(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: "google_folder.units", Actions: updateAction,
		Before: folder("Units"),
		After:  folder("Business units"),
	}}}
	fresh := tofuplan.Plan{
		Changes: []tofuplan.Change{{
			Address: "google_folder.units", Actions: updateAction,
			Before: folder("Units", "labels", map[string]any{}),
			After:  folder("Business units", "labels", map[string]any{}),
		}},
		Drift: []tofuplan.Change{{
			Address: "google_folder.units", Actions: updateAction,
			Before: folder("Units"),
			After:  folder("Units", "labels", map[string]any{}),
		}},
	}
	res := startApply(t, apply{approved: &approved, fresh: &fresh})
	wantApplied(t, res)
}

// Scenario: Values known only after apply agree
func TestValuesKnownOnlyAfterApplyAgree(t *testing.T) {
	audit := tofuplan.Change{
		Address:      "google_folder.audit",
		Actions:      createAction,
		After:        map[string]any{"display_name": "Audit", "parent": "folders/1"},
		AfterUnknown: map[string]any{"id": true, "name": true},
	}
	p := tofuplan.Plan{Changes: []tofuplan.Change{unitsUpdate("Business units"), audit}}
	q := tofuplan.Plan{Changes: []tofuplan.Change{unitsUpdate("Business units"), audit}}
	res := startApply(t, apply{approved: &p, fresh: &q})
	wantApplied(t, res)
}

// --- Requirement: An update that only fills in computed values is no change ---

// noNewChanges answers the new plan with no change at all, as OpenTofu does after reading the
// live objects.
var noNewChanges = fakecli.Prefix(fakecli.Answer{Stdout: newPlanNone, Files: map[string]string{"fresh.tfplan": "new plan of 2-project-factory"}}, "tofu", "plan")

// Scenario: An update that only fills in values known after apply agrees with no change
//
// Production: stage 2's Cloud Run service, never read back after its create, sealed an update
// filling in only computed values (Plan run 49327904827); Apply run 49326594359 refused.
func TestAnUpdateThatOnlyFillsInValuesKnownAfterApplyAgreesWithNoChange(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: "google_folder.units", Actions: updateAction,
		Before:       folder("Business units"),
		After:        folder("Business units"),
		AfterUnknown: map[string]any{"create_time": true, "state": true},
	}}}
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: "google_folder.units", Actions: noOpAction,
		Before: folder("Business units", "create_time", "2026-12-14T00:00:00Z", "state", "ACTIVE"),
		After:  folder("Business units", "create_time", "2026-12-14T00:00:00Z", "state", "ACTIVE"),
	}}}
	res := startApply(t, apply{approved: &approved, fresh: &fresh, answers: []fakecli.Rule{noNewChanges}})
	wantApplied(t, res)
}

// Scenario: An update that fills in values and changes one the code sets still counts
func TestAnUpdateThatFillsInValuesAndChangesOneTheCodeSetsStillCounts(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: "google_folder.units", Actions: updateAction,
		Before:       folder("Units"),
		After:        folder("Business units"),
		AfterUnknown: map[string]any{"create_time": true},
	}}}
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: "google_folder.units", Actions: noOpAction,
		Before: folder("Business units", "create_time", "2026-12-14T00:00:00Z"),
		After:  folder("Business units", "create_time", "2026-12-14T00:00:00Z"),
	}}}
	res := startApply(t, apply{approved: &approved, fresh: &fresh, answers: []fakecli.Rule{noNewChanges}})
	refusedForDifference(t, res)
}

// --- Requirement: Plans that propose different changes stop Apply (modified by
// openspec/specs/stage-apply/spec.md: an untaint made before the new
// plan stays, untaint_apply_test.go; without objects to untaint these scenarios are unchanged) ---

// weaveLabels updates google_folder.weave by changing its labels from {} to to.
func weaveLabels(to map[string]any) tofuplan.Change {
	return tofuplan.Change{
		Address: "google_folder.weave", Actions: updateAction,
		Before: folder("Weave", "labels", map[string]any{}),
		After:  folder("Weave", "labels", to),
	}
}

// Scenario: The live objects need a change the approver did not see
func TestTheLiveObjectsNeedAChangeTheApproverDidNotSee(t *testing.T) {
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{
		unitsUpdate("Business units"),
		weaveLabels(map[string]any{"team": "core"}),
	}}
	res := startApply(t, apply{fresh: &fresh})
	refusedForDifference(t, res)
}

// Scenario: The live objects no longer need a change the approver saw
func TestTheLiveObjectsNoLongerNeedAChangeTheApproverSaw(t *testing.T) {
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: "google_folder.units", Actions: noOpAction,
		Before: folder("Business units"),
		After:  folder("Business units"),
	}}}
	res := startApply(t, apply{fresh: &fresh, answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: newPlanNone, Files: map[string]string{"fresh.tfplan": "new plan of 2-project-factory"}}, "tofu", "plan"),
	}})
	refusedForDifference(t, res)
}

// Scenario: An attribute the code sets was changed outside Tackler
func TestAnAttributeTheCodeSetsWasChangedOutsideTackler(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: "google_folder.units", Actions: updateAction,
		Before: folder("Units", "labels", map[string]any{"team": "core"}),
		After:  folder("Business units", "labels", map[string]any{"team": "core"}),
	}}}
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: "google_folder.units", Actions: updateAction,
		Before: folder("Units", "labels", map[string]any{"team": "other"}),
		After:  folder("Business units", "labels", map[string]any{"team": "core"}),
	}}}
	res := startApply(t, apply{approved: &approved, fresh: &fresh})
	refusedForDifference(t, res)
}

// Scenario: Another action on the same object
func TestAnotherActionOnTheSameObject(t *testing.T) {
	replace := unitsUpdate("Business units")
	replace.Actions = replaceAction
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{replace}}
	res := startApply(t, apply{fresh: &fresh})
	refusedForDifference(t, res)
}

// Scenario: Another planned value
func TestAnotherPlannedValue(t *testing.T) {
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{unitsUpdate("Other units")}}
	res := startApply(t, apply{fresh: &fresh})
	refusedForDifference(t, res)
}

// Scenario: Another output change
func TestAnotherOutputChange(t *testing.T) {
	fresh := validPlan()
	fresh.Outputs = map[string]tofuplan.Output{
		"folders": {Actions: updateAction, Before: "folders/1", After: "folders/2"},
	}
	res := startApply(t, apply{fresh: &fresh})
	refusedForDifference(t, res)
}

// cloudRunNoOp is the sign-in service as the approved plan holds it: no change.
func cloudRunNoOp() tofuplan.Change {
	svc := map[string]any{"name": "tackler", "template": []any{map[string]any{"timeout": "300s"}}}
	return tofuplan.Change{Address: "google_cloud_run_v2_service.tackler", Actions: noOpAction, Before: svc, After: svc}
}

// cloudRunTemplate is the sign-in service in the new plan: the live template differs from the
// state's, so the plan updates it back.
func cloudRunTemplate() tofuplan.Change {
	return tofuplan.Change{
		Address: "google_cloud_run_v2_service.tackler", Actions: updateAction,
		Before: map[string]any{"name": "tackler", "template": []any{map[string]any{"timeout": "60s"}}},
		After:  map[string]any{"name": "tackler", "template": []any{map[string]any{"timeout": "300s"}}},
	}
}

// Scenario: The state records the live objects
// (the production failure: the service's live template differed from its create-time state)
func TestTheStateRecordsTheLiveObjects(t *testing.T) {
	res := startStage2(t, stage2{approved: planOf(labelsBug(), cloudRunNoOp()), fresh: planOf(labelsBug(), cloudRunTemplate())})
	stage2Refused(t, res)
	noWriteToken(t, res)
	rs := refreshes(res.Result)
	if len(rs) != 1 {
		t.Fatalf("the live objects were recorded %d times, want once; calls:\n%s", len(rs), callList(res.Result))
	}
	r := rs[0]
	if res.Rel(r.Dir) != wlDir {
		t.Errorf("%s runs in %s, want %s", r.Line(), res.Rel(r.Dir), wlDir)
	}
	if savedPlanArg(r) != "" {
		t.Errorf("%s applies a saved plan", r.Line())
	}
	if got := r.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
		t.Errorf("%s got access token(s) %q, want only %s's", r.Line(), got, wlRWAccount)
	}
	for _, m := range ghModules {
		if got := r.Lookup(tokenInput[m]); len(got) != 1 || !isReadToken(t, res, got[0], m) {
			t.Errorf("%s got %s = %q, want one read token for %s", r.Line(), tokenInput[m], got, m)
		}
	}
	plan, refresh := -1, -1
	for i, c := range res.Calls {
		switch {
		case c.Is("tofu", "plan"):
			plan = i
		case c.Is("tofu", "apply") && isRefresh(c):
			refresh = i
		}
	}
	if plan < 0 || refresh < plan {
		t.Errorf("the live objects were not recorded after the new plan; calls:\n%s", callList(res.Result))
	}
	for _, l := range errorLines(res.Stderr) {
		mentions(t, l, "nothing live was changed", "the state of stage 2-github now records the live objects", "Setup · Plan")
	}
}

// Scenario: Recording the live objects fails
func TestRecordingTheLiveObjectsFails(t *testing.T) {
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{
		unitsUpdate("Business units"),
		weaveLabels(map[string]any{"team": "core"}),
	}}
	res := startApply(t, apply{fresh: &fresh, answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "apply", "-refresh-only"),
	}})
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Fatalf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	mentions(t, lines[0], "nothing was applied to stage 2-project-factory", "the state may not have been updated", "Error: example failure")
	nothingApplied(t, res)
}

// Scenario: Other stops record nothing
func TestOtherStopsRecordNothing(t *testing.T) {
	for name, a := range map[string]apply{
		"the state changed": {answers: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: stateChanged + "\n"}, "gcloud", "storage", "objects", "describe"),
		}},
		"the new plan fails": {answers: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "plan"),
		}},
		"the new plan adopts": {fresh: planOf(unitsUpdate("Business units"), auditImport())},
	} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, a)
			applyStopped(t, res)
			for _, c := range refreshes(res) {
				t.Errorf("the live objects were recorded in the state: %s", c.Line())
			}
		})
	}
}

// --- Requirement: A difference is shown by name, never by value ---

// Scenario: The run page lists the differences
func TestTheRunPageListsTheDifferences(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{
		unitsUpdate("Business units"),
		{
			Address: "google_folder.weave", Actions: noOpAction,
			Before: folder("Weave", "labels", map[string]any{}),
			After:  folder("Weave", "labels", map[string]any{}),
		},
	}}
	replace := unitsUpdate("Business units")
	replace.Actions = replaceAction
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{replace, weaveLabels(map[string]any{"team": "core"})}}
	res := startApply(t, apply{approved: &approved, fresh: &fresh})
	refusedForDifference(t, res)

	if !strings.HasPrefix(res.Summary, notApplied+"\n") && !strings.Contains(res.Summary, "\n"+notApplied+"\n") {
		t.Fatalf("GITHUB_STEP_SUMMARY has no section that starts with the line %q:\n%s", notApplied, res.Summary)
	}
	sec := sectionFrom(res.Summary, notApplied)

	units := rowFor(sec, "google_folder.units")
	if units == "" {
		t.Errorf("the section does not name google_folder.units:\n%s", sec)
	} else {
		u, r := strings.Index(units, "update"), strings.Index(units, "replace")
		if u < 0 || r < 0 || u > r {
			t.Errorf("google_folder.units is not shown with update in the approved plan and replace in the new plan: %q", units)
		}
	}
	weave := rowFor(sec, "google_folder.weave")
	if weave == "" {
		t.Errorf("the section does not name google_folder.weave:\n%s", sec)
	} else {
		if n := strings.Count(weave, "update"); n != 1 {
			t.Errorf("google_folder.weave is not shown with no action in the approved plan and update in the new plan (%d times update): %q", n, weave)
		}
		if !strings.Contains(weave, "labels") {
			t.Errorf("google_folder.weave is not shown with the attribute labels: %q", weave)
		}
	}
}

// Scenario: The log lists the differences
func TestTheLogListsTheDifferences(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{unitsUpdate("Business units")}}
	replace := unitsUpdate("Business units")
	replace.Actions = replaceAction
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{replace, weaveLabels(map[string]any{"team": "core"})}}
	res := startApply(t, apply{approved: &approved, fresh: &fresh})
	refusedForDifference(t, res)

	before, _, found := strings.Cut(res.Stderr, "::error::")
	if !found {
		t.Fatalf("stderr has no ::error:: line:\n%s", res.Stderr)
	}
	units := rowFor(before, "google_folder.units")
	if u, r := strings.Index(units, "update"), strings.Index(units, "replace"); units == "" || u < 0 || r < 0 || u > r {
		t.Errorf("stderr has no line before its ::error:: line that names google_folder.units with update before replace:\n%s", res.Stderr)
	}
	weave := rowFor(before, "google_folder.weave")
	if weave == "" || !strings.Contains(weave, "update") || !strings.Contains(weave, "labels") {
		t.Errorf("stderr has no line before its ::error:: line that names google_folder.weave with update and labels:\n%s", res.Stderr)
	}
}

// Scenario: No value is shown
func TestNoValueIsShown(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{unitsUpdate("value-approved")}}
	live := unitsUpdate("value-live")
	live.After = folder("value-live", "labels", map[string]any{"label-live": "label-live"})
	fresh := tofuplan.Plan{
		Changes: []tofuplan.Change{live},
		Outputs: map[string]tofuplan.Output{
			"folders": {Actions: updateAction, Before: "folders/1", After: "output-live"},
		},
	}
	res := startApply(t, apply{approved: &approved, fresh: &fresh, planText: "Plan text: plan-text-live\n"})
	refusedForDifference(t, res)

	sec := sectionFrom(res.Summary, notApplied)
	for _, name := range []string{"display_name", "labels", "folders"} {
		if !strings.Contains(sec, name) {
			t.Errorf("the section does not name %s:\n%s", name, sec)
		}
	}
	for _, value := range []string{"value-approved", "value-live", "label-live", "output-live", "plan-text-live"} {
		for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
			if strings.Contains(text, value) {
				t.Errorf("%s shows the value %s:\n%s", where, value, text)
			}
		}
	}
}

// Scenario: The message says what to do next
func TestTheMessageSaysWhatToDoNext(t *testing.T) {
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{unitsUpdate("Other units")}}
	res := startApply(t, apply{fresh: &fresh})
	msg := refusedForDifference(t, res)
	mentions(t, msg, "Setup · Plan", "Setup · Apply")
	// The state now records the live objects: the same plan ID can't be applied again.
	for where, text := range map[string]string{"the message": msg, "GITHUB_STEP_SUMMARY": res.Summary} {
		if strings.Contains(text, "same plan ID") {
			t.Errorf("%s says to apply the same plan ID again:\n%s", where, text)
		}
	}
	for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
		for _, s := range []string{"undo them", "keep them", "Changes made outside Tackler"} {
			if strings.Contains(text, s) {
				t.Errorf("%s contains %q:\n%s", where, s, text)
			}
		}
	}
}

// --- Requirement: Apply applies its own plan, never the sealed one ---

// Scenario: The new plan is what is applied
func TestTheNewPlanIsWhatIsApplied(t *testing.T) {
	res := startApply(t, apply{})
	wantApplied(t, res)
	as := applies(res)
	n := 0
	for _, c := range as {
		for _, a := range c.Args[1:] {
			switch {
			case a == "fresh.tfplan" || strings.HasSuffix(a, "/fresh.tfplan"):
				if res.Rel(c.Dir) == stageDir {
					n++
				}
			case a == "plan.tfplan" || strings.HasSuffix(a, "/plan.tfplan"):
				t.Errorf("the sealed plan is applied: %s", c.Line())
			}
		}
	}
	if n != 1 {
		t.Errorf("fresh.tfplan applied in %s %d times, want once; calls:\n%s", stageDir, n, callList(res))
	}
}

// Scenario: The state lock is held
func TestTheStateLockIsHeld(t *testing.T) {
	res := startApply(t, apply{env: map[string]string{"TF_CLI_ARGS_apply": "-lock=false"}})
	wantApplied(t, res)
	for _, c := range tofuCalls(t, res) {
		for _, a := range c.Args {
			if a == "-lock=false" {
				t.Errorf("%s does not hold the lock", c.Line())
			}
		}
		if tofuSees(c, "TF_CLI_ARGS") {
			t.Errorf("%s sees a TF_CLI_ARGS variable", c.Line())
		}
	}
}

// Scenario: The run page says the stage was applied
func TestTheRunPageSaysTheStageWasApplied(t *testing.T) {
	earlier := "## Earlier step\n\nSomething an earlier step wrote.\n"
	res := startApply(t, apply{summary: earlier})
	wantApplied(t, res)
	if !strings.HasPrefix(res.Summary, earlier) {
		t.Fatalf("the earlier text is not kept at the start of GITHUB_STEP_SUMMARY:\n%s", res.Summary)
	}
	rest := strings.TrimLeft(strings.TrimPrefix(res.Summary, earlier), "\n")
	if !strings.HasPrefix(rest, "## Stage 2-project-factory: applied\n") && rest != "## Stage 2-project-factory: applied" {
		t.Errorf("the earlier text is not followed by a section that starts with the line `## Stage 2-project-factory: applied`:\n%s", res.Summary)
	}
}

// --- Requirement: A failed apply says what was done ---

// Scenario: The apply fails
func TestTheApplyFails(t *testing.T) {
	res := startApply(t, apply{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "apply"),
	}})
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	found := false
	for _, l := range errorLines(res.Stderr) {
		found = found || strings.Contains(l, "tofu apply failed for stage 2-project-factory") && strings.Contains(l, "the state records what was done")
	}
	if !found {
		t.Errorf("stderr has no ::error:: line that says `tofu apply failed for stage 2-project-factory` and `the state records what was done`:\n%s", res.Stderr)
	}
	if !strings.Contains(res.Stderr, "Error: example failure") {
		t.Errorf("OpenTofu's own output is not passed through:\n%s", res.Stderr)
	}
}

// --- Requirement: The state and plans are encrypted with the stage's key (modified by
// openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-apply/spec.md: key-1 from the ring) ---

// Scenario: Apply's encryption uses the stage's key
func TestApplysEncryptionUsesTheStagesKey(t *testing.T) {
	callers := `method "unencrypted" "plain" {}
state {
  method = method.unencrypted.plain
}`
	want := strings.ReplaceAll(encryption, stateKey, factory.key)
	res := startApply(t, apply{env: map[string]string{"TF_ENCRYPTION": callers}})
	for _, c := range tofuCalls(t, res) {
		values := c.Lookup("TF_ENCRYPTION")
		if len(values) != 1 {
			t.Errorf("%s: TF_ENCRYPTION set %d times, want once", c.Line(), len(values))
		}
		for _, v := range values {
			if strings.TrimSuffix(v, "\n") != want {
				t.Errorf("%s: TF_ENCRYPTION =\n%s\nwant exactly\n%s", c.Line(), v, want)
			}
		}
	}
}

// --- Requirement: People read "stage", never "root", in Apply's text ---

// Scenario: No "root" in Apply's text
//
// The runs are those of this file whose fakes print neither "root" nor "drift" (the plans
// with resource_drift are left out).
func TestNoRootInApplysText(t *testing.T) {
	replace := unitsUpdate("Business units")
	replace.Actions = replaceAction
	differ := tofuplan.Plan{Changes: []tofuplan.Change{replace, weaveLabels(map[string]any{"team": "core"})}}
	runs := map[string]apply{
		"applied":          {},
		"wrong arguments":  {args: []string{"apply"}},
		"missing settings": {unset: []string{"KEYRING", "PLANNED_GENERATION"}},
		"key missing":      {answers: []fakecli.Rule{listing(ringWithout("state-2-project-factory"))}},
		"ring unlistable":  {answers: []fakecli.Rule{listRefused}},
		"malformed":        {env: map[string]string{"PLANNED_GENERATION": "latest"}},
		"unknown stage":    {args: []string{"apply", "3-nothing"}},
		"no approved plan": {remove: []string{savedPlan}},
		"can't act":        {answers: []fakecli.Rule{refuse(rwAccount, false)}},
		"state changed":    {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: stateChanged + "\n"}, "gcloud", "storage", "objects", "describe")}},
		"state gone":       {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: stateGone, Exit: 1}, "gcloud", "storage", "objects", "describe")}},
		"state unreadable": {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: stateDenied, Exit: 1}, "gcloud", "storage", "objects", "describe")}},
		"plan fails":       {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: example plan failure\n", Exit: 1}, "tofu", "plan")}},
		"plan unreadable":  {answers: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stdout: "new plan as text\n"}, "tofu", "show", "-json", "fresh.tfplan")}},
		"plans differ":     {fresh: &differ},
		"apply fails":      {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "apply")}},
	}
	for name, a := range runs {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, a)
			// The run must be one of this spec's: applied (0), wrong arguments (2) or stopped (1).
			want := 1
			switch name {
			case "applied":
				want = 0
			case "wrong arguments":
				want = 2
			}
			if res.Code != want {
				t.Errorf("exit code = %d, want %d (not a run of stage apply as this spec has it)\nstderr:\n%s", res.Code, want, res.Stderr)
			}
			for what, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
				lower := strings.ToLower(text)
				for _, s := range []string{"root", "drift"} {
					if strings.Contains(lower, s) {
						t.Errorf("%s contains %q:\n%s", what, s, text)
					}
				}
				for _, s := range []string{"undo them", "keep them", "Changes made outside Tackler"} {
					if strings.Contains(text, s) {
						t.Errorf("%s contains %q:\n%s", what, s, text)
					}
				}
			}
		})
	}
}

// --- Requirement: Apply finds the stage's key on the key ring by its label
// (openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-apply/spec.md) ---

// rwObtainedAt is the index of the first call that acts as account, or -1.
func rwObtainedAt(res inproc.Result, account string) int {
	for i, c := range res.Calls {
		if names(c, account) {
			return i
		}
	}
	return -1
}

// Scenario: Apply finds the key by its label
func TestApplyFindsTheKeyByItsLabel(t *testing.T) {
	ring := []ringKey{{"key-0", "state-0-org-setup"}, {"t49-k3y1rs", "state-2-project-factory"}, {"key-2", "state-2-github"}}
	res := startApply(t, apply{answers: []fakecli.Rule{listing(ring)}})
	wantApplied(t, res)
	want := encryptionWith("t49-k3y1rs")
	for _, c := range tofuCalls(t, res) {
		values := c.Lookup("TF_ENCRYPTION")
		if len(values) != 1 || strings.TrimSuffix(values[0], "\n") != want {
			t.Errorf("%s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), values, keyPath("t49-k3y1rs"))
		}
	}
	listed := onlyListedAsJob(t, res)
	obtained := rwObtainedAt(res, rwAccount)
	if obtained < 0 {
		t.Errorf("the read-write access of %s is never obtained; calls:\n%s", rwAccount, callList(res))
	}
	if listed >= 0 && obtained >= 0 && listed > obtained {
		t.Errorf("the key ring is listed after the read-write access of %s is obtained; calls:\n%s", rwAccount, callList(res))
	}
}

// Scenario: Apply's key is missing or the ring can't be listed
func TestApplysKeyIsMissingOrTheRingCantBeListed(t *testing.T) {
	for name, c := range map[string]struct {
		rule fakecli.Rule
		want string
	}{
		"key missing":    {listing(ringWithout("state-2-project-factory")), "tackler-role=state-2-project-factory"},
		"listing fails":  {listRefused, cantList},
		"listing is odd": {listNotJSON, cantList},
	} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, apply{answers: []fakecli.Rule{c.rule}})
			// applyStopped also checks that GITHUB_STEP_SUMMARY is unchanged (empty).
			msg := applyStopped(t, res)
			mentions(t, msg, c.want)
			if i := rwObtainedAt(res, rwAccount); i >= 0 {
				t.Errorf("the read-write access is obtained: %s", res.Calls[i].Line())
			}
			for _, c := range calls(res, "gcloud", "storage") {
				t.Errorf("the state is read: %s", c.Line())
			}
			noTofu(t, res)
		})
	}
}

// Scenario: Stage 0's Apply gets the names of its keys
func TestStage0sApplyGetsTheNamesOfItsKeys(t *testing.T) {
	res := startStage0Apply(t, nil, nil)
	for _, c := range applies(res) {
		if res.Rel(c.Dir) != stage0Dir {
			t.Errorf("%s runs in %s, want %s", c.Line(), res.Rel(c.Dir), stage0Dir)
		}
	}
	for _, c := range calls(res, "tofu", "plan") {
		keyInput(t, c, "state_keys", wantStateKeys)
		keyInput(t, c, "app_keys", wantAppKeys)
	}
}

// stage0Dir and stage0Gen are the directory and state generation of startStage0Apply.
const (
	stage0Dir = "tofu/0-org-setup"
	stage0Gen = "1700000000000001"
)

// startStage0Apply runs Apply of stage 0 with env (PLANNED_GENERATION added) and files (the
// sealed stage added), where the new plan agrees with the approved one, and checks that it
// applies once.
func startStage0Apply(t *testing.T, env, files map[string]string) inproc.Result {
	t.Helper()
	res := startStage0ApplyWith(t, env, files, nil)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	var inStage0 int
	for _, c := range applies(res) {
		if res.Rel(c.Dir) == stage0Dir {
			inStage0++
		}
	}
	if inStage0 != 1 {
		t.Errorf("OpenTofu applied %d times in %s, want once; calls:\n%s", inStage0, stage0Dir, callList(res))
	}
	if len(calls(res, "tofu", "plan")) == 0 {
		t.Errorf("OpenTofu is not asked to plan; calls:\n%s", callList(res))
	}
	return res
}

// startStage0ApplyWith is startStage0Apply with rules tried before its own, and no check of
// the outcome.
func startStage0ApplyWith(t *testing.T, env, files map[string]string, rules []fakecli.Rule) inproc.Result {
	t.Helper()
	const account = "tackler-org-setup-rw@example-seed.iam.gserviceaccount.com"
	if env == nil {
		env = map[string]string{}
	}
	env["PLANNED_GENERATION"] = stage0Gen
	all := sealedFiles("0-org-setup")
	for name, content := range files {
		all[name] = content
	}
	plan := validPlan()
	res := startApply(t, apply{
		args:  []string{"apply", "0-org-setup"},
		env:   env,
		files: all,
		// Stage 0's own init first: rules answer for a later stage's.
		answers: append(append([]fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init").In(stage0Dir)}, rules...),
			fakecli.Prefix(fakecli.Answer{Stdout: rwToken + "\n"}, "gcloud", impersonate(account)...),
			fakecli.Prefix(fakecli.Answer{Stdout: stage0Gen + "\n"}, "gcloud", "storage", "objects", "describe"),
			fakecli.Exact(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json", "plan.tfplan").In(stage0Dir),
			fakecli.Exact(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json", "fresh.tfplan").In(stage0Dir),
			fakecli.Prefix(fakecli.Answer{Stdout: newPlanText, Exit: 2, Files: map[string]string{"fresh.tfplan": "new plan of 0-org-setup"}}, "tofu", "plan").In(stage0Dir),
			fakecli.Prefix(fakecli.Answer{Stdout: applyStdout}, "tofu", "apply").In(stage0Dir),
		),
	})
	return res
}

// --- Requirement: Stage 2's settings are checked before anything is called (modified by
// openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-apply/spec.md; the stage 2 scenarios
// are in credentials_test.go) ---

// Scenario: Other stages need no GitHub settings
func TestOtherStagesNeedNoGitHubSettings(t *testing.T) {
	res := startApply(t, apply{unset: []string{"GITHUB_API_URL", "GITHUB_REPOSITORY_OWNER", "SIGNIN_IMAGE_LAYOUT"}})
	if res.Exists("config/github/apps") {
		t.Fatalf("the valid apply has config/github/apps/")
	}
	wantApplied(t, res)
}

// --- Requirement: Stage 0's Apply starts a later stage's missing state
// (openspec/changes/apply-starts-missing-states/specs/stage-apply/spec.md) ---

const (
	workloadsRW      = "tackler-github-rw@example-seed.iam.gserviceaccount.com"
	workloadsRWToken = "ya29.token-github-rw"
	workloadsState   = "gs://example-state/2-github/default.tfstate"
)

// laterStages are the later stages' directories, beside stage 0's.
var laterStages = map[string]string{"tofu/2-project-factory/main.tf": applyMainTF, "tofu/2-github/main.tf": applyMainTF}

// noWorkloadsState answers that stage 2-github has no state, and gives its read-write
// account's token.
func noWorkloadsState() []fakecli.Rule {
	return []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: (gcloud.storage.objects.describe) The following URLs matched no objects or files:\n-" + workloadsState + "\n", Exit: 1},
			"gcloud", "storage", "objects", "describe", workloadsState),
		fakecli.Prefix(fakecli.Answer{Stdout: workloadsRWToken + "\n"}, "gcloud", impersonate(workloadsRW)...),
	}
}

// gcloudNotFound is how gcloud answers a describe of an object that doesn't exist, as Apply
// 50035017280 got it for 2-project-factory's state (the object name URL-encoded).
func gcloudNotFound(object string) string {
	bucket, name, _ := strings.Cut(strings.TrimPrefix(object, "gs://"), "/")
	return "WARNING: This command is using service account impersonation. All API calls will be executed as [tackler-org-setup-rw@example-seed.iam.gserviceaccount.com].\n" +
		"ERROR: (gcloud.storage.objects.describe) gs://" + bucket + "/" + strings.ReplaceAll(name, "/", "%2F") + " not found: 404.\n"
}

// startCalls are the tofu calls that start the state at prefix: they name it in a
// -backend-config, or run in the same directory as one that does.
func startCalls(res inproc.Result, prefix string) []fakecli.Call {
	dirs := map[string]bool{}
	for _, c := range calls(res, "tofu") {
		for _, a := range c.Args {
			if a == "-backend-config=prefix="+prefix {
				dirs[c.Dir] = true
			}
		}
	}
	var out []fakecli.Call
	for _, c := range calls(res, "tofu") {
		if dirs[c.Dir] {
			out = append(out, c)
		}
	}
	return out
}

// Scenario: A later stage's missing state is started
func TestALaterStagesMissingStateIsStarted(t *testing.T) {
	res := startStage0ApplyWith(t, nil, laterStages, append(noWorkloadsState(),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{Stdout: "Apply complete! Resources: 0 added, 0 changed, 0 destroyed.\n"}, "tofu", "apply", "-input=false", "-no-color", "-auto-approve"),
	))
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	started := startCalls(res, "2-github")
	var inits, applied int
	for _, c := range started {
		switch c.Args[0] {
		case "init":
			inits++
			if !slices.Contains(c.Args, "-backend-config=bucket=example-state") {
				t.Errorf("%s doesn't name the bucket example-state", c.Line())
			}
		case "apply":
			applied++
		}
		if v, _ := c.Getenv("GOOGLE_OAUTH_ACCESS_TOKEN"); v != workloadsRWToken {
			t.Errorf("%s acts with %q, want %s's token", c.Line(), v, workloadsRW)
		}
		values := c.Lookup("TF_ENCRYPTION")
		if len(values) != 1 || strings.TrimSuffix(values[0], "\n") != encryptionWith("key-2") {
			t.Errorf("%s: TF_ENCRYPTION = %q, want the configuration with %s", c.Line(), values, keyPath("key-2"))
		}
		if res.Rel(c.Dir) == stage0Dir {
			t.Errorf("%s runs in %s, want a directory of its own", c.Line(), stage0Dir)
		}
	}
	if inits != 1 || applied != 1 {
		t.Errorf("the state of 2-github was started with %d inits and %d applies, want one each; calls:\n%s", inits, applied, callList(res))
	}
	for _, c := range started {
		if c.Args[0] == "init" || c.Args[0] == "apply" {
			if entries, err := os.ReadDir(c.Dir); err == nil {
				t.Errorf("%s's directory is left behind (%d entries)", c.Line(), len(entries))
			}
		}
	}
	if !strings.Contains(res.Summary, "empty state of stage 2-github") {
		t.Errorf("the run page doesn't say the empty state of stage 2-github was started:\n%s", res.Summary)
	}
}

// Scenario: Stage 0's Apply starts a later stage's missing state, with gcloud's own answer
// for a missing object (production failure: Apply 50035017280 stopped on "not found: 404").
func TestALaterStagesStateGcloudSaysIsNotFoundIsStarted(t *testing.T) {
	missing := []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: gcloudNotFound(workloadsState), Exit: 1}, "gcloud", "storage", "objects", "describe", workloadsState),
		fakecli.Prefix(fakecli.Answer{Stdout: workloadsRWToken + "\n"}, "gcloud", impersonate(workloadsRW)...),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{Stdout: "Apply complete! Resources: 0 added, 0 changed, 0 destroyed.\n"}, "tofu", "apply", "-input=false", "-no-color", "-auto-approve"),
	}
	res := startStage0ApplyWith(t, nil, laterStages, missing)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	if len(startCalls(res, "2-github")) == 0 {
		t.Errorf("the state of 2-github was not started; calls:\n%s", callList(res))
	}
}

// Scenario: An existing state is left alone
// (Each later stage's state is looked for as its own read-write account, at its own place:
// "A later stage's state is looked for and started at its own place".)
func TestAnExistingStateIsLeftAlone(t *testing.T) {
	res := startStage0ApplyWith(t, nil, laterStages, laterRWTokens())
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, prefix := range []string{"2-project-factory", "2-github"} {
		if started := startCalls(res, prefix); len(started) > 0 {
			t.Errorf("a state is started: %s", started[0].Line())
		}
	}
	for _, c := range calls(res, "tofu") {
		if res.Rel(c.Dir) != stage0Dir {
			t.Errorf("%s runs in %s, want only %s", c.Line(), res.Rel(c.Dir), stage0Dir)
		}
	}
}

// laterRWTokens give the later stages' read-write accounts their tokens.
func laterRWTokens() []fakecli.Rule {
	return []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: "ya29.token-pf-rw\n"}, "gcloud", impersonate("tackler-project-factory-rw@example-seed.iam.gserviceaccount.com")...),
		fakecli.Prefix(fakecli.Answer{Stdout: workloadsRWToken + "\n"}, "gcloud", impersonate(workloadsRW)...),
	}
}

// actsAs reports whether the run obtained account's access.
func actsAs(res inproc.Result, account string) bool {
	for _, c := range res.Calls {
		if c.Is("gcloud", impersonate(account)...) {
			return true
		}
	}
	return false
}

// Scenario: Only stage 0's Apply starts a state
func TestOnlyStage0sApplyStartsAState(t *testing.T) {
	res := startApply(t, apply{files: laterStages, answers: noWorkloadsState()})
	wantApplied(t, res)
	if actsAs(res, workloadsRW) {
		t.Errorf("%s's access is obtained", workloadsRW)
	}
	if started := startCalls(res, "2-github"); len(started) > 0 {
		t.Errorf("a state is started: %s", started[0].Line())
	}
}

// Scenario: A start that keeps failing stops the run
func TestAStartThatKeepsFailingStopsTheRun(t *testing.T) {
	const denied = "Error: Failed to get existing workspaces: googleapi: Error 403: denied"
	res := startStage0ApplyWith(t, nil, laterStages, append(noWorkloadsState(),
		fakecli.Prefix(fakecli.Answer{Stderr: denied + "\n", Exit: 1}, "tofu", "init"),
	))
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Fatalf("want one ::error:: line, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	mentions(t, lines[0], "stage 0-org-setup was applied", "2-github", "Error 403: denied")
	var inits int
	for _, c := range startCalls(res, "2-github") {
		if c.Args[0] == "init" {
			inits++
		}
	}
	if inits < 2 {
		t.Errorf("the start was attempted %d times, want it tried again", inits)
	}
}

// Scenario: A failed start is tried again
func TestAFailedStartIsTriedAgain(t *testing.T) {
	const notYet = "ERROR: (gcloud.auth.print-access-token) PERMISSION_DENIED: Permission 'iam.serviceAccounts.getAccessToken' denied on resource (or it may not exist)."
	res := startStage0ApplyWith(t, nil, laterStages, append([]fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: notYet + "\n", Exit: 1}, "gcloud", impersonate(workloadsRW)...).Only(1),
	}, append(noWorkloadsState(),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "apply", "-input=false", "-no-color", "-auto-approve"),
	)...))
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	var tokens, applied int
	for _, c := range res.Calls {
		if c.Is("gcloud", impersonate(workloadsRW)...) {
			tokens++
		}
	}
	for _, c := range startCalls(res, "2-github") {
		if c.Args[0] == "apply" {
			applied++
		}
	}
	if tokens != 2 || applied != 1 {
		t.Errorf("%s's access was asked for %d times and the state applied %d times, want 2 and 1; calls:\n%s", workloadsRW, tokens, applied, callList(res))
	}
	if !strings.Contains(res.Summary, "empty state of stage 2-github") {
		t.Errorf("the run page doesn't say the empty state of stage 2-github was started:\n%s", res.Summary)
	}
}
