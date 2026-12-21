// Behaviour tests for stage 0's access, one per scenario of the stage-access spec
// (openspec/specs/stage-access/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/0-org-setup/ with stand-in providers, as
// stages_test.go describes; the grants are read by the addresses of design.md, Decision 6.
package stages_test

import (
	"slices"
	"strings"
	"testing"
)

// Requirement: A read-only identity reaches only its own stage's state

// Scenario: A read-only identity reads its own state with its own key
func TestAReadOnlyIdentityReadsItsOwnStateWithItsOwnKey(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A read-only identity reads its own state with its own key",
		stage: "0-org-setup",
		file:  "read-only-reads-own-state.tftest.hcl",
	})
}

// Scenario: A read-only identity holds no role on a project, folder, the organization or billing
func TestAReadOnlyIdentityHoldsNoRoleOnAProjectFolderTheOrganizationOrBilling(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A read-only identity holds no role on a project, folder, the organization or billing",
		stage: "0-org-setup",
		file:  "read-only-no-role.tftest.hcl",
	})
}

// Scenario: A read-only identity can't read the bucket's settings or another stage's state
func TestAReadOnlyIdentityCantReadTheBucketsSettingsOrAnotherStagesState(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A read-only identity can't read the bucket's settings or another stage's state",
		stage: "0-org-setup",
		file:  "read-only-no-bucket-settings.tftest.hcl",
	})
}

// Scenario: A read-only identity lists the state bucket's object names
func TestAReadOnlyIdentityListsTheStateBucketsObjectNames(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A read-only identity lists the state bucket's object names",
		stage: "0-org-setup",
		file:  "read-only-lists-bucket.tftest.hcl",
	})
}

// Scenario: A read-only identity can create, replace or delete nothing
func TestAReadOnlyIdentityCanCreateReplaceOrDeleteNothing(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A read-only identity can create, replace or delete nothing",
		stage: "0-org-setup",
		file:  "read-only-changes-nothing.tftest.hcl",
	})
}

// Requirement: Only stage 2's read-only identity reads the values stage 1 hands on

// Scenario: Stage 2's read-only identity reads the handed-on values
func TestStage2sReadOnlyIdentityReadsTheHandedOnValues(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 2's read-only identity reads the handed-on values",
		stage: "0-org-setup",
		file:  "workloads-ro-reads-outputs.tftest.hcl",
	})
}

// Scenario: Earlier read-only identities don't read the handed-on values
func TestEarlierReadOnlyIdentitiesDontReadTheHandedOnValues(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Earlier read-only identities don't read the handed-on values",
		stage: "0-org-setup",
		file:  "earlier-ro-no-outputs.tftest.hcl",
	})
}

// Requirement: Stage 0 hands on to stage 1 alone

// Scenario: Stage 0's read-write identity writes what stage 0 hands on
func TestStage0sReadWriteIdentityWritesWhatStage0HandsOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 0's read-write identity writes what stage 0 hands on",
		stage: "0-org-setup",
		file:  "bootstrap-rw-writes-handed-on.tftest.hcl",
	})
}

// Scenario: Stage 1's read-only identity reads what stage 0 hands on
func TestStage1sReadOnlyIdentityReadsWhatStage0HandsOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 1's read-only identity reads what stage 0 hands on",
		stage: "0-org-setup",
		file:  "resman-ro-reads-handed-on.tftest.hcl",
	})
}

// Requirement: The plan environment can act as the read-only identities and list the keys
// (renamed from "… can act only as the read-only identities" by
// openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-access/spec.md)

// Scenario: The plan environment acts as each read-only identity
func TestThePlanEnvironmentActsAsEachReadOnlyIdentity(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The plan environment acts as each read-only identity",
		stage: "0-org-setup",
		file:  "plan-acts-as-read-only.tftest.hcl",
	})
}

// Scenario: The plan environment lists the keys and nothing more
func TestThePlanEnvironmentListsTheKeysAndNothingMore(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The plan environment lists the keys and nothing more",
		stage: "0-org-setup",
		file:  "plan-lists-keys.tftest.hcl",
	})
}

