// Behaviour tests for .github/workflows/apply.yaml, one per scenario of the requirement "The
// Apply workflow only runs the commands" in
// openspec/changes/apply-verifies-the-plan/specs/stage-apply/spec.md. The workflow is read as
// text, with the line reader in lines_test.go; design.md (Decision 11) gives its shape.
package workflows_test

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

const applyWorkflow = "apply.yaml"

// block is the value of key inside the step's top-level block name (such as env or with).
func (s step) block(name, key string) (string, bool) {
	top := s.lines[0].indent
	in := false
	for _, l := range s.lines {
		if l.indent == top {
			in = l.key == name
			continue
		}
		if in && l.key == key {
			return l.value, true
		}
	}
	return "", false
}

// entries are the keys and values directly inside the step's top-level block name.
func (s step) entries(name string) map[string]string {
	top := s.lines[0].indent
	out := map[string]string{}
	in := false
	inner := -1
	for _, l := range s.lines {
		if l.indent == top {
			in = l.key == name
			inner = -1
			continue
		}
		if !in {
			continue
		}
		if inner < 0 {
			inner = l.indent
		}
		if l.indent == inner && l.key != "" {
			out[l.key] = l.value
		}
	}
	return out
}

// expr normalises a `${{ … }}` expression's spacing: "${{steps.x.outputs.y}}" and
// "${{ steps.x.outputs.y }}" are the same.
func expr(v string) string {
	v = strings.TrimSpace(v)
	if !strings.HasPrefix(v, "${{") || !strings.HasSuffix(v, "}}") {
		return v
	}
	return "${{ " + strings.TrimSpace(v[3:len(v)-2]) + " }}"
}

// stepRunning is the index of the one step whose run: contains s, or -1 (failing the test
// when there is none or more than one).
func stepRunning(t *testing.T, ss []step, s string) int {
	t.Helper()
	at := -1
	for i, st := range ss {
		if run, ok := st.field("run"); ok && strings.Contains(run, s) {
			if at >= 0 {
				t.Errorf("more than one step runs %q (lines %d and %d)", s, ss[at].start, st.start)
			}
			at = i
		}
	}
	if at < 0 {
		t.Errorf("no step's run: contains %q", s)
	}
	return at
}

// stepUsing is the index of the one step whose uses: starts with action, or -1 (failing the
// test when there is none or more than one).
func stepUsing(t *testing.T, ss []step, action string) int {
	t.Helper()
	at := -1
	for i, st := range ss {
		if uses, _ := st.field("uses"); strings.HasPrefix(uses, action) {
			if at >= 0 {
				t.Errorf("more than one step uses %s (lines %d and %d)", action, ss[at].start, st.start)
			}
			at = i
		}
	}
	if at < 0 {
		t.Errorf("no step uses %s", action)
	}
	return at
}

// id is the step's id:, failing the test when it has none.
func id(t *testing.T, s step) string {
	t.Helper()
	v, ok := s.field("id")
	if !ok || v == "" {
		t.Errorf("the step at line %d has no id:", s.start)
	}
	return v
}

// Scenario: Apply starts by hand with a plan ID
func TestApplyStartsByHandWithAPlanID(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	for _, l := range lines {
		if l.key == "if" {
			t.Errorf("line %d: key if:", l.n)
		}
	}

	on := topLevel(lines, "on")
	if on < 0 {
		on = topLevel(lines, `"on"`)
	}
	if on < 0 {
		t.Fatalf("no top-level `on:`")
	}
	onBlock := children(lines, on)
	if got := keys(direct(onBlock)); strings.Join(got, ",") != "workflow_dispatch" {
		t.Fatalf("`on:` holds %q, want exactly workflow_dispatch", got)
	}
	dispatch := on + 1
	inputsAt := -1
	for i := dispatch + 1; i < len(lines) && lines[i].indent > lines[dispatch].indent; i++ {
		if lines[i].key == "inputs" && lines[i].indent == direct(children(lines, dispatch))[0].indent {
			inputsAt = i
		}
	}
	if got := keys(direct(children(lines, dispatch))); strings.Join(got, ",") != "inputs" {
		t.Errorf("workflow_dispatch holds %q, want only inputs", got)
	}
	if inputsAt < 0 {
		t.Fatalf("workflow_dispatch has no inputs")
	}
	inputs := direct(children(lines, inputsAt))
	if got := keys(inputs); strings.Join(got, ",") != "plan" {
		t.Fatalf("the inputs are %q, want exactly plan", got)
	}
	planAt := -1
	for i, l := range lines {
		if l.n == inputs[0].n {
			planAt = i
		}
	}
	required := false
	for _, c := range direct(children(lines, planAt)) {
		required = required || (c.key == "required" && c.value == "true")
	}
	if !required {
		t.Errorf("the input plan is not required: true")
	}

	name := topLevel(lines, "name")
	if name < 0 {
		t.Fatalf("no top-level `name:`")
	}
	if got := lines[name].value; got != "Setup · Apply" {
		t.Errorf("name: %q, want \"Setup · Apply\"", got)
	}
}

