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
