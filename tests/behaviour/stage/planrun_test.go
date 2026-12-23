// Behaviour tests for `stage plan-run`, one per scenario of the plan-run spec
// (openspec/specs/plan-run/spec.md, as changed by
// openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/plan-run/spec.md; the scenarios of
// openspec/changes/seal-the-plan are in seal_test.go). They call stage.Main in-process, with the
// in-process fake gcloud and tofu, and check outcomes: which stages were planned, with whose
// access (access_test.go), the exit status, messages, results and saved plans.
package behaviour_test

import (
	"fmt"
	"strings"
	"testing"

	cmdrun "github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// The run's number in a valid run, from change seal-the-plan on, and the git trees of a valid
// run's checkout and of another one (change bind-plan-to-tree).
const (
	runID     = "555"
	tree      = "bbbbccccddddeeeeffff00001111222233334444"
	otherTree = "2222333344445555666677778888999900001111"
)

// treeIs answers git's read of the checkout's tree.
func treeIs(sha string) fakecli.Rule {
	return fakecli.Exact(fakecli.Answer{Stdout: sha + "\n"}, "git", "rev-parse", "--verify", "HEAD^{tree}")
}

// gitCheckout is a runner in a checkout with the git tree sha: it answers git's read of it only.
func gitCheckout(t *testing.T, sha string) cmdrun.Runner {
	fake := fakecli.InProcess(t)
	fake.Answer(t, treeIs(sha))
	return fake.Runner()
}

// noTree is git failing to read it.
var noTree = fakecli.Prefix(fakecli.Answer{Stderr: "fatal: not a git repository\n", Exit: 128}, "git")

// runGeneration is stage s's state generation in a valid run: 170000000000000<n+1>, and
// 1700000000000002 for 2-project-factory (stage 1's, before stage 1 folded into stage 0).
func runGeneration(s roStage) string {
	if s.tag == "pf" {
		return "1700000000000002"
	}
	return fmt.Sprintf("170000000000000%d", s.n+1)
}

// planRun describes one run: a valid run of `stage plan-run` unless changed.
type planRun struct {
	args    []string // default: plan-run
	changes string   // the stage whose plan has changes; "" for none
	show    string   // tofu show's output for that stage; default: changes in labels and repos
	missing []string // stage directories not created
	env     map[string]string
	unset   []string
	files   map[string]string // added to (or replacing) the valid files (appFiles)
	remove  []string          // files of the valid run left out
	output  string
	summary string
	answers []fakecli.Rule // tried before the defaults
	// fallback are tried after the defaults (change sealed-untaint: the untainted copy).
	fallback []fakecli.Rule
	// observe, when set, is told of each program call before the fake answers it.
	observe func(cmdrun.Command)
	// init, when set, makes `tofu init` leave a dependency lock and a provider binary in each
	// stage, and the saved plan name its stage (seal_test.go).
	init *initFiles
}

// runShow is the default show output of a stage with changes: modules labels and repos.
var runShow = showJSON(moduleChanges, false)

func runRules(r planRun) []fakecli.Rule {
	show := r.show
	if show == "" {
		show = runShow
	}
	rules := []fakecli.Rule{listing(validRing()), versionsEnabled, bucketListing, treeIs(tree)}
	for _, s := range roStages {
		saved := map[string]string{"plan.tfplan": "saved"}
		var left map[string]string
		if r.init != nil {
			saved, left = r.init.files(s)
		}
		plan := fakecli.Answer{Stdout: noChangesOut, Files: saved}
		if s.name == r.changes {
			plan = fakecli.Answer{Stdout: planStdout, Exit: 2, Files: saved}
		}
		rules = append(rules,
			fakecli.Prefix(fakecli.Answer{Stdout: runGeneration(s) + "\n"}, "gcloud", "storage", "objects", "describe", s.object()),
			fakecli.Prefix(fakecli.Answer{Stdout: initStdout, Files: left}, "tofu", "init").In(s.dir()),
			fakecli.Prefix(plan, "tofu", "plan").In(s.dir()),
			fakecli.Prefix(fakecli.Answer{Stdout: show}, "tofu", "show").In(s.dir()),
		)
	}
	// Stage 0 has handed on: the object exists (change stage-0-hands-on-units).
	rules = append(rules, fakecli.Prefix(fakecli.Answer{Stdout: generation + "\n"}, "gcloud", "storage", "objects", "describe", handedOn))
	return append(rules, accessRules()...)
}

func runEnv() map[string]string {
	env := map[string]string{
		"SEED_PROJECT":  seed,
		"STATE_BUCKET":  bucket,
		"GITHUB_RUN_ID": runID,
		"KEYRING":       keyring,
		// The repository's address (change plan-id-copy-and-apply-link).
		"GITHUB_SERVER_URL": "https://github.com",
		"GITHUB_REPOSITORY": "tunnel49/tackler",
		"GITHUB_REF":        "refs/heads/main",
	}
	return env
}

func startRun(t *testing.T, r planRun) inproc.Result {
	t.Helper()
	if r.args == nil {
		r.args = []string{"plan-run"}
	}
	env := runEnv()
	for k, v := range r.env {
		env[k] = v
	}
	missing := map[string]bool{}
	for _, m := range r.missing {
		missing[m] = true
	}
	var dirs []string
	for _, s := range roStages {
		if !missing[s.dir()] {
			dirs = append(dirs, s.dir())
		}
	}
	files := appFiles(t)
	for k, v := range r.files {
		files[k] = v
	}
	withPlaces(files, dirs...)
	for _, f := range r.remove {
		delete(files, f)
	}
	fake := fakecli.InProcess(t)
	fake.Answer(t, r.answers...)
	fake.Answer(t, runRules(r)...)
	fake.Answer(t, r.fallback...)
	return runStageWith(t, fake, "", r.observe, r.args, inproc.Invocation{
		Env:     env,
		Unset:   r.unset,
		Dirs:    dirs,
		Files:   files,
		Output:  r.output,
		Summary: r.summary,
	})
}

// keyOf is stage s's key in run r: its full name on the key ring (from change
// plan-finds-keys-by-label on, no run has a key setting).
func keyOf(_ planRun, s roStage) string {
	return s.key
}

// runStopped checks "Stops" as the plan-run spec defines it and returns the ::error:: line.
func runStopped(t *testing.T, res inproc.Result) string {
	t.Helper()
	msg := stopped(t, res, "")
	for _, s := range roStages {
		if res.Exists(s.plan()) {
			t.Errorf("%s left behind on a stop", s.plan())
		}
	}
	return msg
}

func succeeded(t *testing.T, res inproc.Result) {
	t.Helper()
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
}

// usesNoStage checks that no stage is used: nothing is run at all.
func usesNoStage(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, s := range roStages {
		notUsed(t, res, s, s.key)
	}
	noExternalCalls(t, res)
}

// headings are the summary's lines that start a section ("## ").
func headings(summary string) []string {
	var out []string
	for _, l := range strings.Split(summary, "\n") {
		if strings.HasPrefix(l, "## ") {
			out = append(out, l)
		}
	}
	return out
}

// inOrder checks that the summary holds the heading lines want, in that order.
func inOrder(t *testing.T, summary string, want ...string) {
	t.Helper()
	got := headings(summary)
	i := 0
	for _, h := range got {
		if i < len(want) && h == want[i] {
			i++
		}
	}
	if i < len(want) {
		t.Errorf("GITHUB_STEP_SUMMARY's sections are %q, want %q in this order\nsummary:\n%s", got, want, summary)
	}
}

// lastSection is the summary from its last "## " line on, or "" if it has none.
func lastSection(summary string) string {
	lines := strings.Split(summary, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(lines[i], "## ") {
			return strings.Join(lines[i:], "\n")
		}
	}
	return ""
}

// sectionFrom is the part of the summary from the line heading on, up to the next "## " line.
func sectionFrom(summary, heading string) string {
	lines := strings.Split(summary, "\n")
	for i, l := range lines {
		if l != heading {
			continue
		}
		j := i + 1
		for j < len(lines) && !strings.HasPrefix(lines[j], "## ") {
			j++
		}
		return strings.Join(lines[i:j], "\n")
	}
	return ""
}

func hasLineStarting(text, prefix string) bool {
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, prefix) {
			return true
		}
	}
	return false
}