// permissionsOf are the entries of the permissions: block at lines[i], as "key: value".
func permissionsOf(t *testing.T, lines []line, i int) []string {
	t.Helper()
	if lines[i].value != "" {
		t.Errorf("line %d: permissions: %s, want a block", lines[i].n, lines[i].value)
		return nil
	}
	var got []string
	for _, c := range direct(children(lines, i)) {
		got = append(got, c.key+": "+c.value)
	}
	sort.Strings(got)
	return got
}

// Scenario: Apply's workflow holds no GitHub or Gandi credential
func TestApplysWorkflowHoldsNoGitHubOrGandiCredential(t *testing.T) {
	text, lines := read(t, applyWorkflow)
	lower := strings.ToLower(text)
	for _, s := range []string{"secrets.", "create-github-app-token", "gandi"} {
		if strings.Contains(lower, s) {
			t.Errorf("the workflow contains %q", s)
		}
	}
	// The permissions: blocks, by where they are: the workflow's, or a job's direct key.
	want := map[string]string{
		"":             "contents: read",
		"apply":        "actions: write; contents: read; id-token: write",
		"cancel-plans": "actions: write; contents: read",
	}
	jobs := map[int]string{} // line number of a job's direct key -> the job
	if at := topLevel(lines, "jobs"); at >= 0 {
		for _, j := range direct(children(lines, at)) {
			for i, l := range lines {
				if l.n == j.n {
					for _, c := range direct(children(lines, i)) {
						jobs[c.n] = j.key
					}
				}
			}
		}
	}
	found := map[string]int{}
	for i, l := range lines {
		if l.key != "permissions" {
			continue
		}
		where, ok := "", l.indent == 0
		if !ok {
			where, ok = jobs[l.n]
		}
		if !ok {
			t.Errorf("line %d: a permissions: block that is neither the workflow's nor a job's", l.n)
			continue
		}
		found[where]++
		if got := strings.Join(permissionsOf(t, lines, i), "; "); got != want[where] {
			t.Errorf("line %d: the permissions of %q (\"\" is the workflow) are %q, want %q", l.n, where, got, want[where])
		}
	}
	for where := range want {
		if found[where] != 1 {
			t.Errorf("%d permissions: blocks for %q (\"\" is the workflow), want 1", found[where], where)
		}
	}
	for where, n := range found {
		if _, ok := want[where]; !ok {
			t.Errorf("%d permissions: blocks for job %q, which should have none", n, where)
		}
	}
	allowed := map[string]bool{
		"actions/checkout":                    true,
		"./.github/actions/install-toolchain": true,
		"actions/download-artifact":           true,
		"google-github-actions/auth":          true,
	}
	for _, st := range steps(lines) {
		uses, ok := st.field("uses")
		if !ok {
			continue
		}
		action, _, _ := strings.Cut(uses, "@")
		if !allowed[action] {
			t.Errorf("line %d: a step uses %s, which is not actions/checkout, ./.github/actions/install-toolchain, actions/download-artifact or google-github-actions/auth", st.start, uses)
		}
	}
}

var (
	pinnedCheckout = regexp.MustCompile(`^actions/checkout@[0-9a-f]{40}$`)
	pinnedDownload = regexp.MustCompile(`^actions/download-artifact@[0-9a-f]{40}$`)
	pinnedAuth     = regexp.MustCompile(`^google-github-actions/auth@[0-9a-f]{40}$`)
)