// Requirement: Plan and Apply runs list the seed project's buckets
// (openspec/changes/state-buckets-listed/specs/stage-access/spec.md)

// Scenario: Plan and Apply runs list the buckets and nothing more
func TestPlanAndApplyRunsListTheBucketsAndNothingMore(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Plan and Apply runs list the buckets and nothing more",
		stage: "0-org-setup",
		file:  "plan-apply-list-buckets.tftest.hcl",
	})
}

// Scenario: The plan environment holds nothing else
func TestThePlanEnvironmentHoldsNothingElse(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The plan environment holds nothing else",
		stage: "0-org-setup",
		file:  "plan-holds-nothing-else.tftest.hcl",
	})
}

// Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a
// Gandi token

// Scenario: Approved Apply runs act as every read-write identity
func TestApprovedApplyRunsActAsEveryReadWriteIdentity(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Approved Apply runs act as every read-write identity",
		stage: "0-org-setup",
		file:  "apply-acts-as-read-write.tftest.hcl",
	})
}

// Scenario: Approved Apply runs sign with every App's key and read both Gandi tokens
func TestApprovedApplyRunsSignWithEveryAppsKeyAndReadBothGandiTokens(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Approved Apply runs sign with every App's key and read both Gandi tokens",
		stage: "0-org-setup",
		file:  "apply-signs-and-reads-gandi.tftest.hcl",
	})
}

// Scenario: Approved app-import runs import App keys and never touch a state key
func TestApprovedAppImportRunsImportAppKeysAndNeverTouchAStateKey(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Approved app-import runs import App keys and never touch a state key",
		stage: "0-org-setup",
		file:  "app-import-imports-app-keys.tftest.hcl",
	})
}

// Scenario: Approved app-import runs add versions to the sign-in secret and read none
func TestApprovedAppImportRunsAddVersionsToTheSignInSecretAndReadNone(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Approved app-import runs add versions to the sign-in secret and read none",
		stage: "0-org-setup",
		file:  "app-import-adds-signin-versions.tftest.hcl",
	})
}

// Scenario: A run counts as approved only when the approver started its first attempt
func TestARunCountsAsApprovedOnlyWhenTheApproverStartedItsFirstAttempt(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "A run counts as approved only when the approver started its first attempt",
		stage:  "0-org-setup",
		file:   "approved-run.tftest.hcl",
		config: "approved-run.org-setup",
	})
}

// Scenario: Only this repository's main branch is trusted
func TestOnlyThisRepositorysMainBranchIsTrusted(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Only this repository's main branch is trusted",
		stage: "0-org-setup",
		file:  "only-main-trusted.tftest.hcl",
	})
}

// Requirement: Read-write identities keep main's access

// Scenario: A read-write identity reads and writes its own state
func TestAReadWriteIdentityReadsAndWritesItsOwnState(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A read-write identity reads and writes its own state",
		stage: "0-org-setup",
		file:  "read-write-own-state.tftest.hcl",
	})
}

// Scenario: Stage 1 writes the handed-on values and stage 2 reads them
func TestStage1WritesTheHandedOnValuesAndStage2ReadsThem(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 1 writes the handed-on values and stage 2 reads them",
		stage: "0-org-setup",
		file:  "handed-on-values.tftest.hcl",
	})
}

// Scenario: Stage 1's read-write identity reads what stage 0 hands on
func TestStage1sReadWriteIdentityReadsWhatStage0HandsOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 1's read-write identity reads what stage 0 hands on",
		stage: "0-org-setup",
		file:  "resman-rw-reads-handed-on.tftest.hcl",
	})
}

// Scenario: Configured roles reach the read-write identities
func TestConfiguredRolesReachTheReadWriteIdentities(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "Configured roles reach the read-write identities",
		stage:  "0-org-setup",
		file:   "configured-roles.tftest.hcl",
		config: "configured-roles.org-setup",
	})
}

// Requirement: FAST's read-write IaC accounts hold their stages' configured roles