var (
	bootstrap = roStages[0]
	factory   = roStages[1]
	workloads = roStages[2]
	weave     = roStages[3]
)

// --- Requirement: Run the Plan with `stage plan-run` ---

// Scenario: A run that finds changes succeeds
func TestARunThatFindsChangesSucceeds(t *testing.T) {
	res := startRun(t, planRun{changes: factory.name})
	succeeded(t, res)
}

// Scenario: A run that finds no changes succeeds
func TestARunThatFindsNoChangesSucceeds(t *testing.T) {
	res := startRun(t, planRun{})
	succeeded(t, res)
}

// Scenario: Wrong arguments to plan-run
func TestWrongArgumentsToPlanRun(t *testing.T) {
	for _, args := range [][]string{
		{"plan-run", "2-project-factory"},
		{"plan-run", "--all"},
		{"plan-run", "-refresh=true"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			res := startRun(t, planRun{args: args})
			if res.Code != 2 {
				t.Errorf("exit code = %d, want 2", res.Code)
			}
			found := false
			for _, l := range strings.Split(res.Stderr, "\n") {
				found = found || strings.TrimSpace(l) == "usage: stage plan-run"
			}
			if !found {
				t.Errorf("stderr has no line `usage: stage plan-run`:\n%s", res.Stderr)
			}
			usesNoStage(t, res)
			if res.Output != "" || res.Summary != "" {
				t.Errorf("results written: GITHUB_OUTPUT %q, GITHUB_STEP_SUMMARY %q", res.Output, res.Summary)
			}
		})
	}
}

