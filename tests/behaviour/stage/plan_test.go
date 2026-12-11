// Behaviour tests for `stage plan <stage>`, one per scenario of the stage-plan spec
// (openspec/changes/plan-one-stage/specs/stage-plan/spec.md). They run only the built binary,
// with fake gcloud and tofu on PATH.
package behaviour_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// "A valid run", as the spec's conventions define it.
const (
	stage      = "1-resman"
	stageDir   = "tofu/1-resman"
	savedPlan  = "tofu/1-resman/plan.tfplan"
	seed       = "example-seed"
	bucket     = "example-state"
	stateKey   = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/example-key"
	account    = "tackler-resman-ro@example-seed.iam.gserviceaccount.com"
	generation = "1700000000000001"
	token      = "ya29.example-token"

	initStdout   = "OpenTofu has been successfully initialized!\n"
	planStdout   = "Plan: 1 to add, 0 to change, 0 to destroy.\n"
	noChangesOut = "No changes. Your infrastructure matches the configuration.\n"
	stateMissing = "ERROR: (gcloud.storage.objects.describe) The following URLs matched no objects or files:\n-gs://example-state/1-resman/default.tfstate\n"
)

// The exact external calls (design.md "Steps and external calls").
var (
	authList   = []string{"auth", "list", "--filter=status:ACTIVE", "--format=value(account)"}
	describe   = []string{"storage", "objects", "describe", "gs://example-state/1-resman/default.tfstate", "--format=value(generation)"}
	printToken = []string{"auth", "print-access-token"}
	tofuInit   = []string{"init", "-input=false", "-no-color", "-lock=false", "-backend-config=bucket=example-state", "-backend-config=prefix=1-resman"}
	tofuPlan   = []string{"plan", "-input=false", "-no-color", "-lock=false", "-refresh=false", "-detailed-exitcode", "-out=plan.tfplan"}
	tofuShow   = []string{"show", "-json", "plan.tfplan"}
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
		fakecli.Prefix(fakecli.Answer{Stdout: acct + "\n"}, "gcloud", "auth", "list"),
		fakecli.Prefix(fakecli.Answer{Stdout: generation + "\n"}, "gcloud", "storage", "objects", "describe"),
		fakecli.Prefix(fakecli.Answer{Stdout: token + "\n"}, "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{Stdout: planStdout, Exit: 2, Files: map[string]string{"plan.tfplan": "saved"}}, "tofu", "plan"),
		fakecli.Prefix(fakecli.Answer{Stdout: showJSON(moduleChanges, false)}, "tofu", "show"),
	}
}

func validEnv() map[string]string {
	return map[string]string{
		"SEED_PROJECT": seed,
		"STATE_BUCKET": bucket,
		"STATE_KEY":    stateKey,
	}
}

// run describes one run: a valid run of `stage plan 1-resman` unless changed.
type run struct {
	args    []string          // default: plan 1-resman
	dirs    []string          // default: tofu/1-resman
	account string            // default: the -ro account of 1-resman
	env     map[string]string // added to (or replacing) the valid settings
	unset   []string
	files   map[string]string
	output  string
	summary string
	answers []fakecli.Rule // tried before the defaults
}

