// Behaviour tests for the key our Grafana starts a Claude thread with: one per scenario of the requirements
// "Apply gives Grafana's key for Claude to the stage that asks for it" (openspec/specs/stage-apply/spec.md) and
// "Plan never holds Grafana's key for Claude" (openspec/specs/stage-plan/spec.md).
package behaviour_test

import (
	"os"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const (
	claudeKey      = "example-claude-key"
	claudeVar      = "TF_VAR_token_claude"
	noClaudeKey    = "ERROR: (gcloud.secrets.versions.access) NOT_FOUND: Secret [projects/1/secrets/claude-thread-key] not found or has no versions.\n"
	declaresClaude = "variable \"token_claude\" {\n  type      = string\n  ephemeral = true\n}\n"
)

// asksForClaude is a stage whose code declares token_claude.
var asksForClaude = map[string]string{"tofu/2-project-factory/variables.tf": declaresClaude}

// Scenario: The stage gets the key for Claude
func TestTheStageGetsTheKeyForClaude(t *testing.T) {
	res := startApply(t, apply{files: asksForClaude, answers: secretAnswer(fakecli.Answer{Stdout: claudeKey + "\n"})})
	wantApplied(t, res)
	reads := calls(res, "gcloud", "secrets")
	if len(reads) != 1 || !names(reads[0], "claude-thread-key") || !names(reads[0], seed) || names(reads[0], "impersonate") {
		t.Errorf("want claude-thread-key in %s read once, with the job's own sign-in; calls:\n%s", seed, callList(res))
	}
	for _, c := range append(calls(res, "tofu", "plan"), applies(res)...) {
		if got := c.Lookup(claudeVar); len(got) != 1 || got[0] != claudeKey {
			t.Errorf("%s: %s = %q, want only the key", c.Line(), claudeVar, got)
		}
	}
	for _, c := range res.Calls {
		if names(c, claudeKey) {
			t.Errorf("the key is an argument of %s", c.Line())
		}
	}
	mask := "::add-mask::" + claudeKey
	if !hasLine(res.Stdout, mask) {
		t.Errorf("stdout has no line %q:\n%s", mask, res.Stdout)
	}
	if shown := strings.Replace(res.Stdout, mask, "", 1) + res.Stderr + res.Summary; strings.Contains(shown, claudeKey) {
		t.Errorf("the key is shown:\n%s", shown)
	}
}

// Scenario: The key for Claude is missing
func TestTheKeyForClaudeIsMissing(t *testing.T) {
	text, err := os.ReadFile("../../../config/keys/claude-thread-key.md")
	if err != nil {
		t.Fatal(err)
	}
	res := startApply(t, apply{
		files: map[string]string{
			"tofu/2-project-factory/variables.tf": declaresClaude,
			"config/keys/claude-thread-key.md":    strings.Replace(string(text), "stage: 3-weave", "stage: 2-project-factory", 1),
		},
		answers: secretAnswer(fakecli.Answer{Stderr: noClaudeKey, Exit: 1}),
	})
	if res.Code != 1 || len(applies(res)) != 0 {
		t.Errorf("exit code = %d with %d applies, want 1 and none", res.Code, len(applies(res)))
	}
	mentions(t, res.Stderr, "nothing was applied", "claude-thread-key", "NOT_FOUND")
	if plans := calls(res, "tofu", "plan"); len(plans) != 0 {
		t.Errorf("OpenTofu made a new plan: %s", plans[0].Line())
	}
	mentions(t, res.Summary, "### Grafana's key for Claude", "https://claude.ai/code/routines")
}

// Scenario: Plan gets a placeholder for the key for Claude
func TestPlanGetsAPlaceholderForTheKeyForClaude(t *testing.T) {
	res := startRO(t, run{files: asksForClaude, env: map[string]string{claudeVar: claudeKey}})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		if got := c.Lookup(claudeVar); len(got) != 1 || got[0] != "none" {
			t.Errorf("%s: %s = %q, want only \"none\"", c.Line(), claudeVar, got)
		}
	}
	if reads := calls(res, "gcloud", "secrets"); len(reads) != 0 {
		t.Errorf("a secret was read: %s", reads[0].Line())
	}
}