// --- Requirement: The run's settings are checked before anything is called ---

// Scenario: Run settings are missing
func TestRunSettingsAreMissing(t *testing.T) {
	res := startRun(t, planRun{unset: []string{"SEED_PROJECT", "GITHUB_OUTPUT"}})
	msg := runStopped(t, res)
	mentions(t, msg, "SEED_PROJECT", "GITHUB_OUTPUT")
	usesNoStage(t, res)
}

// Scenario: A run setting is malformed
func TestARunSettingIsMalformed(t *testing.T) {
	for setting, value := range map[string]string{"STATE_BUCKET": "gs://example-state", "KEYRING": "example-ring"} {
		t.Run(setting, func(t *testing.T) {
			res := startRun(t, planRun{env: map[string]string{setting: value}})
			msg := runStopped(t, res)
			mentions(t, msg, setting)
			usesNoStage(t, res)
		})
	}
}

// Scenario: The key ring is missing
func TestTheKeyRingIsMissing(t *testing.T) {
	res := startRun(t, planRun{unset: []string{"KEYRING"}})
	msg := runStopped(t, res)
	mentions(t, msg, "KEYRING")
	usesNoStage(t, res)
}

// --- Requirement: Stages are planned in order and the run stops at the first with changes ---

// Scenario: Planning stops at the first stage with changes
func TestPlanningStopsAtTheFirstStageWithChanges(t *testing.T) {
	r := planRun{changes: factory.name}
	res := startRun(t, r)
	succeeded(t, res)
	wantPlanned(t, res, bootstrap.name, factory.name)
	notUsed(t, res, workloads, keyOf(r, workloads))
}

// Scenario: All stages are planned when none has changes
func TestAllStagesArePlannedWhenNoneHasChanges(t *testing.T) {
	res := startRun(t, planRun{})
	succeeded(t, res)
	wantPlanned(t, res, bootstrap.name, factory.name, workloads.name, weave.name)
}