// Scenario: iac-org-rw holds stage 0's and stage 1's configured roles
func TestIacOrgRwHoldsStage0sAndStage1sConfiguredRoles(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "iac-org-rw holds stage 0's and stage 1's configured roles",
		stage:  "0-org-setup",
		file:   "iac-org-rw-configured-roles.tftest.hcl",
		config: "configured-roles.org-setup",
	})
}

// Scenario: iac-pf-rw holds the project factory's configured roles
func TestIacPfRwHoldsTheProjectFactorysConfiguredRoles(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "iac-pf-rw holds the project factory's configured roles",
		stage:  "0-org-setup",
		file:   "iac-pf-rw-configured-roles.tftest.hcl",
		config: "iac-stage-roles.org-setup",
	})
}

// Scenario: iac-github-rw holds the workloads stage's configured roles
func TestIacGithubRwHoldsTheWorkloadsStagesConfiguredRoles(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "iac-github-rw holds the workloads stage's configured roles",
		stage:  "0-org-setup",
		file:   "iac-github-rw-configured-roles.tftest.hcl",
		config: "iac-stage-roles.org-setup",
	})
}

// Requirement: The configuration cannot widen a read-only identity

// Scenario: A role for a read-only identity is refused
func TestARoleForAReadOnlyIdentityIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A role for a read-only identity is refused",
		stage:      "0-org-setup",
		file:       "refuse-read-only-role.tftest.hcl",
		config:     "refuse-read-only-role.org-setup",
		failingRun: "read_only_role_is_refused",
		// design.md, Decision 8: the precondition's message.
		want: []string{
			"config/gcp/org-setup/projects/core/iac-0.yaml gives bootstrap-ro a role under stages",
			"read-only identities hold no role",
		},
	})
}

// Scenario: A role for an unknown identity is refused
func TestARoleForAnUnknownIdentityIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A role for an unknown identity is refused",
		stage:      "0-org-setup",
		file:       "refuse-unknown-identity.tftest.hcl",
		config:     "refuse-unknown-identity.org-setup",
		failingRun: "unknown_identity_is_refused",
		// design.md, Decision 8: the precondition's message.
		want: []string{
			"config/gcp/org-setup/organization/.config.yaml names audit-rw under stages",
			"not an identity of Tackler",
		},
	})
}

// Scenario: The repository's configuration gives no read-only identity a role
func TestTheRepositorysConfigurationGivesNoReadOnlyIdentityARole(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The repository's configuration gives no read-only identity a role",
		stage: "0-org-setup",
		file:  "repository-config.tftest.hcl",
	})
}

// Scenario: The bootstrap read-write identity holds the baseline's roles
// (openspec/specs/stage-access/spec.md.)
func TestTheBootstrapReadWriteIdentityHoldsTheBaselinesRoles(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The bootstrap read-write identity holds the baseline's roles",
		stage: "0-org-setup",
		file:  "bootstrap-rw-baseline-roles.tftest.hcl",
	})
}

// Scenario: No read-only identity gains access through the baseline
// (openspec/specs/stage-access/spec.md. Every planned grant
// on the organization, the billing account, the folder foundation (its stand-in name) or the
// logs project (t49-logsaa, from the stand-in random ID) is read, whatever its address.)
func TestNoReadOnlyIdentityGainsAccessThroughTheBaseline(t *testing.T) {
	t.Parallel()
	name := "No read-only identity gains access through the baseline"
	refused := map[string]bool{
		"serviceAccount:tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com":                                                                        true,
		"serviceAccount:tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com":                                                                           true,
		"serviceAccount:tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com":                                                                  true,
		"serviceAccount:tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com":                                                                        true,
		"principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan": true,
	}
	runScenario(t, scenario{
		name:    name,
		stage:   "0-org-setup",
		file:    "read-only-no-baseline-access.tftest.hcl",
		planRun: "no_read_only_identity_gains_access_through_the_baseline",
		check: func(t *testing.T, plan string) {
			seen := map[string]int{}
			for _, g := range plannedGrants(plan) {
				on := ""
				switch {
				case g.attrs["org_id"] != "":
					on = "the organization"
				case g.attrs["billing_account_id"] != "":
					on = "the billing account"
				case g.attrs["folder"] == "folders/222222222222":
					on = "the folder foundation"
				case g.attrs["project"] == "t49-logsaa":
					on = "the logs project"
				default:
					continue
				}
				seen[on]++
				if m := g.attrs["member"]; refused[m] || strings.Contains(m, "(known after apply)") {
					t.Errorf("Scenario %q: %s on %s is planned for %s", name, g.addr, on, m)
				}
			}
			for _, on := range []string{"the organization", "the billing account", "the logs project"} {
				if seen[on] == 0 {
					t.Errorf("Scenario %q: the plan holds no grant on %s, so the check read nothing there:\n%s", name, on, plan)
				}
			}
		},
	})
}

