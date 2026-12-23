// Behaviour tests for the scenarios that change seal-the-plan adds to or modifies in the
// plan-run spec (openspec/changes/seal-the-plan/specs/plan-run/spec.md): the run's number and
// its checkout's git tree, what a run with a stage to apply seals in sealed-plan/, the plan ID on the run page,
// and that nothing is kept when there is nothing to apply. They call the commands' API
// in-process (stage.Main, and planid.Main for "The record tells Apply what was planned") with
// the in-process fakes, and
// never compute a hash: a plan ID is read from the run page.
package behaviour_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

const (
	sealed = "sealed-plan"
	record = "plan-meta.json"
	// provider is where `tofu init` leaves the provider binary, relative to the stage
	// (design.md Decision 7).
	provider = ".terraform/providers/registry.opentofu.org/hashicorp/google/6.0.0/linux_amd64/terraform-provider-google_v6.0.0"
	lockFile = ".terraform.lock.hcl"
)

// initFiles are the contents `tofu init` and `tofu plan` leave in each stage; each is a format
// with one %s, the stage's name, so the contents name the stage. Empty means the default.
type initFiles struct {
	plan, lock, provider string
	// extra are more files `tofu init` leaves (relative to the stage -> format).
	extra map[string]string
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// files are what the saved plan holds and what `tofu init` leaves in stage s.
func (f *initFiles) files(s roStage) (saved, left map[string]string) {
	saved = map[string]string{"plan.tfplan": fmt.Sprintf(or(f.plan, "saved plan of %s"), s.name)}
	left = map[string]string{
		lockFile: fmt.Sprintf(or(f.lock, "lock of %s"), s.name),
		provider: fmt.Sprintf(or(f.provider, "provider binary of %s"), s.name),
	}
	for name, format := range f.extra {
		left[name] = fmt.Sprintf(format, s.name)
	}
	return saved, left
}

// sealRun is a valid run in which `tofu init` leaves a lock and a provider binary.
func sealRun(t *testing.T, r planRun) inproc.Result {
	t.Helper()
	if r.init == nil {
		r.init = &initFiles{}
	}
	return startRun(t, r)
}

// planIDBlock is how the run page shows a plan ID: the line `Plan ID:`, an empty line, and the
// ID alone in its own fenced code block (change plan-id-copy-and-apply-link).
var planIDBlock = regexp.MustCompile("(?m)^Plan ID:\n\n```\n([^\\s:]+:[0-9]+:[0-9a-f]{16})\n```$")

// planIDs are the plan IDs on the run page, in order.
func planIDs(summary string) []string {
	var out []string
	for _, m := range planIDBlock.FindAllStringSubmatch(summary, -1) {
		out = append(out, m[1])
	}
	return out
}

// planIDOf is the one plan ID on the run page, failing the test when there isn't exactly one.
func planIDOf(t *testing.T, res inproc.Result) string {
	t.Helper()
	ids := planIDs(res.Summary)
	if len(ids) != 1 {
		t.Fatalf("the run page shows %d plan IDs (a line \"Plan ID:\" and the ID in its own code block), want 1\nexit %d, stderr:\n%s\nsummary:\n%s", len(ids), res.Code, res.Stderr, res.Summary)
	}
	return ids[0]
}

// readFiles reads every file under dir (relative path -> content).
func readFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, f := range files(t, dir) {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			t.Fatalf("reading %s: %v", f, err)
		}
		out[f] = string(data)
	}
	return out
}

// copyTree copies the regular files under src to dst, with their bytes, as an artifact
// download would (modes are not kept).
func copyTree(t testing.TB, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copying %s: %v", src, err)
	}
}

// --- Requirement: The run's settings and files are checked before any stage is used ---

// Scenario: The run's number is missing or malformed
func TestTheRunsNumberIsMissingOrMalformed(t *testing.T) {
	cases := map[string]planRun{
		"unset": {unset: []string{"GITHUB_RUN_ID"}},
		"12a":   {env: map[string]string{"GITHUB_RUN_ID": "12a"}},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			// No stage has changes: the settings are checked even then.
			res := startRun(t, r)
			msg := runStopped(t, res)
			mentions(t, msg, "GITHUB_RUN_ID")
			usesNoStage(t, res)
		})
	}
}