// Scenario: Each stage is planned with its own key
func TestEachStageIsPlannedWithItsOwnKey(t *testing.T) {
	res := startRun(t, planRun{})
	succeeded(t, res)
	for _, s := range roStages {
		want := strings.Replace(encryption, stateKey, s.key, 1)
		tofus := tofuIn(res, s)
		if len(tofus) == 0 {
			t.Errorf("no tofu call in %s", s.dir())
		}
		for _, c := range tofus {
			values := c.Lookup("TF_ENCRYPTION")
			if len(values) != 1 || strings.TrimSuffix(values[0], "\n") != want {
				t.Errorf("%s in %s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), s.dir(), values, s.key)
			}
			for _, o := range roStages {
				if o.name == s.name {
					continue
				}
				for _, kv := range c.Env {
					if strings.Contains(kv, o.key) {
						name, _, _ := strings.Cut(kv, "=")
						t.Errorf("%s in %s sees stage %s's key (in %s)", c.Line(), s.dir(), o.name, name)
					}
				}
			}
			// Only stage 0 is given the inputs state_keys and app_keys, as stage-plan gives them.
			if s.name == bootstrap.name {
				keyInput(t, c, "state_keys", wantStateKeys)
				keyInput(t, c, "app_keys", wantAppKeys)
			} else {
				noKeyInputs(t, c)
			}
		}
	}
}

// Scenario: The stopping stage keeps its saved plan and no other does
func TestTheStoppingStageKeepsItsSavedPlanAndNoOtherDoes(t *testing.T) {
	res := startRun(t, planRun{
		changes: factory.name,
		files:   map[string]string{bootstrap.plan(): "earlier", workloads.plan(): "earlier"},
	})
	succeeded(t, res)
	if !res.Exists(factory.plan()) {
		t.Errorf("%s does not exist afterwards", factory.plan())
	}
	for _, p := range []string{bootstrap.plan(), workloads.plan()} {
		if res.Exists(p) {
			t.Errorf("%s exists afterwards", p)
		}
	}
}

// Scenario: Stage 2 is planned from its state alone
func TestStage2IsPlannedFromItsStateAlone(t *testing.T) {
	secrets := map[string]string{
		"TF_VAR_token_repos": "ghs_example",
		"GITHUB_TOKEN":       "ghs_ambient",
	}
	res := startRun(t, planRun{changes: workloads.name, env: secrets})
	succeeded(t, res)
	wantPlanned(t, res, bootstrap.name, factory.name, workloads.name)
	tofus := tofuIn(res, workloads)
	if len(tofus) == 0 {
		t.Fatalf("no tofu call in %s; calls:\n%s", workloads.dir(), callList(res))
	}
	for _, c := range tofus {
		placeholdersSet(t, c)
	}
	for _, c := range calls(res, "tofu") {
		for _, secret := range secrets {
			if where := reachesTofu(c, secret); where != "" {
				t.Errorf("%s in %s: %s reaches OpenTofu (in %s)", c.Line(), res.Rel(c.Dir), secret, where)
			}
		}
	}
}

// --- Requirement: Each stage is planned with only its own read-only access ---

// Scenario: Each stage is planned with only that stage's read-only access
func TestEachStageIsPlannedWithOnlyThatStagesReadOnlyAccess(t *testing.T) {
	res := startRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	plannedWithOnly(t, res, bootstrap)
	plannedWithOnly(t, res, factory)
}

// Scenario: A later stage's access is not used before that stage is reached
func TestALaterStagesAccessIsNotUsedBeforeThatStageIsReached(t *testing.T) {
	res := startRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	lastPlan0 := -1
	for i, c := range res.Calls {
		if c.Is("tofu", "plan") && res.Rel(c.Dir) == bootstrap.dir() {
			lastPlan0 = i
		}
	}
	if lastPlan0 < 0 {
		t.Fatalf("stage %s was not planned; calls:\n%s", bootstrap.name, callList(res))
	}
	if i := obtainedAt(res, factory); i < 0 {
		t.Errorf("stage %s's access was never obtained; calls:\n%s", factory.name, callList(res))
	} else if i < lastPlan0 {
		t.Errorf("stage %s's access was obtained (%s) before stage %s was planned; calls:\n%s", factory.name, res.Calls[i].Line(), bootstrap.name, callList(res))
	}
	if i := obtainedAt(res, workloads); i >= 0 {
		t.Errorf("stage %s's access was obtained: %s", workloads.name, res.Calls[i].Line())
	}
}

// Scenario: The job's sign-in is left as it was
func TestTheJobsSignInIsLeftAsItWas(t *testing.T) {
	runs := map[string]struct {
		r     planRun
		valid bool
	}{
		"valid, changes at 2-project-factory": {planRun{changes: factory.name}, true},
		"valid, no changes":                   {planRun{}, true},
		"stopped: missing setting":            {planRun{unset: []string{"SEED_PROJECT"}}, false},
		"stopped: access refused":             {planRun{answers: []fakecli.Rule{refuse(factory.account, false)}}, false},
		"stopped: key missing":                {planRun{answers: []fakecli.Rule{listing(ringWithout("state-2-project-factory"))}}, false},
		"stopped: plan fails":                 {planRun{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: 1}, "tofu", "plan").In(factory.dir())}}, false},
		"stopped: missing directory":          {planRun{missing: []string{workloads.dir()}}, false},
	}
	for name, c := range runs {
		t.Run(name, func(t *testing.T) {
			sc := newScratch(t)
			r := c.r
			r.env = sc.env(r.env)
			res := startRun(t, r)
			if c.valid {
				succeeded(t, res)
				tofuCalls(t, res)
			} else if res.Code != 1 {
				t.Errorf("exit code = %d, want 1 (stopped)\nstderr:\n%s", res.Code, res.Stderr)
			}
			onlyReads(t, res)
			sc.noFileWritten(t, res, nil)
		})
	}
}

// Scenario: The job's own credentials don't reach OpenTofu
func TestTheJobsOwnCredentialsDontReachOpenTofu(t *testing.T) {
	signIn := map[string]string{
		"GOOGLE_APPLICATION_CREDENTIALS":         "/tmp/job-creds.json",
		"GOOGLE_GHA_CREDS_PATH":                  "/tmp/job-creds.json",
		"CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE": "/tmp/job-creds.json",
		"ACTIONS_ID_TOKEN_REQUEST_URL":           "https://token.example/request",
		"ACTIONS_ID_TOKEN_REQUEST_TOKEN":         "example-request-token",
	}
	res := startRun(t, planRun{env: signIn})
	succeeded(t, res)
	wantPlanned(t, res, bootstrap.name, factory.name, workloads.name, weave.name)
	for _, c := range calls(res, "tofu") {
		for _, secret := range []string{"job-creds.json", "token.example", "example-request-token"} {
			if where := reachesTofu(c, secret); where != "" {
				t.Errorf("%s in %s: %s reaches OpenTofu (in %s)", c.Line(), res.Rel(c.Dir), secret, where)
			}
		}
	}
}

// Scenario: A stage's read-only access can't be obtained
func TestAStagesReadOnlyAccessCantBeObtained(t *testing.T) {
	for name, empty := range map[string]bool{"refused": false, "no credential": true} {
		t.Run(name, func(t *testing.T) {
			r := planRun{answers: []fakecli.Rule{refuse(factory.account, empty)}}
			res := startRun(t, r)
			msg := runStopped(t, res)
			mentions(t, msg, "can't act as "+factory.account)
			wantPlanned(t, res, bootstrap.name)
			if reads := stateReads(res, factory); len(reads) != 0 {
				t.Errorf("stage %s's state is read: %s", factory.name, reads[0].Line())
			}
			if tofus := tofuIn(res, factory); len(tofus) != 0 {
				t.Errorf("OpenTofu is run in %s: %s", factory.dir(), tofus[0].Line())
			}
			notUsed(t, res, workloads, keyOf(r, workloads))
		})
	}
}

