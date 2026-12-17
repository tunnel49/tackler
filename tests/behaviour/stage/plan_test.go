// Behaviour tests for `stage plan <stage>`, one per scenario of the stage-plan spec
// (openspec/specs/stage-plan/spec.md, as changed by
// openspec/changes/plan-stops-at-first-changed-stage/specs/stage-plan/spec.md and
// openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-plan/spec.md and
// openspec/specs/stage-plan/spec.md). They call stage.Main
// in-process (runStage), with the in-process fake gcloud and tofu (fakecli.InProcess).
//
// Tests of the requirements that change kept their scenarios run with readOnly set: the job is
// signed in as the plan environment and the fakes give each stage's read-only access as
// access_test.go describes. The other tests run with the fakes of the first change, which
// answer every gcloud call whatever account it names.
package behaviour_test

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"testing"

	cmdrun "github.com/tunnel49/tackler/internal/run"
	tackler "github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// "A valid run", as the spec's conventions define it; from change plan-finds-keys-by-label on,
// KEYRING replaces STATE_KEY and the stage's key is key-1, found on the ring by its label
// (keyring_test.go).
const (
	stage      = "1-resman"
	stageDir   = "tofu/1-resman"
	savedPlan  = "tofu/1-resman/plan.tfplan"
	seed       = "example-seed"
	bucket     = "example-state"
	stateKey   = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-1"
	account    = "tackler-resman-ro@example-seed.iam.gserviceaccount.com"
	generation = "1700000000000001"
	token      = "ya29.example-token"

	initStdout   = "OpenTofu has been successfully initialized!\n"
	planStdout   = "Plan: 1 to add, 0 to change, 0 to destroy.\n"
	noChangesOut = "No changes. Your infrastructure matches the configuration.\n"
	stateMissing = "ERROR: (gcloud.storage.objects.describe) The following URLs matched no objects or files:\n-gs://example-state/1-resman/default.tfstate\n"
)

// encryption is TF_ENCRYPTION exactly as design.md (Decision "Encryption") gives it.
const encryption = `key_provider "gcp_kms" "stage" {
  kms_encryption_key = "` + stateKey + `"
  key_length         = 32
}
method "aes_gcm" "stage" {
  keys = key_provider.gcp_kms.stage
}
state {
  method   = method.aes_gcm.stage
  enforced = true
}
plan {
  method   = method.aes_gcm.stage
  enforced = true
}`

// change is one resource_changes entry of `tofu show -json`; an empty module address is
// left out, as OpenTofu does for resources outside any module.
type change struct {
	module  string
	actions []string
}

// showJSON is a `tofu show -json` document with the given resource changes and, if outputs,
// one output change.
func showJSON(changes []change, outputs bool) string {
	type ch struct {
		Actions []string `json:"actions"`
	}
	type rc struct {
		Address       string `json:"address"`
		ModuleAddress string `json:"module_address,omitempty"`
		Change        ch     `json:"change"`
	}
	doc := struct {
		FormatVersion   string        `json:"format_version"`
		ResourceChanges []rc          `json:"resource_changes"`
		OutputChanges   map[string]ch `json:"output_changes,omitempty"`
	}{FormatVersion: "1.2", ResourceChanges: []rc{}}
	for i, c := range changes {
		addr := fmt.Sprintf("example_thing.t%d", i)
		if c.module != "" {
			addr = c.module + "." + addr
		}
		doc.ResourceChanges = append(doc.ResourceChanges, rc{Address: addr, ModuleAddress: c.module, Change: ch{c.actions}})
	}
	if outputs {
		doc.OutputChanges = map[string]ch{"example": {Actions: []string{"create"}}}
	}
	data, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// moduleChanges is the show output of "Outputs of a plan with changes".
var moduleChanges = []change{
	{`module.repos.module.ruleset["a"]`, []string{"create"}},
	{"module.labels", []string{"update"}},
	{"module.repos", []string{"delete", "create"}},
	{"module.planning", []string{"no-op"}},
}

// Answers that replace a default when given in run.answers (earlier rules win).
var (
	planNoChanges = fakecli.Prefix(fakecli.Answer{Stdout: noChangesOut, Files: map[string]string{"plan.tfplan": "saved"}}, "tofu", "plan")
	showOutside   = fakecli.Prefix(fakecli.Answer{Stdout: showJSON([]change{{"", []string{"update"}}}, false)}, "tofu", "show")
	showOutputs   = fakecli.Prefix(fakecli.Answer{Stdout: showJSON([]change{{"module.planning", []string{"no-op"}}}, true)}, "tofu", "show")
)

// defaults answer as in a valid run, matching each call by its first arguments only, so a
// test about one thing does not fail on another.
func defaults(acct string) []fakecli.Rule {
	return []fakecli.Rule{
		listing(validRing()),
		versionsEnabled,
		fakecli.Prefix(fakecli.Answer{Stdout: acct + "\n"}, "gcloud", "auth", "list"),
		fakecli.Prefix(fakecli.Answer{Stdout: generation + "\n"}, "gcloud", "storage", "objects", "describe"),
		fakecli.Prefix(fakecli.Answer{Stdout: token + "\n"}, "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{Stdout: planStdout, Exit: 2, Files: map[string]string{"plan.tfplan": "saved"}}, "tofu", "plan"),
		fakecli.Prefix(fakecli.Answer{Stdout: showJSON(moduleChanges, false)}, "tofu", "show"),
	}
}

// readOnlyDefaults answer as in a valid run of the changed spec: every stage's state has the
// generation, OpenTofu plans with changes, and the job's sign-in gives each read-only account's
// access only when the command acts as it (access_test.go).
func readOnlyDefaults() []fakecli.Rule {
	rules := []fakecli.Rule{listing(validRing()), versionsEnabled}
	for _, s := range roStages {
		rules = append(rules, fakecli.Prefix(fakecli.Answer{Stdout: generation + "\n"}, "gcloud", "storage", "objects", "describe", s.object()))
	}
	// Stage 0 has handed on: the object exists (change stage-0-hands-on-units).
	rules = append(rules, fakecli.Prefix(fakecli.Answer{Stdout: generation + "\n"}, "gcloud", "storage", "objects", "describe", handedOn))
	// Stage 1 has handed on: the object exists (change stage-2-unit-projects).
	rules = append(rules, fakecli.Prefix(fakecli.Answer{Stdout: generation + "\n"}, "gcloud", "storage", "objects", "describe", resmanHandedOn))
	rules = append(rules,
		fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{Stdout: planStdout, Exit: 2, Files: map[string]string{"plan.tfplan": "saved"}}, "tofu", "plan"),
		fakecli.Prefix(fakecli.Answer{Stdout: showJSON(moduleChanges, false)}, "tofu", "show"),
	)
	return append(rules, accessRules()...)
}

func validEnv() map[string]string {
	return map[string]string{
		"SEED_PROJECT": seed,
		"STATE_BUCKET": bucket,
		"KEYRING":      keyring,
	}
}

// run describes one run: a valid run of `stage plan 1-resman` unless changed.
type run struct {
	args    []string          // default: plan 1-resman
	dirs    []string          // default: tofu/1-resman
	account string            // default: the -ro account of 1-resman
	env     map[string]string // added to (or replacing) the valid settings
	unset   []string
	files   map[string]string // added to (or replacing) the valid files (appFiles)
	remove  []string          // files of the valid run left out
	output  string
	summary string
	answers []fakecli.Rule // tried before the defaults
	// readOnly uses readOnlyDefaults: the job is not signed in as the stage's account.
	readOnly bool
}

func start(t *testing.T, r run) inproc.Result {
	t.Helper()
	if r.args == nil {
		r.args = []string{"plan", stage}
	}
	if r.dirs == nil {
		r.dirs = []string{stageDir}
	}
	if r.account == "" {
		r.account = account
	}
	env := validEnv()
	for k, v := range r.env {
		env[k] = v
	}
	files := appFiles(t)
	for k, v := range r.files {
		files[k] = v
	}
	for _, f := range r.remove {
		delete(files, f)
	}
	fake := fakecli.InProcess(t)
	fake.Answer(t, r.answers...)
	if r.readOnly {
		fake.Answer(t, readOnlyDefaults()...)
	} else {
		fake.Answer(t, defaults(r.account)...)
	}
	return runStage(t, fake, r.args, inproc.Invocation{
		Env:     env,
		Unset:   r.unset,
		Dirs:    r.dirs,
		Files:   files,
		Output:  r.output,
		Summary: r.summary,
	})
}

// runStage calls stage.Main in-process with args, fake's runner and inv, and no registry.
func runStage(t *testing.T, fake *fakecli.Fake, args []string, inv inproc.Invocation) inproc.Result {
	t.Helper()
	return runStageWith(t, fake, "", nil, args, inv)
}

// runStageWith calls stage.Main in-process as runStage does, with registry (a stand-in
// registry's URL) as the address of every image registry request, and observe (when not nil)
// told of each program call before the fake answers it.
func runStageWith(t *testing.T, fake *fakecli.Fake, registry string, observe func(cmdrun.Command), args []string, inv inproc.Invocation) inproc.Result {
	t.Helper()
	inv.Fake = fake
	var r cmdrun.Runner = fake.Runner()
	if observe != nil {
		r = observed{r, observe}
	}
	return inproc.Invoke(t, inv, func(dir string, env []string, stdout, stderr io.Writer) int {
		return tackler.Main(r, registry, dir, args, env, stdout, stderr)
	})
}

// observed is a runner that tells observe of each call before r runs it.
type observed struct {
	r       cmdrun.Runner
	observe func(cmdrun.Command)
}

func (o observed) Run(c cmdrun.Command) (cmdrun.Result, error) {
	o.observe(c)
	return o.r.Run(c)
}

// startRO starts r with readOnly set.
func startRO(t *testing.T, r run) inproc.Result {
	t.Helper()
	r.readOnly = true
	return start(t, r)
}

// errorLines are the stderr lines that start with ::error::.
func errorLines(stderr string) []string {
	var out []string
	for _, l := range strings.Split(stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			out = append(out, l)
		}
	}
	return out
}

