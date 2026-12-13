package workflows_test

// Workflow tests of the console image build (openspec/changes/archive/2026-12-13-console-sign-in:
// specs/plan-run/spec.md and specs/stage-apply/spec.md).

import "testing"

// buildConsole is what a step's run: holds when it builds the console image from the
// checked-out code.
const buildConsole = "./cmd/build-console"

// buildsTheConsoleBeforeSigningIn checks that exactly one step of workflow builds the console
// image, after the toolchain and before the Google sign-in, and does nothing else.
func buildsTheConsoleBeforeSigningIn(t *testing.T, workflow string) {
	t.Helper()
	_, lines := read(t, workflow)
	ss := steps(lines)
	build := stepRunning(t, ss, buildConsole)
	toolchain := stepUsing(t, ss, "./.github/actions/install-toolchain")
	auth := stepUsing(t, ss, "google-github-actions/auth")
	if build >= 0 && toolchain >= 0 && build < toolchain {
		t.Errorf("the console image is built (line %d) before the toolchain is installed (line %d)", ss[build].start, ss[toolchain].start)
	}
	if build >= 0 && auth >= 0 && build > auth {
		t.Errorf("the console image is built (line %d) after the sign-in (line %d)", ss[build].start, ss[auth].start)
	}
	if build >= 0 {
		if uses, ok := ss[build].field("uses"); ok {
			t.Errorf("the build step at line %d also uses %s", ss[build].start, uses)
		}
	}
}

// Scenario: The workflow builds the console image before signing in
func TestTheWorkflowBuildsTheConsoleImageBeforeSigningIn(t *testing.T) {
	buildsTheConsoleBeforeSigningIn(t, planWorkflow)
}

// Scenario: Apply builds the console image
func TestApplyBuildsTheConsoleImage(t *testing.T) {
	buildsTheConsoleBeforeSigningIn(t, applyWorkflow)
}
