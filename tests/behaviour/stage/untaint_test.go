// Behaviour tests for the Plan side of change sealed-untaint
// (openspec/specs/stage-untaint/spec.md): `stage plan-run` given a stage
// to untaint in (UNTAINT_STAGE) and the objects' addresses (UNTAINT), as design.md (Decision 3)
// names them. They call stage.Main in-process with the in-process fakes, as planrun_test.go does.
package behaviour_test

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	cmdrun "github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// The untaint inputs' settings (design.md, Decision 3).
const (
	untaintStage = "UNTAINT_STAGE"
	untaintList  = "UNTAINT"
)

// comparableCalls are a run's calls as text that doesn't depend on where the run was made: the
// program, its arguments, the directory and the sorted environment, with the run's temporary
// directory replaced and the untaint inputs themselves left out.
func comparableCalls(res inproc.Result) []string {
	root := filepath.Dir(res.Dir)
	var out []string
	for _, c := range res.Calls {
		var env []string
		for _, kv := range c.Env {
			name, _, _ := strings.Cut(kv, "=")
			if name == untaintStage || name == untaintList {
				continue
			}
			env = append(env, strings.ReplaceAll(kv, root, "<run>"))
		}
		sort.Strings(env)
		out = append(out, strings.ReplaceAll(res.Rel(c.Dir)+" "+c.Line()+" "+strings.Join(env, " "), root, "<run>"))
	}
	return out
}

// --- Requirement: Plan takes objects to untaint as optional inputs ---

// Scenario: A run without untaint inputs is as before (the three runs agree)
func TestARunWithoutUntaintInputsIsAsBefore(t *testing.T) {
	base := sealRun(t, planRun{changes: factory.name})
	succeeded(t, base)
	// plan-id open of that seal reports untaint= (empty).
	if opened := openSeal(t, base); opened.Code != 0 || !hasLine(opened.Output, "untaint=") {
		t.Errorf("plan-id open: exit %d, GITHUB_OUTPUT %q, want the line untaint=\nstderr:\n%s", opened.Code, opened.Output, opened.Stderr)
	}
	variants := map[string]planRun{
		"both empty":             {env: map[string]string{untaintStage: "", untaintList: ""}},
		"stage none, no address": {env: map[string]string{untaintStage: "none", untaintList: ""}},
	}
	for name, r := range variants {
		t.Run(name, func(t *testing.T) {
			r.changes = factory.name
			res := sealRun(t, r)
			succeeded(t, res)
			if a, b := strings.Join(comparableCalls(base), "\n"), strings.Join(comparableCalls(res), "\n"); a != b {
				t.Errorf("the calls differ from the run without untaint inputs\nwithout:\n%s\nwith:\n%s", a, b)
			}
			if res.Output != base.Output {
				t.Errorf("GITHUB_OUTPUT = %q, want %q (the run without untaint inputs)", res.Output, base.Output)
			}
			if res.Summary != base.Summary {
				t.Errorf("GITHUB_STEP_SUMMARY differs from the run without untaint inputs\nwithout:\n%s\nwith:\n%s", base.Summary, res.Summary)
			}
			want, got := readFiles(t, base.Path(sealed)), readFiles(t, res.Path(sealed))
			if len(want) == 0 || len(got) != len(want) {
				t.Errorf("%s/ holds %d files, want %d (the run without untaint inputs)", sealed, len(got), len(want))
			}
			for f, content := range want {
				if got[f] != content {
					t.Errorf("%s/%s = %q, want %q (the run without untaint inputs)", sealed, f, got[f], content)
				}
			}
		})
	}
}

// The objects of an untaint run's stage 2 state (the spec's conventions).
const (
	serviceAddr = "google_cloud_run_v2_service.tackler"
	bugAddr     = `module.labels.github_label.this["tackler/bug"]`
	projectAddr = `module.unit["weave"].module.project["example"].google_project.this`
)

// stage2Settings are the settings plan-run adds for the repository's own tofu/2-github/.
func stage2Settings() map[string]string {
	return map[string]string{
		"GITHUB_REPOSITORY_OWNER": owner,
		"BILLING_ACCOUNT":         "0A0A0A-1B1B1B-2C2C2C",
		"SEED_PROJECT_NUMBER":     "123456789012",
		"SIGNIN_IMAGE":            digestA,
	}
}