// stopped checks "Stops" as the spec's conventions define it and returns the ::error:: line.
// planFile is the stage's saved plan when the stage is known, or "" when it isn't.
func stopped(t *testing.T, res inproc.Result, planFile string) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (stopped)\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	if res.Output != "" {
		t.Errorf("GITHUB_OUTPUT written on a stop: %q", res.Output)
	}
	if res.Summary != "" {
		t.Errorf("GITHUB_STEP_SUMMARY written on a stop: %q", res.Summary)
	}
	if planFile != "" && res.Exists(planFile) {
		t.Errorf("%s left behind on a stop", planFile)
	}
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}

func mentions(t *testing.T, msg string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(msg, p) {
			t.Errorf("message %q does not contain %q", msg, p)
		}
	}
}

func calls(res inproc.Result, program string, args ...string) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range res.Calls {
		if c.Is(program, args...) {
			out = append(out, c)
		}
	}
	return out
}

func noExternalCalls(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, c := range res.Calls {
		t.Errorf("unexpected external call: %s", c.Line())
	}
}

func noTofu(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, c := range calls(res, "tofu") {
		t.Errorf("unexpected tofu call: %s", c.Line())
	}
}

// tofuCalls are all tofu calls, failing the test if there are none (so checks on every call
// can't pass by making none).
func tofuCalls(t *testing.T, res inproc.Result) []fakecli.Call {
	t.Helper()
	cs := calls(res, "tofu")
	if len(cs) == 0 {
		t.Fatalf("no tofu call made; calls:\n%s\nstderr:\n%s", callList(res), res.Stderr)
	}
	return cs
}

func callList(res inproc.Result) string {
	var b strings.Builder
	for _, c := range res.Calls {
		fmt.Fprintf(&b, "  [%s] %s\n", res.Rel(c.Dir), c.Line())
	}
	return b.String()
}