// --- Requirement: A later stage is not used before it is reached
// (openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/plan-run/spec.md, replacing "A later stage
// needs nothing before it is reached") ---

// notReached checks that stage s was not used: its read-only access was not obtained, its
// state not read, OpenTofu not run in its directory, and no tofu call's encryption uses its key.
func notReached(t *testing.T, res inproc.Result, s roStage) {
	t.Helper()
	if i := obtainedAt(res, s); i >= 0 {
		t.Errorf("stage %s's read-only access is obtained: %s", s.name, res.Calls[i].Line())
	}
	if reads := stateReads(res, s); len(reads) != 0 {
		t.Errorf("stage %s's state is read: %s", s.name, reads[0].Line())
	}
	for _, c := range res.Calls {
		if rel := res.Rel(c.Dir); rel == s.dir() || strings.HasPrefix(rel, s.dir()+"/") {
			t.Errorf("stage %s is used: %s runs in %s", s.name, c.Line(), rel)
		}
	}
	for _, c := range calls(res, "tofu") {
		for _, v := range c.Lookup("TF_ENCRYPTION") {
			if strings.Contains(v, s.key) {
				t.Errorf("%s in %s: its encryption uses stage %s's key %s", c.Line(), res.Rel(c.Dir), s.name, s.key)
			}
		}
	}
}

// Scenario: Bootstrapping, stage 0 has changes and the later stages don't exist yet
func TestBootstrappingStage0HasChangesAndTheLaterStagesDontExistYet(t *testing.T) {
	res := startRun(t, planRun{
		changes: bootstrap.name,
		missing: []string{factory.dir(), workloads.dir()},
	})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	wantPlanned(t, res, bootstrap.name)
	notReached(t, res, factory)
	notReached(t, res, workloads)
}

// Scenario: A key is missing from the ring
func TestAKeyIsMissingFromTheRing(t *testing.T) {
	r := planRun{answers: []fakecli.Rule{listing(ringWithout("app-planning"))}}
	res := startRun(t, r)
	msg := runStopped(t, res)
	mentions(t, msg, "tackler-role=app-planning")
	wantPlanned(t, res)
	if i := obtainedAt(res, bootstrap); i >= 0 {
		t.Errorf("stage %s's read-only access is obtained: %s", bootstrap.name, res.Calls[i].Line())
	}
	notUsed(t, res, factory, keyOf(r, factory))
	notUsed(t, res, workloads, keyOf(r, workloads))
}

// Scenario: A later stage's key is not on the ring yet
// (openspec/changes/stage0-names-new-state-keys/specs/plan-run/spec.md)
func TestALaterStagesKeyIsNotOnTheRingYet(t *testing.T) {
	ring := []fakecli.Rule{listing(ringWithout("state-2-github"))}
	t.Run("no stage has changes", func(t *testing.T) {
		res := startRun(t, planRun{answers: ring})
		msg := runStopped(t, res)
		mentions(t, msg, "tackler-role=state-2-github")
		wantPlanned(t, res, bootstrap.name, factory.name)
		if i := obtainedAt(res, workloads); i >= 0 {
			t.Errorf("stage %s's access is obtained: %s", workloads.name, res.Calls[i].Line())
		}
		if reads := stateReads(res, workloads); len(reads) != 0 {
			t.Errorf("stage %s's state is read: %s", workloads.name, reads[0].Line())
		}
	})
	t.Run("stage 0 has changes", func(t *testing.T) {
		r := planRun{changes: bootstrap.name, answers: ring}
		res := startRun(t, r)
		if res.Code != 0 {
			t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
		}
		wantPlanned(t, res, bootstrap.name)
		notUsed(t, res, factory, keyOf(r, factory))
		notReached(t, res, workloads)
	})
}

// Scenario: A key is doubled on the ring
func TestAKeyIsDoubledOnTheRing(t *testing.T) {
	r := planRun{answers: []fakecli.Rule{listing(append(validRing(), ringKey{"key-pfb", "state-2-project-factory"}))}}
	res := startRun(t, r)
	msg := runStopped(t, res)
	mentions(t, msg, "2 keys labelled tackler-role=state-2-project-factory")
	wantPlanned(t, res)
	notUsed(t, res, factory, keyOf(r, factory))
	notUsed(t, res, workloads, keyOf(r, workloads))
}