// Scenario: The checkout's tree can't be read
func TestTheCheckoutsTreeCantBeRead(t *testing.T) {
	res := startRun(t, planRun{answers: []fakecli.Rule{noTree}})
	msg := runStopped(t, res)
	mentions(t, msg, "fatal: not a git repository")
	for _, c := range res.Calls {
		if c.Program != "git" {
			t.Errorf("called: %s", c.Line())
		}
	}
}

// --- Requirement: A run with a stage to apply seals it for Apply ---

// Scenario: The stage to apply is sealed
func TestTheStageToApplyIsSealed(t *testing.T) {
	res := sealRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	if !res.Exists(sealed) {
		t.Fatalf("%s/ does not exist after the run", sealed)
	}

	stageFiles := readFiles(t, res.Path(factory.dir()))
	want := map[string]bool{record: true}
	for f := range stageFiles {
		if f == "plan.tfplan" || f == lockFile || strings.HasPrefix(f, ".terraform/") {
			want[factory.name+"/"+f] = true
		}
	}
	// The fakes must have left what the scenario needs, or the comparison proves nothing.
	for _, f := range []string{"plan.tfplan", lockFile, provider} {
		if _, ok := stageFiles[f]; !ok {
			t.Fatalf("%s/%s was not left by the fakes; %s holds %q", factory.dir(), f, factory.dir(), files(t, res.Path(factory.dir())))
		}
	}

	got := readFiles(t, res.Path(sealed))
	for f, content := range got {
		if !want[f] {
			t.Errorf("%s/ holds %s, which is not part of the seal", sealed, f)
			continue
		}
		if f == record {
			continue
		}
		if orig := stageFiles[strings.TrimPrefix(f, factory.name+"/")]; content != orig {
			t.Errorf("%s/%s holds %q, want %q (the content of %s/%s)", sealed, f, content, orig, factory.dir(), strings.TrimPrefix(f, factory.name+"/"))
		}
	}
	for f := range want {
		if _, ok := got[f]; !ok {
			t.Errorf("%s/ does not hold %s", sealed, f)
		}
	}
	for f, content := range got {
		if strings.Contains(f, bootstrap.name) || strings.Contains(content, bootstrap.name) {
			t.Errorf("%s/%s is of stage %s", sealed, f, bootstrap.name)
		}
	}
}

// Scenario: The record tells Apply what was planned
func TestTheRecordTellsApplyWhatWasPlanned(t *testing.T) {
	show := showJSON([]change{{"module.repos", []string{"create"}}, {"module.labels", []string{"update"}}}, false)
	run := sealRun(t, planRun{changes: workloads.name, show: show})
	succeeded(t, run)
	id := planIDOf(t, run)

	res := inproc.Invoke(t, inproc.Invocation{
		Env:   map[string]string{"PLAN_ID": id},
		Files: map[string]string{workloads.dir() + "/main.tf": "# stage 2\n"},
		Prepare: func(t testing.TB, dir string) {
			copyTree(t, run.Path(sealed), filepath.Join(dir, "fetched"))
		},
	}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return planid.Main(gitCheckout(t, tree), dir, []string{"open", "fetched"}, env, stdout, stderr)
	})
	if res.Code != 0 {
		t.Fatalf("plan-id open: exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, l := range []string{"stage=2-github", "state-generation=1700000000000003", "modules=labels,repos"} {
		if !hasLine(res.Output, l) {
			t.Errorf("plan-id open does not report %s; GITHUB_OUTPUT:\n%s", l, res.Output)
		}
	}
}

// Scenario: A stale sealed plan is replaced
func TestAStaleSealedPlanIsReplaced(t *testing.T) {
	res := sealRun(t, planRun{
		changes: bootstrap.name,
		files: map[string]string{
			sealed + "/2-project-factory/plan.tfplan": "stale plan",
			sealed + "/stale.txt":                     "stale",
		},
	})
	succeeded(t, res)
	got := files(t, res.Path(sealed))
	hasRecord := false
	for _, f := range got {
		switch {
		case f == record:
			hasRecord = true
		case strings.HasPrefix(f, bootstrap.name+"/"):
		default:
			t.Errorf("%s/ holds %s after the run", sealed, f)
		}
	}
	if !hasRecord {
		t.Errorf("%s/ holds no %s after a run with a stage to apply; it holds %q", sealed, record, got)
	}
}