// outputLines are the lines of a results file, without the trailing newline.
func outputLines(s string) []string {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func hasLine(s, line string) bool {
	for _, l := range strings.Split(s, "\n") {
		if l == line {
			return true
		}
	}
	return false
}

// sameLines checks that text holds exactly the given lines (in any order).
func sameLines(t *testing.T, name, text string, want ...string) {
	t.Helper()
	got := outputLines(text)
	g := append([]string(nil), got...)
	w := append([]string(nil), want...)
	sort.Strings(g)
	sort.Strings(w)
	if !reflect.DeepEqual(g, w) {
		t.Errorf("%s holds lines %q, want exactly %q", name, got, want)
	}
}

// section is the part of the summary from the line "## Stage <stage>" on, or "" if absent.
func section(summary, stage string) string {
	heading := "## Stage " + stage
	if strings.HasPrefix(summary, heading+"\n") {
		return summary
	}
	if i := strings.Index(summary, "\n"+heading+"\n"); i >= 0 {
		return summary[i+1:]
	}
	return ""
}

// --- Requirement: Plan one stage with `stage plan <stage>` (modified) ---

// Scenario: A stage with changes is planned
func TestAStageWithChangesIsPlanned(t *testing.T) {
	res := startRO(t, run{})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	if !res.Exists(savedPlan) {
		t.Errorf("%s does not exist afterwards", savedPlan)
	}
}

// Scenario: A stage without changes is planned
func TestAStageWithoutChangesIsPlanned(t *testing.T) {
	res := startRO(t, run{answers: []fakecli.Rule{planNoChanges}})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	if res.Exists(savedPlan) {
		t.Errorf("%s exists afterwards", savedPlan)
	}
}

// Scenario: Wrong arguments
//
// As modified by openspec/changes/apply-verifies-the-plan: `apply` is no longer a wrong first
// argument (its own wrong arguments are in apply_test.go).
func TestWrongArguments(t *testing.T) {
	for name, args := range map[string][]string{
		"no arguments":                      {},
		"only plan":                         {"plan"},
		"first not plan, plan-run or apply": {"applies", stage},
		"first a command not known":         {"destroy", stage},
		"first a near miss":                 {"plans", stage},
		"plan and two further":              {"plan", stage, "extra"},
		"plan and three further":            {"plan", stage, "2-workloads", "extra"},
		"flag as stage":                     {"plan", "-refresh=true"},
		"flag after the stage":              {"plan", stage, "-refresh-only"},
		"flag before plan":                  {"-h", "plan"},
		"double-dash flag only":             {"--help"},
		"double-dash flag after stage":      {"plan", stage, "--all"},
	} {
		t.Run(name, func(t *testing.T) {
			res := startRO(t, run{args: args})
			if res.Code != 2 {
				t.Errorf("exit code = %d, want 2", res.Code)
			}
			found := false
			for _, l := range strings.Split(res.Stderr, "\n") {
				if strings.TrimSpace(l) == "usage: stage plan <stage>" {
					found = true
				}
			}
			if !found {
				t.Errorf("stderr has no line `usage: stage plan <stage>`:\n%s", res.Stderr)
			}
			noExternalCalls(t, res)
			if res.Output != "" || res.Summary != "" {
				t.Errorf("results written: GITHUB_OUTPUT %q, GITHUB_STEP_SUMMARY %q", res.Output, res.Summary)
			}
		})
	}
}

// --- Requirement: The settings, the key ring among them, and the stage are checked before
// anything is called (openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-plan/spec.md,
// replacing "Settings and the stage are checked before anything is called") ---

// Scenario: A setting is missing
func TestASettingIsMissing(t *testing.T) {
	for _, setting := range []string{"SEED_PROJECT", "STATE_BUCKET", "KEYRING", "GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"} {
		for _, how := range []string{"unset", "empty"} {
			t.Run(setting+" "+how, func(t *testing.T) {
				r := run{}
				if how == "unset" {
					r.unset = []string{setting}
				} else {
					r.env = map[string]string{setting: ""}
				}
				res := start(t, r)
				msg := stopped(t, res, savedPlan)
				mentions(t, msg, setting)
				noExternalCalls(t, res)
			})
		}
	}
}

// Scenario: Several settings are missing
func TestSeveralSettingsAreMissing(t *testing.T) {
	res := start(t, run{unset: []string{"STATE_BUCKET", "KEYRING"}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "STATE_BUCKET", "KEYRING")
	noExternalCalls(t, res)
}

// Scenario: The key ring is malformed
func TestTheKeyRingIsMalformed(t *testing.T) {
	res := start(t, run{env: map[string]string{"KEYRING": "example-ring"}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "KEYRING", "projects/<project>/locations/<location>/keyRings/<ring>")
	noExternalCalls(t, res)
}

// Scenario: The seed project or bucket is malformed
func TestTheSeedProjectOrBucketIsMalformed(t *testing.T) {
	for setting, value := range map[string]string{
		"SEED_PROJECT": "Example Seed",
		"STATE_BUCKET": "gs://example-state",
	} {
		t.Run(setting, func(t *testing.T) {
			res := start(t, run{env: map[string]string{setting: value}})
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, setting)
			noExternalCalls(t, res)
		})
	}
}

// Scenario: Unknown stage
func TestUnknownStage(t *testing.T) {
	for _, name := range []string{"3-nothing", "resman"} {
		t.Run(name, func(t *testing.T) {
			res := start(t, run{args: []string{"plan", name}})
			msg := stopped(t, res, "")
			mentions(t, msg, "unknown stage "+name)
			noExternalCalls(t, res)
		})
	}
}

// --- Requirement: The plan uses only the stage's read-only access (added) ---

// Scenario: A stage is planned with its read-only access
func TestAStageIsPlannedWithItsReadOnlyAccess(t *testing.T) {
	res := startRO(t, run{})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	plannedWithOnly(t, res, stageNamed(stage))
}

// Scenario: The read-only access follows the stage
func TestTheReadOnlyAccessFollowsTheStage(t *testing.T) {
	res := startRO(t, run{args: []string{"plan", "2-workloads"}, dirs: []string{"tofu/2-workloads"}})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	workloads := stageNamed("2-workloads")
	plannedWithOnly(t, res, workloads)
	for _, s := range roStages {
		if s.name == workloads.name {
			continue
		}
		if i := obtainedAt(res, s); i >= 0 {
			t.Errorf("%s's access is obtained: %s", s.account, res.Calls[i].Line())
		}
	}
}

// Scenario: The job need not be signed in as the read-only account
func TestTheJobNeedNotBeSignedInAsTheReadOnlyAccount(t *testing.T) {
	// The fakes' job is signed in as the plan environment (jobIdentity), which may act as the
	// read-only account but is not it.
	res := startRO(t, run{})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	wantPlanned(t, res, stage)
}

// Scenario: The read-only access can't be obtained
func TestTheReadOnlyAccessCantBeObtained(t *testing.T) {
	for name, rule := range map[string]fakecli.Rule{
		"refused":       refuse(account, false),
		"no credential": refuse(account, true),
		"empty output":  fakecli.Prefix(fakecli.Answer{}, "gcloud", impersonate(account)...),
	} {
		t.Run(name, func(t *testing.T) {
			res := startRO(t, run{answers: []fakecli.Rule{rule}})
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, "can't act as "+account)
			if reads := stateReads(res, stageNamed(stage)); len(reads) != 0 {
				t.Errorf("the stage's state is read: %s", reads[0].Line())
			}
			noTofu(t, res)
		})
	}
}

// --- Requirement: The plan reads nothing but its own stage's state and the names of the keys
// (renamed and modified by openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-plan/spec.md;
// modified by openspec/specs/stage-plan/spec.md) ---

// keyOrBucketReads are words that name a key ring, a key or the bucket's settings in a call.
var keyOrBucketReads = []string{"kms", "keyRings", "keyrings", "cryptoKeys", "buckets"}

// handedTo is the object each stage reads from the stage before it: stage 0's for 1-resman
// (change stage-0-hands-on-units), stage 1's for 2-project-factory (change unit-projects-own-stage).
var handedTo = map[string]string{"1-resman": handedOn, "2-project-factory": resmanHandedOn}

// onlyStateRead checks that every object a gcloud call names is s's state object (or the object
// handed on to s), and that at least one call read it.
func onlyStateRead(t *testing.T, res inproc.Result, s roStage) {
	t.Helper()
	if len(stateReads(res, s)) == 0 {
		t.Errorf("%s was not read; calls:\n%s", s.object(), callList(res))
	}
	for _, c := range calls(res, "gcloud") {
		for _, a := range c.Args {
			if i := strings.Index(a, "gs://"); i >= 0 && a[i:] != s.object() && a[i:] != handedTo[s.name] {
				t.Errorf("another object is read: %s", c.Line())
			}
		}
	}
}

// readsObject reports whether a gcloud storage call names object.
func readsObject(res inproc.Result, object string) bool {
	for _, c := range calls(res, "gcloud", "storage") {
		if names(c, object) {
			return true
		}
	}
	return false
}

// Scenario: Only the stage's own state is read
// (modified by openspec/specs/stage-plan/spec.md: the only other
// object of the bucket read is the one stage 0 hands on.)
func TestOnlyTheStagesOwnStateIsRead(t *testing.T) {
	res := startRO(t, run{})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	onlyStateRead(t, res, stageNamed(stage))
	if !readsObject(res, handedOn) {
		t.Errorf("%s was not read; calls:\n%s", handedOn, callList(res))
	}
	for _, c := range tofuCalls(t, res) {
		if rel := res.Rel(c.Dir); rel != stageDir {
			t.Errorf("OpenTofu is run in %s: %s", rel, c.Line())
		}
	}
	inits := calls(res, "tofu", "init")
	if len(inits) == 0 {
		t.Errorf("OpenTofu is not initialised; calls:\n%s", callList(res))
	}
	for _, c := range inits {
		for _, a := range []string{"-backend-config=bucket=" + bucket, "-backend-config=prefix=" + stage} {
			if !names(c, a) {
				t.Errorf("%s: the backend is not given %s", c.Line(), a)
			}
		}
	}
	// The only Cloud KMS read is one listing of the key ring's keys, with the job's own sign-in.
	onlyListedAsJob(t, res)
	for _, c := range res.Calls {
		for _, w := range keyOrBucketReads {
			if !isRingListing(c) && names(c, w) {
				t.Errorf("%s names a key ring, key or the bucket's settings (%s)", c.Line(), w)
			}
		}
		for _, o := range roStages {
			// The handed-on object names stage 0 (change stage-0-hands-on-units).
			if o.name != stage && !names(c, handedOn) && (names(c, o.name) || names(c, o.short)) {
				t.Errorf("%s names another stage, %s", c.Line(), o.name)
			}
		}
	}
}

// Scenario: Another stage's state is not read
// (modified by openspec/specs/stage-plan/spec.md: stage 2 doesn't read the object stage 0 hands
// on; modified by change stage-2-unit-projects: it reads the one stage 1 hands on.)
func TestAnotherStagesStateIsNotRead(t *testing.T) {
	res := startRO(t, run{args: []string{"plan", "2-project-factory"}, dirs: []string{"tofu/2-project-factory"}})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	// The only state read is stage 2-project-factory's; the only other object, the one stage 1 hands on.
	onlyStateRead(t, res, stageNamed("2-project-factory"))
	if !readsObject(res, resmanHandedOn) {
		t.Errorf("%s was not read; calls:\n%s", resmanHandedOn, callList(res))
	}
	if readsObject(res, handedOn) {
		t.Errorf("%s is read; calls:\n%s", handedOn, callList(res))
	}
	// No state or prefix of stage 1 (gs://example-state/1-resman/…); its handed-on object names it.
	for _, c := range res.Calls {
		if (names(c, "1-resman") && !names(c, resmanHandedOn)) || strings.Contains(res.Rel(c.Dir), "1-resman") {
			t.Errorf("%s names 1-resman", c.Line())
		}
	}
}

// --- Requirement: OpenTofu gets no GitHub or Gandi credential (added) ---

// placeholders are the variables through which OpenTofu gets each module's GitHub token
// (design.md, Decision 5).
var placeholders = []string{"TF_VAR_token_repos", "TF_VAR_token_labels", "TF_VAR_token_planning"}

func placeholdersSet(t *testing.T, c fakecli.Call) {
	t.Helper()
	for _, name := range placeholders {
		if got := c.Lookup(name); len(got) != 1 || got[0] != "none" {
			t.Errorf("%s: %s = %q, want only \"none\"", c.Line(), name, got)
		}
	}
	for _, a := range c.Args {
		if strings.Contains(a, "token_") {
			t.Errorf("%s: a token is given on the command line: %s", c.Line(), a)
		}
	}
}

// reachesTofu reports where secret shows in a tofu call (an argument or a variable), or "".
func reachesTofu(c fakecli.Call, secret string) string {
	if names(c, secret) {
		return "an argument"
	}
	for _, kv := range c.Env {
		if strings.Contains(kv, secret) {
			name, _, _ := strings.Cut(kv, "=")
			return name
		}
	}
	return ""
}

// Scenario: The token placeholders are set
func TestTheTokenPlaceholdersAreSet(t *testing.T) {
	res := startRO(t, run{})
	for _, c := range tofuCalls(t, res) {
		placeholdersSet(t, c)
	}
}

// Scenario: The environment can't replace a placeholder
func TestTheEnvironmentCantReplaceAPlaceholder(t *testing.T) {
	ambient := map[string]string{
		"TF_VAR_token_repos":          "ghs_example",
		"TF_VAR_token_org":            "ghs_org",
		"GITHUB_TOKEN":                "ghs_ambient",
		"GH_TOKEN":                    "gho_ambient",
		"GANDI_PERSONAL_ACCESS_TOKEN": "example-pat",
	}
	res := startRO(t, run{env: ambient})
	for _, c := range tofuCalls(t, res) {
		placeholdersSet(t, c)
		for _, secret := range ambient {
			if where := reachesTofu(c, secret); where != "" {
				t.Errorf("%s: %s reaches OpenTofu (in %s)", c.Line(), secret, where)
			}
		}
	}
}

// --- Requirement: OpenTofu gets no other Google credential ---

// Scenario: Ambient credentials are not passed on
func TestAmbientCredentialsAreNotPassedOn(t *testing.T) {
	ambient := map[string]string{
		"GOOGLE_APPLICATION_CREDENTIALS":         "/tmp/example-credentials.json",
		"GOOGLE_CREDENTIALS":                     "{}",
		"GOOGLE_IMPERSONATE_SERVICE_ACCOUNT":     "tackler-resman-rw@example-seed.iam.gserviceaccount.com",
		"GOOGLE_OAUTH_ACCESS_TOKEN":              "other",
		"CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE": "/tmp/example-override.json",
		"ACTIONS_ID_TOKEN_REQUEST_URL":           "https://example.invalid/token",
		"ACTIONS_ID_TOKEN_REQUEST_TOKEN":         "example-request-token",
	}
	res := start(t, run{env: ambient})
	for _, c := range tofuCalls(t, res) {
		for _, kv := range c.Env {
			name, value, _ := strings.Cut(kv, "=")
			switch {
			case name == "GOOGLE_OAUTH_ACCESS_TOKEN":
				if value != token {
					t.Errorf("%s: GOOGLE_OAUTH_ACCESS_TOKEN = %q, want %q", c.Line(), value, token)
				}
			case strings.HasPrefix(name, "GOOGLE_"), strings.HasPrefix(name, "CLOUDSDK_"), strings.HasPrefix(name, "ACTIONS_ID_TOKEN_REQUEST_"):
				t.Errorf("%s sees %s", c.Line(), name)
			}
		}
		if _, ok := c.Getenv("GOOGLE_OAUTH_ACCESS_TOKEN"); !ok {
			t.Errorf("%s: GOOGLE_OAUTH_ACCESS_TOKEN not set", c.Line())
		}
	}
}

// --- Requirement: The credential never shows in the log or the results ---

// Scenario: The token is masked and not printed
func TestTheTokenIsMaskedAndNotPrinted(t *testing.T) {
	res := start(t, run{})
	tofuCalls(t, res)
	mask := "::add-mask::" + token
	if !hasLine(res.Stdout, mask) {
		t.Fatalf("stdout has no line %q:\n%s", mask, res.Stdout)
	}
	// tofu's stdout is passed through, so the first tofu call's output marks when it ran.
	maskAt := strings.Index(res.Stdout, mask)
	if initAt := strings.Index(res.Stdout, initStdout); initAt < 0 || maskAt > initAt {
		t.Errorf("the mask line is not written before the first tofu call (mask at %d, tofu init output at %d)", maskAt, initAt)
	}
	if n := strings.Count(res.Stdout, token); n != 1 {
		t.Errorf("the token appears %d times in stdout, want once (in the mask line)", n)
	}
	for name, text := range map[string]string{"stderr": res.Stderr, "GITHUB_OUTPUT": res.Output, "GITHUB_STEP_SUMMARY": res.Summary} {
		if strings.Contains(text, token) {
			t.Errorf("the token appears in %s", name)
		}
	}
	for _, c := range res.Calls {
		for _, a := range c.Args {
			if strings.Contains(a, token) {
				t.Errorf("the token appears in an argument of %s", c.Program)
			}
		}
	}
}

// --- Requirement: The plan never reads the objects Tackler manages ---

// Scenario: Refresh is always off
func TestRefreshIsAlwaysOff(t *testing.T) {
	res := start(t, run{})
	plans := calls(res, "tofu", "plan")
	if len(plans) == 0 {
		t.Fatalf("no tofu plan call; calls:\n%s", callList(res))
	}
	for _, c := range plans {
		has := map[string]bool{}
		for _, a := range c.Args {
			has[a] = true
		}
		if !has["-refresh=false"] {
			t.Errorf("%s: no -refresh=false", c.Line())
		}
		if has["-refresh-only"] || has["-refresh=true"] {
			t.Errorf("%s: refreshes", c.Line())
		}
	}
}

// Scenario: OpenTofu's argument variables are not passed on
func TestOpenTofusArgumentVariablesAreNotPassedOn(t *testing.T) {
	res := start(t, run{env: map[string]string{"TF_CLI_ARGS": "-refresh=true", "TF_CLI_ARGS_plan": "-refresh-only"}})
	for _, c := range tofuCalls(t, res) {
		for _, kv := range c.Env {
			if strings.HasPrefix(kv, "TF_CLI_ARGS") {
				name, _, _ := strings.Cut(kv, "=")
				t.Errorf("%s sees %s", c.Line(), name)
			}
		}
	}
}

// Scenario: Main's refresh settings have no effect
func TestMainsRefreshSettingsHaveNoEffect(t *testing.T) {
	// A call as program, argv and directory relative to the run's working directory.
	shape := func(res inproc.Result) []string {
		var out []string
		for _, c := range res.Calls {
			out = append(out, fmt.Sprintf("[%s] %q", res.Rel(c.Dir), append([]string{c.Program}, c.Args...)))
		}
		return out
	}
	without := start(t, run{})
	with := start(t, run{env: map[string]string{"REFRESH": "full", "IDENTITY": "rw"}})
	if len(without.Calls) == 0 {
		t.Fatalf("the run without them made no external call")
	}
	if a, b := shape(without), shape(with); !reflect.DeepEqual(a, b) {
		t.Errorf("external calls differ\nwithout:\n%s\nwith REFRESH=full IDENTITY=rw:\n%s", strings.Join(a, "\n"), strings.Join(b, "\n"))
	}
}

// --- Requirement: Plan creates and changes nothing (modified) ---

// Scenario: No lock is taken
func TestNoLockIsTaken(t *testing.T) {
	res := startRO(t, run{})
	for _, sub := range []string{"init", "plan"} {
		cs := calls(res, "tofu", sub)
		if len(cs) == 0 {
			t.Errorf("no tofu %s call; calls:\n%s", sub, callList(res))
		}
		for _, c := range cs {
			found := false
			for _, a := range c.Args {
				found = found || a == "-lock=false"
			}
			if !found {
				t.Errorf("%s: no -lock=false", c.Line())
			}
		}
	}
}

// stopCauses are runs with the first change's fakes that stop at each step, for the scenario
// about "any run" in "People read "stage", never "root"".
var stopCauses = map[string]run{
	"missing setting":   {unset: []string{"KEYRING"}},
	"another identity":  {account: "tackler-resman-rw@example-seed.iam.gserviceaccount.com"},
	"identity unusable": {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Exit: 1}, "gcloud", "auth", "print-access-token")}},
	"no state":          {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: stateMissing, Exit: 1}, "gcloud", "storage", "objects", "describe")}},
	"state unreadable":  {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: HTTPError 403: forbidden\n", Exit: 1}, "gcloud", "storage", "objects", "describe")}},
	"init fails":        {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: backend\n", Exit: 1}, "tofu", "init")}},
	"plan fails":        {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: 1}, "tofu", "plan")}},
	"show fails":        {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: show\n", Exit: 1}, "tofu", "show")}},
}

