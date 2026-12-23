package behaviour_test

// Behaviour tests of the input outputs_bucket, iac-outputs' name
// (openspec/specs/stage-plan/spec.md "A stage that declares outputs_bucket gets iac-outputs'
// name", specs/stage-apply/spec.md "Apply gives outputs_bucket as Plan does").

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// outputsBucket is the seed project's bucket labelled tackler-role=iac-outputs in bucketListing.
const outputsBucket = "t49-outabc"

// callerOutputs is a caller's own TF_VAR_outputs_bucket.
const callerOutputs = "other"

// getsOutputsBucket checks that each of tofuCalls gets outputs_bucket = outputsBucket and that no
// tofu call gets the caller's value.
func getsOutputsBucket(t *testing.T, res inproc.Result, plans []fakecli.Call) {
	t.Helper()
	if len(plans) == 0 {
		t.Errorf("no tofu call plans; calls:\n%s", callList(res))
	}
	for _, c := range plans {
		if v := c.Lookup("TF_VAR_outputs_bucket"); len(v) != 1 || v[0] != outputsBucket {
			t.Errorf("%s gets outputs_bucket = %q, want only %q", c.Line(), v, outputsBucket)
		}
	}
	for _, c := range calls(res, "tofu") {
		for _, kv := range append(c.Env, c.Args...) {
			if _, value, _ := strings.Cut(kv, "="); value == callerOutputs {
				t.Errorf("%s gets the caller's %q (%s)", c.Line(), callerOutputs, kv)
			}
		}
	}
}

// Scenario: The project factory gets iac-outputs' name
func TestTheProjectFactoryGetsIacOutputsName(t *testing.T) {
	res := startRO(t, run{
		env:   map[string]string{"TF_VAR_outputs_bucket": callerOutputs},
		files: map[string]string{stageDir + "/variables.tf": declaring("outputs_bucket")},
	})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	getsOutputsBucket(t, res, calls(res, "tofu", "plan"))
}

// Scenario: No bucket is labelled iac-outputs
func TestNoBucketIsLabelledIacOutputs(t *testing.T) {
	none := fakecli.Prefix(fakecli.Answer{Stdout: `[{"name": "example-state", "labels": {"tackler-role": "example-state"}}, {"name": "t49-stgabc", "labels": {"tackler-role": "iac-stage-state"}}]` + "\n"},
		"gcloud", "storage", "buckets", "list")
	res := startRO(t, run{
		files:   map[string]string{stageDir + "/variables.tf": declaring("outputs_bucket")},
		answers: []fakecli.Rule{none},
	})
	msg := stopped(t, res, savedPlan)
	mentions(t, msg, "0 buckets labelled tackler-role=iac-outputs")
	if len(calls(res, "tofu")) != 0 {
		t.Errorf("OpenTofu was run:\n%s", callList(res))
	}
}

// Scenario: The project factory's Apply gets iac-outputs' name
func TestTheProjectFactorysApplyGetsIacOutputsName(t *testing.T) {
	res := startApply(t, apply{
		env:     map[string]string{"TF_VAR_outputs_bucket": callerOutputs},
		files:   map[string]string{stageDir + "/variables.tf": declaring("outputs_bucket")},
		answers: []fakecli.Rule{bucketListing},
	})
	wantApplied(t, res)
	getsOutputsBucket(t, res, calls(res, "tofu", "plan"))
}
