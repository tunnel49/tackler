// Behaviour tests for .github/workflows/untaint.yaml, one per scenario of the requirement "The
// Untaint workflow only runs the commands" in
// openspec/specs/stage-untaint/spec.md, from openspec/changes/archive/2026-12-14-untaint-a-stage-object. The workflow is read as
// text, with the line reader in lines_test.go and the helpers of apply_test.go and
// plan_test.go.
package workflows_test

import (
	"strings"
	"testing"
)

const untaintWorkflow = "untaint.yaml"

// inputNamed is the index in lines of the workflow_dispatch input name, or -1.
func inputNamed(lines []line, name string) int {
	inInputs := -1
	for i, l := range lines {
		if l.key == "inputs" {
			inInputs = l.indent
			continue
		}
		if inInputs >= 0 && l.indent <= inInputs {
			inInputs = -1
		}
		if inInputs >= 0 && l.key == name {
			return i
		}
	}
	return -1
}

// Scenario: Untaint starts by hand with a stage and an address
func TestUntaintStartsByHandWithAStageAndAnAddress(t *testing.T) {
	_, lines := read(t, untaintWorkflow)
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
	if got := keys(direct(children(lines, on))); strings.Join(got, ",") != "workflow_dispatch" {
		t.Fatalf("`on:` holds %q, want exactly workflow_dispatch", got)
	}
	dispatch := on + 1
	if got := keys(direct(children(lines, dispatch))); strings.Join(got, ",") != "inputs" {
		t.Fatalf("workflow_dispatch holds %q, want only inputs", got)
	}
	inputs := direct(children(lines, dispatch+1))
	if got := keys(inputs); strings.Join(got, ",") != "address,stage" {
		t.Fatalf("the inputs are %q, want exactly stage and address", got)
	}
	fields := func(name string) (map[string]string, []string) {
		at := inputNamed(lines, name)
		out := map[string]string{}
		var options []string
		for i, c := range children(lines, at) {
			if c.key != "" && c.indent == direct(children(lines, at))[0].indent {
				out[c.key] = c.value
				if c.key == "options" {
					for _, o := range direct(children(lines, at+1+i)) {
						options = append(options, unquote(o.text))
					}
				}
			}
		}
		return out, options
	}
	stage, options := fields("stage")
	if stage["type"] != "choice" || stage["required"] != "true" {
		t.Errorf("the input stage is type %q, required %q; want a required choice", stage["type"], stage["required"])
	}
	if strings.Join(options, ",") != "0-bootstrap,1-resman,2-workloads" {
		t.Errorf("the stage's options are %q, want 0-bootstrap, 1-resman and 2-workloads", options)
	}
	address, _ := fields("address")
	if address["type"] != "string" || address["required"] != "true" {
		t.Errorf("the input address is type %q, required %q; want a required string", address["type"], address["required"])
	}
	name := topLevel(lines, "name")
	if name < 0 {
		t.Fatalf("no top-level `name:`")
	}
	if got := lines[name].value; got != "Setup · Untaint" {
		t.Errorf("name: %q, want \"Setup · Untaint\"", got)
	}
}

// Scenario: Untaint's workflow holds no GitHub or Gandi credential
func TestUntaintsWorkflowHoldsNoGitHubOrGandiCredential(t *testing.T) {
	text, lines := read(t, untaintWorkflow)
	lower := strings.ToLower(text)
	for _, s := range []string{"secrets.", "create-github-app-token", "gandi"} {
		if strings.Contains(lower, s) {
			t.Errorf("the workflow contains %q", s)
		}
	}
	workflow, job := 0, 0
	for i, l := range lines {
		if l.key != "permissions" {
			continue
		}
		got := strings.Join(permissionsOf(t, lines, i), "; ")
		if l.indent == 0 {
			workflow++
			if got != "contents: read" {
				t.Errorf("line %d: the workflow's permissions are %q, want only contents: read", l.n, got)
			}
			continue
		}
		job++
		if got != "contents: read; id-token: write" {
			t.Errorf("line %d: the job's permissions are %q, want only contents: read and id-token: write", l.n, got)
		}
	}
	if workflow != 1 || job != 1 {
		t.Errorf("%d top-level and %d job permissions: blocks, want 1 of each", workflow, job)
	}
	allowed := map[string]bool{
		"actions/checkout":                    true,
		"./.github/actions/install-toolchain": true,
		"google-github-actions/auth":          true,
	}
	for _, st := range steps(lines) {
		if uses, ok := st.field("uses"); ok {
			if action, _, _ := strings.Cut(uses, "@"); !allowed[action] {
				t.Errorf("line %d: a step uses %s, which is not actions/checkout, ./.github/actions/install-toolchain or google-github-actions/auth", st.start, uses)
			}
		}
	}
}

