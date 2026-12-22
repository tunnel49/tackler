package behaviour_test

// Behaviour tests of stage 2-github's key under its former label (openspec/specs/stage-plan/spec.md,
// "Stage 2-github's key is found under its former label until it is relabelled", and
// stage-apply/spec.md, "Apply finds stage 2-github's key under its former label until it is
// relabelled"; tackler#176 drops it).

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// formerRing is the valid ring with stage 2-github's key still labelled as before the rename.
func formerRing() []ringKey {
	return append(ringWithout("state-2-github"), ringKey{"key-2", "state-2-workloads"})
}

// Scenario: Plan gives stage 0 stage 2-github's key found under its former label
func TestPlanGivesStage0TheKeyFoundUnderItsFormerLabel(t *testing.T) {
	r := bootstrapRun
	r.answers = []fakecli.Rule{listing(formerRing())}
	res := startRO(t, r)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		keyInput(t, c, "state_keys", wantStateKeys)
	}
}

// Scenario: Plan finds stage 2-github's key under its former label
func TestPlanFindsStage2sKeyUnderItsFormerLabel(t *testing.T) {
	res := startRun(t, planRun{changes: workloads.name, show: labelsOnly, answers: []fakecli.Rule{listing(formerRing())}})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuIn(res, workloads) {
		values := c.Lookup("TF_ENCRYPTION")
		if len(values) != 1 || strings.TrimSuffix(values[0], "\n") != encryptionWith("key-2") {
			t.Errorf("%s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), values, keyPath("key-2"))
		}
	}
}

// Scenario: Apply gives stage 0 stage 2-github's key found under its former label
func TestApplyGivesStage0TheKeyFoundUnderItsFormerLabel(t *testing.T) {
	res := startStage0ApplyWith(t, nil, nil, []fakecli.Rule{listing(formerRing())})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range calls(res, "tofu", "plan") {
		keyInput(t, c, "state_keys", wantStateKeys)
	}
}

// Scenario: Two keys under stage 2-github's labels stop the run
func TestTwoKeysUnderStage2sLabelsStopTheRun(t *testing.T) {
	r := bootstrapRun
	r.answers = []fakecli.Rule{listing(append(validRing(), ringKey{"key-old", "state-2-workloads"}))}
	res := startRO(t, r)
	msg := stopped(t, res, "tofu/0-org-setup/plan.tfplan")
	mentions(t, msg, "tackler-role=state-2-github", "tackler-role=state-2-workloads")
	noTofu(t, res)
}