// Requirement: The sign-in service's account reads the sign-in secret and lists the keys
// (openspec/changes/app-key-readiness/specs/stage-access/spec.md)

// Scenario: The service's account reads the sign-in secret and lists the keys
// (the run checks the grants by their address; every planned grant, whatever its address, is read
// from the plan `tofu test -verbose` prints, so no other grant to tackler-web escapes.)
func TestTheServicesAccountReadsTheSignInSecretAndListsTheKeys(t *testing.T) {
	t.Parallel()
	name := "The service's account reads the sign-in secret and lists the keys"
	web := "serviceAccount:tackler-web@t49-seedaa.iam.gserviceaccount.com"
	runScenario(t, scenario{
		name:    name,
		stage:   "0-org-setup",
		file:    "web-reads-signin-secret.tftest.hcl",
		planRun: "the_services_account_reads_the_sign_in_secret_and_lists_the_keys",
		check: func(t *testing.T, plan string) {
			var held []string
			for _, g := range plannedGrants(plan) {
				if m := g.attrs["member"]; m == web || strings.Contains(m, "tackler-web@") {
					held = append(held, g.addr+" "+g.attrs["role"])
				}
			}
			want := []string{"google_kms_key_ring_iam_member.web_list_keys projects/t49-seedaa/roles/tacklerKeyLister",
				"google_secret_manager_secret_iam_member.web roles/secretmanager.secretAccessor"}
			slices.Sort(held)
			if strings.Join(held, "\n") != strings.Join(want, "\n") {
				t.Errorf("Scenario %q: the grants planned to tackler-web are %q, want only %q", name, held, want)
			}
		},
	})
}

// Requirement: Stage 2's read-write identity deploys the sign-in service

// Scenario: The workloads read-write identity pushes to the repository
func TestTheWorkloadsReadWriteIdentityPushesToTheRepository(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The workloads read-write identity pushes to the repository",
		stage: "0-org-setup",
		file:  "workloads-rw-pushes.tftest.hcl",
	})
}

// Scenario: The workloads read-write identity acts as the service's account
// (the run checks the grant by its address; every planned grant on tackler-web, whatever its
// address, is read from the plan `tofu test -verbose` prints.)
func TestTheWorkloadsReadWriteIdentityActsAsTheServicesAccount(t *testing.T) {
	t.Parallel()
	name := "The workloads read-write identity acts as the service's account"
	runScenario(t, scenario{
		name:    name,
		stage:   "0-org-setup",
		file:    "workloads-rw-acts-as-web.tftest.hcl",
		planRun: "the_workloads_read_write_identity_acts_as_the_services_account",
		check: func(t *testing.T, plan string) {
			var held []string
			for _, g := range plannedGrants(plan) {
				if strings.Contains(g.attrs["service_account_id"], "tackler-web@") {
					held = append(held, g.attrs["member"]+" "+g.attrs["role"])
				}
			}
			want := []string{"serviceAccount:tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com roles/iam.serviceAccountUser"}
			if strings.Join(held, "\n") != strings.Join(want, "\n") {
				t.Errorf("Scenario %q: the grants planned on tackler-web are %q, want only %q", name, held, want)
			}
		},
	})
}