// Scenario: A reached stage's directory is missing
func TestAReachedStagesDirectoryIsMissing(t *testing.T) {
	r := planRun{missing: []string{workloads.dir()}}
	res := startRun(t, r)
	msg := runStopped(t, res)
	mentions(t, msg, "unknown stage 2-github")
	wantPlanned(t, res, bootstrap.name, factory.name)
	if i := obtainedAt(res, workloads); i >= 0 {
		t.Errorf("stage %s's access is obtained: %s", workloads.name, res.Calls[i].Line())
	}
	if reads := stateReads(res, workloads); len(reads) != 0 {
		t.Errorf("stage %s's state is read: %s", workloads.name, reads[0].Line())
	}
	notUsed(t, res, workloads, keyOf(r, workloads))
}

// --- Requirement: A stage that can't be planned fails the run ---

// Scenario: A stage's plan fails
func TestAStagesPlanFails(t *testing.T) {
	r := planRun{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: 1, Files: map[string]string{"plan.tfplan": "saved"}}, "tofu", "plan").In(factory.dir()),
	}}
	res := startRun(t, r)
	msg := runStopped(t, res)
	mentions(t, msg, "tofu plan failed for stage 2-project-factory")
	notUsed(t, res, workloads, keyOf(r, workloads))
}

// Scenario: A reached stage has no state
func TestAReachedStageHasNoState(t *testing.T) {
	missing := "ERROR: (gcloud.storage.objects.describe) The following URLs matched no objects or files:\n-" + factory.object() + "\n"
	r := planRun{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: missing, Exit: 1}, "gcloud", "storage", "objects", "describe", factory.object()),
	}}
	res := startRun(t, r)
	msg := runStopped(t, res)
	mentions(t, msg, "stage 2-project-factory has no state yet")
	wantPlanned(t, res, bootstrap.name)
	if tofus := tofuIn(res, factory); len(tofus) != 0 {
		t.Errorf("OpenTofu is run in %s: %s", factory.dir(), tofus[0].Line())
	}
	notUsed(t, res, workloads, keyOf(r, workloads))
}

// Scenario: The first stage can't be planned
func TestTheFirstStageCantBePlanned(t *testing.T) {
	r := planRun{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: backend\n", Exit: 1}, "tofu", "init").In(bootstrap.dir()),
	}}
	res := startRun(t, r)
	msg := runStopped(t, res)
	mentions(t, msg, "tofu init failed for stage 0-org-setup")
	notUsed(t, res, factory, keyOf(r, factory))
	notUsed(t, res, workloads, keyOf(r, workloads))
}

// --- Requirement: The run reports at most one stage to apply ---

// Scenario: Outputs of a run that stops at a stage
func TestOutputsOfARunThatStopsAtAStage(t *testing.T) {
	res := startRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "stage=2-project-factory", "changes=true", "modules=labels,repos", "state-generation=1700000000000002")
}

// Scenario: Outputs of a run with nothing to apply
func TestOutputsOfARunWithNothingToApply(t *testing.T) {
	res := startRun(t, planRun{})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "stage=", "changes=false", "modules=", "state-generation=")
}

// Scenario: Run outputs are appended, not overwritten
func TestRunOutputsAreAppendedNotOverwritten(t *testing.T) {
	earlierOutput := "earlier=kept\n"
	earlierSummary := "## Earlier step\n\nkept\n"
	res := startRun(t, planRun{changes: factory.name, output: earlierOutput, summary: earlierSummary})
	succeeded(t, res)
	if !strings.HasPrefix(res.Output, earlierOutput) {
		t.Errorf("GITHUB_OUTPUT lost its earlier text:\n%s", res.Output)
	} else if rest := strings.TrimPrefix(res.Output, earlierOutput); !hasLine(rest, "stage=2-project-factory") {
		t.Errorf("the run's outputs do not follow the earlier text:\n%s", res.Output)
	}
	if !strings.HasPrefix(res.Summary, earlierSummary) {
		t.Errorf("GITHUB_STEP_SUMMARY lost its earlier text:\n%s", res.Summary)
	} else if rest := strings.TrimPrefix(res.Summary, earlierSummary); !hasLine(rest, "## Stage 0-org-setup") {
		t.Errorf("the run's summary does not follow the earlier text:\n%s", res.Summary)
	}
}

// --- Requirement: The run page says what was planned and what comes next ---

// Scenario: The run page of a run that stops at the project factory stage
func TestTheRunPageOfARunThatStopsAtTheProjectFactoryStage(t *testing.T) {
	res := startRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	inOrder(t, res.Summary, "## Stage 0-org-setup", "## Stage 2-project-factory", "## Stage to apply: 2-project-factory")
	apply := sectionFrom(res.Summary, "## Stage to apply: 2-project-factory")
	line := "Not planned: 2-github, 3-weave. The next Plan run plans them, after 2-project-factory is applied."
	if !hasLine(apply, line) {
		t.Errorf("the section on the stage to apply has no line %q:\n%s", line, apply)
	}
	if hasLine(res.Summary, "## Stage 2-github") {
		t.Errorf("GITHUB_STEP_SUMMARY has a section on 2-github:\n%s", res.Summary)
	}
	if hasLineStarting(res.Summary, "Modules that need write access at Apply") {
		t.Errorf("GITHUB_STEP_SUMMARY names modules that need write access:\n%s", res.Summary)
	}
}