// --- Requirement: The run page shows the plan ID and how to apply it ---

// Scenario: The plan ID on the run page
func TestThePlanIDOnTheRunPage(t *testing.T) {
	res := sealRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	sec := sectionFrom(res.Summary, "## Stage to apply: 2-project-factory")
	if sec == "" {
		t.Fatalf("no section `## Stage to apply: 2-project-factory`:\n%s", res.Summary)
	}
	// Scenario: The plan ID on the run page (change plan-id-copy-and-apply-link): the line
	// `Plan ID:`, an empty line, then the ID alone between two lines of three backticks.
	ids := planIDs(sec)
	if len(ids) != 1 || !strings.HasPrefix(ids[0], "main:555:") {
		t.Errorf("the section holds plan IDs %q, want one: a line `Plan ID:`, an empty line, then ``` / main:555:[0-9a-f]{16} / ```:\n%s", ids, sec)
	}
	// Right after the block, an empty line and the line on how to apply it, linking to Setup ·
	// Apply's workflow page.
	link := "To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval."
	if len(ids) == 1 && !strings.Contains(sec, "\n```\n"+ids[0]+"\n```\n\n"+link+"\n") {
		t.Errorf("the line after the plan ID's block and an empty line is not %q:\n%s", link, sec)
	}
	for _, l := range []string{
		"The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. After that, run Setup · Plan again.",
	} {
		if !hasLine(sec, l) {
			t.Errorf("the section has no line %q:\n%s", l, sec)
		}
	}
}

// --- Requirement: A branch's run page says to merge first ---

// Scenario: The plan ID on a branch's run page
func TestThePlanIDOnABranchsRunPage(t *testing.T) {
	res := sealRun(t, planRun{changes: factory.name, env: map[string]string{"GITHUB_REF": "refs/heads/fix/Labels"}})
	succeeded(t, res)
	sec := sectionFrom(res.Summary, "## Stage to apply: 2-project-factory")
	ids := planIDs(sec)
	if len(ids) != 1 || !strings.HasPrefix(ids[0], "fix/Labels:555:") {
		t.Fatalf("the section holds plan IDs %q, want one of fix/Labels and run 555:\n%s", ids, sec)
	}
	how := "To apply it, merge this branch first, then [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval."
	if !strings.Contains(sec, "\n```\n"+ids[0]+"\n```\n\n"+how+"\n") {
		t.Errorf("the line after the plan ID's block and an empty line is not %q:\n%s", how, sec)
	}
	holds := "The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. If Apply refuses it, use the plan ID of main's own Setup · Plan run."
	if !hasLine(sec, holds) {
		t.Errorf("the section has no line %q:\n%s", holds, sec)
	}
}

// Scenario: The plan ID is shown once
func TestThePlanIDIsShownOnce(t *testing.T) {
	res := sealRun(t, planRun{changes: workloads.name})
	succeeded(t, res)
	var starts []string
	for _, l := range strings.Split(res.Summary, "\n") {
		if strings.HasPrefix(l, "Plan ID:") {
			starts = append(starts, l)
		}
	}
	if len(starts) != 1 {
		t.Fatalf("%d lines of GITHUB_STEP_SUMMARY start with `Plan ID:`, want 1:\n%s", len(starts), res.Summary)
	}
	if !hasLine(lastSection(res.Summary), starts[0]) {
		t.Errorf("the plan ID is not in the last section:\n%s", res.Summary)
	}
	id := planIDOf(t, res)
	// Change plan-id-copy-and-apply-link: the ID itself appears exactly once on the run page.
	if n := strings.Count(res.Summary, id); n != 1 {
		t.Errorf("the plan ID %s appears %d times in GITHUB_STEP_SUMMARY, want 1:\n%s", id, n, res.Summary)
	}
	if strings.Contains(res.Output, id) {
		t.Errorf("the plan ID %s appears in GITHUB_OUTPUT:\n%s", id, res.Output)
	}
}