// Scenario: The Cloud Run roles are granted without a condition (change cloud-run-roles-unconditioned)
func TestTheCloudRunRolesAreGrantedWithoutACondition(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The Cloud Run roles are granted without a condition",
		stage: "0-org-setup",
		file:  "deployer-only-tackler.tftest.hcl",
	})
}

// Scenario: The workloads read-write identity manages Cloud Run
// (with the repository's config/gcp/org-setup/; the run checks the custom role and its grant by
// address; every planned grant, whatever its address, is read from the plan `tofu test -verbose`
// prints, for a predefined Cloud Run role.)
func TestTheWorkloadsReadWriteIdentityManagesCloudRun(t *testing.T) {
	t.Parallel()
	name := "The workloads read-write identity manages Cloud Run"
	runScenario(t, scenario{
		name:    name,
		stage:   "0-org-setup",
		file:    "workloads-rw-manages-run.tftest.hcl",
		planRun: "the_workloads_read_write_identity_manages_cloud_run",
		check: func(t *testing.T, plan string) {
			grants := plannedGrants(plan)
			if len(grants) == 0 {
				t.Fatalf("Scenario %q: the plan holds no grant, so the check read nothing", name)
			}
			for _, g := range grants {
				if strings.HasPrefix(g.attrs["role"], "roles/run.") && strings.Contains(g.attrs["member"], "tackler-workloads-rw@") {
					t.Errorf("Scenario %q: %s gives tackler-workloads-rw the predefined role %s", name, g.addr, g.attrs["role"])
				}
			}
		},
	})
}

// Requirement: Stage 0's read-write identity can make the image repository

// Scenario: The bootstrap read-write identity manages Artifact Registry
// (with the repository's config/gcp/org-setup/)
func TestTheBootstrapReadWriteIdentityManagesArtifactRegistry(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The bootstrap read-write identity manages Artifact Registry",
		stage: "0-org-setup",
		file:  "bootstrap-rw-manages-registry.tftest.hcl",
	})
}

// Requirement: No read-only identity reaches the sign-in service's objects

// Scenario: Nothing new for Plan
// (with the repository's config/gcp/org-setup/; every planned grant, whatever its address, is
// read from the plan `tofu test -verbose` prints. The check fails when it read no grant on one
// of the objects or of the roles, so it can't rot into reading nothing.)
func TestNothingNewForPlan(t *testing.T) {
	t.Parallel()
	name := "Nothing new for Plan"
	readOnly := []string{
		"serviceAccount:tackler-bootstrap-ro@",
		"serviceAccount:tackler-resman-ro@",
		"serviceAccount:tackler-project-factory-ro@",
		"serviceAccount:tackler-workloads-ro@",
		"/attribute.repo_env/example/tackler:plan",
	}
	runScenario(t, scenario{
		name:    name,
		stage:   "0-org-setup",
		file:    "nothing-new-for-plan.tftest.hcl",
		planRun: "nothing_new_for_plan",
		check: func(t *testing.T, plan string) {
			seen := map[string]int{}
			for _, g := range plannedGrants(plan) {
				role := g.attrs["role"]
				var on []string
				if strings.HasPrefix(g.addr, "google_artifact_registry_repository_iam_member.") && g.attrs["repository"] == "tackler" {
					on = append(on, "the repository tackler")
				}
				if strings.Contains(g.attrs["service_account_id"], "/serviceAccounts/tackler-web@") {
					on = append(on, "the account tackler-web")
				}
				if g.attrs["secret_id"] == "github-app-signin" {
					on = append(on, "the secret github-app-signin")
				}
				if strings.HasPrefix(role, "roles/run.") || strings.HasSuffix(role, "/roles/tacklerRunDeployer") || strings.HasSuffix(role, "/roles/tacklerRunLister") {
					on = append(on, "a Cloud Run role")
				}
				if strings.HasPrefix(role, "roles/artifactregistry.") {
					on = append(on, "an Artifact Registry role")
				}
				for _, o := range on {
					seen[o]++
					m := g.attrs["member"]
					for _, ro := range readOnly {
						if strings.Contains(m, ro) || strings.Contains(m, "(known after apply)") {
							t.Errorf("Scenario %q: %s (%s, %s) is planned for %s", name, g.addr, o, role, m)
						}
					}
				}
			}
			for _, o := range []string{"the repository tackler", "the account tackler-web", "the secret github-app-signin", "a Cloud Run role", "an Artifact Registry role"} {
				if seen[o] == 0 {
					t.Errorf("Scenario %q: the plan holds no grant on %s, so the check read nothing there", name, o)
				}
			}
		},
	})
}