// stop is a run that stops, with the message it stops with.
type stop struct {
	run
	cause string
}

// readOnlyStops are runs that stop at each step with the changed spec's fakes.
var readOnlyStops = map[string]stop{
	"missing setting":             {run{unset: []string{"KEYRING"}}, "KEYRING"},
	"access refused":              {run{answers: []fakecli.Rule{refuse(account, false)}}, "can't act as " + account},
	"no credential":               {run{answers: []fakecli.Rule{refuse(account, true)}}, "can't act as " + account},
	"no state":                    {run{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: stateMissing, Exit: 1}, "gcloud", "storage", "objects", "describe")}}, "stage 1-resman has no state yet"},
	"no state, as gcloud says it": {run{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: gcloudNotFound("gs://example-state/1-resman/default.tfstate"), Exit: 1}, "gcloud", "storage", "objects", "describe")}}, "stage 1-resman has no state yet"},
	"state unreadable":            {run{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: HTTPError 403: forbidden\n", Exit: 1}, "gcloud", "storage", "objects", "describe")}}, "can't read the state of stage 1-resman"},
	"init fails":                  {run{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: backend\n", Exit: 1}, "tofu", "init")}}, "tofu init failed for stage 1-resman"},
	"plan fails":                  {run{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: 1}, "tofu", "plan")}}, "tofu plan failed for stage 1-resman"},
	"show fails":                  {run{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: show\n", Exit: 1}, "tofu", "show")}}, "can't read the plan of stage 1-resman"},
}

// Scenario: No writing command is called
func TestNoWritingCommandIsCalled(t *testing.T) {
	type tc struct {
		r     run
		cause string // "" for a valid run
	}
	runs := map[string]tc{
		"with changes":    {run{}, ""},
		"without changes": {run{answers: []fakecli.Rule{planNoChanges}}, ""},
	}
	for name, s := range readOnlyStops {
		runs["stopped: "+name] = tc{s.run, s.cause}
	}
	for name, c := range runs {
		t.Run(name, func(t *testing.T) {
			sc := newScratch(t)
			r := c.r
			r.env = sc.env(r.env)
			res := startRO(t, r)
			if c.cause == "" {
				// A valid run must get as far as OpenTofu, or the checks below prove nothing.
				if res.Code != 0 {
					t.Errorf("exit code = %d, want 0 (a valid run)\nstderr:\n%s", res.Code, res.Stderr)
				}
				tofuCalls(t, res)
			} else {
				mentions(t, stopped(t, res, savedPlan), c.cause)
			}
			onlyReads(t, res)
			sc.noFileWritten(t, res, nil)
		})
	}
}

// --- Requirement: The state and the saved plan are encrypted with the stage's key (modified by
// openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-plan/spec.md: the key is key-1, found
// on the ring by its label) ---

func checkEncryption(t *testing.T, c fakecli.Call) {
	t.Helper()
	values := c.Lookup("TF_ENCRYPTION")
	if len(values) == 0 {
		t.Errorf("%s: TF_ENCRYPTION not set", c.Line())
	}
	for _, v := range values {
		// The configuration is the design's block; one trailing newline is allowed.
		if strings.TrimSuffix(v, "\n") != encryption {
			t.Errorf("%s: TF_ENCRYPTION =\n%s\nwant exactly\n%s", c.Line(), v, encryption)
		}
	}
}

// Scenario: Encryption uses the stage's key and is enforced
func TestEncryptionUsesTheStagesKeyAndIsEnforced(t *testing.T) {
	res := start(t, run{})
	for _, c := range tofuCalls(t, res) {
		checkEncryption(t, c)
		v, _ := c.Getenv("TF_ENCRYPTION")
		if !strings.Contains(v, `kms_encryption_key = "`+stateKey+`"`) {
			t.Errorf("%s: TF_ENCRYPTION does not use the stage's key", c.Line())
		}
		for _, block := range []string{"\nstate {\n", "\nplan {\n"} {
			i := strings.Index(v, block)
			if i < 0 {
				t.Errorf("%s: TF_ENCRYPTION has no%sblock", c.Line(), strings.TrimSuffix(block, "{\n"))
				continue
			}
			body := v[i+len(block):]
			if end := strings.Index(body, "}"); end >= 0 {
				body = body[:end]
			}
			if !strings.Contains(body, "enforced = true") {
				t.Errorf("%s: TF_ENCRYPTION's%sblock is not enforced", c.Line(), strings.TrimSuffix(block, "{\n"))
			}
		}
		if strings.Contains(v, "unencrypted") || strings.Contains(v, "fallback") {
			t.Errorf("%s: TF_ENCRYPTION has an unencrypted method or a fallback", c.Line())
		}
	}
}

// Scenario: A caller's encryption configuration is replaced
func TestACallersEncryptionConfigurationIsReplaced(t *testing.T) {
	callers := `method "unencrypted" "plain" {}
state {
  method = method.unencrypted.plain
}`
	res := start(t, run{env: map[string]string{"TF_ENCRYPTION": callers}})
	for _, c := range tofuCalls(t, res) {
		checkEncryption(t, c)
	}
}

// Scenario: No key, no run
func TestNoKeyNoRun(t *testing.T) {
	res := startRO(t, run{answers: []fakecli.Rule{listing(ringWithout("state-1-resman"))}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "tackler-role=state-1-resman")
	noTofu(t, res)
	if reads := stateReads(res, stageNamed(stage)); len(reads) != 0 {
		t.Errorf("the stage's state is read: %s", reads[0].Line())
	}
}

// --- Requirement: A stage with no state is not planned (modified) ---

// Scenario: The stage has no state yet
func TestTheStageHasNoStateYet(t *testing.T) {
	res := startRO(t, run{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: stateMissing, Exit: 1}, "gcloud", "storage", "objects", "describe", "gs://example-state/1-resman/default.tfstate"),
	}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "stage 1-resman has no state yet", "needs an approved run that reads the live objects")
	noTofu(t, res)
}

// --- Requirement: Stage 1 is not planned before stage 0 has handed on (change stage-0-hands-on-units) ---

// handedOn is the object stage 0 hands on, which stage 1's plan reads first.
const handedOn = "gs://example-state/outputs/0-bootstrap.json"

// handedOnMissing answers a read of the handed-on object as gcloud does when it doesn't exist.
var handedOnMissing = fakecli.Answer{
	Stderr: "ERROR: (gcloud.storage.objects.describe) The following URLs matched no objects or files:\n-" + handedOn + "\n",
	Exit:   1,
}

// Scenario: Stage 0 has handed nothing on yet
func TestStage0HasHandedNothingOnYet(t *testing.T) {
	res := startRO(t, run{answers: []fakecli.Rule{
		fakecli.Prefix(handedOnMissing, "gcloud", "storage", "objects", "describe", handedOn),
		fakecli.Prefix(handedOnMissing, "gcloud", "storage", "cat", handedOn),
	}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "stage 0 has handed nothing on yet", "apply stage 0 first")
	for _, c := range calls(res, "tofu", "plan") {
		t.Errorf("tofu plan run: %s", c.Line())
	}
}

// Scenario: The handed-on object can't be read
func TestTheHandedOnObjectCantBeRead(t *testing.T) {
	denied := "ERROR: (gcloud.storage.objects.describe) [tackler-resman-ro@example-seed.iam.gserviceaccount.com] does not have permission to access b instance [example-state] (or it may not exist): storage.objects.get denied"
	answer := fakecli.Answer{Stderr: denied + "\n", Exit: 1}
	res := startRO(t, run{answers: []fakecli.Rule{
		fakecli.Prefix(answer, "gcloud", "storage", "objects", "describe", handedOn),
		fakecli.Prefix(answer, "gcloud", "storage", "cat", handedOn),
	}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, handedOn, "storage.objects.get denied")
	noPlanCall(t, res)
}

// Scenario: The handed-on object is read with the read-only access
func TestTheHandedOnObjectIsReadWithTheReadOnlyAccess(t *testing.T) {
	res := startRO(t, run{})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	readAs(t, res, handedOn, stageNamed(stage))
	wantPlanned(t, res, stage)
}

// readAs checks that object was read, and only with s's read-only access.
func readAs(t *testing.T, res inproc.Result, object string, s roStage) {
	t.Helper()
	var reads []fakecli.Call
	for _, c := range calls(res, "gcloud", "storage") {
		if names(c, object) {
			reads = append(reads, c)
		}
	}
	if len(reads) == 0 {
		t.Errorf("%s was not read; calls:\n%s", object, callList(res))
	}
	for _, c := range reads {
		if !names(c, s.account) {
			t.Errorf("the read of %s does not act as %s: %s", object, s.account, c.Line())
		}
		for _, o := range roStages {
			if o.name != s.name && names(c, o.account) {
				t.Errorf("the read of %s acts as %s: %s", object, o.account, c.Line())
			}
		}
	}
}

// --- Requirement: Stage 2 is not planned before stage 1 has handed on (change stage-2-unit-projects) ---

// resmanHandedOn is the object stage 1 hands on, which stage 2's plan reads first.
const resmanHandedOn = "gs://example-state/outputs/1-resman.json"

// resmanHandedOnMissing answers a read of stage 1's handed-on object as gcloud does when it
// doesn't exist.
var resmanHandedOnMissing = fakecli.Answer{
	Stderr: "ERROR: (gcloud.storage.objects.describe) The following URLs matched no objects or files:\n-" + resmanHandedOn + "\n",
	Exit:   1,
}

// Scenario: Stage 1 has handed nothing on yet
func TestStage1HasHandedNothingOnYet(t *testing.T) {
	res := startRO(t, run{
		args: []string{"plan", "2-project-factory"},
		dirs: []string{"tofu/2-project-factory"},
		answers: []fakecli.Rule{
			fakecli.Prefix(resmanHandedOnMissing, "gcloud", "storage", "objects", "describe", resmanHandedOn),
			fakecli.Prefix(resmanHandedOnMissing, "gcloud", "storage", "cat", resmanHandedOn),
		},
	})
	msg := stopped(t, res, "tofu/2-project-factory/plan.tfplan")
	mentions(t, msg, "stage 1 has handed nothing on yet", "apply stage 1 first")
	noPlanCall(t, res)
}

// Scenario: Stage 1's handed-on object is read with stage 2's read-only access
func TestStage1sHandedOnObjectIsReadWithStage2sReadOnlyAccess(t *testing.T) {
	res := startRO(t, run{args: []string{"plan", "2-project-factory"}, dirs: []string{"tofu/2-project-factory"}})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	readAs(t, res, resmanHandedOn, stageNamed("2-project-factory"))
	wantPlanned(t, res, "2-project-factory")
}

// Scenario: Stage 1's handed-on object can't be read
func TestStage1sHandedOnObjectCantBeRead(t *testing.T) {
	denied := "ERROR: (gcloud.storage.objects.describe) [tackler-project-factory-ro@example-seed.iam.gserviceaccount.com] does not have permission to access b instance [example-state] (or it may not exist): storage.objects.get denied"
	answer := fakecli.Answer{Stderr: denied + "\n", Exit: 1}
	res := startRO(t, run{
		args: []string{"plan", "2-project-factory"},
		dirs: []string{"tofu/2-project-factory"},
		answers: []fakecli.Rule{
			fakecli.Prefix(answer, "gcloud", "storage", "objects", "describe", resmanHandedOn),
			fakecli.Prefix(answer, "gcloud", "storage", "cat", resmanHandedOn),
		},
	})
	msg := stopped(t, res, "tofu/2-project-factory/plan.tfplan")
	mentions(t, msg, resmanHandedOn, "storage.objects.get denied")
	noPlanCall(t, res)
}

// Scenario: Stage 1 doesn't need stage 2's object
func TestStage1DoesntNeedStage2sObject(t *testing.T) {
	res := startRO(t, run{answers: []fakecli.Rule{
		fakecli.Prefix(resmanHandedOnMissing, "gcloud", "storage", "objects", "describe", resmanHandedOn),
		fakecli.Prefix(resmanHandedOnMissing, "gcloud", "storage", "cat", resmanHandedOn),
	}})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	if readsObject(res, resmanHandedOn) {
		t.Errorf("%s is read; calls:\n%s", resmanHandedOn, callList(res))
	}
}

// --- Requirement: The result is reported for the workflow and the person ---

// Scenario: Outputs of a plan with changes
func TestOutputsOfAPlanWithChanges(t *testing.T) {
	res := start(t, run{})
	sameLines(t, "GITHUB_OUTPUT", res.Output, "changes=true", "modules=labels,repos", "state-generation="+generation)
}

// outsideModules are the two cases of "Changes outside any module".
var outsideModules = map[string]fakecli.Rule{
	"empty module address": showOutside,
	"only output changes":  showOutputs,
}

// Scenario: Changes outside any module
func TestChangesOutsideAnyModule(t *testing.T) {
	for name, rule := range outsideModules {
		t.Run(name, func(t *testing.T) {
			res := start(t, run{answers: []fakecli.Rule{rule}})
			for _, line := range []string{"changes=true", "modules=", "state-generation=" + generation} {
				if !hasLine(res.Output, line) {
					t.Errorf("GITHUB_OUTPUT has no line %q:\n%s", line, res.Output)
				}
			}
		})
	}
}

// Scenario: Outputs of a plan without changes
func TestOutputsOfAPlanWithoutChanges(t *testing.T) {
	res := start(t, run{answers: []fakecli.Rule{planNoChanges}})
	sameLines(t, "GITHUB_OUTPUT", res.Output, "changes=false", "modules=", "state-generation="+generation)
}

// Scenario: The plan's text is shown under the stage's name
func TestThePlansTextIsShownUnderTheStagesName(t *testing.T) {
	planStderr := "Warning: example warning\n"
	res := start(t, run{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: planStdout, Stderr: planStderr, Exit: 2, Files: map[string]string{"plan.tfplan": "saved"}}, "tofu", "plan"),
	}})
	sec := section(res.Summary, stage)
	if sec == "" {
		t.Fatalf("GITHUB_STEP_SUMMARY has no line `## Stage 1-resman`:\n%s", res.Summary)
	}
	for _, line := range []string{"Changes: yes (modules: labels, repos)", "State generation: " + generation} {
		if !hasLine(sec, line) {
			t.Errorf("the stage's section has no line %q:\n%s", line, sec)
		}
	}
	open := "\n````text\n"
	i := strings.Index(sec, open)
	if i < 0 {
		t.Fatalf("the stage's section has no fence opened with ````text:\n%s", sec)
	}
	body := sec[i+len(open):]
	if !strings.HasPrefix(body, planStdout) {
		t.Errorf("the fenced block does not start with tofu plan's stdout verbatim:\n%s", body)
	} else if rest := strings.TrimPrefix(body, planStdout); !strings.HasPrefix(strings.TrimPrefix(rest, "\n"), "````") {
		t.Errorf("the fenced block is not closed with ```` after tofu plan's stdout:\n%s", body)
	}
	if !strings.Contains(res.Stdout, planStdout) {
		t.Errorf("tofu plan's stdout is not passed through to stdout:\n%s", res.Stdout)
	}
	if !strings.Contains(res.Stderr, planStderr) {
		t.Errorf("tofu plan's stderr is not passed through to stderr:\n%s", res.Stderr)
	}
}

