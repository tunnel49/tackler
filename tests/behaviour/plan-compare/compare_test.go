// Behaviour tests for `plan-compare`, ci's comparison of what each stage plans at a pull
// request's merge base and at its head (spec plan-compare; change
// openspec/changes/archive/2026-12-16-ci-plan-compare/), one per scenario. They call the command's API in-process, plancompare.Main, in a fresh working
// directory that stands for ci's checkout. git is faked in-process (fakecli.InProcess): it
// answers the merge base and writes each commit's tree, which the test gives as files, as the
// archive the command asks for. The Go toolchain is faked too. tofu is the real one (design.md,
// Decision 3), planning small stages of terraform_data, which is built in: nothing is
// downloaded.
package plancompare_test

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/plancompare"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// The pull request's commits, as the workflow hands them on, and their merge base.
const (
	base      = "1111111111111111111111111111111111111111"
	head      = "2222222222222222222222222222222222222222"
	mergeBase = "3333333333333333333333333333333333333333"
)

// comparison describes one run of the comparison.
type comparison struct {
	event string // GITHUB_EVENT_NAME; "" is pull_request
	title string // PR_TITLE
	// atBase and atHead are the files of the merge base's tree and the head's (slash path ->
	// content).
	atBase, atHead map[string]string
	// rules are more answers of the fake programs (git, go), tried before the default ones.
	rules []fakecli.Rule
}

// realTofu sends tofu to the real one and every other program (git, go) to the fake.
type realTofu struct{ fake run.Runner }

func (g realTofu) Run(c run.Command) (run.Result, error) {
	if filepath.Base(c.Name) != "tofu" {
		return g.fake.Run(c)
	}
	return run.Exec{}.Run(c)
}

// compare runs the comparison and returns what it left.
func compare(t *testing.T, c comparison) inproc.Result {
	t.Helper()
	fake := fakecli.InProcess(t)
	fake.Answer(t, append(c.rules,
		fakecli.Exact(fakecli.Answer{Stdout: mergeBase + "\n"}, "git", "merge-base", base, head),
		fakecli.Prefix(fakecli.Answer{ArgFiles: map[string]string{"--output=": tarOf(t, c.atBase)}}, "git", "archive").Ending(mergeBase),
		fakecli.Prefix(fakecli.Answer{ArgFiles: map[string]string{"--output=": tarOf(t, c.atHead)}}, "git", "archive").Ending(head),
	)...)
	event := c.event
	if event == "" {
		event = "pull_request"
	}
	env := map[string]string{
		"GITHUB_EVENT_NAME": event, "BASE_SHA": base, "HEAD_SHA": head, "PR_TITLE": c.title,
		"PATH": os.Getenv("PATH"), "HOME": os.Getenv("HOME"), "RUNNER_TEMP": t.TempDir(),
	}
	// Locally the registry may be reached through a filesystem mirror the caller names.
	if rc := os.Getenv("TF_CLI_CONFIG_FILE"); rc != "" {
		env["TF_CLI_CONFIG_FILE"] = rc
	}
	return inproc.Invoke(t, inproc.Invocation{Env: env, Fake: fake},
		func(dir string, env []string, stdout, stderr io.Writer) int {
			return plancompare.Main(realTofu{fake.Runner()}, dir, env, stdout, stderr)
		})
}