// Requirement: FAST's IaC accounts hold only their key, state places and stages' roles

// Scenario: A FAST account uses its stage's key and no other
func TestAFASTAccountUsesItsStagesKeyAndNoOther(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A FAST account uses its stage's key and no other",
		stage: "0-org-setup",
		file:  "fast-iac-keys.tftest.hcl",
	})
}

// Scenario: A FAST account holds nothing else
func TestAFASTAccountHoldsNothingElse(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A FAST account holds nothing else",
		stage: "0-org-setup",
		file:  "fast-iac-nothing-else.tftest.hcl",
	})
}

// Requirement: FAST's IaC accounts reach only their state's objects
// (One scenario file holds the five scenarios, a run each; each test runs it.)

// Scenario: Stage 0's accounts reach iac-org-state's objects
func TestStage0sAccountsReachIacOrgStatesObjects(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 0's accounts reach iac-org-state's objects",
		stage: "0-org-setup",
		file:  "fast-iac-state-places.tftest.hcl",
	})
}

// Scenario: The project factory's accounts reach their managed folder's objects
func TestTheProjectFactorysAccountsReachTheirManagedFoldersObjects(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The project factory's accounts reach their managed folder's objects",
		stage: "0-org-setup",
		file:  "fast-iac-state-places.tftest.hcl",
	})
}

// Scenario: The GitHub stage's accounts reach their managed folder's objects
func TestTheGitHubStagesAccountsReachTheirManagedFoldersObjects(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The GitHub stage's accounts reach their managed folder's objects",
		stage: "0-org-setup",
		file:  "fast-iac-state-places.tftest.hcl",
	})
}

// Scenario: Stage 0 writes iac-outputs and the project factory reads it
func TestStage0WritesIacOutputsAndTheProjectFactoryReadsIt(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 0 writes iac-outputs and the project factory reads it",
		stage: "0-org-setup",
		file:  "fast-iac-state-places.tftest.hcl",
	})
}

// Scenario: No IaC account manages a state place
func TestNoIaCAccountManagesAStatePlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "No IaC account manages a state place",
		stage: "0-org-setup",
		file:  "fast-iac-state-places.tftest.hcl",
	})
}

// Requirement: Stage 0's read-write identity can rename the seed project

// Scenario: The bootstrap read-write identity may update the seed project
// (Regression of the stage 0 Apply 50311511887: Google refused tackler-bootstrap-rw's update of
// the seed project, 403.)
func TestTheBootstrapReadWriteIdentityMayUpdateTheSeedProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The bootstrap read-write identity may update the seed project",
		stage: "0-org-setup",
		file:  "bootstrap-rw-updates-seed.tftest.hcl",
	})
}

// Scenario: iac-org-rw may update the seed and logs projects
func TestIacOrgRwMayUpdateTheSeedAndLogsProjects(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "iac-org-rw may update the seed and logs projects",
		stage: "0-org-setup",
		file:  "iac-org-rw-updates-projects.tftest.hcl",
	})
}

// Scenario: iac-org-rw reads the logs project's roles
// (Regression of the stage 0 Apply 50689285079: Google refused iac-org-rw's read of the logs
// project's custom role, 403.)
func TestIacOrgRwReadsTheLogsProjectsRoles(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "iac-org-rw reads the logs project's roles",
		stage: "0-org-setup",
		file:  "iac-org-rw-reads-logs-roles.tftest.hcl",
	})
}