// runnerTemp normalises the runner's temporary directory in a path or a shell line.
func runnerTemp(s string) string {
	s = strings.NewReplacer(`"`, "", "'", "", "${RUNNER_TEMP}", "$RUNNER_TEMP").Replace(s)
	re := regexp.MustCompile(`\$\{\{\s*runner\.temp\s*\}\}`)
	return re.ReplaceAllString(s, "$$RUNNER_TEMP")
}

// Scenario: Apply's steps run in order
func TestApplysStepsRunInOrder(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	ss := steps(job(t, lines, "apply"))
	if len(ss) < 2 {
		t.Fatalf("the job apply has %d steps", len(ss))
	}
	if uses, _ := ss[0].field("uses"); !strings.HasPrefix(uses, "actions/checkout@") {
		t.Errorf("the first step uses %q, want actions/checkout", uses)
	} else if !pinnedCheckout.MatchString(uses) {
		t.Errorf("line %d: %s is not pinned by commit hash", ss[0].start, uses)
	}
	if uses, _ := ss[1].field("uses"); uses != "./.github/actions/install-toolchain" {
		t.Errorf("the second step uses %q, want ./.github/actions/install-toolchain", uses)
	}

	operator := stepRunning(t, ss, "require-operator")
	requeue := stepRunning(t, ss, "requeue-plans")
	check := stepRunning(t, ss, "plan-id check-run")
	download := stepUsing(t, ss, "actions/download-artifact")
	open := stepRunning(t, ss, "plan-id open")
	auth := stepUsing(t, ss, "google-github-actions/auth")
	apply := stepRunning(t, ss, "stage apply")
	order := []int{0, 1, operator, requeue, check, download, open, auth, apply}
	for i := 1; i < len(order); i++ {
		if order[i] >= 0 && order[i-1] >= 0 && order[i] <= order[i-1] {
			t.Errorf("the steps are not in order: checkout, toolchain, require-operator, requeue-plans, plan-id check-run, download-artifact, plan-id open, auth, stage apply (step indexes %v)", order)
			break
		}
	}
	// The steps that build Tackler's provider and the sign-in image are left out (their own
	// scenarios place them).
	var all []int
	for _, s := range ss {
		if run, _ := s.field("run"); !strings.Contains(run, buildProvider) && !strings.Contains(run, buildSigninImage) {
			all = append(all, s.start)
		}
	}
	if len(all) != len(order) {
		t.Errorf("the job apply has %d steps besides the provider and image builds (at lines %v), want exactly the %d named", len(all), all, len(order))
	}

	if download >= 0 {
		s := ss[download]
		uses, _ := s.field("uses")
		if !pinnedDownload.MatchString(uses) {
			t.Errorf("line %d: %s is not pinned by commit hash", s.start, uses)
		}
		if v, _ := s.with("name"); v != "plan" {
			t.Errorf("line %d: the download fetches artifact %q, want plan", s.start, v)
		}
		if check >= 0 {
			want := "${{ steps." + id(t, ss[check]) + ".outputs.run }}"
			if v, _ := s.with("run-id"); expr(v) != want {
				t.Errorf("line %d: run-id is %q, want %s (the run plan-id check-run reported)", s.start, v, want)
			}
		}
		path, _ := s.with("path")
		dir := strings.TrimRight(runnerTemp(path), "/")
		if !strings.HasPrefix(dir, "$RUNNER_TEMP/") {
			t.Errorf("line %d: the download's path %q is not under the runner's temporary directory", s.start, path)
		} else if open >= 0 {
			run, _ := ss[open].field("run")
			if !strings.Contains(runnerTemp(run), dir) {
				t.Errorf("line %d: plan-id open is not run with the downloaded directory %s: %q", ss[open].start, dir, run)
			}
		}
	}
	if auth >= 0 {
		s := ss[auth]
		uses, _ := s.field("uses")
		if !pinnedAuth.MatchString(uses) {
			t.Errorf("line %d: %s is not pinned by commit hash", s.start, uses)
		}
		if v, ok := s.with("workload_identity_provider"); !ok || expr(v) != "${{ vars.GCP_WIF_PROVIDER }}" {
			t.Errorf("line %d: workload_identity_provider is %q (set %v), want ${{ vars.GCP_WIF_PROVIDER }}", s.start, v, ok)
		}
		if v, ok := s.with("project_id"); !ok || v != "${{ vars.GCP_SEED_PROJECT }}" {
			t.Errorf("line %d: project_id is %q (set %v), want ${{ vars.GCP_SEED_PROJECT }} (the sign-in names a project, so it doesn't warn)", s.start, v, ok)
		}
		for _, l := range s.lines {
			if l.key == "service_account" {
				t.Errorf("line %d: the sign-in names a service account", l.n)
			}
		}
	}
	for _, s := range steps(lines) {
		if run, ok := s.field("run"); ok && strings.Contains(run, "tofu ") {
			t.Errorf("line %d: a run: calls tofu: %q", s.start, run)
		}
	}
}