// Scenario: Untaint's steps run in order
func TestUntaintsStepsRunInOrder(t *testing.T) {
	_, lines := read(t, untaintWorkflow)
	ss := steps(lines)
	if len(ss) < 2 {
		t.Fatalf("the workflow has %d steps", len(ss))
	}
	if uses, _ := ss[0].field("uses"); !pinnedCheckout.MatchString(uses) {
		t.Errorf("the first step uses %q, want actions/checkout pinned by commit hash", uses)
	}
	if uses, _ := ss[1].field("uses"); uses != "./.github/actions/install-toolchain" {
		t.Errorf("the second step uses %q, want ./.github/actions/install-toolchain", uses)
	}
	build := stepRunning(t, ss, buildProvider)
	operator := stepRunning(t, ss, "require-operator")
	auth := stepUsing(t, ss, "google-github-actions/auth")
	untaint := stepRunning(t, ss, "stage untaint")
	order := []int{0, 1, build, operator, auth, untaint}
	for i := 1; i < len(order); i++ {
		if order[i] < 0 || order[i-1] < 0 || order[i] <= order[i-1] {
			t.Errorf("the steps are not in order: checkout, toolchain, build-provider, require-operator, auth, stage untaint (step indexes %v)", order)
			break
		}
	}
	if len(ss) != len(order) {
		t.Errorf("the workflow has %d steps, want exactly the %d named", len(ss), len(order))
	}
	// As the Plan workflow's step builds the provider: the same run: line.
	_, planLines := read(t, planWorkflow)
	plan := steps(planLines)
	if p := stepRunning(t, plan, buildProvider); p >= 0 && build >= 0 {
		pr, _ := plan[p].field("run")
		ur, _ := ss[build].field("run")
		if pr != ur {
			t.Errorf("Untaint builds the provider with %q, Plan with %q", ur, pr)
		}
	}
	if auth >= 0 {
		s := ss[auth]
		if uses, _ := s.field("uses"); !pinnedAuth.MatchString(uses) {
			t.Errorf("line %d: %s is not pinned by commit hash", s.start, uses)
		}
		if v, ok := s.with("workload_identity_provider"); !ok || expr(v) != "${{ vars.GCP_WIF_PROVIDER }}" {
			t.Errorf("line %d: workload_identity_provider is %q (set %v), want ${{ vars.GCP_WIF_PROVIDER }}", s.start, v, ok)
		}
		for _, l := range s.lines {
			if l.key == "service_account" {
				t.Errorf("line %d: the sign-in names a service account", l.n)
			}
		}
	}
	for _, s := range ss {
		run, _ := s.field("run")
		if strings.Contains(run, "tofu ") || strings.Contains(run, buildSigninImage) {
			t.Errorf("line %d: a run: calls tofu or builds the sign-in image: %q", s.start, run)
		}
	}
}

// Scenario: The inputs never reach a shell line
func TestTheInputsNeverReachAShellLine(t *testing.T) {
	_, lines := read(t, untaintWorkflow)
	ss := steps(lines)
	for _, s := range ss {
		if run, ok := s.field("run"); ok && strings.Contains(run, "${{") {
			t.Errorf("line %d: a run: holds an expression: %q", s.start, run)
		}
	}
	u := stepRunning(t, ss, "stage untaint")
	if u < 0 {
		t.FailNow()
	}
	from := map[string]bool{}
	for _, v := range ss[u].entries("env") {
		from[expr(v)] = true
	}
	for _, want := range []string{"${{ inputs.stage }}", "${{ inputs.address }}"} {
		if !from[want] {
			t.Errorf("the step that runs stage untaint gets nothing from %s through env:", want)
		}
	}
}

// Scenario: Untaint never runs beside Plan or Apply
func TestUntaintNeverRunsBesidePlanOrApply(t *testing.T) {
	_, lines := read(t, untaintWorkflow)
	concurrencyOf(t, untaintWorkflow, lines)
	env, timeout := false, false
	for _, l := range lines {
		env = env || (l.key == "environment" && l.value == "apply")
		timeout = timeout || (l.key == "timeout-minutes" && l.value != "")
	}
	if !env {
		t.Errorf("the Untaint job has no `environment: apply`")
	}
	if !timeout {
		t.Errorf("the Untaint job has no timeout-minutes:")
	}
}

// Scenario: Untaint gets the seed project, bucket and key ring from repository variables
func TestUntaintGetsTheSeedProjectBucketAndKeyRingFromRepositoryVariables(t *testing.T) {
	_, lines := read(t, untaintWorkflow)
	ss := steps(lines)
	u := stepRunning(t, ss, "stage untaint")
	if u < 0 {
		t.FailNow()
	}
	got := fromVars(ss[u])
	want := map[string]string{
		"SEED_PROJECT": "${{ vars.GCP_SEED_PROJECT }}",
		"STATE_BUCKET": "${{ vars.GCP_STATE_BUCKET }}",
		"KEYRING":      "${{ vars.GCP_KMS_KEYRING }}",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("Untaint's %s is %q, want %s", k, got[k], v)
		}
	}
	for k, v := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("Untaint sets %s from %q, which it doesn't need", k, v)
		}
	}
	for _, l := range ss[u].lines {
		if strings.Contains(l.text, "github.token") {
			t.Errorf("line %d: the step that runs stage untaint gets github.token: %q", l.n, l.text)
		}
	}
}