// tarOf is a tar archive of files (slash path -> content), as git archive writes a tree.
func tarOf(t *testing.T, files map[string]string) string {
	t.Helper()
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if err := w.WriteHeader(&tar.Header{Name: n, Mode: 0o644, Size: int64(len(files[n])), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, files[n]); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// scenarioFile is the planning scenario of a stage, at its place in a tree.
func scenarioFile(stage string) string {
	return "tests/behaviour/stages/" + stage + "/whole-plan.tftest.hcl"
}

// wholePlan is a planning scenario that plans the stage once, in run "whole".
const wholePlan = "run \"whole\" {\n  command = plan\n}\n"

// tree is a tree of files with the stages given (stage -> its main.tf), each with wholePlan.
func tree(stages map[string]string) map[string]string {
	files := map[string]string{}
	for s, code := range stages {
		files["tofu/"+s+"/main.tf"] = code
		files[scenarioFile(s)] = wholePlan
	}
	return files
}

// passes fails the test unless the comparison passed.
func passes(t *testing.T, scenario string, res inproc.Result) {
	t.Helper()
	if res.Code != 0 {
		t.Fatalf("Scenario %q: exit %d, want 0; stderr:\n%s", scenario, res.Code, res.Stderr)
	}
}

// says fails the test unless the run page and the log both hold each text.
func says(t *testing.T, scenario string, res inproc.Result, texts ...string) {
	t.Helper()
	for _, w := range texts {
		if !strings.Contains(res.Summary, w) {
			t.Errorf("Scenario %q: the run page doesn't say %q:\n%s", scenario, w, res.Summary)
		}
		if !strings.Contains(res.Stderr, w) {
			t.Errorf("Scenario %q: the log doesn't say %q:\n%s", scenario, w, res.Stderr)
		}
	}
}

// Scenario: A push compares nothing
func TestAPushComparesNothing(t *testing.T) {
	res := compare(t, comparison{event: "push"})
	if res.Code != 0 {
		t.Fatalf("Scenario %q: exit %d, want 0; stderr:\n%s", "A push compares nothing", res.Code, res.Stderr)
	}
	if len(res.Calls) != 0 {
		t.Errorf("Scenario %q: the comparison called %d programs, want none: %v", "A push compares nothing", len(res.Calls), res.Calls)
	}
	if res.Summary != "" {
		t.Errorf("Scenario %q: the run page holds %q, want nothing", "A push compares nothing", res.Summary)
	}
}

// Scenario: A pull request that changes no planned object
func TestAPullRequestThatChangesNoPlannedObject(t *testing.T) {
	const scenario = "A pull request that changes no planned object"
	res := compare(t, comparison{
		title: "feat: tidy",
		atBase: tree(map[string]string{
			"1-demo": `resource "terraform_data" "a" { input = "x" }`,
			"2-more": `resource "terraform_data" "b" { input = "y" }`,
		}),
		atHead: tree(map[string]string{
			"1-demo": "# The same object, written otherwise.\nresource \"terraform_data\" \"a\" {\n  input = \"x\"\n}\n",
			"2-more": `resource "terraform_data" "b" { input = "y" }`,
		}),
	})
	passes(t, scenario, res)
	says(t, scenario, res, "1-demo", "2-more", "plans the same")
	if strings.Count(res.Summary, "plans the same") != 2 {
		t.Errorf("Scenario %q: the run page doesn't say for each of the two stages that it plans the same:\n%s", scenario, res.Summary)
	}
}

// lineWith is the first line of text that holds s, "" when none does.
func lineWith(text, s string) string {
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, s) {
			return l
		}
	}
	return ""
}

// listed fails the test unless the run page and the log each have a line naming address that
// also says how it differs (added, removed or changed).
func listed(t *testing.T, scenario string, res inproc.Result, address, how string) {
	t.Helper()
	for where, text := range map[string]string{"run page": res.Summary, "log": res.Stderr} {
		l := lineWith(text, address)
		if !strings.Contains(strings.ToLower(l), how) {
			t.Errorf("Scenario %q: the %s doesn't list %s as %s:\n%s", scenario, where, address, how, text)
		}
	}
}

// Scenario: A pull request that adds, removes and changes planned objects
func TestAPullRequestThatAddsRemovesAndChangesPlannedObjects(t *testing.T) {
	const scenario = "A pull request that adds, removes and changes planned objects"
	res := compare(t, comparison{
		title: "feat: more",
		atBase: tree(map[string]string{
			"1-demo": `
resource "terraform_data" "kept" { input = "x" }
resource "terraform_data" "gone" { input = "y" }
resource "terraform_data" "other" { input = "z" }
`,
		}),
		atHead: tree(map[string]string{
			"1-demo": `
resource "terraform_data" "kept" { input = "x" }
resource "terraform_data" "other" { input = "z2" }
resource "terraform_data" "new" { input = "w" }
`,
		}),
	})
	passes(t, scenario, res)
	listed(t, scenario, res, "terraform_data.new", "added")
	listed(t, scenario, res, "terraform_data.gone", "removed")
	listed(t, scenario, res, "terraform_data.other", "changed")
	if strings.Contains(res.Summary, "terraform_data.kept") || strings.Contains(res.Summary, "plans the same at the merge base") {
		t.Errorf("Scenario %q: the run page lists an object that plans the same, or says the stage plans the same:\n%s", scenario, res.Summary)
	}
}