// Scenario: The run page of a run that stops at stage 0
func TestTheRunPageOfARunThatStopsAtStage0(t *testing.T) {
	res := startRun(t, planRun{changes: bootstrap.name})
	succeeded(t, res)
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, "## Stage to apply: 0-org-setup\n") && last != "## Stage to apply: 0-org-setup" {
		t.Errorf("the last section does not start with `## Stage to apply: 0-org-setup`:\n%s", res.Summary)
	}
	line := "Not planned: 2-project-factory, 2-github, 3-weave. The next Plan run plans them, after 0-org-setup is applied."
	if !hasLine(last, line) {
		t.Errorf("the last section has no line %q:\n%s", line, last)
	}
}

// Scenario: The run page when stage 2 is to apply
func TestTheRunPageWhenStage2IsToApply(t *testing.T) {
	show := showJSON([]change{{"module.repos", []string{"create"}}, {"module.labels", []string{"update"}}}, false)
	res := startRun(t, planRun{changes: workloads.name, show: show})
	succeeded(t, res)
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, "## Stage to apply: 2-github\n") {
		t.Errorf("the last section does not start with `## Stage to apply: 2-github`:\n%s", res.Summary)
	}
	if line := "Modules that need write access at Apply: labels, repos"; !hasLine(last, line) {
		t.Errorf("the last section has no line %q:\n%s", line, last)
	}
	if line := "Not planned: 3-weave. The next Plan run plans them, after 2-github is applied."; !hasLine(last, line) {
		t.Errorf("the last section has no line %q:\n%s", line, last)
	}
}

// Scenario: The run page when the last stage is to apply
func TestTheRunPageWhenTheLastStageIsToApply(t *testing.T) {
	res := startRun(t, planRun{changes: weave.name})
	succeeded(t, res)
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, "## Stage to apply: 3-weave\n") {
		t.Errorf("the last section does not start with `## Stage to apply: 3-weave`:\n%s", res.Summary)
	}
	for _, start := range []string{"Not planned", "Modules that need write access"} {
		if hasLineStarting(last, start) {
			t.Errorf("the last section has a line starting with `%s`:\n%s", start, last)
		}
	}
}

// Scenario: The run page when stage 2 is to apply with changes outside any module
func TestTheRunPageWhenStage2IsToApplyWithChangesOutsideAnyModule(t *testing.T) {
	for name, show := range map[string]string{
		"empty module address": showJSON([]change{{"", []string{"update"}}}, false),
		"only output changes":  showJSON([]change{{"module.planning", []string{"no-op"}}}, true),
	} {
		t.Run(name, func(t *testing.T) {
			res := startRun(t, planRun{changes: workloads.name, show: show})
			succeeded(t, res)
			last := lastSection(res.Summary)
			if line := "Modules that need write access at Apply: none"; !hasLine(last, line) {
				t.Errorf("the last section has no line %q:\n%s", line, res.Summary)
			}
		})
	}
}

// Scenario: The run page when nothing changed
func TestTheRunPageWhenNothingChanged(t *testing.T) {
	res := startRun(t, planRun{})
	succeeded(t, res)
	inOrder(t, res.Summary, "## Stage 0-org-setup", "## Stage 2-project-factory", "## Stage 2-github", "## Stage 3-weave", "## Nothing to apply")
	if sec := sectionFrom(res.Summary, "## Nothing to apply"); !hasLine(sec, "No stage has changes.") {
		t.Errorf("the section `## Nothing to apply` has no line `No stage has changes.`:\n%s", res.Summary)
	}
}