// stateSecret is a value the stage 2 state holds, which Plan must never show.
const stateSecret = "example-state-secret"

// stateEntry is one object of a state as `tofu state pull` prints it.
type stateEntry struct {
	module, typ, name string
	key               any // the instance's index_key: nil, a string or a number
	tainted           bool
}

// stateObjects are the objects of an untaint run's stage 2 state: the service and the label
// tainted, the project not.
var stateObjects = []stateEntry{
	{typ: "google_cloud_run_v2_service", name: "tackler", tainted: true},
	{module: "module.labels", typ: "github_label", name: "this", key: "tackler/bug", tainted: true},
	{module: `module.unit["weave"].module.project["example"]`, typ: "google_project", name: "this"},
}

// pulledState is a state as `tofu state pull` prints it (format version 4), with objs and a
// data source, every object holding stateSecret.
func pulledState(objs []stateEntry) string {
	type instance map[string]any
	type resource map[string]any
	resources := []resource{{
		"mode": "data", "type": "google_storage_bucket_object_content", "name": "handed_on",
		"provider":  `provider["registry.opentofu.org/hashicorp/google"]`,
		"instances": []instance{{"schema_version": 0, "attributes": map[string]any{"content": stateSecret}}},
	}}
	for _, o := range objs {
		in := instance{"schema_version": 0, "attributes": map[string]any{"id": o.name, "description": stateSecret}}
		if o.key != nil {
			in["index_key"] = o.key
		}
		if o.tainted {
			in["status"] = "tainted"
		}
		r := resource{"mode": "managed", "type": o.typ, "name": o.name,
			"provider": `provider["registry.opentofu.org/hashicorp/google"]`, "instances": []instance{in}}
		if o.module != "" {
			r["module"] = o.module
		}
		if o.key != nil {
			r["each"] = "map"
		}
		resources = append(resources, r)
	}
	data, err := json.MarshalIndent(map[string]any{
		"version": 4, "terraform_version": "1.13.11", "serial": 7,
		"lineage": "3f6c2d1e-0000-4000-8000-000000000002", "outputs": map[string]any{}, "resources": resources,
		"check_results": nil,
	}, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// pull answers `tofu state pull` in stage 2 with a state of objs.
func pull(objs []stateEntry) fakecli.Rule {
	return fakecli.Prefix(fakecli.Answer{Stdout: pulledState(objs)}, "tofu", "state", "pull").In(workloads.dir())
}

// copyPlanContent is the saved plan OpenTofu leaves when it plans the untainted copy.
const copyPlanContent = "saved plan of the untainted copy"

// copyRules answer for the untainted copy wherever the command makes it: initialised, given a
// state and planned, with changes when r's changes are in stage 2.
func copyRules(r planRun) []fakecli.Rule {
	copyPlan := fakecli.Answer{Stdout: noChangesOut, Files: map[string]string{"plan.tfplan": copyPlanContent}}
	if r.changes == workloads.name {
		copyPlan = fakecli.Answer{Stdout: planStdout, Exit: 2, Files: map[string]string{"plan.tfplan": copyPlanContent}}
	}
	return []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "state", "push"),
		fakecli.Prefix(copyPlan, "tofu", "plan"),
	}
}

// untaintRun is an untaint run (the spec's conventions) changed by r: the repository's own
// tofu/2-github/ with its settings, and the untaint inputs stage and addresses; r's env
// wins, so a test can unset or change them.
func untaintRun(t *testing.T, r planRun, stage, addresses string) inproc.Result {
	t.Helper()
	env := stage2Settings()
	env[untaintStage] = stage
	env[untaintList] = addresses
	for k, v := range r.env {
		env[k] = v
	}
	r.env = env
	files := realStage(t, workloads.name)
	for k, v := range r.files {
		files[k] = v
	}
	r.files = files
	r.answers = append(r.answers, pull(stateObjects))
	if r.show == "" {
		r.show = showJSON(nil, false) // stage 2's plan has no changes unless the scenario says so
	}
	r.fallback = append(r.fallback, copyRules(r)...)
	return sealRun(t, r)
}

// --- Requirement: The untaint inputs are checked before anything is called ---