// Scenario: A changed object names the attributes that differ
func TestAChangedObjectNamesTheAttributesThatDiffer(t *testing.T) {
	const scenario = "A changed object names the attributes that differ"
	res := compare(t, comparison{
		title:  "feat: rotate",
		atBase: tree(map[string]string{"1-demo": "resource \"terraform_data\" \"c\" {\n  input            = \"old-value-1234\"\n  triggers_replace = \"kept\"\n}\n"}),
		atHead: tree(map[string]string{"1-demo": "resource \"terraform_data\" \"c\" {\n  input            = \"new-value-5678\"\n  triggers_replace = \"kept\"\n}\n"}),
	})
	passes(t, scenario, res)
	listed(t, scenario, res, "terraform_data.c", "changed")
	for where, text := range map[string]string{"run page": res.Summary, "log": res.Stderr, "standard output": res.Stdout} {
		l := lineWith(text, "terraform_data.c")
		if where != "standard output" && !strings.Contains(l, "input") {
			t.Errorf("Scenario %q: the %s's line for terraform_data.c doesn't name the attribute input: %q", scenario, where, l)
		}
		for _, notSet := range []string{"output", "triggers_replace"} {
			if strings.Contains(l, notSet) {
				t.Errorf("Scenario %q: the %s's line for terraform_data.c names %s, which doesn't differ or the code doesn't set: %q", scenario, where, notSet, l)
			}
		}
		for _, v := range []string{"old-value-1234", "new-value-5678"} {
			if strings.Contains(text, v) {
				t.Errorf("Scenario %q: the %s holds the planned value %q:\n%s", scenario, where, v, text)
			}
		}
	}
}

// Scenario: A stage's scenario with several runs
func TestAStagesScenarioWithSeveralRuns(t *testing.T) {
	const scenario = "A stage's scenario with several runs"
	twoRuns := wholePlan + "\nrun \"bootstrap_set\" {\n  command = plan\n\n  plan_options {\n    target = [terraform_data.kept]\n  }\n}\n"
	atBase := tree(map[string]string{"0-boot": "resource \"terraform_data\" \"kept\" { input = \"x\" }\nresource \"terraform_data\" \"extra\" { input = \"y\" }\n"})
	atHead := tree(map[string]string{"0-boot": "resource \"terraform_data\" \"kept\" { input = \"x\" }\nresource \"terraform_data\" \"extra\" { input = \"y2\" }\n"})
	atHead[scenarioFile("0-boot")] = twoRuns
	res := compare(t, comparison{title: "feat: more", atBase: atBase, atHead: atHead})
	passes(t, scenario, res)
	for where, text := range map[string]string{"run page": res.Summary, "log": res.Stderr} {
		if l := lineWith(text, "terraform_data.extra"); !strings.Contains(l, "whole") {
			t.Errorf("Scenario %q: the %s's line for terraform_data.extra doesn't name the run whole: %q", scenario, where, l)
		}
		if l := lineWith(text, "bootstrap_set"); !strings.Contains(l, "plans the same") {
			t.Errorf("Scenario %q: the %s doesn't say run bootstrap_set plans the same:\n%s", scenario, where, text)
		}
	}
}

// fails fails the test unless the comparison failed with an error that holds each text.
func fails(t *testing.T, scenario string, res inproc.Result, texts ...string) {
	t.Helper()
	if res.Code == 0 {
		t.Fatalf("Scenario %q: exit 0, want a failure; stderr:\n%s", scenario, res.Stderr)
	}
	var errs []string
	for _, l := range strings.Split(res.Stderr, "\n") {
		if strings.HasPrefix(l, "::error") {
			errs = append(errs, l)
		}
	}
	all := strings.Join(errs, "\n")
	for _, w := range texts {
		if !strings.Contains(all, w) {
			t.Errorf("Scenario %q: no error says %q; errors:\n%s\nstderr:\n%s", scenario, w, all, res.Stderr)
		}
	}
}

// changesOne is a merge base and a head of one stage, 1-demo, whose object
// terraform_data.c's input differs.
func changesOne() (atBase, atHead map[string]string) {
	return tree(map[string]string{"1-demo": `resource "terraform_data" "c" { input = "x" }`}),
		tree(map[string]string{"1-demo": `resource "terraform_data" "c" { input = "x2" }`})
}

// Scenario: A refactor that changes a planned object fails
func TestARefactorThatChangesAPlannedObjectFails(t *testing.T) {
	const scenario = "A refactor that changes a planned object fails"
	atBase, atHead := changesOne()
	res := compare(t, comparison{title: "refactor(stages)!: tidy", atBase: atBase, atHead: atHead})
	fails(t, scenario, res, "1-demo", "terraform_data.c")
	listed(t, scenario, res, "terraform_data.c", "changed")
}

