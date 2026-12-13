// Behaviour tests for .github/workflows/app-import.yaml, one per scenario of the requirement
// "The App import workflow only runs the command, named after its App" in
// openspec/specs/app-key-import/spec.md. The workflow is read as text,
// with the line reader in lines_test.go.
package workflows_test

import (
	"slices"
	"strings"
	"testing"
)

const appImportWorkflow = "app-import.yaml"

// Scenario: The workflow is started by hand with a code and its App
// (five App names, t49-tackler-signin among them: openspec/changes/signin-app-secret.)
func TestTheAppImportIsStartedByHandWithACode(t *testing.T) {
	_, lines := read(t, appImportWorkflow)
	on := topLevel(lines, "on")
	if on < 0 {
		t.Fatal("no on:")
	}
	triggers := keys(direct(children(lines, on)))
	if len(triggers) != 1 || triggers[0] != "workflow_dispatch" {
		t.Errorf("triggers %v, want only workflow_dispatch", triggers)
	}
	var inputs []string
	required := map[string]string{}
	var options []string
	for i, l := range lines {
		if l.key == "inputs" && i > on {
			for _, in := range direct(children(lines, i)) {
				inputs = append(inputs, in.key)
			}
			for j, in := range lines {
				if j <= i || in.indent <= l.indent {
					continue
				}
				if !containsLine(children(lines, i), in) {
					break
				}
				if in.indent == l.indent+2 {
					for _, c := range children(lines, j) {
						if c.key == "required" {
							required[in.key] = c.value
						}
						if c.key == "options" {
							for _, o := range children(lines, indexOf(lines, c)) {
								options = append(options, strings.Trim(o.text, `"`))
							}
						}
					}
				}
			}
			break
		}
	}
	if strings.Join(inputs, ",") != "code,app" || required["code"] != "true" || required["app"] != "true" {
		t.Errorf("inputs %v (required %v), want two required inputs, code and app", inputs, required)
	}
	if want := "t49-tackler-labels,t49-tackler-plan,t49-tackler-repos,t49-tackler-signin,t49-tackler-tracking"; strings.Join(sorted(options), ",") != want {
		t.Errorf("app options %v, want the five App names %s", options, want)
	}
	envs := 0
	for _, l := range lines {
		if l.key == "environment" {
			envs++
			if l.value != "app-import" {
				t.Errorf("line %d: environment %q, want app-import", l.n, l.value)
			}
		}
	}
	if envs != 1 {
		t.Errorf("%d environment: lines, want 1 (the job's)", envs)
	}
}

// Scenario: The operator check comes first
func TestTheAppImportChecksTheOperatorFirst(t *testing.T) {
	_, lines := read(t, appImportWorkflow)
	ss := steps(lines)
	operator := stepRunning(t, ss, "go run ./cmd/require-operator")
	importing := stepRunning(t, ss, "go run ./cmd/app-import")
	signIn := -1
	for i, s := range ss {
		if uses, _ := s.field("uses"); strings.HasPrefix(uses, "google-github-actions/auth@") {
			signIn = i
		}
	}
	if operator < 0 || importing < 0 || signIn < 0 {
		t.Fatalf("steps: operator check %d, sign-in %d, import %d", operator, signIn, importing)
	}
	for i := 0; i < operator; i++ {
		uses, _ := ss[i].field("uses")
		if !strings.HasPrefix(uses, "actions/checkout@") && uses != "./.github/actions/install-toolchain" {
			t.Errorf("line %d: a step before the operator check that is neither the checkout nor the toolchain", ss[i].start)
		}
	}
	if !(operator < signIn && signIn < importing) {
		t.Errorf("order: operator check %d, sign-in %d, import %d; want operator check, then sign-in, then import", operator, signIn, importing)
	}
	if n := strings.Count(strings.Join(func() []string {
		var out []string
		for _, s := range ss {
			r, _ := s.field("run")
			out = append(out, r)
		}
		return out
	}(), "\n"), "./cmd/app-import"); n != 1 {
		t.Errorf("the import runs %d times, want once", n)
	}
	if v, _ := ss[signIn].with("workload_identity_provider"); expr(v) != "${{ vars.GCP_WIF_PROVIDER }}" {
		t.Errorf("sign-in provider %q", v)
	}
}

// Scenario: Imports started one after another all run
func TestImportsStartedOneAfterAnotherAllRun(t *testing.T) {
	_, lines := read(t, appImportWorkflow)
	for _, l := range lines {
		if l.key == "concurrency" {
			t.Errorf("line %d: concurrency: a third queued run would cancel the second, and its one-time code expires unused", l.n)
		}
	}
}

// Scenario: The run is named after the App
func TestTheImportRunIsNamedAfterTheApp(t *testing.T) {
	_, lines := read(t, appImportWorkflow)
	i := topLevel(lines, "run-name")
	if i < 0 || !strings.Contains(lines[i].value, "${{ inputs.app }}") {
		t.Errorf("run-name doesn't name the App (inputs.app)")
	}
}

func containsLine(block []line, l line) bool {
	for _, b := range block {
		if b.n == l.n {
			return true
		}
	}
	return false
}

func indexOf(lines []line, l line) int {
	for i, x := range lines {
		if x.n == l.n {
			return i
		}
	}
	return -1
}

func sorted(s []string) []string {
	out := append([]string{}, s...)
	slices.Sort(out)
	return out
}