func start(t *testing.T, r run) clitest.Result {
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
	fake := fakecli.New(t)
	fake.Answer(t, r.answers...)
	fake.Answer(t, defaults(r.account)...)
	return clitest.Run(t, fake, clitest.Options{
		Command: "stage",
		Args:    r.args,
		Env:     env,
		Unset:   r.unset,
		Dirs:    r.dirs,
		Files:   r.files,
		Output:  r.output,
		Summary: r.summary,
	})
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
func stopped(t *testing.T, res clitest.Result, planFile string) string {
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

func calls(res clitest.Result, program string, args ...string) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range res.Calls {
		if c.Is(program, args...) {
			out = append(out, c)
		}
	}
	return out
}

func noExternalCalls(t *testing.T, res clitest.Result) {
	t.Helper()
	for _, c := range res.Calls {
		t.Errorf("unexpected external call: %s", c.Line())
	}
}

func noTofu(t *testing.T, res clitest.Result) {
	t.Helper()
	for _, c := range calls(res, "tofu") {
		t.Errorf("unexpected tofu call: %s", c.Line())
	}
}

// one returns the single call of program with exactly args, failing the test if there isn't one.
func one(t *testing.T, res clitest.Result, program string, args []string) fakecli.Call {
	t.Helper()
	var found []fakecli.Call
	for _, c := range res.Calls {
		if c.Program == program && reflect.DeepEqual(c.Args, args) {
			found = append(found, c)
		}
	}
	if len(found) != 1 {
		t.Fatalf("want one call %q, got %d; calls:\n%s", strings.Join(append([]string{program}, args...), " "), len(found), callList(res))
	}
	return found[0]
}

// tofuCalls are all tofu calls, failing the test if there are none (so checks on every call
// can't pass by making none).
func tofuCalls(t *testing.T, res clitest.Result) []fakecli.Call {
	t.Helper()
	cs := calls(res, "tofu")
	if len(cs) == 0 {
		t.Fatalf("no tofu call made; calls:\n%s\nstderr:\n%s", callList(res), res.Stderr)
	}
	return cs
}

func callList(res clitest.Result) string {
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

// --- Requirement: Plan one stage with `stage plan <stage>` ---

// Scenario: A stage with changes is planned
func TestAStageWithChangesIsPlanned(t *testing.T) {
	res := start(t, run{})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	if !res.Exists(savedPlan) {
		t.Errorf("%s does not exist afterwards", savedPlan)
	}
}

// Scenario: A stage without changes is planned
func TestAStageWithoutChangesIsPlanned(t *testing.T) {
	res := start(t, run{answers: []fakecli.Rule{planNoChanges}})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	if res.Exists(savedPlan) {
		t.Errorf("%s exists afterwards", savedPlan)
	}
}

// Scenario: Wrong arguments
func TestWrongArguments(t *testing.T) {
	for name, args := range map[string][]string{
		"no arguments":          {},
		"only plan":             {"plan"},
		"first not plan":        {"apply", stage},
		"more than two":         {"plan", stage, "extra"},
		"flag as stage":         {"plan", "-refresh=true"},
		"flag after the stage":  {"plan", stage, "-refresh-only"},
		"flag before plan":      {"-h", "plan"},
		"double-dash flag only": {"--help"},
	} {
		t.Run(name, func(t *testing.T) {
			res := start(t, run{args: args})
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

// --- Requirement: Settings and the stage are checked before anything is called ---

// Scenario: A setting is missing
func TestASettingIsMissing(t *testing.T) {
	for _, setting := range []string{"SEED_PROJECT", "STATE_BUCKET", "STATE_KEY", "GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"} {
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
	res := start(t, run{unset: []string{"STATE_BUCKET", "STATE_KEY"}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "STATE_BUCKET", "STATE_KEY")
	noExternalCalls(t, res)
}

// Scenario: The state key is malformed
func TestTheStateKeyIsMalformed(t *testing.T) {
	res := start(t, run{env: map[string]string{"STATE_KEY": "example-key"}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "STATE_KEY", "projects/<project>/locations/<location>/keyRings/<ring>/cryptoKeys/<key>")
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

// --- Requirement: The plan runs as the stage's read-only identity ---

// Scenario: Signed in as the stage's read-only identity
func TestSignedInAsTheStagesReadOnlyIdentity(t *testing.T) {
	res := start(t, run{})
	if len(res.Calls) == 0 {
		t.Fatalf("no external call made\nstderr:\n%s", res.Stderr)
	}
	first := res.Calls[0]
	if first.Program != "gcloud" || !reflect.DeepEqual(first.Args, authList) {
		t.Errorf("first external call = %q, want %q", first.Line(), "gcloud "+strings.Join(authList, " "))
	}
	one(t, res, "gcloud", printToken)
	for _, c := range tofuCalls(t, res) {
		if v, ok := c.Getenv("GOOGLE_OAUTH_ACCESS_TOKEN"); !ok || v != token {
			t.Errorf("%s: GOOGLE_OAUTH_ACCESS_TOKEN = %q (set %v), want %q", c.Line(), v, ok, token)
		}
	}
}

// Scenario: The account follows the stage
func TestTheAccountFollowsTheStage(t *testing.T) {
	res := start(t, run{
		args:    []string{"plan", "2-workloads"},
		dirs:    []string{"tofu/2-workloads"},
		account: "tackler-workloads-ro@example-seed.iam.gserviceaccount.com",
	})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0 (not stopped)\nstderr:\n%s", res.Code, res.Stderr)
	}
	one(t, res, "gcloud", []string{"storage", "objects", "describe", "gs://example-state/2-workloads/default.tfstate", "--format=value(generation)"})
}

// Scenario: Signed in as another identity
func TestSignedInAsAnotherIdentity(t *testing.T) {
	for name, acct := range map[string]string{
		"read-write account": "tackler-resman-rw@example-seed.iam.gserviceaccount.com",
		"no active account":  "",
	} {
		t.Run(name, func(t *testing.T) {
			res := start(t, run{answers: []fakecli.Rule{
				fakecli.Prefix(fakecli.Answer{Stdout: acct}, "gcloud", "auth", "list"),
			}})
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, account)
			if len(res.Calls) != 1 || res.Calls[0].Program != "gcloud" || !reflect.DeepEqual(res.Calls[0].Args, authList) {
				t.Errorf("want only the gcloud auth list call; calls:\n%s", callList(res))
			}
		})
	}
}

// Scenario: The identity can't be used
func TestTheIdentityCantBeUsed(t *testing.T) {
	for name, rule := range map[string]fakecli.Rule{
		"auth list fails":           fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: (gcloud.auth.list) failed\n", Exit: 1}, "gcloud", "auth", "list"),
		"print-access-token fails":  fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: (gcloud.auth.print-access-token) failed\n", Exit: 1}, "gcloud", "auth", "print-access-token"),
		"print-access-token empty":  fakecli.Prefix(fakecli.Answer{Stdout: ""}, "gcloud", "auth", "print-access-token"),
		"print-access-token blanks": fakecli.Prefix(fakecli.Answer{Stdout: "\n"}, "gcloud", "auth", "print-access-token"),
	} {
		t.Run(name, func(t *testing.T) {
			res := start(t, run{answers: []fakecli.Rule{rule}})
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, "read-only identity", "can't be used")
			noTofu(t, res)
		})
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
	shape := func(res clitest.Result) []string {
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

// --- Requirement: Plan reads only its own stage's state, with the key it is given ---

type wantCall struct {
	program string
	args    []string
	dir     string // relative to the working directory; "" when not pinned (gcloud)
}

func exactCalls(t *testing.T, res clitest.Result, want []wantCall) {
	t.Helper()
	ok := len(res.Calls) == len(want)
	for i := 0; ok && i < len(want); i++ {
		c := res.Calls[i]
		if c.Program != want[i].program || !reflect.DeepEqual(c.Args, want[i].args) {
			ok = false
		}
		if want[i].dir != "" && res.Rel(c.Dir) != want[i].dir {
			ok = false
		}
	}
	if !ok {
		var w strings.Builder
		for _, c := range want {
			fmt.Fprintf(&w, "  [%s] %s\n", c.dir, strings.Join(append([]string{c.program}, c.args...), " "))
		}
		t.Errorf("external calls are not exactly the expected ones\ngot:\n%swant:\n%s", callList(res), w.String())
	}
}

var callsWithChanges = []wantCall{
	{"gcloud", authList, ""},
	{"gcloud", describe, ""},
	{"gcloud", printToken, ""},
	{"tofu", tofuInit, stageDir},
	{"tofu", tofuPlan, stageDir},
	{"tofu", tofuShow, stageDir},
}

// Scenario: Exact external calls of a plan with changes
func TestExactExternalCallsOfAPlanWithChanges(t *testing.T) {
	res := start(t, run{})
	exactCalls(t, res, callsWithChanges)
}

// Scenario: Exact external calls of a plan without changes
func TestExactExternalCallsOfAPlanWithoutChanges(t *testing.T) {
	res := start(t, run{answers: []fakecli.Rule{planNoChanges}})
	exactCalls(t, res, callsWithChanges[:5])
	if shows := calls(res, "tofu", "show"); len(shows) != 0 {
		t.Errorf("tofu show called %d times", len(shows))
	}
}

// --- Requirement: Plan creates and changes nothing ---

// Scenario: No lock is taken
func TestNoLockIsTaken(t *testing.T) {
	res := start(t, run{})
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

// stopCauses are runs that stop at each step, for the scenarios about "any run".
var stopCauses = map[string]run{
	"missing setting":   {unset: []string{"STATE_KEY"}},
	"another identity":  {account: "tackler-resman-rw@example-seed.iam.gserviceaccount.com"},
	"identity unusable": {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Exit: 1}, "gcloud", "auth", "print-access-token")}},
	"no state":          {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: stateMissing, Exit: 1}, "gcloud", "storage", "objects", "describe")}},
	"state unreadable":  {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: HTTPError 403: forbidden\n", Exit: 1}, "gcloud", "storage", "objects", "describe")}},
	"init fails":        {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: backend\n", Exit: 1}, "tofu", "init")}},
	"plan fails":        {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: 1}, "tofu", "plan")}},
	"show fails":        {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: show\n", Exit: 1}, "tofu", "show")}},
}

// Scenario: No writing command is called
func TestNoWritingCommandIsCalled(t *testing.T) {
	runs := map[string]run{
		"with changes":    {},
		"without changes": {answers: []fakecli.Rule{planNoChanges}},
	}
	for name, r := range stopCauses {
		runs["stopped: "+name] = r
	}
	allowed := map[string][][]string{
		"gcloud": {{"auth", "list"}, {"storage", "objects", "describe"}, {"auth", "print-access-token"}},
		"tofu":   {{"init"}, {"plan"}, {"show"}},
	}
	for name, r := range runs {
		t.Run(name, func(t *testing.T) {
			res := start(t, r)
			for _, c := range res.Calls {
				ok := false
				for _, prefix := range allowed[c.Program] {
					ok = ok || c.Is(c.Program, prefix...)
				}
				if !ok {
					t.Errorf("call not allowed: %s", c.Line())
				}
			}
		})
	}
}

// --- Requirement: The state and the saved plan are encrypted with the stage's key ---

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
	res := start(t, run{unset: []string{"STATE_KEY"}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "STATE_KEY")
	noExternalCalls(t, res)
}

// --- Requirement: A stage with no state is not planned ---

// Scenario: The stage has no state yet
func TestTheStageHasNoStateYet(t *testing.T) {
	res := start(t, run{answers: []fakecli.Rule{
		fakecli.Exact(fakecli.Answer{Stderr: stateMissing, Exit: 1}, "gcloud", describe...),
	}})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "stage 1-resman has no state yet", "needs an approved run that reads the live objects")
	if n := len(calls(res, "gcloud", printToken...)); n != 0 {
		t.Errorf("gcloud auth print-access-token called %d times", n)
	}
	noTofu(t, res)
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

// --- Requirement: A plan that can't be trusted stops with its cause and no result ---

// Scenario: The state can't be read
func TestTheStateCantBeRead(t *testing.T) {
	for name, answer := range map[string]fakecli.Answer{
		"403":        {Stderr: "ERROR: (gcloud.storage.objects.describe) HTTPError 403: forbidden\n", Exit: 1},
		"not number": {Stdout: "not-a-number\n"},
		"empty":      {Stdout: ""},
	} {
		t.Run(name, func(t *testing.T) {
			res := start(t, run{answers: []fakecli.Rule{fakecli.Prefix(answer, "gcloud", "storage", "objects", "describe")}})
			msg := stopped(t, res, savedPlan)
			mentions(t, msg, "can't read the state of stage 1-resman")
			if n := len(calls(res, "gcloud", printToken...)); n != 0 {
				t.Errorf("gcloud auth print-access-token called %d times", n)
			}
			noTofu(t, res)
		})
	}
}

// Scenario: OpenTofu init fails
func TestOpenTofuInitFails(t *testing.T) {
	res := start(t, run{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: backend\n", Exit: 1}, "tofu", "init")}})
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
			res := start(t, run{answers: []fakecli.Rule{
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
			res := start(t, run{answers: []fakecli.Rule{fakecli.Prefix(answer, "tofu", "show")}})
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
	for name, r := range stopCauses {
		t.Run(name, func(t *testing.T) {
			// The earlier plan is there before the run; tofu plan here writes none of its own.
			r.files = map[string]string{savedPlan: "earlier"}
			r.answers = append([]fakecli.Rule(nil), r.answers...)
			if name != "plan fails" {
				r.answers = append(r.answers, fakecli.Prefix(fakecli.Answer{Stdout: planStdout, Exit: 2}, "tofu", "plan"))
			}
			res := start(t, r)
			if res.Code != 1 {
				t.Errorf("exit code = %d, want 1 (stopped)", res.Code)
			}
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
		"all settings missing":   {unset: []string{"SEED_PROJECT", "STATE_BUCKET", "STATE_KEY", "GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"}},
		"malformed settings":     {env: map[string]string{"SEED_PROJECT": "Example Seed", "STATE_BUCKET": "gs://example-state", "STATE_KEY": "example-key"}},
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