// Scenario: A refactor that plans the same passes
func TestARefactorThatPlansTheSamePasses(t *testing.T) {
	const scenario = "A refactor that plans the same passes"
	res := compare(t, comparison{
		title:  "refactor: tidy",
		atBase: tree(map[string]string{"1-demo": `resource "terraform_data" "c" { input = "x" }`}),
		atHead: tree(map[string]string{"1-demo": "resource \"terraform_data\" \"c\" {\n  input = \"x\"\n}\n"}),
	})
	passes(t, scenario, res)
	says(t, scenario, res, "plans the same")
}

// Scenario: Another type only reports
func TestAnotherTypeOnlyReports(t *testing.T) {
	const scenario = "Another type only reports"
	for _, title := range []string{"feat: more", "fix: refactor the labels", "refactoring: x"} {
		t.Run(title, func(t *testing.T) {
			atBase, atHead := changesOne()
			res := compare(t, comparison{title: title, atBase: atBase, atHead: atHead})
			passes(t, scenario, res)
			listed(t, scenario, res, "terraform_data.c", "changed")
		})
	}
}

// newStage is a merge base with stage 1-demo and a head that adds stage 2-new.
func newStage() (atBase, atHead map[string]string) {
	return tree(map[string]string{"1-demo": `resource "terraform_data" "c" { input = "x" }`}),
		tree(map[string]string{
			"1-demo": `resource "terraform_data" "c" { input = "x" }`,
			"2-new":  `resource "terraform_data" "n" { input = "y" }`,
		})
}

// Scenario: A new stage
func TestANewStage(t *testing.T) {
	const scenario = "A new stage"
	atBase, atHead := newStage()
	res := compare(t, comparison{title: "feat: a stage", atBase: atBase, atHead: atHead})
	passes(t, scenario, res)
	says(t, scenario, res, "1-demo plans the same")
	for where, text := range map[string]string{"run page": res.Summary, "log": res.Stderr} {
		if !strings.Contains(text, "2-new doesn't exist at the merge base") {
			t.Errorf("Scenario %q: the %s doesn't say 2-new doesn't exist at the merge base:\n%s", scenario, where, text)
		}
	}
}

// notFitting is a merge base and a head whose planning scenario for 1-demo gives a stand-in
// value to an object only the head has.
func notFitting() (atBase, atHead map[string]string) {
	atBase = tree(map[string]string{"1-demo": `resource "terraform_data" "c" { input = "x" }`})
	atHead = tree(map[string]string{"1-demo": "resource \"terraform_data\" \"c\" { input = \"x\" }\nresource \"terraform_data\" \"extra\" { input = \"y\" }\n"})
	atHead[scenarioFile("1-demo")] = "override_resource {\n  target = terraform_data.extra\n  values = { output = \"z\" }\n}\n\n" + wholePlan
	return atBase, atHead
}

// Scenario: The head's scenario doesn't fit the merge base
func TestTheHeadsScenarioDoesntFitTheMergeBase(t *testing.T) {
	const scenario = "The head's scenario doesn't fit the merge base"
	atBase, atHead := notFitting()
	res := compare(t, comparison{title: "feat: more", atBase: atBase, atHead: atHead})
	passes(t, scenario, res)
	says(t, scenario, res, "1-demo can't be planned at the merge base", "Resource not found: terraform_data.extra")
}

// Scenario: A refactor whose stage the merge base can't plan
func TestARefactorWhoseStageTheMergeBaseCantPlan(t *testing.T) {
	const scenario = "A refactor whose stage the merge base can't plan"
	t.Run("a new stage", func(t *testing.T) {
		atBase, atHead := newStage()
		res := compare(t, comparison{title: "refactor: x", atBase: atBase, atHead: atHead})
		fails(t, scenario, res, "2-new")
	})
	t.Run("the scenario doesn't fit", func(t *testing.T) {
		atBase, atHead := notFitting()
		res := compare(t, comparison{title: "refactor: x", atBase: atBase, atHead: atHead})
		fails(t, scenario, res, "1-demo")
	})
}

// Scenario: A stage without a planning scenario
func TestAStageWithoutAPlanningScenario(t *testing.T) {
	const scenario = "A stage without a planning scenario"
	atBase, atHead := changesOne()
	delete(atHead, scenarioFile("1-demo"))
	res := compare(t, comparison{title: "feat: x", atBase: atBase, atHead: atHead})
	fails(t, scenario, res, "1-demo has no planning scenario ("+scenarioFile("1-demo")+")")
}

// Scenario: A stage the head can't plan
func TestAStageTheHeadCantPlan(t *testing.T) {
	const scenario = "A stage the head can't plan"
	atBase := tree(map[string]string{"1-demo": `resource "terraform_data" "c" { input = "x" }`})
	atHead := tree(map[string]string{"1-demo": `resource "terraform_data" "c" { input = var.missing }`})
	res := compare(t, comparison{title: "feat: x", atBase: atBase, atHead: atHead})
	fails(t, scenario, res, "1-demo can't be planned at the head", "Reference to undeclared input variable")
}