// Scenario: The summary of a plan without changes
func TestTheSummaryOfAPlanWithoutChanges(t *testing.T) {
	res := start(t, run{answers: []fakecli.Rule{planNoChanges}})
	sec := section(res.Summary, stage)
	if sec == "" {
		t.Fatalf("GITHUB_STEP_SUMMARY has no line `## Stage 1-resman`:\n%s", res.Summary)
	}
	if !hasLine(sec, "Changes: none") {
		t.Errorf("the stage's section has no line `Changes: none`:\n%s", sec)
	}
}

// Scenario: The summary of changes outside any module
func TestTheSummaryOfChangesOutsideAnyModule(t *testing.T) {
	for name, rule := range outsideModules {
		t.Run(name, func(t *testing.T) {
			res := start(t, run{answers: []fakecli.Rule{rule}})
			if !hasLine(res.Summary, "Changes: yes") {
				t.Errorf("GITHUB_STEP_SUMMARY has no line `Changes: yes`:\n%s", res.Summary)
			}
		})
	}
}

// Scenario: Results are appended, not overwritten
func TestResultsAreAppendedNotOverwritten(t *testing.T) {
	earlierOutput := "earlier=kept\n"
	earlierSummary := "## Stage 0-bootstrap\n\nChanges: none\n"
	res := start(t, run{output: earlierOutput, summary: earlierSummary})
	if !strings.HasPrefix(res.Output, earlierOutput) {
		t.Errorf("GITHUB_OUTPUT lost its earlier text:\n%s", res.Output)
	} else if rest := strings.TrimPrefix(res.Output, earlierOutput); !hasLine(rest, "changes=true") {
		t.Errorf("the run's outputs do not follow the earlier text:\n%s", res.Output)
	}
	if !strings.HasPrefix(res.Summary, earlierSummary) {
		t.Errorf("GITHUB_STEP_SUMMARY lost its earlier text:\n%s", res.Summary)
	} else if rest := strings.TrimPrefix(res.Summary, earlierSummary); !hasLine(rest, "## Stage 1-resman") {
		t.Errorf("the run's summary does not follow the earlier text:\n%s", res.Summary)
	}
}