// Scenario: Unknown stage to untaint in
func TestUnknownStageToUntaintIn(t *testing.T) {
	for _, s := range []string{"3-nothing", "resman", "1-resman"} {
		t.Run(s, func(t *testing.T) {
			// tofu/1-resman/ exists: stage 1 folded into stage 0 (change remove-stage-1), so its
			// directory alone doesn't make it a stage.
			files := map[string]string{sealed + "/" + record: "{}\n", stage1.dir() + "/main.tf": ""}
			res := untaintRun(t, planRun{files: files}, s, serviceAddr)
			msg := runStopped(t, res)
			mentions(t, msg, "unknown stage", s)
			usesNoStage(t, res)
			if res.Exists(sealed) {
				t.Errorf("%s/ exists after the run", sealed)
			}
		})
	}
}

// Scenario: Not a resource address
func TestNotAResourceAddressToUntaint(t *testing.T) {
	for _, a := range []string{
		"google_cloud_run_v2_service",
		"data.google_storage_bucket_object_content.handed_on",
		"module.labels",
		"module.labels.github_label.this[*]",
		"-lock=false",
	} {
		t.Run(a, func(t *testing.T) {
			res := untaintRun(t, planRun{}, workloads.name, a)
			msg := runStopped(t, res)
			mentions(t, msg, "is not a resource address", a)
			usesNoStage(t, res)
		})
	}
}

// Scenario: An address given twice
func TestAnUntaintAddressGivenTwice(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, serviceAddr+" "+serviceAddr)
	msg := runStopped(t, res)
	mentions(t, msg, serviceAddr, "given twice")
	usesNoStage(t, res)
}

// Scenario: A stage without addresses or addresses without a stage
func TestAStageWithoutAddressesOrAddressesWithoutAStage(t *testing.T) {
	cases := map[string]struct {
		r              planRun
		stage, address string
	}{
		"a stage without addresses":       {stage: workloads.name},
		"an address with the stage unset": {r: planRun{unset: []string{untaintStage}}, address: serviceAddr},
		"an address with the stage empty": {address: serviceAddr},
		"an address with the stage none":  {stage: "none", address: serviceAddr},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			res := untaintRun(t, c.r, c.stage, c.address)
			msg := runStopped(t, res)
			mentions(t, msg, "needs both a stage and the addresses to untaint")
			usesNoStage(t, res)
		})
	}
}

// Scenario: The untaint inputs can't add lines to the log
func TestTheUntaintInputsCantAddLinesToTheLog(t *testing.T) {
	cases := map[string]struct{ stage, address string }{
		"in the addresses": {workloads.name, "x\n::warning::injected"},
		"in the stage":     {"x\n::warning::injected", serviceAddr},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			res := untaintRun(t, planRun{}, c.stage, c.address)
			runStopped(t, res)
			if n := len(outputLines(res.Stderr)); n != 1 {
				t.Errorf("stderr holds %d lines, want 1:\n%s", n, res.Stderr)
			}
			for _, l := range append(outputLines(res.Stdout), outputLines(res.Stderr)...) {
				if strings.HasPrefix(l, "::warning::") {
					t.Errorf("a line starts with ::warning::: %q", l)
				}
			}
		})
	}
}

// --- Requirement: Stages before the named stage must have no changes ---

// Scenario: An earlier stage has changes
func TestAnEarlierStageHasChanges(t *testing.T) {
	res := untaintRun(t, planRun{changes: factory.name, files: map[string]string{sealed + "/" + record: "{}\n"}}, workloads.name, serviceAddr)
	msg := runStopped(t, res)
	mentions(t, msg, "can't untaint in stage 2-github before stage 2-project-factory is applied", "Setup · Plan")
	wantPlanned(t, res, bootstrap.name, factory.name)
	notUsed(t, res, workloads, workloads.key)
	if res.Exists(sealed) {
		t.Errorf("%s/ exists after the run; it holds %q", sealed, files(t, res.Path(sealed)))
	}
}

// --- Requirement: Only tainted objects in the state are untainted ---

// Scenario: An address not in the state
func TestAnUntaintAddressNotInTheState(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, "google_cloud_run_v2_service.missing")
	msg := runStopped(t, res)
	mentions(t, msg, "google_cloud_run_v2_service.missing", "is not in the state of stage 2-github")
	wantPlanned(t, res, bootstrap.name, factory.name)
}

