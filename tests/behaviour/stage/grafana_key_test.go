// Behaviour tests for Tackler's key for Grafana Cloud: one per scenario of the requirements "Apply gives
// Tackler's Grafana key to the stage that asks for it" (openspec/specs/stage-apply/spec.md) and "Plan
// never holds Tackler's Grafana key" (openspec/specs/stage-plan/spec.md).
package behaviour_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const (
	grafanaKey      = "example-grafana-key"
	grafanaVar      = "TF_VAR_token_grafana"
	noGrafanaKey    = "ERROR: (gcloud.secrets.versions.access) NOT_FOUND: Secret [projects/1/secrets/grafana-admin-key] not found or has no versions.\n"
	declaresGrafana = "variable \"token_grafana\" {\n  type      = string\n  ephemeral = true\n}\n"
)

// asksForGrafana is a stage whose code declares token_grafana.
var asksForGrafana = map[string]string{"tofu/2-project-factory/variables.tf": declaresGrafana}

// secretNamed answers the read of the secret called name.
func secretNamed(name string, a fakecli.Answer) fakecli.Rule {
	return fakecli.Prefix(a, "gcloud", "secrets", "versions", "access", "latest", "--secret="+name)
}

// Scenario: The stage gets the Grafana key
func TestTheStageGetsTheGrafanaKey(t *testing.T) {
	res := startApply(t, apply{files: asksForGrafana, answers: secretAnswer(fakecli.Answer{Stdout: grafanaKey + "\n"})})
	wantApplied(t, res)
	reads := calls(res, "gcloud", "secrets")
	if len(reads) != 1 || !names(reads[0], "grafana-admin-key") || !names(reads[0], seed) || names(reads[0], "impersonate") {
		t.Errorf("want grafana-admin-key in %s read once, with the job's own sign-in; calls:\n%s", seed, callList(res))
	}
	for _, c := range append(calls(res, "tofu", "plan"), applies(res)...) {
		if got := c.Lookup(grafanaVar); len(got) != 1 || got[0] != grafanaKey {
			t.Errorf("%s: %s = %q, want only the key", c.Line(), grafanaVar, got)
		}
	}
	for _, c := range res.Calls {
		if names(c, grafanaKey) {
			t.Errorf("the key is an argument of %s", c.Line())
		}
	}
	mask := "::add-mask::" + grafanaKey
	if !hasLine(res.Stdout, mask) {
		t.Errorf("stdout has no line %q:\n%s", mask, res.Stdout)
	}
	if shown := strings.Replace(res.Stdout, mask, "", 1) + res.Stderr + res.Summary; strings.Contains(shown, grafanaKey) {
		t.Errorf("the key is shown:\n%s", shown)
	}
}

// Scenario: A stage that asks for both of Tackler's own keys
func TestAStageThatAsksForBothOfTacklersOwnKeys(t *testing.T) {
	files := map[string]string{"tofu/2-project-factory/variables.tf": declaresTemporal + declaresGrafana}
	res := startApply(t, apply{files: files, answers: []fakecli.Rule{
		secretNamed("temporal-admin-key", fakecli.Answer{Stdout: temporalKey + "\n"}),
		secretNamed("grafana-admin-key", fakecli.Answer{Stdout: grafanaKey + "\n"}),
	}})
	wantApplied(t, res)
	for _, c := range append(calls(res, "tofu", "plan"), applies(res)...) {
		if got := c.Lookup(temporalVar); len(got) != 1 || got[0] != temporalKey {
			t.Errorf("%s: %s = %q, want only the Temporal key", c.Line(), temporalVar, got)
		}
		if got := c.Lookup(grafanaVar); len(got) != 1 || got[0] != grafanaKey {
			t.Errorf("%s: %s = %q, want only the Grafana key", c.Line(), grafanaVar, got)
		}
	}
}

// Scenario: A stage that doesn't ask gets no Grafana key
func TestAStageThatDoesntAskGetsNoGrafanaKey(t *testing.T) {
	res := startApply(t, apply{answers: secretAnswer(fakecli.Answer{Stdout: grafanaKey + "\n"})})
	wantApplied(t, res)
	if reads := calls(res, "gcloud", "secrets"); len(reads) != 0 {
		t.Errorf("a secret was read: %s", reads[0].Line())
	}
	for _, c := range tofuCalls(t, res) {
		if got := c.Lookup(grafanaVar); len(got) != 1 || got[0] != "none" {
			t.Errorf("%s: %s = %q, want only \"none\"", c.Line(), grafanaVar, got)
		}
	}
}

// Scenario: The Grafana key can't be read
func TestTheGrafanaKeyCantBeRead(t *testing.T) {
	for name, tc := range map[string]struct {
		answer fakecli.Answer
		want   []string
	}{
		"no version": {fakecli.Answer{Stderr: noGrafanaKey, Exit: 1}, []string{"grafana-admin-key", "NOT_FOUND"}},
		"empty":      {fakecli.Answer{Stdout: "\n"}, []string{"grafana-admin-key", "empty"}},
	} {
		t.Run(name, func(t *testing.T) {
			res := startApply(t, apply{files: asksForGrafana, answers: secretAnswer(tc.answer)})
			mentions(t, applyStopped(t, res), tc.want...)
			if plans := calls(res, "tofu", "plan"); len(plans) != 0 {
				t.Errorf("OpenTofu made a new plan: %s", plans[0].Line())
			}
		})
	}
}

// Scenario: Plan gets a placeholder for the Grafana key
func TestPlanGetsAPlaceholderForTheGrafanaKey(t *testing.T) {
	res := startRO(t, run{files: asksForGrafana, env: map[string]string{grafanaVar: grafanaKey}})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		if got := c.Lookup(grafanaVar); len(got) != 1 || got[0] != "none" {
			t.Errorf("%s: %s = %q, want only \"none\"", c.Line(), grafanaVar, got)
		}
	}
	if reads := calls(res, "gcloud", "secrets"); len(reads) != 0 {
		t.Errorf("a secret was read: %s", reads[0].Line())
	}
}
