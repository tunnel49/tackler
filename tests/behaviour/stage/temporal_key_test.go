// Behaviour tests for Tackler's key for Temporal Cloud: one per scenario of the requirements "Apply
// gives Tackler's Temporal key to the stage that asks for it" (openspec/specs/stage-apply/spec.md) and
// "Plan never holds Tackler's Temporal key" (openspec/specs/stage-plan/spec.md).
package behaviour_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const (
	temporalKey      = "example-temporal-key"
	temporalVar      = "TF_VAR_token_temporal"
	noSecretVersion  = "ERROR: (gcloud.secrets.versions.access) NOT_FOUND: Secret [projects/1/secrets/temporal-admin-key] not found or has no versions.\n"
	declaresTemporal = "variable \"token_temporal\" {\n  type      = string\n  ephemeral = true\n}\n"
)

// asksForTemporal is a stage whose code declares token_temporal.
var asksForTemporal = map[string]string{"tofu/2-project-factory/variables.tf": declaresTemporal}

func secretAnswer(a fakecli.Answer) []fakecli.Rule {
	return []fakecli.Rule{fakecli.Prefix(a, "gcloud", "secrets", "versions", "access")}
}

// Scenario: The stage gets the Temporal key
func TestTheStageGetsTheTemporalKey(t *testing.T) {
	res := startApply(t, apply{files: asksForTemporal, answers: secretAnswer(fakecli.Answer{Stdout: temporalKey + "\n"})})
	wantApplied(t, res)
	reads := calls(res, "gcloud", "secrets")
	if len(reads) != 1 || !names(reads[0], "temporal-admin-key") || !names(reads[0], seed) || names(reads[0], "impersonate") {
		t.Errorf("want temporal-admin-key in %s read once, with the job's own sign-in; calls:\n%s", seed, callList(res))
	}
	for _, c := range append(calls(res, "tofu", "plan"), applies(res)...) {
		if got := c.Lookup(temporalVar); len(got) != 1 || got[0] != temporalKey {
			t.Errorf("%s: %s = %q, want only the key", c.Line(), temporalVar, got)
		}
	}
	for _, c := range res.Calls {
		if names(c, temporalKey) {
			t.Errorf("the key is an argument of %s", c.Line())
		}
	}
	mask := "::add-mask::" + temporalKey
	if !hasLine(res.Stdout, mask) {
		t.Errorf("stdout has no line %q:\n%s", mask, res.Stdout)
	}
	if shown := strings.Replace(res.Stdout, mask, "", 1) + res.Stderr + res.Summary; strings.Contains(shown, temporalKey) {
		t.Errorf("the key is shown:\n%s", shown)
	}
}

// Scenario: A stage that doesn't ask gets no Temporal key
func TestAStageThatDoesntAskGetsNoTemporalKey(t *testing.T) {
	res := startApply(t, apply{answers: secretAnswer(fakecli.Answer{Stdout: temporalKey + "\n"})})
	wantApplied(t, res)
	if reads := calls(res, "gcloud", "secrets"); len(reads) != 0 {
		t.Errorf("a secret was read: %s", reads[0].Line())
	}
	for _, c := range tofuCalls(t, res) {
		if got := c.Lookup(temporalVar); len(got) != 1 || got[0] != "none" {
			t.Errorf("%s: %s = %q, want only \"none\"", c.Line(), temporalVar, got)
		}
	}
}

// Scenario: The Temporal key can't be read
func TestTheTemporalKeyCantBeRead(t *testing.T) {
	for name, tc := range map[string]struct {
		answer fakecli.Answer
		want   []string
	}{
		"no version": {fakecli.Answer{Stderr: noSecretVersion, Exit: 1}, []string{"temporal-admin-key", "NOT_FOUND"}},
		"empty":      {fakecli.Answer{Stdout: "\n"}, []string{"temporal-admin-key", "empty"}},
	} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, apply{files: asksForTemporal, answers: secretAnswer(tc.answer)})
			mentions(t, applyStopped(t, res), tc.want...)
			if plans := calls(res, "tofu", "plan"); len(plans) != 0 {
				t.Errorf("OpenTofu made a new plan: %s", plans[0].Line())
			}
		})
	}
}

// Scenario: Plan gets a placeholder for the Temporal key
func TestPlanGetsAPlaceholderForTheTemporalKey(t *testing.T) {
	res := startRO(t, run{files: asksForTemporal, env: map[string]string{temporalVar: temporalKey}})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		if got := c.Lookup(temporalVar); len(got) != 1 || got[0] != "none" {
			t.Errorf("%s: %s = %q, want only \"none\"", c.Line(), temporalVar, got)
		}
	}
	if reads := calls(res, "gcloud", "secrets"); len(reads) != 0 {
		t.Errorf("a secret was read: %s", reads[0].Line())
	}
}