// Scenario: An object that isn't tainted
func TestAnUntaintObjectThatIsntTainted(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, projectAddr)
	msg := runStopped(t, res)
	mentions(t, msg, projectAddr, "is not tainted")
	wantPlanned(t, res, bootstrap.name, factory.name)
}

// Scenario: Every refused address is named
func TestEveryRefusedUntaintAddressIsNamed(t *testing.T) {
	missing := "google_cloud_run_v2_service.missing"
	res := untaintRun(t, planRun{}, workloads.name, missing+" "+projectAddr+" "+serviceAddr)
	msg := runStopped(t, res)
	mentions(t, msg, missing+" is not in the state of stage 2-github", projectAddr+" is not tainted")
	if strings.Contains(msg, serviceAddr) {
		t.Errorf("the message names %s, which is tainted in the state: %q", serviceAddr, msg)
	}
	wantPlanned(t, res, bootstrap.name, factory.name)
}

// noCopyLeft checks that tofu/ holds only the stages' directories and that no sealed-plan/
// exists.
func noCopyLeft(t *testing.T, res inproc.Result) {
	t.Helper()
	entries, err := os.ReadDir(res.Path("tofu"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !slices.ContainsFunc(roStages, func(s roStage) bool { return s.name == e.Name() }) {
			t.Errorf("tofu/ holds %s after the run", e.Name())
		}
	}
	if res.Exists(sealed) {
		t.Errorf("%s/ exists after the run", sealed)
	}
}

// Scenario: OpenTofu's error reaches Plan's log (reading the state fails)
func TestOpenTofusErrorReachesPlansLogWhenTheStateCantBeRead(t *testing.T) {
	res := untaintRun(t, planRun{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "state", "pull").In(workloads.dir()),
	}}, workloads.name, serviceAddr)
	msg := runStopped(t, res)
	mentions(t, msg, "stage 2-github", "Error: example failure")
	noCopyLeft(t, res)
}

// stateNotShown checks that the state's value stateSecret is in none of the run's outputs and
// in no file left in its working directory.
func stateNotShown(t *testing.T, res inproc.Result) {
	t.Helper()
	for name, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr,
		"GITHUB_OUTPUT": res.Output, "GITHUB_STEP_SUMMARY": res.Summary} {
		if strings.Contains(text, stateSecret) {
			t.Errorf("%s shows the state (%s)", name, stateSecret)
		}
	}
	for f, content := range readFiles(t, res.Dir) {
		if strings.Contains(content, stateSecret) {
			t.Errorf("%s holds the state (%s)", f, stateSecret)
		}
	}
}

// Scenario: The state is never shown by Plan (a run that stops because an address is not
// tainted)
func TestTheStateIsNeverShownByPlanWhenItStops(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, projectAddr)
	runStopped(t, res)
	stateNotShown(t, res)
}

// --- Requirement: Plan takes objects to untaint as optional inputs ---

// Scenario: An untaint with no other changes is sealed
func TestAnUntaintWithNoOtherChangesIsSealed(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, serviceAddr)
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "stage=2-github", "changes=true", "modules=", "state-generation=1700000000000003")
	if !res.Exists(sealed+"/"+workloads.name+"/plan.tfplan") || !res.Exists(sealed+"/"+record) {
		t.Errorf("stage 2-github is not sealed; %s/ holds %q", sealed, files(t, res.Path(sealed)))
	}
	planIDOf(t, res)
}

// --- Requirement: The named stage is planned against an untainted copy of its state ---

// untainted is stateObjects with the objects at addresses not tainted.
func untainted(addresses ...string) []stateEntry {
	out := slices.Clone(stateObjects)
	for i, o := range out {
		address := o.typ + "." + o.name
		if o.module != "" {
			address = o.module + "." + address
		}
		if o.key != nil {
			address += fmt.Sprintf("[%q]", o.key)
		}
		if slices.Contains(addresses, address) {
			out[i].tainted = false
		}
	}
	return out
}

// stagePlan is the last tofu plan call: the plan of the stage the run stopped at.
func stagePlan(t *testing.T, res inproc.Result) fakecli.Call {
	t.Helper()
	plans := calls(res, "tofu", "plan")
	if len(plans) == 0 {
		t.Fatalf("no tofu plan call; calls:\n%s\nstderr:\n%s", callList(res), res.Stderr)
	}
	return plans[len(plans)-1]
}