// --- Requirement: A plan that can't be trusted stops with its cause and no result (modified) ---

// Scenario: The state can't be read
func TestTheStateCantBeRead(t *testing.T) {
	for name, answer := range map[string]fakecli.Answer{
		"403":        {Stderr: "ERROR: (gcloud.storage.objects.describe) HTTPError 403: forbidden\n", Exit: 1},
		"not number": {Stdout: "not-a-number\n"},
		"empty":      {Stdout: ""},
	} {
		t.Run(name, func(t *testing.T) {
			res := startRO(t, run{answers: []fakecli.Rule{fakecli.Prefix(answer, "gcloud", "storage", "objects", "describe")}})
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, "can't read the state of stage 1-resman")
			noTofu(t, res)
		})
	}
}

// Scenario: OpenTofu init fails
func TestOpenTofuInitFails(t *testing.T) {
	res := startRO(t, run{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: backend\n", Exit: 1}, "tofu", "init")}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "tofu init failed for stage 1-resman")
	if n := len(calls(res, "tofu", "plan")); n != 0 {
		t.Errorf("tofu plan called %d times", n)
	}
}

// Scenario: OpenTofu plan fails
func TestOpenTofuPlanFails(t *testing.T) {
	for _, code := range []int{1, 3} {
		t.Run(fmt.Sprintf("exit %d", code), func(t *testing.T) {
			res := startRO(t, run{answers: []fakecli.Rule{
				fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: code, Files: map[string]string{"plan.tfplan": "saved"}}, "tofu", "plan"),
			}})
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, "tofu plan failed for stage 1-resman")
			if res.Exists(savedPlan) {
				t.Errorf("%s exists afterwards", savedPlan)
			}
		})
	}
}