// Scenario: The plan ID never reaches a shell line
func TestThePlanIDNeverReachesAShellLine(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	ss := steps(lines)
	for _, s := range ss {
		if run, ok := s.field("run"); ok && strings.Contains(run, "${{") {
			t.Errorf("line %d: a run: holds an expression: %q", s.start, run)
		}
	}
	for _, cmd := range []string{"plan-id check-run", "plan-id open"} {
		at := stepRunning(t, ss, cmd)
		if at < 0 {
			continue
		}
		if v, ok := ss[at].block("env", "PLAN_ID"); !ok || expr(v) != "${{ inputs.plan }}" {
			t.Errorf("line %d: the step that runs %s gets PLAN_ID %q (set %v), want ${{ inputs.plan }} through env:", ss[at].start, cmd, v, ok)
		}
	}
}

// Scenario: Apply is told the stage by the opened plan
func TestApplyIsToldTheStageByTheOpenedPlan(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	ss := steps(lines)
	open := stepRunning(t, ss, "plan-id open")
	apply := stepRunning(t, ss, "stage apply")
	if open < 0 || apply < 0 {
		t.FailNow()
	}
	openID := id(t, ss[open])
	env := ss[apply].entries("env")
	run, _ := ss[apply].field("run")

	stageVar := ""
	for k, v := range env {
		if expr(v) == "${{ steps."+openID+".outputs.stage }}" {
			stageVar = k
		}
	}
	if stageVar == "" {
		t.Errorf("line %d: no env: entry of the step that runs stage apply is ${{ steps.%s.outputs.stage }}; env is %q", ss[apply].start, openID, env)
	} else if !strings.Contains(run, "$"+stageVar) && !strings.Contains(run, "${"+stageVar+"}") {
		t.Errorf("line %d: stage apply is not given $%s as its stage: %q", ss[apply].start, stageVar, run)
	}
	if v := env["PLANNED_GENERATION"]; expr(v) != "${{ steps."+openID+".outputs.state-generation }}" {
		t.Errorf("line %d: PLANNED_GENERATION is %q, want ${{ steps.%s.outputs.state-generation }}", ss[apply].start, v, openID)
	}
	for _, l := range ss[apply].lines {
		if strings.Contains(l.text, "outputs.modules") {
			t.Errorf("line %d: the step that runs stage apply takes the output modules: %q", l.n, l.text)
		}
	}
}

// planGroup is Plan's concurrency group: main's runs share Apply's, and a run on another branch has
// one of its own, so it waits for nothing and holds nothing up.
const planGroup = "${{ github.ref == 'refs/heads/main' && 'tackler-state' || format('plan-{0}', github.run_id) }}"

// concurrencyOf checks the workflow's concurrency group, cancel-in-progress and queue.
func concurrencyOf(t *testing.T, workflow string, lines []line, want string) {
	t.Helper()
	found := 0
	for i, l := range lines {
		if l.key != "concurrency" {
			continue
		}
		found++
		group, cancel, queue := "", "", ""
		for _, c := range direct(children(lines, i)) {
			switch c.key {
			case "group":
				group = c.value
			case "cancel-in-progress":
				cancel = c.value
			case "queue":
				queue = c.value
			}
		}
		if group != want || cancel != "false" || queue != "max" {
			t.Errorf("%s line %d: concurrency group %q, cancel-in-progress %q, queue %q; want %s, false and max", workflow, l.n, group, cancel, queue, want)
		}
	}
	if found != 1 {
		t.Errorf("%s has %d concurrency: blocks, want 1", workflow, found)
	}
}

