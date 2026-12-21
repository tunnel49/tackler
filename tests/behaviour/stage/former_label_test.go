package behaviour_test

// Behaviour tests of stage 0's key under its former label (openspec/specs/stage-plan/spec.md,
// "Stage 0's key is found under its former label until it is relabelled", and stage-apply/spec.md,
// "Apply finds stage 0's key under its former label until it is relabelled"; tackler#176 drops it).

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// formerRing is the valid ring with stage 0's key still labelled as before the rename.
func formerRing() []ringKey {
	var out []ringKey
	for _, k := range validRing() {
		if k.role == "state-0-org-setup" {
			k.role = "state-0-bootstrap"
		}
		out = append(out, k)
	}
	return out
}

// Scenario: Plan finds stage 0's key under its former label
func TestPlanFindsStage0sKeyUnderItsFormerLabel(t *testing.T) {
	r := bootstrapRun
	r.answers = []fakecli.Rule{listing(formerRing())}
	res := startRO(t, r)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		keyInput(t, c, "state_keys", wantStateKeys)
		values := c.Lookup("TF_ENCRYPTION")
		if len(values) != 1 || strings.TrimSuffix(values[0], "\n") != encryptionWith("key-0") {
			t.Errorf("%s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), values, keyPath("key-0"))
		}
	}
}

// Scenario: Apply finds stage 0's key under its former label
func TestApplyFindsStage0sKeyUnderItsFormerLabel(t *testing.T) {
	res := startStage0ApplyWith(t, nil, nil, []fakecli.Rule{listing(formerRing())})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range calls(res, "tofu", "plan") {
		values := c.Lookup("TF_ENCRYPTION")
		if len(values) != 1 || strings.TrimSuffix(values[0], "\n") != encryptionWith("key-0") {
			t.Errorf("%s: TF_ENCRYPTION = %q, want only the configuration with %s", c.Line(), values, keyPath("key-0"))
		}
	}
}

// Scenario: Two keys under stage 0's labels stop the run
func TestTwoKeysUnderStage0sLabelsStopTheRun(t *testing.T) {
	r := bootstrapRun
	r.answers = []fakecli.Rule{listing(append(validRing(), ringKey{"key-old", "state-0-bootstrap"}))}
	res := startRO(t, r)
	msg := stopped(t, res, "tofu/0-org-setup/plan.tfplan")
	mentions(t, msg, "tackler-role=state-0-org-setup", "tackler-role=state-0-bootstrap")
	noTofu(t, res)
}
