// Behaviour tests for what Tackler sets up at Temporal Cloud: the temporal-cloud spec
// (openspec/specs/temporal-cloud/spec.md), and the secret that holds Tackler's own key there
// (specs stage-code and stage-access).
package stages_test

import (
	"slices"
	"strings"
	"testing"
	"time"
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
	wantSecretInput(t, files, "token_temporal")
}

// wantSecretInput fails the test unless the stage declares the input name so that neither a plan nor a
// state ever holds it.
func wantSecretInput(t *testing.T, files []codeFile, name string) {
	t.Helper()
	declared := false
	for _, v := range hclBlocks(files, "variable") {
		if v.name != name {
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
		t.Errorf("the stage declares no input %s", name)
	}
}

// Requirement: Tackler makes and renews each service account's key

// Scenario: The plan shows the key
func TestThePlanShowsTheKey(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The plan shows the key",
		stage:   "3-weave",
		file:    "key-planned.tftest.hcl",
		planRun: "the_plan_shows_the_key",
		check: func(t *testing.T, plan string) {
			year := time.Now().UTC().Add(-4380 * time.Hour).Format("2006")
			for _, want := range []string{
				`module.key["loom/loom-build"].terraform_data.this will be created`,
				`secret  = "projects/t49-ja2hvq/secrets/temporal-api-key"`,
				`year    = "` + year + `"`,
			} {
				if !strings.Contains(plan, want) {
					t.Errorf("the plan doesn't hold %q:\n%s", want, plan)
				}
			}
		},
	})
}

// Requirement: Stage 0 makes the secrets for Tackler's own keys, never a version

// Scenario: The secrets for Tackler's own keys are planned without a value
func TestTheSecretsForTacklersOwnKeysArePlannedWithoutAValue(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The secrets for Tackler's own keys are planned without a value",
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

// Requirement: Only approved Apply runs read Tackler's own keys

// Scenario: Who reaches the secrets of Tackler's own keys
func TestWhoReachesTheSecretsOfTacklersOwnKeys(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Who reaches the secrets of Tackler's own keys",
		stage:   "0-org-setup",
		file:    "temporal-secret-grants.tftest.hcl",
		planRun: "who_reaches_the_temporal_keys_secret",
		check: func(t *testing.T, plan string) {
			want := []string{
				"roles/secretmanager.secretAccessor principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply",
				"roles/secretmanager.secretVersionAdder group:gcp-organization-admins@tunnel49.net",
				"roles/secretmanager.viewer group:gcp-organization-admins@tunnel49.net",
				"roles/secretmanager.viewer principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply",
				"roles/secretmanager.viewer principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan",
			}
			for _, secret := range []string{"temporal-admin-key", "grafana-admin-key", "claude-thread-key"} {
				var got []string
				for _, g := range plannedGrants(plan) {
					if strings.HasSuffix(g.attrs["secret_id"], secret) {
						got = append(got, g.attrs["role"]+" "+g.attrs["member"])
					}
				}
				slices.Sort(got)
				if !slices.Equal(got, want) {
					t.Errorf("the grants on %s are\n%s\nwant\n%s", secret, strings.Join(got, "\n"), strings.Join(want, "\n"))
				}
			}
		},
	})
}

// Requirement: The account of 3-weave adds keys to the units' secrets and reads none

// Scenario: The account of 3-weave may add secret versions and read none
func TestTheAccountOf3WeaveMayAddSecretVersionsAndReadNone(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The account of 3-weave may add secret versions and read none",
		stage:   "0-org-setup",
		file:    "weave-adds-secret-versions.tftest.hcl",
		planRun: "the_account_of_3_weave_may_add_secret_versions",
		check: func(t *testing.T, plan string) {
			var got []string
			for _, g := range plannedGrants(plan) {
				if strings.HasPrefix(g.attrs["member"], "serviceAccount:iac-weave-rw@") && g.attrs["folder"]+g.attrs["secret_id"]+g.attrs["project"]+g.attrs["org_id"] != "" {
					got = append(got, g.attrs["role"]+" on "+g.attrs["folder"]+g.attrs["secret_id"]+g.attrs["project"]+g.attrs["org_id"])
				}
			}
			if want := []string{"roles/secretmanager.secretVersionAdder on folders/333333333333"}; !slices.Equal(got, want) {
				t.Errorf("iac-weave-rw's grants on folders, projects, secrets and the organization are %q, want %q", got, want)
			}
		},
	})
}
