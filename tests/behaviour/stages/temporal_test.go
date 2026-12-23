// Behaviour tests for what Tackler sets up at Temporal Cloud: the temporal-cloud spec
// (openspec/specs/temporal-cloud/spec.md), and the secret that holds Tackler's own key there
// (specs stage-code and stage-access).
package stages_test

import (
	"slices"
	"strings"
	"testing"
)

// Requirement: Loom's namespace and its Worker's account are set up at Temporal Cloud

// Scenario: The namespace loom and its one account
func TestTheNamespaceLoomAndItsOneAccount(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The namespace loom and its one account",
		stage: "3-weave",
		file:  "temporal-namespace.tftest.hcl",
	})
}

// Requirement: Weave's namespaces are in weave's own project at Temporal

// Scenario: The namespace is in the project
func TestTheNamespaceIsInTheProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The namespace is in the project",
		stage: "3-weave",
		file:  "namespace-in-project.tftest.hcl",
	})
}

// Scenario: A namespace without a project
func TestANamespaceWithoutAProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A namespace without a project",
		stage:      "3-weave",
		file:       "namespace-without-project.tftest.hcl",
		failingRun: "plan_without_the_project",
		wantRE:     []string{`gives no project_id`},
	})
}

// Requirement: A plan never deletes a namespace

// Scenario: A namespace taken out of the configuration
func TestANamespaceTakenOutOfTheConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A namespace taken out of the configuration",
		stage:      "3-weave",
		file:       "namespace-taken-out.tftest.hcl",
		failingRun: "plan_without_the_namespace",
		wantRE:     []string{`Resource instance temporalcloud_namespace\.this\["loom"\] has prevent_destroy set`},
	})
}

// Requirement: No Temporal key is in the state

// Scenario: The stage makes no key and keeps none
func TestTheStageMakesNoKeyAndKeepsNone(t *testing.T) {
	t.Parallel()
	files := readStage(t, "3-weave")
	for _, b := range blocks(files) {
		if strings.HasPrefix(b.typ, "temporalcloud_") && strings.Contains(b.typ, "key") {
			t.Errorf("%s:%d: %s %s: the provider keeps the key in the state", b.file, b.line, b.kind, b.typ)
		}
	}
	declared := false
	for _, v := range hclBlocks(files, "variable") {
		if v.name != "token_temporal" {
			continue
		}
		declared = true
		for _, a := range []string{"ephemeral", "sensitive"} {
			if got := attr(v.body, a); got != "true" {
				t.Errorf("%s:%d: variable %q has %s = %q, want true", v.file, v.line, v.name, a, got)
			}
		}
	}
	if !declared {
		t.Error("the stage declares no input token_temporal")
	}
}

// Requirement: Stage 0 makes the secret for Tackler's Temporal key, never a version

// Scenario: The Temporal key's secret is planned without a value
func TestTheTemporalKeysSecretIsPlannedWithoutAValue(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The Temporal key's secret is planned without a value",
		stage:   "0-org-setup",
		file:    "temporal-secret-no-value.tftest.hcl",
		planRun: "the_temporal_keys_secret_is_planned_without_a_value",
		check: func(t *testing.T, plan string) {
			for _, o := range plannedObjects(plan) {
				if strings.HasPrefix(o.addr, "google_secret_manager_secret_version.") {
					t.Errorf("secret version %s is planned", o.addr)
				}
			}
		},
	})
}

// Requirement: Only approved Apply runs read Tackler's Temporal key

// Scenario: Who reaches the Temporal key's secret
func TestWhoReachesTheTemporalKeysSecret(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Who reaches the Temporal key's secret",
		stage:   "0-org-setup",
		file:    "temporal-secret-grants.tftest.hcl",
		planRun: "who_reaches_the_temporal_keys_secret",
		check: func(t *testing.T, plan string) {
			var got []string
			for _, g := range plannedGrants(plan) {
				if strings.HasSuffix(g.attrs["secret_id"], "temporal-admin-key") {
					got = append(got, g.attrs["role"]+" "+g.attrs["member"])
				}
			}
			slices.Sort(got)
			want := []string{
				"roles/secretmanager.secretAccessor principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply",
				"roles/secretmanager.secretVersionAdder group:gcp-organization-admins@tunnel49.net",
				"roles/secretmanager.viewer group:gcp-organization-admins@tunnel49.net",
				"roles/secretmanager.viewer principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply",
				"roles/secretmanager.viewer principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan",
			}
			if !slices.Equal(got, want) {
				t.Errorf("the grants on temporal-admin-key are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		},
	})
}

// Requirement: Plan and Apply may see the versions of the units' secrets

// Scenario: Who may see the units' secrets
func TestWhoMaySeeTheUnitsSecrets(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Who may see the units' secrets",
		stage:   "0-org-setup",
		file:    "units-secrets-seen.tftest.hcl",
		planRun: "who_may_see_the_units_secrets",
		check: func(t *testing.T, plan string) {
			var got []string
			for _, g := range plannedGrants(plan) {
				if g.attrs["folder"] == "folders/333333333333" && strings.Contains(g.attrs["member"], "example/tackler:") {
					got = append(got, g.attrs["role"]+" "+g.attrs["member"])
				}
			}
			slices.Sort(got)
			want := []string{
				"roles/secretmanager.viewer principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply",
				"roles/secretmanager.viewer principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan",
			}
			if !slices.Equal(got, want) {
				t.Errorf("the environments' grants on the folder units are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		},
	})
}