// Scenario: Reading the saved plan fails
func TestReadingTheSavedPlanFails(t *testing.T) {
	for name, answer := range map[string]fakecli.Answer{
		"exit 1":   {Stderr: "Error: show\n", Exit: 1},
		"not JSON": {Stdout: "this is not JSON\n"},
	} {
		t.Run(name, func(t *testing.T) {
			res := startRO(t, run{answers: []fakecli.Rule{fakecli.Prefix(answer, "tofu", "show")}})
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, "can't read the plan of stage 1-resman")
			if res.Exists(savedPlan) {
				t.Errorf("%s exists afterwards", savedPlan)
			}
		})
	}
}

// Scenario: A saved plan from an earlier run is not left behind
func TestASavedPlanFromAnEarlierRunIsNotLeftBehind(t *testing.T) {
	for name, s := range readOnlyStops {
		t.Run(name, func(t *testing.T) {
			// The earlier plan is there before the run; tofu plan here writes none of its own.
			r := s.run
			r.files = map[string]string{savedPlan: "earlier"}
			r.answers = append([]fakecli.Rule(nil), r.answers...)
			if name != "plan fails" {
				r.answers = append(r.answers, fakecli.Prefix(fakecli.Answer{Stdout: planStdout, Exit: 2}, "tofu", "plan"))
			}
			res := startRO(t, r)
			if res.Code != 1 {
				t.Errorf("exit code = %d, want 1 (stopped)", res.Code)
			}
			// The run must stop for the cause named, or it doesn't test that cause.
			mentions(t, strings.Join(errorLines(res.Stderr), "\n"), s.cause)
			if res.Exists(savedPlan) {
				t.Errorf("%s exists afterwards", savedPlan)
			}
		})
	}
}

// --- Requirement: People read "stage", never "root" ---

// The function name avoids the word itself: t.TempDir paths, which hold the test name, could
// otherwise show up in a message and fail the check for the wrong reason.
//
// Scenario: No "root" in Tackler's own text
func TestPeopleReadStageInTacklersOwnText(t *testing.T) {
	runs := map[string]run{
		"with changes":           {},
		"without changes":        {answers: []fakecli.Rule{planNoChanges}},
		"changes outside module": {answers: []fakecli.Rule{showOutside}},
		"only output changes":    {answers: []fakecli.Rule{showOutputs}},
		"wrong arguments":        {args: []string{"plan"}},
		"all settings missing":   {unset: []string{"SEED_PROJECT", "STATE_BUCKET", "KEYRING", "GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"}},
		"malformed settings":     {env: map[string]string{"SEED_PROJECT": "Example Seed", "STATE_BUCKET": "gs://example-state", "KEYRING": "example-ring"}},
		"unknown stage":          {args: []string{"plan", "3-nothing"}},
		"malformed stage":        {args: []string{"plan", "resman"}},
		"no active account":      {account: "\n"},
		"state not a number":     {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: "x\n"}, "gcloud", "storage", "objects", "describe")}},
		"plan not JSON":          {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: "x\n"}, "tofu", "show")}},
	}
	for name, r := range stopCauses {
		runs["stopped: "+name] = r
	}
	for name, r := range runs {
		t.Run(name, func(t *testing.T) {
			res := start(t, r)
			for what, text := range map[string]string{
				"stdout": res.Stdout, "stderr": res.Stderr,
				"GITHUB_OUTPUT": res.Output, "GITHUB_STEP_SUMMARY": res.Summary,
			} {
				if strings.Contains(strings.ToLower(text), "root") {
					t.Errorf("%s contains \"root\":\n%s", what, text)
				}
				if strings.Contains(text, "Changes made outside Tackler") {
					t.Errorf("%s points at \"Changes made outside Tackler\":\n%s", what, text)
				}
			}
		})
	}
}

// --- Requirement: The stage's key is found on the key ring by its label
// (openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-plan/spec.md) ---