// Scenario: Plan and Apply never run at the same time
func TestPlanAndApplyNeverRunAtTheSameTime(t *testing.T) {
	_, apply := read(t, applyWorkflow)
	_, plan := read(t, planWorkflow)
	concurrencyOf(t, planWorkflow, plan, planGroup)
	if at := topLevel(plan, "concurrency"); at < 0 {
		t.Errorf("%s has no concurrency group at the workflow's level", planWorkflow)
	}
	// Apply's one group is the job apply's own, so the job cancel-plans runs while a Plan does.
	concurrencyOf(t, applyWorkflow, apply, "tackler-state")
	if at := topLevel(apply, "concurrency"); at >= 0 {
		t.Errorf("%s line %d: a concurrency group at the workflow's level, want it in the job apply", applyWorkflow, apply[at].n)
	}
	applyJob := job(t, apply, "apply")
	if _, ok := jobKeys(t, apply, "apply")["concurrency"]; !ok {
		t.Errorf("the job apply has no concurrency group")
	}
	env := false
	for i, l := range applyJob {
		if l.key != "environment" {
			continue
		}
		env = env || l.value == "apply"
		for _, c := range direct(children(applyJob, i)) {
			env = env || (c.key == "name" && c.value == "apply")
		}
	}
	if !env {
		t.Errorf("the Apply job has no `environment: apply`")
	}
}

// fromVars are the env: entries of a step that come from repository variables.
func fromVars(s step) map[string]string {
	out := map[string]string{}
	for k, v := range s.entries("env") {
		if strings.Contains(v, "vars.") {
			out[k] = expr(v)
		}
	}
	return out
}

// Scenario: Apply gets the same inputs as Plan
func TestApplyGetsTheSameInputsAsPlan(t *testing.T) {
	_, apply := read(t, applyWorkflow)
	_, plan := read(t, planWorkflow)
	as, ps := steps(apply), steps(plan)
	a := stepRunning(t, as, "stage apply")
	p := stepRunning(t, ps, "stage plan-run")
	if a < 0 || p < 0 {
		t.FailNow()
	}
	got, want := fromVars(as[a]), fromVars(ps[p])
	if len(want) == 0 {
		t.Fatalf("the step that runs stage plan-run sets nothing from repository variables")
	}
	// From change plan-finds-keys-by-label, Plan sets KEYRING too (Decision 7); either way
	// Apply's comes from vars.GCP_KMS_KEYRING.
	if v, ok := want["KEYRING"]; ok && v != "${{ vars.GCP_KMS_KEYRING }}" {
		t.Errorf("Plan sets KEYRING from %q, want ${{ vars.GCP_KMS_KEYRING }}", v)
	}
	want["KEYRING"] = "${{ vars.GCP_KMS_KEYRING }}"
	for k, v := range want {
		if got[k] != v {
			t.Errorf("Apply's %s is %q, want %q as in Plan", k, got[k], v)
		}
	}
	for k, v := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("Apply sets %s from %q, which Plan does not set", k, v)
		}
	}
	for _, l := range as[a].lines {
		if strings.Contains(l.text, "github.token") {
			t.Errorf("line %d: the step that runs stage apply gets github.token: %q", l.n, l.text)
		}
	}
}

// --- Requirement: The Apply workflow names the key ring, not the keys
// (openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-apply/spec.md) ---

// Scenario: Apply's workflow passes the key ring only
func TestApplysWorkflowPassesTheKeyRingOnly(t *testing.T) {
	keyRingOnly(t, applyWorkflow, "stage apply")
}

// --- Requirement: Apply installs Tackler's provider from the checked-out code
// (openspec/specs/stage-apply/spec.md) ---

// Scenario: Apply installs Tackler's provider from the checked-out code
func TestApplyInstallsTacklersProviderFromTheCheckedOutCode(t *testing.T) {
	buildsTheProviderBeforeSigningIn(t, applyWorkflow, "apply")
}

// --- Requirement: Apply builds the sign-in image from the checked-out code
// (openspec/specs/stage-apply/spec.md) ---

