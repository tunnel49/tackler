package stages_test

import (
	"strings"
	"testing"
	"time"
)

// The scenarios of openspec/specs/grafana-cloud on stage 3-weave.

// Requirement: Loom's builds may only write traces, metrics and rules to our stack

// Scenario: The access policy of Loom's builds
func TestTheAccessPolicyOfLoomsBuilds(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The access policy of Loom's builds",
		stage: "3-weave",
		file:  "grafana-policy.tftest.hcl",
	})
}

// Requirement: Renovate's log job may only write logs to our stack

// Scenario: The access policy of Renovate's log job
func TestTheAccessPolicyOfRenovatesLogJob(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The access policy of Renovate's log job",
		stage: "3-weave",
		file:  "renovate-log-policy.tftest.hcl",
	})
}

// Requirement: No Grafana key is in the state

// Scenario: The stage makes no Grafana key and keeps none
func TestTheStageMakesNoGrafanaKeyAndKeepsNone(t *testing.T) {
	t.Parallel()
	files := readStage(t, "3-weave")
	for _, b := range blocks(files) {
		if strings.HasPrefix(b.typ, "grafana_") && b.typ != "grafana_cloud_access_policy" {
			t.Errorf("%s:%d: %s %s: only access policies are made with Grafana's provider", b.file, b.line, b.kind, b.typ)
		}
	}
	wantSecretInput(t, files, "token_grafana")
}

// Requirement: Tackler makes and renews the builds' Grafana key

// Scenario: The plan shows the Grafana key
func TestThePlanShowsTheGrafanaKey(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The plan shows the Grafana key",
		stage:   "3-weave",
		file:    "grafana-key-planned.tftest.hcl",
		planRun: "the_plan_shows_the_grafana_key",
		check: func(t *testing.T, plan string) {
			year := time.Now().UTC().Add(-4380 * time.Hour).Format("2006")
			for _, want := range []string{
				`module.grafana_key["loom-builds"].terraform_data.this will be created`,
				`secret = "projects/t49-ja2hvq/secrets/grafana-write-key"`,
				`module.grafana_key["renovate-log"].terraform_data.this will be created`,
				`secret = "projects/t49-ja2hvq/secrets/renovate-grafana-key"`,
				`year   = "` + year + `"`,
			} {
				if !strings.Contains(plan, want) {
					t.Errorf("the plan doesn't hold %q:\n%s", want, plan)
				}
			}
		},
	})
}

// Requirement: Our Grafana reads the dashboards in weave

// Scenario: The plan shows the repository Grafana reads
func TestThePlanShowsTheRepositoryGrafanaReads(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The plan shows the repository Grafana reads",
		stage:   "3-weave",
		file:    "grafana-repository-planned.tftest.hcl",
		planRun: "the_plan_shows_the_repository_grafana_reads",
		check: func(t *testing.T, plan string) {
			for _, want := range []string{
				`module.grafana_repository["weave"].terraform_data.this will be created`,
				`stack  = "1978734"`,
				`url    = "https://github.com/tunnel49/weave"`,
				`branch = "main"`,
				`path   = "grafana/"`,
			} {
				if !strings.Contains(plan, want) {
					t.Errorf("the plan doesn't hold %q:\n%s", want, plan)
				}
			}
			if got := strings.Count(plan, "module.grafana_repository["); got != 1 {
				t.Errorf("the plan sets up %d repositories, want 1:\n%s", got, plan)
			}
		},
	})
}

// Requirement: Our Grafana starts a Claude thread when an alert holds

// Scenario: The plan shows the receiver and the alerts
func TestThePlanShowsTheReceiverAndTheAlerts(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The plan shows the receiver and the alerts",
		stage:   "3-weave",
		file:    "grafana-alerts-planned.tftest.hcl",
		planRun: "the_plan_shows_the_receiver_and_the_alerts",
		check: func(t *testing.T, plan string) {
			_, alerts, found := strings.Cut(plan, "module.grafana_alerts.terraform_data.this will be created")
			if !found {
				t.Fatalf("the plan sets up no alerts:\n%s", plan)
			}
			alerts, _, _ = strings.Cut(alerts, "will be created")
			for _, want := range []string{
				`"claude-thread"`,
				`"https://api.anthropic.com/v1/claude_code/routines/`,
				`"1978734"`,
				`key_since`,
				// The call names the alert in the one field Claude reads.
				`{{ coll.Dict \"text\" (tmpl.Exec \"default.message\" .) | data.ToJSON }}`,
				`run-failed`,
				`"A run ended badly"`,
				`renovate-missing`,
				`"Renovate didn't run for eight days"`,
			} {
				if !strings.Contains(alerts, want) {
					t.Errorf("the plan of the alerts doesn't hold %q:\n%s", want, alerts)
				}
			}
			if got := strings.Count(alerts, "query"); got != 2 {
				t.Errorf("the plan sets up %d alerts, want 2:\n%s", got, alerts)
			}
			if strings.Contains(plan, claudeTestKey) {
				t.Errorf("the plan holds the key:\n%s", plan)
			}
		},
	})
}

// claudeTestKey is the key that grafana-alerts-planned.tftest.hcl gives the stage.
const claudeTestKey = "example-claude-key"

// Requirement: No key to Claude is in the state

// Scenario: The stage keeps no key to Claude
func TestTheStageKeepsNoKeyToClaude(t *testing.T) {
	t.Parallel()
	wantSecretInput(t, readStage(t, "3-weave"), "token_claude")
}