// Scenario: The key is found by its label, not its name
func TestTheKeyIsFoundByItsLabelNotItsName(t *testing.T) {
	ring := []ringKey{{"key-0", "state-0-bootstrap"}, {"key-1", "retired"}, {"t49-k3y1rs", "state-1-resman"}, {"key-2", "state-2-workloads"}}
	res := startRO(t, run{answers: []fakecli.Rule{listing(ring)}})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	want := encryptionWith("t49-k3y1rs")
	for _, c := range tofuCalls(t, res) {
		values := c.Lookup("TF_ENCRYPTION")
		if len(values) != 1 || strings.TrimSuffix(values[0], "\n") != want {
			t.Errorf("%s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), values, keyPath("t49-k3y1rs"))
		}
	}
}

// Scenario: The keys are listed with the job's own sign-in, before the read-only access
func TestTheKeysAreListedWithTheJobsOwnSignInBeforeTheReadOnlyAccess(t *testing.T) {
	res := startRO(t, run{})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	listed := onlyListedAsJob(t, res)
	obtained := obtainedAt(res, stageNamed(stage))
	if obtained < 0 {
		t.Errorf("the read-only access of %s is never obtained; calls:\n%s", account, callList(res))
	}
	if listed >= 0 && obtained >= 0 && listed > obtained {
		t.Errorf("the key ring is listed after the read-only access of %s is obtained; calls:\n%s", account, callList(res))
	}
}

// keyStopped checks a stop on the key ring's listing: the read-only access is not obtained,
// the state is not read and no tofu is called.
func keyStopped(t *testing.T, res inproc.Result, s roStage) string {
	t.Helper()
	msg := stopped(t, res, s.plan())
	if i := obtainedAt(res, s); i >= 0 {
		t.Errorf("the read-only access of %s is obtained: %s", s.account, res.Calls[i].Line())
	}
	if reads := stateReads(res, s); len(reads) != 0 {
		t.Errorf("the stage's state is read: %s", reads[0].Line())
	}
	noTofu(t, res)
	return msg
}

// Scenario: The stage's key is missing or doubled
func TestTheStagesKeyIsMissingOrDoubled(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		res := startRO(t, run{answers: []fakecli.Rule{listing(ringWithout("state-1-resman"))}})
		msg := keyStopped(t, res, stageNamed(stage))
		mentions(t, msg, "tackler-role=state-1-resman", "example-ring")
	})
	t.Run("doubled", func(t *testing.T) {
		ring := append(validRing(), ringKey{"key-1b", "state-1-resman"})
		res := startRO(t, run{answers: []fakecli.Rule{listing(ring)}})
		msg := keyStopped(t, res, stageNamed(stage))
		mentions(t, msg, "2 keys labelled tackler-role=state-1-resman", "key-1", "key-1b")
	})
}

// Scenario: The key ring can't be listed
func TestTheKeyRingCantBeListed(t *testing.T) {
	for name, rule := range map[string]fakecli.Rule{"access denied": listRefused, "not JSON": listNotJSON} {
		t.Run(name, func(t *testing.T) {
			res := startRO(t, run{answers: []fakecli.Rule{rule}})
			msg := keyStopped(t, res, stageNamed(stage))
			mentions(t, msg, cantList)
		})
	}
}

// Scenario: Main's state key settings have no effect
func TestMainsStateKeySettingsHaveNoEffect(t *testing.T) {
	shape := func(res inproc.Result) []string {
		var out []string
		for _, c := range res.Calls {
			out = append(out, fmt.Sprintf("[%s] %q", res.Rel(c.Dir), append([]string{c.Program}, c.Args...)))
		}
		return out
	}
	other := "projects/x/locations/y/keyRings/z/cryptoKeys/other"
	without := startRO(t, run{})
	// The run without them must be a valid run, or comparing proves nothing.
	if without.Code != 0 {
		t.Errorf("exit code without them = %d, want 0\nstderr:\n%s", without.Code, without.Stderr)
	}
	tofuCalls(t, without)
	with := startRO(t, run{env: map[string]string{"STATE_KEY": other, "STATE_KEY_1_RESMAN": other}})
	if a, b := shape(without), shape(with); !reflect.DeepEqual(a, b) {
		t.Errorf("external calls differ\nwithout:\n%s\nwith STATE_KEY and STATE_KEY_1_RESMAN:\n%s", strings.Join(a, "\n"), strings.Join(b, "\n"))
	}
	for _, c := range with.Calls {
		for _, name := range []string{"STATE_KEY", "STATE_KEY_1_RESMAN"} {
			if _, ok := c.Getenv(name); ok {
				t.Errorf("%s sees %s", c.Line(), name)
			}
		}
		if where := reachesTofu(c, other); where != "" {
			t.Errorf("%s sees the caller's key (in %s)", c.Line(), where)
		}
	}
}

// --- Requirement: Stage 0 is given the names of its keys
// (openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-plan/spec.md) ---

var bootstrapRun = run{args: []string{"plan", "0-bootstrap"}, dirs: []string{"tofu/0-bootstrap"}}

// Scenario: Stage 0 gets its key names from the ring
func TestStage0GetsItsKeyNamesFromTheRing(t *testing.T) {
	res := startRO(t, bootstrapRun)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		keyInput(t, c, "state_keys", wantStateKeys)
		keyInput(t, c, "app_keys", wantAppKeys)
		values := c.Lookup("TF_ENCRYPTION")
		if len(values) != 1 || strings.TrimSuffix(values[0], "\n") != encryptionWith("key-0") {
			t.Errorf("%s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), values, keyPath("key-0"))
		}
	}
}

// Scenario: A key stage 0 names is missing
func TestAKeyStage0NamesIsMissing(t *testing.T) {
	for _, role := range []string{"app-planning", "state-0-bootstrap"} {
		t.Run(role, func(t *testing.T) {
			r := bootstrapRun
			r.answers = []fakecli.Rule{listing(ringWithout(role))}
			res := startRO(t, r)
			msg := stopped(t, res, "tofu/0-bootstrap/plan.tfplan")
			mentions(t, msg, "tackler-role="+role)
			if i := obtainedAt(res, stageNamed("0-bootstrap")); i >= 0 {
				t.Errorf("the read-only access of %s is obtained: %s", stageNamed("0-bootstrap").account, res.Calls[i].Line())
			}
			noTofu(t, res)
		})
	}
}

// Scenario: A later stage's missing key is left out
// (openspec/changes/stage0-names-new-state-keys/specs/stage-plan/spec.md)
func TestALaterStagesMissingKeyIsLeftOut(t *testing.T) {
	r := bootstrapRun
	r.answers = []fakecli.Rule{listing(ringWithout("state-2-workloads"))}
	res := startRO(t, r)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		keyInput(t, c, "state_keys", map[string]string{"0-bootstrap": "key-0", "1-resman": "key-1", "2-project-factory": "key-pf"})
		keyInput(t, c, "app_keys", wantAppKeys)
	}
}

// Scenario: A doubled key stops it
// (openspec/changes/stage0-names-new-state-keys/specs/stage-plan/spec.md)
func TestADoubledKeyStopsIt(t *testing.T) {
	r := bootstrapRun
	r.answers = []fakecli.Rule{listing(append(validRing(), ringKey{"key-2b", "state-2-workloads"}))}
	res := startRO(t, r)
	msg := stopped(t, res, "tofu/0-bootstrap/plan.tfplan")
	mentions(t, msg, "2 keys labelled tackler-role=state-2-workloads", "key-2", "key-2b")
	noTofu(t, res)
}

// Scenario: A caller's key inputs are replaced
func TestACallersKeyInputsAreReplaced(t *testing.T) {
	r := bootstrapRun
	r.env = map[string]string{
		"TF_VAR_state_keys": `{"0-bootstrap" = "t49-other0", "1-resman" = "t49-other1", "2-workloads" = "t49-other2"}`,
		"TF_VAR_app_keys":   `{"readonly" = "t49-otherr", "repos" = "t49-otherp", "labels" = "t49-otherl", "planning" = "t49-othern"}`,
	}
	res := startRO(t, r)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		keyInput(t, c, "state_keys", wantStateKeys)
		keyInput(t, c, "app_keys", wantAppKeys)
		if where := reachesTofu(c, "t49-other"); where != "" {
			t.Errorf("%s gets the caller's key names (in %s)", c.Line(), where)
		}
	}
}

// Scenario: Other stages need and get no other key
func TestOtherStagesNeedAndGetNoOtherKey(t *testing.T) {
	res := startRO(t, run{
		answers: []fakecli.Rule{listing([]ringKey{{"key-1", "state-1-resman"}})},
		env: map[string]string{
			"TF_VAR_state_keys": `{"1-resman" = "t49-other1"}`,
			"TF_VAR_app_keys":   `{"readonly" = "t49-otherr"}`,
		},
	})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		noKeyInputs(t, c)
	}
}