// Scenario: Apply builds the image before signing in
func TestApplyBuildsTheImageBeforeSigningIn(t *testing.T) {
	buildsTheImageBeforeSigningIn(t, applyWorkflow, "apply", "SIGNIN_IMAGE", "SIGNIN_IMAGE_LAYOUT")
	// As the Plan workflow's step does: the same run: line.
	_, planLines := read(t, planWorkflow)
	_, applyLines := read(t, applyWorkflow)
	plan, apply := steps(planLines), steps(applyLines)
	p, a := stepRunning(t, plan, buildSigninImage), stepRunning(t, apply, buildSigninImage)
	if p >= 0 && a >= 0 {
		pr, _ := plan[p].field("run")
		ar, _ := apply[a].field("run")
		if pr != ar {
			t.Errorf("Apply builds the image with %q, Plan with %q", ar, pr)
		}
	}
}

// --- Requirement: Apply cancels the Plan runs that haven't finished before it waits
// (openspec/specs/stage-apply/spec.md) ---

// jobKeys are the direct keys of the job name, as key -> value.
func jobKeys(t *testing.T, lines []line, name string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, l := range direct(job(t, lines, name)) {
		out[l.key] = l.value
	}
	return out
}

// Scenario: Apply's first job cancels the Plan runs
func TestApplysFirstJobCancelsThePlanRuns(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	jobs := topLevel(lines, "jobs")
	if jobs < 0 {
		t.Fatalf("no top-level jobs:")
	}
	if got := keys(direct(children(lines, jobs))); strings.Join(got, ",") != "apply,cancel-plans" {
		t.Errorf("the jobs are %q, want exactly cancel-plans and apply", got)
	}
	if needs := strings.Trim(jobKeys(t, lines, "apply")["needs"], "[] "); needs != "cancel-plans" {
		t.Errorf("the job apply needs %q, want cancel-plans", needs)
	}
	first := jobKeys(t, lines, "cancel-plans")
	for _, k := range []string{"environment", "concurrency"} {
		if _, ok := first[k]; ok {
			t.Errorf("the job cancel-plans has %s:", k)
		}
	}

	ss := steps(job(t, lines, "cancel-plans"))
	if len(ss) != 4 {
		t.Fatalf("the job cancel-plans has %d steps, want 4: checkout, toolchain, require-operator, cancel-plans", len(ss))
	}
	if uses, _ := ss[0].field("uses"); !pinnedCheckout.MatchString(uses) {
		t.Errorf("line %d: the first step uses %q, want actions/checkout pinned by commit hash", ss[0].start, uses)
	}
	if uses, _ := ss[1].field("uses"); uses != "./.github/actions/install-toolchain" {
		t.Errorf("line %d: the second step uses %q, want ./.github/actions/install-toolchain", ss[1].start, uses)
	}
	if run, _ := ss[2].field("run"); !strings.Contains(run, "require-operator") {
		t.Errorf("line %d: the third step runs %q, want require-operator", ss[2].start, run)
	}
	if run, _ := ss[3].field("run"); !strings.Contains(run, "cancel-plans") {
		t.Errorf("line %d: the fourth step runs %q, want cancel-plans", ss[3].start, run)
	}
	if v, ok := ss[3].block("env", "GITHUB_TOKEN"); !ok || expr(v) != "${{ github.token }}" {
		t.Errorf("line %d: the step that runs cancel-plans gets GITHUB_TOKEN %q (set %v), want ${{ github.token }} through env:", ss[3].start, v, ok)
	}
}

// --- Requirement: Apply re-runs the Plans that arrived after it started

// Scenario: Apply re-runs the late Plans behind itself
func TestApplyRerunsTheLatePlansBehindItself(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	ss := steps(job(t, lines, "apply"))
	operator := stepRunning(t, ss, "require-operator")
	requeue := stepRunning(t, ss, "requeue-plans")
	if operator < 0 || requeue < 0 {
		t.FailNow()
	}
	if operator != 2 || requeue != 3 {
		t.Errorf("the job apply runs require-operator as step %d and requeue-plans as step %d, want them right after the checkout and the toolchain (2 and 3)", operator, requeue)
	}
	if v, ok := ss[requeue].block("env", "GITHUB_TOKEN"); !ok || expr(v) != "${{ github.token }}" {
		t.Errorf("line %d: the step that runs requeue-plans gets GITHUB_TOKEN %q (set %v), want ${{ github.token }} through env:", ss[requeue].start, v, ok)
	}
	for _, s := range steps(job(t, lines, "cancel-plans")) {
		if run, _ := s.field("run"); strings.Contains(run, "requeue-plans") {
			t.Errorf("line %d: the job cancel-plans runs requeue-plans", s.start)
		}
	}
}