// plannedAgainst is the state the stage's plan was made against: what OpenTofu was given, in
// the directory of the plan, before it.
func plannedAgainst(t *testing.T, res inproc.Result) string {
	t.Helper()
	plan := stagePlan(t, res)
	var pushed []string
	for _, c := range res.Calls {
		if c.Dir == plan.Dir && c.Is("tofu", "plan") {
			break
		}
		if c.Dir == plan.Dir && c.Is("tofu", "state", "push") {
			pushed = append(pushed, c.Stdin)
		}
	}
	if len(pushed) != 1 {
		t.Fatalf("the plan in %s was made against %d states given to OpenTofu, want 1; calls:\n%s", res.Rel(plan.Dir), len(pushed), callList(res))
	}
	return pushed[0]
}

// sameState checks that got is the state want, field for field.
func sameState(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("the state planned against is not JSON: %v", err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("the state planned against is\n%s\nwant\n%s", got, want)
	}
}

// Scenario: The plan is made against the untainted copy (two addresses, refresh off, the
// project as in the state)
func TestThePlanIsMadeAgainstTheUntaintedCopy(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, serviceAddr+" "+bugAddr)
	succeeded(t, res)
	wantPlanned(t, res, bootstrap.name, factory.name, workloads.name)
	if plan := stagePlan(t, res); !slices.Contains(plan.Args, "-refresh=false") {
		t.Errorf("stage 2-github is planned with refresh on: %s", plan.Line())
	}
	sameState(t, plannedAgainst(t, res), pulledState(untainted(serviceAddr, bugAddr)))
}

// Scenario: The plan is made against the untainted copy (only stage 2's read-only access, only
// key-2)
func TestTheUntaintedCopyIsPlannedWithOnlyTheStagesAccessAndKey(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, serviceAddr+" "+bugAddr)
	succeeded(t, res)
	copyPlannedWithOnlyStage2(t, res)
}

// copyPlannedWithOnlyStage2 checks that stage 2 was planned against a copy, and every call for
// the copy made with only stage 2's read-only access and only its key.
func copyPlannedWithOnlyStage2(t *testing.T, res inproc.Result) {
	t.Helper()
	plannedWithOnly(t, res, workloads)
	copyDir := stagePlan(t, res).Dir
	if res.Rel(copyDir) == workloads.dir() {
		t.Fatalf("stage 2-github was planned in its own directory, not against a copy")
	}
	var forCopy int
	for _, c := range calls(res, "tofu") {
		if c.Dir != copyDir {
			continue
		}
		forCopy++
		if got := c.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != workloads.token {
			t.Errorf("%s got access token(s) %q, want only %s's", c.Line(), got, workloads.account)
		}
		for _, tok := range allTokens() {
			for _, kv := range c.Env {
				if tok != workloads.token && strings.Contains(kv, tok) {
					t.Errorf("%s sees another access (%s)", c.Line(), tok)
				}
			}
		}
		enc, _ := c.Getenv("TF_ENCRYPTION")
		for _, s := range roStages {
			if has := strings.Contains(enc, `"`+s.key+`"`); has != (s.name == workloads.name) {
				t.Errorf("%s: TF_ENCRYPTION names %s's key: %t", c.Line(), s.name, has)
			}
		}
		if !strings.Contains(enc, "enforced = true") {
			t.Errorf("%s: encryption is not enforced:\n%s", c.Line(), enc)
		}
	}
	if forCopy < 3 {
		t.Errorf("%d tofu calls for the copy, want its init, its state and its plan; calls:\n%s", forCopy, callList(res))
	}
}

// Scenario: Only the given objects are untainted in the copy
func TestOnlyTheGivenObjectsAreUntaintedInTheCopy(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, serviceAddr)
	succeeded(t, res)
	sameState(t, plannedAgainst(t, res), pulledState(untainted(serviceAddr)))
}

// --- Requirement: Plan changes no state when it plans an untaint ---

// localBackend reports whether the code in dir (its .tf files) sets a local backend.
func localBackend(dir string) bool {
	tfs, _ := filepath.Glob(filepath.Join(dir, "*.tf"))
	for _, f := range tfs {
		if data, err := os.ReadFile(f); err == nil && strings.Contains(string(data), `backend "local"`) {
			return true
		}
	}
	return false
}