// Spec upstream-errors: when git fails, the comparison stops with git's own message.
func TestGitFailingStopsWithGitsOwnMessage(t *testing.T) {
	const scenario = "git fails (spec upstream-errors)"
	t.Run("merge base", func(t *testing.T) {
		res := compare(t, comparison{title: "feat: x", rules: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stderr: "fatal: Not a valid commit name 1111\n", Exit: 128}, "git", "merge-base"),
		}})
		fails(t, scenario, res, "fatal: Not a valid commit name 1111")
	})
	t.Run("archive", func(t *testing.T) {
		atBase, atHead := changesOne()
		res := compare(t, comparison{title: "feat: x", atBase: atBase, atHead: atHead, rules: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stderr: "fatal: not a tree object: 2222\n", Exit: 128}, "git", "archive").Ending(head),
		}})
		fails(t, scenario, res, "fatal: not a tree object: 2222")
	})
}

// requiresTacklersProvider is a stage 2 versions.tf that requires Tackler's provider.
const requiresTacklersProvider = `terraform {
  required_providers {
    github = {
      source  = "tunnel49.local/tackler/github"
      version = "0.0.1"
    }
  }
}
`

// Scenario: A stage the head can't plan
// Tackler's provider is built from each tree's own code for a stage that requires it
// (design.md, Decision 4); a build that fails at the head fails with Go's own message.
func TestTacklersProviderIsBuiltFromTheTreesCode(t *testing.T) {
	const scenario = "A stage the head can't plan"
	atBase := tree(map[string]string{"2-workloads": `resource "terraform_data" "c" { input = "x" }`})
	atHead := tree(map[string]string{"2-workloads": `resource "terraform_data" "c" { input = "x" }`})
	atHead["tofu/2-workloads/versions.tf"] = requiresTacklersProvider
	atHead["cmd/terraform-provider-github/main.go"] = "package main\n"
	res := compare(t, comparison{title: "feat: x", atBase: atBase, atHead: atHead, rules: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "main.go:1: syntax error near provider\n", Exit: 1}, "go", "build"),
	}})
	fails(t, scenario, res, "2-workloads can't be planned at the head", "syntax error near provider")
	built := false
	for _, c := range res.Calls {
		if c.Program == "go" && strings.HasSuffix(filepath.ToSlash(c.Dir), "/head/cmd/terraform-provider-github") {
			built = true
		}
	}
	if !built {
		t.Errorf("Scenario %q: the provider was not built from the head's cmd/terraform-provider-github: %v", scenario, res.Calls)
	}
}

// Scenario: A stage's scenario with several runs
// A run limited to the bootstrap set (the marker terraform_data.BOOTSTRAP_TARGETS, as the
// stage tests write it) plans each tree's own bootstrap.targets.
func TestARunLimitedToTheBootstrapSetPlansTheTreesOwnSet(t *testing.T) {
	const scenario = "A stage's scenario with several runs"
	set := wholePlan + "\nrun \"bootstrap_set\" {\n  command = plan\n\n  plan_options {\n    target = [terraform_data.BOOTSTRAP_TARGETS]\n  }\n}\n"
	atBase := tree(map[string]string{"0-boot": "resource \"terraform_data\" \"kept\" { input = \"x\" }\nresource \"terraform_data\" \"extra\" { input = \"y\" }\n"})
	atHead := tree(map[string]string{"0-boot": "resource \"terraform_data\" \"kept\" { input = \"x2\" }\nresource \"terraform_data\" \"extra\" { input = \"y\" }\n"})
	for _, files := range []map[string]string{atBase, atHead} {
		files["tofu/0-boot/bootstrap.targets"] = "# The bootstrap set.\nterraform_data.kept\n"
		files[scenarioFile("0-boot")] = set
	}
	res := compare(t, comparison{title: "feat: x", atBase: atBase, atHead: atHead})
	passes(t, scenario, res)
	for where, text := range map[string]string{"run page": res.Summary, "log": res.Stderr} {
		if !strings.Contains(text, "Changed: `terraform_data.kept` (input) in run `bootstrap_set`") && !strings.Contains(text, "Changed: terraform_data.kept (input) in run bootstrap_set") {
			t.Errorf("Scenario %q: the %s doesn't list terraform_data.kept as changed in run bootstrap_set:\n%s", scenario, where, text)
		}
	}
}