// The function name avoids the word itself: t.TempDir paths, which hold the test name, could
// otherwise show up in a message and fail the check for the wrong reason.
//
// Scenario: No "root" on the run page
func TestPeopleReadStageOnTheRunPage(t *testing.T) {
	// Each run with the exit code it must end with, so the check below is about that run.
	type tc struct {
		r    planRun
		code int
	}
	runs := map[string]tc{
		"changes at 0-org-setup":               {planRun{changes: bootstrap.name}, 0},
		"changes at 2-project-factory":         {planRun{changes: factory.name}, 0},
		"changes at 2-github":                  {planRun{changes: workloads.name}, 0},
		"changes outside any module":           {planRun{changes: workloads.name, show: showJSON([]change{{"", []string{"update"}}}, false)}, 0},
		"no changes":                           {planRun{}, 0},
		"wrong arguments":                      {planRun{args: []string{"plan-run", "--all"}}, 2},
		"run settings missing":                 {planRun{unset: []string{"SEED_PROJECT", "STATE_BUCKET", "GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"}}, 1},
		"run setting malformed":                {planRun{env: map[string]string{"STATE_BUCKET": "gs://example-state"}}, 1},
		"access refused":                       {planRun{answers: []fakecli.Rule{refuse(factory.account, false)}}, 1},
		"key ring malformed":                   {planRun{env: map[string]string{"KEYRING": "example-ring"}}, 1},
		"key missing":                          {planRun{answers: []fakecli.Rule{listing(ringWithout("state-2-project-factory"))}}, 1},
		"key doubled":                          {planRun{answers: []fakecli.Rule{listing(append(validRing(), ringKey{"key-pfb", "state-2-project-factory"}))}}, 1},
		"ring can't be listed":                 {planRun{answers: []fakecli.Rule{listRefused}}, 1},
		"directory missing":                    {planRun{missing: []string{workloads.dir()}}, 1},
		"bootstrapping":                        {planRun{changes: bootstrap.name, missing: []string{factory.dir(), workloads.dir()}}, 0},
		"plan fails":                           {planRun{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: 1}, "tofu", "plan").In(factory.dir())}}, 1},
		"init fails":                           {planRun{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "Error: backend\n", Exit: 1}, "tofu", "init").In(bootstrap.dir())}}, 1},
		"no state":                             {planRun{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: stateMissing, Exit: 1}, "gcloud", "storage", "objects", "describe", factory.object())}}, 1},
		"main's selection settings":            {planRun{changes: factory.name, env: map[string]string{"ROOTS": "2-github", "STAGES": "2-github"}}, 0},
		"state of 2-project-factory not a gen": {planRun{answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: "x\n"}, "gcloud", "storage", "objects", "describe", factory.object())}}, 1},
	}
	for name, c := range runs {
		t.Run(name, func(t *testing.T) {
			res := startRun(t, c.r)
			if res.Code != c.code {
				t.Errorf("exit code = %d, want %d (the run this case describes)\nstderr:\n%s", res.Code, c.code, res.Stderr)
			}
			for what, text := range map[string]string{
				"stdout": res.Stdout, "stderr": res.Stderr,
				"GITHUB_OUTPUT": res.Output, "GITHUB_STEP_SUMMARY": res.Summary,
			} {
				if strings.Contains(strings.ToLower(text), "root") {
					t.Errorf("%s contains \"root\":\n%s", what, text)
				}
				for _, s := range []string{"Roots to plan", "Changes made outside Tackler"} {
					if strings.Contains(text, s) {
						t.Errorf("%s contains %q:\n%s", what, s, text)
					}
				}
			}
		})
	}
}

// --- Requirement: No setting changes which stages are planned or how ---

// outcome is what a run did, as far as the spec states it: which stages were planned in which
// order, with whose access and which key, and its results.
func outcome(res inproc.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "exit %d\n", res.Code)
	for _, c := range res.Calls {
		switch c.Program {
		case "tofu":
			tok, _ := c.Getenv("GOOGLE_OAUTH_ACCESS_TOKEN")
			enc, _ := c.Getenv("TF_ENCRYPTION")
			key := ""
			for _, s := range roStages {
				if strings.Contains(enc, s.key) {
					key += s.key + " "
				}
			}
			fmt.Fprintf(&b, "[%s] tofu %s token=%s keys=%s\n", res.Rel(c.Dir), c.Args[0], tok, key)
		case "gcloud":
			var as []string
			for _, s := range roStages {
				if names(c, s.account) {
					as = append(as, s.account)
				}
				if names(c, s.object()) {
					as = append(as, "reads "+s.object())
				}
			}
			fmt.Fprintf(&b, "gcloud %s\n", strings.Join(as, " "))
		}
	}
	fmt.Fprintf(&b, "GITHUB_OUTPUT:\n%s\nGITHUB_STEP_SUMMARY:\n%s\n", res.Output, res.Summary)
	return b.String()
}

// Scenario: Main's selection and refresh settings have no effect
func TestMainsSelectionAndRefreshSettingsHaveNoEffect(t *testing.T) {
	without := startRun(t, planRun{changes: factory.name})
	// The run without them must be a valid run, or comparing proves nothing.
	succeeded(t, without)
	wantPlanned(t, without, bootstrap.name, factory.name)
	with := startRun(t, planRun{changes: factory.name, env: map[string]string{
		"ROOTS":     "2-github",
		"STAGES":    "2-github",
		"REFRESH":   "full",
		"IDENTITY":  "rw",
		"STATE_KEY": "projects/x/locations/y/keyRings/z/cryptoKeys/other",
	}})
	if a, b := outcome(without), outcome(with); a != b {
		t.Errorf("the run's outcome differs\nwithout:\n%s\nwith ROOTS, STAGES, REFRESH, IDENTITY and STATE_KEY:\n%s", a, b)
	}
	for _, c := range calls(with, "tofu") {
		if where := reachesTofu(c, "cryptoKeys/other"); where != "" {
			t.Errorf("%s gets the caller's STATE_KEY (in %s)", c.Line(), where)
		}
	}
}