// Scenario: The stage's state is left as it was (only reads, no lock, no write with the stage's
// own backend)
func TestTheStagesStateIsLeftAsItWas(t *testing.T) {
	stateLeftAsItWas(t, func(observe func(cmdrun.Command)) inproc.Result {
		return untaintRun(t, planRun{observe: observe}, workloads.name, serviceAddr)
	})
}

// stateLeftAsItWas checks that the run made by start, told of each call, succeeds, that every
// gcloud call only reads, that no tofu call holds a state lock and that no tofu call made with a
// stage's own backend writes a state: a state is pushed only into a copy whose code sets a local
// backend.
func stateLeftAsItWas(t *testing.T, start func(observe func(cmdrun.Command)) inproc.Result) {
	t.Helper()
	local := map[string]bool{} // directory of each tofu state push -> its code set a local backend
	res := start(func(c cmdrun.Command) {
		if filepath.Base(c.Name) == "tofu" && len(c.Args) > 1 && c.Args[0] == "state" && c.Args[1] == "push" {
			local[c.Dir] = localBackend(c.Dir)
		}
	})
	succeeded(t, res)
	for _, c := range res.Calls {
		switch {
		case c.Program == "gcloud":
			if !slices.ContainsFunc(readOnlyGcloud, func(p []string) bool { return c.Is("gcloud", p...) }) {
				t.Errorf("gcloud call that may write: %s", c.Line())
			}
		case c.Is("tofu", "init"), c.Is("tofu", "plan"):
			if !slices.Contains(c.Args, "-lock=false") {
				t.Errorf("[%s] %s may hold the state lock", res.Rel(c.Dir), c.Line())
			}
		case c.Is("tofu", "show"), c.Is("tofu", "state", "pull"), c.Is("tofu", "providers", "schema"), c.Is("git", "rev-parse"):
		case c.Is("tofu", "state", "push"):
			if !slices.Contains(c.Args, "-lock=false") {
				t.Errorf("[%s] %s may hold the state lock", res.Rel(c.Dir), c.Line())
			}
			if !local[c.Dir] || slices.ContainsFunc(roStages, func(s roStage) bool { return res.Rel(c.Dir) == s.dir() }) {
				t.Errorf("[%s] %s writes a state with the stage's own backend", res.Rel(c.Dir), c.Line())
			}
		default:
			t.Errorf("[%s] %s may write a state", res.Rel(c.Dir), c.Line())
		}
	}
}

// Scenario: The stage's state is left as it was (no copy left under tofu/, the stage's
// directory holds only its own files and plan.tfplan)
func TestNoCopyOfTheStageIsLeft(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, serviceAddr)
	succeeded(t, res)
	onlyStage2sOwnFilesLeft(t, res, realStage(t, workloads.name))
}

// onlyStage2sOwnFilesLeft checks that tofu/ holds only the stages' directories, and stage 2's
// only its own files (own), its state place, its .terraform/, its dependency lock and the copy's saved plan.
func onlyStage2sOwnFilesLeft(t *testing.T, res inproc.Result, own map[string]string) {
	t.Helper()
	entries, err := os.ReadDir(res.Path("tofu"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !slices.ContainsFunc(roStages, func(s roStage) bool { return s.name == e.Name() }) {
			t.Errorf("tofu/ holds %s after the run", e.Name())
		}
	}
	for _, f := range files(t, res.Path(workloads.dir())) {
		switch {
		case own[workloads.dir()+"/"+f] != "", f == "state-place.json", f == "plan.tfplan", f == lockFile, strings.HasPrefix(f, ".terraform/"):
		default:
			t.Errorf("%s/ holds %s after the run", workloads.dir(), f)
		}
	}
	if data, err := os.ReadFile(res.Path(workloads.plan())); err != nil || string(data) != copyPlanContent {
		t.Errorf("%s = %q (%v), want the plan of the copy", workloads.plan(), data, err)
	}
}

// failing is OpenTofu failing with its own message.
var failing = fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}

// Scenario: The copy is removed when the run stops
func TestTheCopyIsRemovedWhenTheRunStops(t *testing.T) {
	res := untaintRun(t, planRun{fallback: []fakecli.Rule{fakecli.Prefix(failing, "tofu", "plan")}}, workloads.name, serviceAddr)
	msg := runStopped(t, res)
	mentions(t, msg, "tofu plan failed for stage 2-github")
	noCopyLeft(t, res)
}