// --- Requirement: Nothing is kept for Apply when there is nothing to apply ---

// Scenario: No plan ID when nothing changed
func TestNoPlanIDWhenNothingChanged(t *testing.T) {
	res := sealRun(t, planRun{files: map[string]string{sealed + "/" + record: "{}\n"}})
	succeeded(t, res)
	if hasLineStarting(res.Summary, "Plan ID:") {
		t.Errorf("GITHUB_STEP_SUMMARY shows a plan ID:\n%s", res.Summary)
	}
	if res.Exists(sealed) {
		t.Errorf("%s/ exists after the run; it holds %q", sealed, files(t, res.Path(sealed)))
	}
}

// Scenario: No plan ID when the run stops
func TestNoPlanIDWhenTheRunStops(t *testing.T) {
	res := sealRun(t, planRun{
		files: map[string]string{sealed + "/" + record: "{}\n"},
		answers: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: 1}, "tofu", "plan").In(factory.dir()),
		},
	})
	runStopped(t, res)
	if res.Exists(sealed) {
		t.Errorf("%s/ exists after the run; it holds %q", sealed, files(t, res.Path(sealed)))
	}
}

// --- Requirement: The plan ID changes with anything sealed ---

// Scenario: The same seal gives the same plan ID
func TestTheSameSealGivesTheSamePlanID(t *testing.T) {
	first := sealRun(t, planRun{changes: factory.name})
	succeeded(t, first)
	second := sealRun(t, planRun{changes: factory.name})
	succeeded(t, second)
	if a, b := planIDOf(t, first), planIDOf(t, second); a != b {
		t.Errorf("the two runs show plan IDs %s and %s, want the same", a, b)
	}
}

// Scenario: The same files at another commit give the same plan ID
func TestTheSameFilesAtAnotherCommitGiveTheSamePlanID(t *testing.T) {
	var ids []string
	for _, sha := range []string{"aaaabbbbccccddddeeeeffff0000111122223333", "1111222233334444555566667777888899990000"} {
		res := sealRun(t, planRun{changes: factory.name, env: map[string]string{"GITHUB_SHA": sha}})
		succeeded(t, res)
		ids = append(ids, planIDOf(t, res))
	}
	if ids[0] != ids[1] {
		t.Errorf("the two runs show plan IDs %s and %s, want the same", ids[0], ids[1])
	}
}

// Scenario: A different seal gives a different plan ID
func TestADifferentSealGivesADifferentPlanID(t *testing.T) {
	first := sealRun(t, planRun{changes: factory.name})
	succeeded(t, first)
	base := planIDOf(t, first)

	variants := map[string]planRun{
		"the saved plan's content":       {init: &initFiles{plan: "another saved plan of %s"}},
		"the dependency lock's content":  {init: &initFiles{lock: "another lock of %s"}},
		"the provider binary's content":  {init: &initFiles{provider: "another provider binary of %s"}},
		"an extra file under .terraform": {init: &initFiles{extra: map[string]string{".terraform/modules/modules.json": `{"Modules":[],"stage":"%s"}`}}},
		"the state generation":           {answers: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: "1700000000000009\n"}, "gcloud", "storage", "objects", "describe", factory.object())}},
		"the modules":                    {show: showJSON([]change{{"module.repos", []string{"create"}}}, false)},
		"the run's number":               {env: map[string]string{"GITHUB_RUN_ID": "556"}},
		"the checkout's tree":            {answers: []fakecli.Rule{treeIs(otherTree)}},
	}
	for name, r := range variants {
		t.Run(name, func(t *testing.T) {
			r.changes = factory.name
			res := sealRun(t, r)
			succeeded(t, res)
			id := planIDOf(t, res)
			if id == base {
				t.Errorf("the run shows the plan ID %s, the same as the first run's", id)
			}
			if name == "the run's number" && !strings.HasPrefix(id, "main:556:") {
				t.Errorf("the plan ID %s does not start with main:556:", id)
			}
		})
	}
}
