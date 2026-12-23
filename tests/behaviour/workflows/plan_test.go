// Behaviour tests for .github/workflows/plan.yaml, one per scenario of the requirement "The Plan
// workflow only runs the command" in openspec/specs/plan-run/spec.md, as modified by
// openspec/changes/seal-the-plan/specs/plan-run/spec.md. The workflow is
// read as text, with the line reader in lines_test.go.
package workflows_test

import (
	"maps"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const planWorkflow = "plan.yaml"

// Scenario: The workflow has no inputs and no conditions (modified by
// openspec/specs/plan-run/spec.md: the untaint inputs are the only inputs)
func TestTheWorkflowHasNoInputsAndNoConditions(t *testing.T) {
	_, lines := read(t, planWorkflow)
	inputsAt := -1
	for _, l := range job(t, lines, "plan") {
		if l.key == "if" {
			t.Errorf("line %d: key %s:", l.n, l.key)
		}
	}
	for i, l := range lines {
		if l.key == "inputs" {
			if inputsAt >= 0 {
				t.Errorf("line %d: a second inputs: key", l.n)
			}
			inputsAt = i
		}
	}
	if inputsAt < 0 {
		t.Errorf("no inputs: key; want the untaint inputs under workflow_dispatch")
	}
	if got := keys(direct(dispatchBlock(t, lines))); strings.Join(got, ",") != "inputs" {
		t.Errorf("workflow_dispatch holds %q, want only inputs", got)
	}
	inputs := dispatchInputs(t, lines)
	if len(inputs) != 2 || inputs[untaintStageInput] == nil || inputs[untaintInput] == nil {
		t.Errorf("workflow_dispatch's inputs are %v, want exactly the untaint inputs %s and %s", inputs, untaintStageInput, untaintInput)
	}

	on := topLevel(lines, "on")
	if on < 0 {
		on = topLevel(lines, `"on"`)
	}
	if on < 0 {
		t.Fatalf("no top-level `on:`")
	}
	if lines[on].value != "" {
		t.Errorf("`on:` is %q; want a block with workflow_dispatch and push", lines[on].value)
	}
	onBlock := children(lines, on)
	if got := keys(direct(onBlock)); strings.Join(got, ",") != "push,workflow_dispatch" {
		t.Errorf("`on:` holds %q, want exactly workflow_dispatch and push", got)
	}
	for i := on + 1; i < len(lines) && lines[i].indent > lines[on].indent; i++ {
		l := lines[i]
		if l.indent != direct(onBlock)[0].indent {
			continue
		}
		switch l.key {
		case "push":
			push := children(lines, i)
			if got := keys(direct(push)); strings.Join(got, ",") != "branches-ignore" {
				t.Errorf("push holds %q, want only branches-ignore", got)
				continue
			}
			b := push[0]
			value := strings.Join(strings.Fields(strings.NewReplacer(`"`, "", "'", "").Replace(b.value)), "")
			if value == "" {
				var items []string
				for _, c := range push[1:] {
					items = append(items, unquote(c.text))
				}
				value = "[" + strings.Join(items, ",") + "]"
			}
			if value != "[main]" {
				t.Errorf("push ignores the branches %s, want [main] only", value)
			}
		}
	}

	name := topLevel(lines, "name")
	if name < 0 {
		t.Fatalf("no top-level `name:`")
	}
	if got := lines[name].value; got != "Setup · Plan" {
		t.Errorf("name: %q, want \"Setup · Plan\"", got)
	}
}

// Scenario: The workflow holds no GitHub or Gandi credential
func TestTheWorkflowHoldsNoGitHubOrGandiCredential(t *testing.T) {
	text, lines := read(t, planWorkflow)
	lower := strings.ToLower(text)
	for _, s := range []string{"secrets.", "create-github-app-token", "gandi"} {
		if strings.Contains(lower, s) {
			t.Errorf("the workflow contains %q", s)
		}
	}
	found := 0
	for _, l := range job(t, lines, "plan") {
		if l.key == "permissions" {
			t.Errorf("line %d: the job plan has permissions of its own", l.n)
		}
	}
	for i, l := range lines {
		if l.key != "permissions" || l.indent != 0 {
			continue
		}
		found++
		if l.value != "" {
			t.Errorf("line %d: permissions: %s, want only contents: read, id-token: write and issues: write", l.n, l.value)
			continue
		}
		var got []string
		for _, c := range direct(children(lines, i)) {
			got = append(got, c.key+": "+c.value)
		}
		sort.Strings(got)
		if strings.Join(got, "; ") != "contents: read; id-token: write; issues: write" {
			t.Errorf("line %d: permissions are %q, want only contents: read, id-token: write and issues: write", l.n, got)
		}
	}
	if found == 0 {
		t.Errorf("no permissions: block; want only contents: read, id-token: write and issues: write")
	}
}

// planRunStep is the index of the step whose run: holds `stage plan-run`, failing the test
// unless there is exactly one.
func planRunStep(t *testing.T, ss []step) int {
	t.Helper()
	at := -1
	for i, s := range ss {
		if run, ok := s.field("run"); ok && strings.Contains(run, "stage plan-run") {
			if at >= 0 {
				t.Errorf("more than one step runs `stage plan-run` (lines %d and %d)", ss[at].start, s.start)
			}
			at = i
		}
	}
	if at < 0 {
		t.Errorf("no step's run: contains `stage plan-run`")
	}
	return at
}

var planOneStage = regexp.MustCompile(`stage plan\s+\S`)

// Scenario: The workflow runs the command once
func TestTheWorkflowRunsTheCommandOnce(t *testing.T) {
	_, lines := read(t, planWorkflow)
	ss := steps(lines)
	planRunStep(t, ss)
	for _, s := range ss {
		if run, ok := s.field("run"); ok && planOneStage.MatchString(run) {
			t.Errorf("the step at line %d plans one stage: %q", s.start, run)
		}
	}

	env := false
	for i, l := range lines {
		switch l.key {
		case "environment":
			if l.value == "plan" {
				env = true
			}
			for _, c := range direct(children(lines, i)) {
				env = env || (c.key == "name" && c.value == "plan")
			}
		}
	}
	if !env {
		t.Errorf("the job has no `environment: plan`")
	}
}

var pinned = regexp.MustCompile(`^google-github-actions/auth@[0-9a-f]{40}$`)

// Scenario: The workflow signs in once, as the plan environment
func TestTheWorkflowSignsInOnceAsThePlanEnvironment(t *testing.T) {
	_, lines := read(t, planWorkflow)
	ss := steps(lines)
	auth := -1
	for i, s := range ss {
		uses, _ := s.field("uses")
		if !strings.HasPrefix(uses, "google-github-actions/auth") {
			continue
		}
		if auth >= 0 {
			t.Errorf("more than one step uses google-github-actions/auth (lines %d and %d)", ss[auth].start, s.start)
		}
		auth = i
		if !pinned.MatchString(uses) {
			t.Errorf("line %d: %s is not pinned by commit hash", s.start, uses)
		}
		for _, l := range s.lines {
			if l.key == "service_account" {
				t.Errorf("line %d: the sign-in names a service account", l.n)
			}
		}
	}
	if auth < 0 {
		t.Fatalf("no step uses google-github-actions/auth")
	}
	if run := planRunStep(t, ss); run >= 0 && run < auth {
		t.Errorf("the step that runs `stage plan-run` (line %d) comes before the sign-in (line %d)", ss[run].start, ss[auth].start)
	}
}

var pinnedUpload = regexp.MustCompile(`^actions/upload-artifact@[0-9a-f]{40}$`)

// Scenario: The workflow keeps the sealed plan for seven days
func TestTheWorkflowKeepsTheSealedPlanForSevenDays(t *testing.T) {
	_, lines := read(t, planWorkflow)
	ss := steps(lines)
	run := planRunStep(t, ss)
	upload := -1
	for i, s := range ss {
		uses, _ := s.field("uses")
		runText, _ := s.field("run")
		if strings.HasPrefix(uses, "actions/upload-artifact") {
			if upload >= 0 {
				t.Errorf("more than one step uses actions/upload-artifact (lines %d and %d)", ss[upload].start, s.start)
			}
			upload = i
			continue
		}
		if strings.Contains(strings.ToLower(uses), "upload") || strings.Contains(strings.ToLower(runText), "upload") {
			t.Errorf("the step at line %d uploads something", s.start)
		}
	}
	if upload < 0 {
		t.Fatalf("no step uses actions/upload-artifact")
	}
	s := ss[upload]
	if uses, _ := s.field("uses"); !pinnedUpload.MatchString(uses) {
		t.Errorf("line %d: %s is not pinned by commit hash", s.start, uses)
	}
	if run >= 0 && upload < run {
		t.Errorf("the upload (line %d) comes before the step that runs `stage plan-run` (line %d)", s.start, ss[run].start)
	}
	for key, want := range map[string]string{
		"name":                 "plan",
		"path":                 "sealed-plan/",
		"include-hidden-files": "true",
		"retention-days":       "7",
		"if-no-files-found":    "ignore",
	} {
		if v, ok := s.with(key); !ok || strings.TrimSpace(v) != want {
			t.Errorf("line %d: with.%s is %q (set %v), want %q", s.start, key, v, ok, want)
		}
	}
	for _, l := range s.lines {
		if l.key == "if" && l.indent == s.lines[0].indent {
			t.Errorf("line %d: the upload step has an if:", l.n)
		}
	}
}

// caches are the actions that restore a GitHub Actions cache.
var caches = regexp.MustCompile(`^actions/(cache|setup-go|setup-node)(/restore)?@`)

// Scenario: The workflow restores no cache
// (an earlier push to a branch could have filled it, and Apply runs what the sealed plan holds)
func TestTheWorkflowRestoresNoCache(t *testing.T) {
	for _, file := range []string{planWorkflow, "../actions/install-toolchain/action.yaml"} {
		_, lines := read(t, file)
		for _, l := range lines {
			if l.key == "uses" && caches.MatchString(l.value) {
				t.Errorf("%s line %d restores a cache: %s", file, l.n, l.value)
			}
		}
	}
}

// --- Requirement: The Plan workflow takes its settings from the branch `environment`
// (openspec/specs/plan-run/spec.md) ---

// readSettings is the step that hands the later steps the settings the bootstrap run printed.
const readSettings = `cat environment/bootstrap.env >> "$GITHUB_ENV"`

// settingsFromTheBranch checks that a workflow's job takes the bootstrap's settings from the
// branch environment only: read once, after the checkouts and before the sign-in, which uses them;
// set nowhere else; and no repository variable read but those in vars, each on the step that
// runs command.
func settingsFromTheBranch(t *testing.T, workflow, jobName, command string, vars map[string]string) {
	t.Helper()
	text, lines := read(t, workflow)
	ss := steps(job(t, lines, jobName))
	reads, signIn := stepRunning(t, ss, readSettings), stepUsing(t, ss, "google-github-actions/auth@")
	at := stepRunning(t, ss, command)
	if reads < 0 || signIn < 0 || at < 0 {
		t.FailNow()
	}
	if run, _ := ss[reads].field("run"); run != readSettings {
		t.Errorf("line %d: the step that reads the settings runs %q, want only %q", ss[reads].start, run, readSettings)
	}
	branch := reads - 1
	if uses, _ := ss[branch].field("uses"); !strings.HasPrefix(uses, "actions/checkout@") {
		t.Fatalf("line %d: the step before the settings are read uses %q, want actions/checkout", ss[branch].start, uses)
	}
	for name, want := range map[string]string{"ref": "refs/heads/environment", "path": "environment", "persist-credentials": "false"} {
		if v, _ := ss[branch].with(name); v != want {
			t.Errorf("the settings' checkout has %s %q, want %q", name, v, want)
		}
	}
	if !(0 < branch && reads < signIn && signIn < at) {
		t.Errorf("order: settings %d, sign-in %d, %s %d", reads, signIn, command, at)
	}
	for name, want := range map[string]string{"workload_identity_provider": "${{ env.WIF_PROVIDER }}", "project_id": "${{ env.SEED_PROJECT }}"} {
		if v, _ := ss[signIn].with(name); expr(v) != want {
			t.Errorf("the sign-in's %s is %q, want %s", name, v, want)
		}
	}
	for _, l := range lines {
		switch l.key {
		case "WIF_PROVIDER", "SEED_PROJECT", "SEED_PROJECT_NUMBER", "STATE_BUCKET", "KEYRING", "ORG_ID", "BILLING_ACCOUNT":
			t.Errorf("line %d sets %s, which only bootstrap.env may", l.n, l.key)
		}
	}
	if got := fromVars(ss[at]); !maps.Equal(got, vars) {
		t.Errorf("the step that runs %s sets %v from repository variables, want %v", command, got, vars)
	}
	if n := strings.Count(text, "vars."); n != len(vars) {
		t.Errorf("%s reads %d repository variables, want %d", workflow, n, len(vars))
	}
}

// alertEmail is the one setting that stays a repository variable: an address, kept out of the
// repository.
var alertEmail = map[string]string{"ALERT_EMAIL": "${{ vars.GCP_ALERT_EMAIL }}"}

// Scenario: Plan's settings come from the branch `environment`
func TestPlansSettingsComeFromTheEnvironmentBranch(t *testing.T) {
	settingsFromTheBranch(t, planWorkflow, "plan", "stage plan-run", alertEmail)
	// The runner sets these itself; neither an env: key nor a line written to $GITHUB_ENV may.
	_, lines := read(t, planWorkflow)
	for _, l := range lines {
		for _, name := range []string{"GITHUB_REPOSITORY_ID", "GITHUB_REPOSITORY_OWNER_ID", "GITHUB_REPOSITORY_OWNER"} {
			if l.key == name || strings.Contains(l.text, name+"=") {
				t.Errorf("line %d sets %s: %q", l.n, name, l.text)
			}
		}
	}
}

// --- Requirement: Plan builds Tackler's provider from the checked-out code
// (openspec/specs/plan-run/spec.md; design.md Decision 1) ---

// buildProvider is what a step's run: holds when it builds the provider from the checked-out
// code: the build tool in the workspace, not one fetched by version.
const buildProvider = "./cmd/build-provider"

// fetches are the ways a step's run: could download something.
var fetches = regexp.MustCompile(`\b(curl|wget)\b|gh\s+release\s+download|go\s+install\s+\S+@`)

// Scenario: The workflow builds the provider before signing in
func TestTheWorkflowBuildsTheProviderBeforeSigningIn(t *testing.T) {
	buildsTheProviderBeforeSigningIn(t, planWorkflow, "plan")
}

// buildsTheProviderBeforeSigningIn checks that exactly one step of the workflow's job builds
// Tackler's provider from the checked-out code, after that job's toolchain and before the Google
// sign-in, and that no step of the workflow downloads it.
func buildsTheProviderBeforeSigningIn(t *testing.T, workflow, jobName string) {
	t.Helper()
	_, lines := read(t, workflow)
	ss := steps(job(t, lines, jobName))
	build := stepRunning(t, ss, buildProvider)
	toolchain := stepUsing(t, ss, "./.github/actions/install-toolchain")
	auth := stepUsing(t, ss, "google-github-actions/auth")
	if build >= 0 && toolchain >= 0 && build < toolchain {
		t.Errorf("the provider is built (line %d) before the toolchain is installed (line %d)", ss[build].start, ss[toolchain].start)
	}
	if build >= 0 && auth >= 0 && build > auth {
		t.Errorf("the provider is built (line %d) after the sign-in (line %d)", ss[build].start, ss[auth].start)
	}
	if build >= 0 {
		if uses, ok := ss[build].field("uses"); ok {
			t.Errorf("the build step at line %d also uses %s", ss[build].start, uses)
		}
	}

	// AND no step downloads Tackler's provider: nothing fetched by a run: line, no downloaded
	// artifact but the sealed plan, and no step but the build names the provider.
	buildAt := -1
	if build >= 0 {
		buildAt = ss[build].start
	}
	for _, s := range steps(lines) {
		uses, _ := s.field("uses")
		run, _ := s.field("run")
		// Apply fetches the sealed plan (artifact plan), which its own scenarios cover.
		if name, _ := s.with("name"); strings.HasPrefix(uses, "actions/download-artifact") && name != "plan" {
			t.Errorf("the step at line %d downloads artifact %q", s.start, name)
		}
		if fetches.MatchString(run) {
			t.Errorf("the step at line %d downloads something: %q", s.start, run)
		}
		if s.start == buildAt {
			continue
		}
		for _, l := range s.lines {
			if strings.Contains(l.text, "terraform-provider-github") || strings.Contains(l.text, "tunnel49.local") {
				t.Errorf("line %d, outside the build step, names Tackler's provider: %q", l.n, l.text)
			}
		}
	}
}

// --- Requirement: Plan builds the sign-in image from the checked-out code
// (openspec/specs/plan-run/spec.md) ---

// buildSigninImage is what a step's run: holds when it builds the sign-in image from the
// checked-out code.
const buildSigninImage = "./cmd/build-signin-image"

// containerTools are the ways a step could build or push an image other than the build tool.
var containerTools = regexp.MustCompile(`\b(docker|podman|buildah|crane|skopeo|kaniko|ko|oras|nerdctl)\b|gcloud\s+(builds|artifacts)|\bpush\b`)

// Scenario: The workflow builds the image before signing in
func TestTheWorkflowBuildsTheImageBeforeSigningIn(t *testing.T) {
	buildsTheImageBeforeSigningIn(t, planWorkflow, "plan", "SIGNIN_IMAGE")
}

// buildsTheImageBeforeSigningIn checks that exactly one step of the workflow's job builds the
// sign-in image from the checked-out code, after that job's toolchain and before the Google
// sign-in; that no line of the workflow sets any of settings (the build hands them on); and that no step pushes an image or uses
// a container tool.
func buildsTheImageBeforeSigningIn(t *testing.T, workflow, jobName string, settings ...string) {
	t.Helper()
	_, lines := read(t, workflow)
	js := steps(job(t, lines, jobName))
	build := stepRunning(t, js, buildSigninImage)
	toolchain := stepUsing(t, js, "./.github/actions/install-toolchain")
	auth := stepUsing(t, js, "google-github-actions/auth")
	if build >= 0 && toolchain >= 0 && build < toolchain {
		t.Errorf("the image is built (line %d) before the toolchain is installed (line %d)", js[build].start, js[toolchain].start)
	}
	if build >= 0 && auth >= 0 && build > auth {
		t.Errorf("the image is built (line %d) after the sign-in (line %d)", js[build].start, js[auth].start)
	}
	if build >= 0 {
		if uses, ok := js[build].field("uses"); ok {
			t.Errorf("the build step at line %d also uses %s", js[build].start, uses)
		}
	}
	ss := steps(lines)
	// AND no step sets the settings from anything but that build, which hands them on through
	// GITHUB_ENV itself.
	for _, l := range lines {
		for _, name := range settings {
			if l.key == name || strings.Contains(l.text, name+"=") || strings.Contains(l.text, name+" =") {
				t.Errorf("line %d sets %s: %q", l.n, name, l.text)
			}
		}
	}
	// AND no step pushes an image or uses a container tool.
	for _, s := range ss {
		uses, _ := s.field("uses")
		run, _ := s.field("run")
		if containerTools.MatchString(run) || containerTools.MatchString(uses) || strings.HasPrefix(uses, "docker://") {
			t.Errorf("the step at line %d uses a container tool: %q %q", s.start, uses, run)
		}
	}
}

// --- Requirement: The Plan workflow keeps the steps issue
// (openspec/changes/archive/2026-12-15-manual-steps-issue/specs/plan-run/spec.md) ---

// Scenario: The workflow keeps the steps issue
func TestTheWorkflowKeepsTheStepsIssue(t *testing.T) {
	_, lines := read(t, planWorkflow)
	plan := job(t, lines, "plan")
	ss := steps(plan)
	at := stepRunning(t, ss, "manual-issue")
	upload := stepUsing(t, ss, "actions/upload-artifact")
	if at < 0 || upload < 0 {
		return
	}
	if at < upload {
		t.Errorf("the step that runs manual-issue (line %d) comes before the one that keeps the sealed plan (line %d)", ss[at].start, ss[upload].start)
	}
	if v, ok := ss[at].block("env", "GITHUB_TOKEN"); !ok || expr(v) != "${{ github.token }}" {
		t.Errorf("the step that runs manual-issue sets GITHUB_TOKEN to %q (set %v), want ${{ github.token }}", v, ok)
	}
	n := 0
	for _, l := range plan {
		if strings.Contains(strings.ReplaceAll(l.text, " ", ""), "github.token") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d lines of the job plan contain github.token, want only the manual-issue step's", n)
	}
}

// Scenario: The title of a branch's run
func TestTheTitleOfABranchsRun(t *testing.T) {
	_, lines := read(t, planWorkflow)
	i := topLevel(lines, "run-name")
	if i < 0 {
		t.Fatal("no run-name: GitHub titles a branch's run with its last commit")
	}
	if want := "${{ github.ref != 'refs/heads/main' && github.ref_name || '' }}"; lines[i].value != want {
		t.Errorf("line %d: run-name is %q, want %q", lines[i].n, lines[i].value, want)
	}
}