// Scenario: OpenTofu's error reaches Plan's log (preparing the copy fails, the plan against it
// fails)
func TestOpenTofusErrorReachesPlansLogWhenTheCopyFails(t *testing.T) {
	for _, step := range [][]string{{"init"}, {"state", "push"}, {"plan"}} {
		t.Run(strings.Join(step, " "), func(t *testing.T) {
			res := untaintRun(t, planRun{fallback: []fakecli.Rule{fakecli.Prefix(failing, "tofu", step...)}}, workloads.name, serviceAddr)
			msg := runStopped(t, res)
			mentions(t, msg, "stage 2-github", "Error: example failure")
			noCopyLeft(t, res)
		})
	}
}

// Scenario: The state is never shown by Plan (an untaint run that succeeds)
func TestTheStateIsNeverShownByPlan(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, serviceAddr+" "+bugAddr)
	succeeded(t, res)
	stateNotShown(t, res)
}

// labelsUpdate is the show output of a plan that also updates the label.
var labelsUpdate = showJSON([]change{{"module.labels", []string{"update"}}}, false)

// Scenario: The plan's other changes are sealed with the untaint
func TestThePlansOtherChangesAreSealedWithTheUntaint(t *testing.T) {
	res := untaintRun(t, planRun{changes: workloads.name, show: labelsUpdate}, workloads.name, serviceAddr)
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "stage=2-github", "changes=true", "modules=labels", "state-generation=1700000000000003")
	if !res.Exists(sealed + "/" + workloads.name + "/plan.tfplan") {
		t.Errorf("stage 2-github is not sealed")
	}
}

// Scenario: The run stops at the named stage
func TestTheUntaintRunStopsAtTheNamedStage(t *testing.T) {
	res := sealRun(t, planRun{
		env:      map[string]string{untaintStage: factory.name, untaintList: unitsAddr},
		answers:  []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: pulledState([]stateEntry{{typ: "google_folder", name: "units", tainted: true}})}, "tofu", "state", "pull").In(factory.dir())},
		show:     showJSON(nil, false),
		fallback: copyRules(planRun{}),
	})
	succeeded(t, res)
	for _, l := range []string{"stage=2-project-factory", "changes=true"} {
		if !hasLine(res.Output, l) {
			t.Errorf("GITHUB_OUTPUT has no line %s:\n%s", l, res.Output)
		}
	}
	if !res.Exists(sealed + "/" + factory.name + "/plan.tfplan") {
		t.Errorf("stage 2-project-factory is not sealed")
	}
	notUsed(t, res, workloads, workloads.key)
}

// Scenario: Untaint in the first stage
func TestUntaintInTheFirstStage(t *testing.T) {
	res := sealRun(t, planRun{
		changes:  factory.name,
		env:      map[string]string{untaintStage: bootstrap.name, untaintList: unitsAddr},
		answers:  []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: pulledState([]stateEntry{{typ: "google_folder", name: "units", tainted: true}})}, "tofu", "state", "pull").In(bootstrap.dir())},
		fallback: copyRules(planRun{}),
	})
	succeeded(t, res)
	if !hasLine(res.Output, "stage=0-org-setup") {
		t.Errorf("GITHUB_OUTPUT has no line stage=0-org-setup:\n%s", res.Output)
	}
	if !res.Exists(sealed + "/" + bootstrap.name + "/plan.tfplan") {
		t.Errorf("stage 0-org-setup is not sealed")
	}
	notUsed(t, res, factory, factory.key)
	notUsed(t, res, workloads, workloads.key)
}

// --- Requirement: The untaint is sealed with the plan ---

// openSeal runs `plan-id open` of the run's seal with its plan ID, in a checkout with the run's tree, and
// returns its result. checkout adds files to the checkout it runs in (beside stage 2's main.tf).
func openSeal(t *testing.T, run inproc.Result, checkout ...map[string]string) inproc.Result {
	t.Helper()
	id := planIDOf(t, run)
	files := map[string]string{workloads.dir() + "/main.tf": "# stage 2\n"}
	for _, more := range checkout {
		maps.Copy(files, more)
	}
	return inproc.Invoke(t, inproc.Invocation{
		Env:   map[string]string{"PLAN_ID": id},
		Dirs:  []string{bootstrap.dir(), factory.dir(), workloads.dir()},
		Files: files,
		Prepare: func(t testing.TB, dir string) {
			copyTree(t, run.Path(sealed), filepath.Join(dir, "fetched"))
		},
	}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return planid.Main(gitCheckout(t, tree), dir, []string{"open", "fetched"}, env, stdout, stderr)
	})
}

// Scenario: The record tells Apply what to untaint
func TestTheRecordTellsApplyWhatToUntaint(t *testing.T) {
	run := untaintRun(t, planRun{}, workloads.name, serviceAddr+" "+bugAddr)
	succeeded(t, run)
	res := openSeal(t, run)
	if res.Code != 0 {
		t.Fatalf("plan-id open: exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameLines(t, "plan-id open's GITHUB_OUTPUT", res.Output, "stage=2-github", "state-generation=1700000000000003", "modules=",
		"untaint="+serviceAddr+" "+bugAddr, "imports=")
}

// Scenario: The plan ID covers the objects to untaint
func TestThePlanIDCoversTheObjectsToUntaint(t *testing.T) {
	ids := map[string]string{}
	for _, addresses := range []string{serviceAddr, serviceAddr + " " + bugAddr, bugAddr + " " + serviceAddr} {
		res := untaintRun(t, planRun{}, workloads.name, addresses)
		succeeded(t, res)
		id := planIDOf(t, res)
		if other, ok := ids[id]; ok {
			t.Errorf("the runs with %q and %q show the same plan ID %s", other, addresses, id)
		}
		ids[id] = addresses
	}
}

// --- Requirement: The run page lists the objects to untaint ---

// listsUntaint checks that the section lists the objects to untaint, in order, after the line
// `Objects Apply will untaint:` and before the plan's fenced text.
func listsUntaint(t *testing.T, sec string, addresses ...string) {
	t.Helper()
	lines := strings.Split(sec, "\n")
	at := slices.Index(lines, "Objects Apply will untaint:")
	fence := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "```") })
	if at < 0 || fence < 0 || at > fence {
		t.Fatalf("no line `Objects Apply will untaint:` before the plan's fenced text:\n%s", sec)
	}
	for i, a := range addresses {
		if want := "- `" + a + "`"; at+1+i >= len(lines) || lines[at+1+i] != want {
			t.Errorf("line %d after `Objects Apply will untaint:` is not %q:\n%s", i+1, want, sec)
		}
	}
	if at+1+len(addresses) >= fence {
		t.Errorf("the list does not come before the plan's fenced text:\n%s", sec)
	}
}

// Scenario: The objects to untaint above the plan
func TestTheObjectsToUntaintAboveThePlan(t *testing.T) {
	res := untaintRun(t, planRun{}, workloads.name, serviceAddr+" "+bugAddr)
	succeeded(t, res)
	sec := sectionFrom(res.Summary, "## Stage 2-github")
	if !hasLine(sec, "Changes: untaint only") {
		t.Errorf("the section has no line `Changes: untaint only`:\n%s", sec)
	}
	listsUntaint(t, sec, serviceAddr, bugAddr)
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, "## Stage to apply: 2-github\n") || !hasLine(last, "Modules that need write access at Apply: none") {
		t.Errorf("the last section is not stage 2-github's to apply, with no module:\n%s", last)
	}
	if ids := planIDs(last); len(ids) != 1 {
		t.Errorf("the last section shows %d plan IDs, want 1:\n%s", len(ids), last)
	}
}

// Scenario: The untaint beside other changes
func TestTheUntaintBesideOtherChanges(t *testing.T) {
	res := untaintRun(t, planRun{changes: workloads.name, show: labelsUpdate}, workloads.name, serviceAddr)
	succeeded(t, res)
	sec := sectionFrom(res.Summary, "## Stage 2-github")
	if !hasLine(sec, "Changes: yes (modules: labels)") {
		t.Errorf("the section has no line `Changes: yes (modules: labels)`:\n%s", sec)
	}
	listsUntaint(t, sec, serviceAddr)
}

// Scenario: No untaint list without untaint inputs
func TestNoUntaintListWithoutUntaintInputs(t *testing.T) {
	res := sealRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	if hasLineStarting(res.Summary, "Objects Apply will untaint") {
		t.Errorf("the run page lists objects to untaint:\n%s", res.Summary)
	}
}
