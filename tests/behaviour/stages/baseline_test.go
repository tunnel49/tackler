// Behaviour tests for stage 0's organization baseline, one per scenario of the
// organization-baseline spec (openspec/specs/organization-baseline/spec.md). Each runs the scenario's .tftest.hcl in
// tests/behaviour/stages/0-bootstrap/ with stand-in providers, as stages_test.go describes.
package stages_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Requirement: The logs project's ID is random and kept for its life

// providerRequirement is one entry of a required_providers block: its body.
var providerRequirement = regexp.MustCompile(`(?m)^\s*[a-z][a-z0-9_-]*\s*=\s*\{([^{}]*)\}`)

// Scenario: The logs project gets a random ID
func TestTheLogsProjectGetsARandomID(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The logs project gets a random ID",
		stage: "0-bootstrap",
		file:  "logs-project-random-id.tftest.hcl",
	})
}

// Scenario: The logs project's ID is kept
// (Stage 0 reads the display name with file(), so the scenario file's helper module
// set-logs-project/ rewrites the stage copy's dataset between the apply and the plan; the plan
// uses the real google provider, which replaces a project whose ID changes; see
// logs-id-kept.tftest.hcl. The plan is read as `tofu test -verbose` prints it: the logs project
// updated in place with its new display name, and nothing added or destroyed, so neither the
// project nor its random ID is replaced.)
func TestTheLogsProjectsIDIsKept(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The logs project's ID is kept",
		stage:   "0-bootstrap",
		file:    "logs-id-kept.tftest.hcl",
		planRun: "plan_with_the_logs_project_renamed",
		want: []string{
			"# google_project.logs will be updated in-place",
			`~ name = "t49-logs" -> "t49-audit"`,
		},
		wantRE: []string{`Plan: 0 to add, \d+ to change, 0 to destroy\.`},
	})
}

// Scenario: The logs project gets a random ID
// (What it needs: stage 0 requires hashicorp/random at main's 3.9.1, exactly, and locks it with
// the hashes stage 2 locks it with (design.md, Decision 1); and the stage declares the input
// alert_email, sensitive and with no value by default (design.md, Decision 2), so the existing
// scenarios run with it declared.)
func TestStage0RequiresRandomAtMainsVersion(t *testing.T) {
	t.Parallel()
	var required []string
	for _, f := range readStage(t, "0-bootstrap") {
		code := strings.Join(f.lines, "\n")
		for _, m := range providerRequirement.FindAllStringSubmatch(code, -1) {
			if attr(m[1], "source") != `"hashicorp/random"` {
				continue
			}
			required = append(required, f.path)
			if got := strings.TrimSpace(strings.SplitN(attr(m[1], "version"), "#", 2)[0]); got != `"3.9.1"` {
				t.Errorf("%s requires hashicorp/random with the version constraint %s, want exactly \"3.9.1\"", f.path, got)
			}
		}
	}
	if len(required) == 0 {
		t.Error("tofu/0-bootstrap/ does not require hashicorp/random")
	}

	entry := regexp.MustCompile(`(?s)provider "registry\.opentofu\.org/hashicorp/random" \{.*?\n\}`)
	lock := func(stage string) string {
		data, err := os.ReadFile(filepath.Join(stageDir(t, stage), ".terraform.lock.hcl"))
		if err != nil {
			t.Fatalf("tofu/%s/ has no dependency lock: %v", stage, err)
		}
		return string(entry.Find(data))
	}
	want := lock("2-workloads")
	if want == "" {
		t.Fatal("tofu/2-workloads/'s dependency lock does not name registry.opentofu.org/hashicorp/random")
	}
	if got := lock("0-bootstrap"); got != want {
		t.Errorf("tofu/0-bootstrap/'s dependency lock names hashicorp/random as\n%s\nwant stage 2's entry\n%s", got, want)
	}

	var declared bool
	for _, v := range hclBlocks(readStage(t, "0-bootstrap"), "variable") {
		if v.name != "alert_email" {
			continue
		}
		declared = true
		if attr(v.body, "sensitive") != "true" {
			t.Errorf("%s:%d: the input alert_email is not sensitive", v.file, v.line)
		}
		if got := attr(v.body, "default"); got != "null" {
			t.Errorf("%s:%d: the input alert_email has the default %q, want null (no value)", v.file, v.line, got)
		}
	}
	if !declared {
		t.Error("tofu/0-bootstrap/ does not declare the input alert_email")
	}
}

// Requirement: Stage 0 makes the folder `foundation`

// Scenario: The foundation folder is made under the organization
func TestTheFoundationFolderIsMadeUnderTheOrganization(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The foundation folder is made under the organization",
		stage: "0-bootstrap",
		file:  "foundation-folder-made.tftest.hcl",
	})
}

// Requirement: The logs project is stage 0's, in `foundation`, with billing

// Scenario: The logs project is planned in foundation
// (managed-by and tackler-stage come from the provider's default_labels, which mock_provider
// doesn't apply: read from the stage's provider block.)
func TestTheLogsProjectIsPlannedInFoundation(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The logs project is planned in foundation",
		stage: "0-bootstrap",
		file:  "logs-project-in-foundation.tftest.hcl",
	})
	markedByTheProvider(t)
}

// Requirement: The logs project's APIs are turned on and never off

// Scenario: The logs project's APIs are on
func TestTheLogsProjectsAPIsAreOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The logs project's APIs are on",
		stage: "0-bootstrap",
		file:  "logs-apis-on.tftest.hcl",
	})
}

// Requirement: Audit logs are kept in the bucket `audit-logs`

// Scenario: The audit bucket keeps logs for the configured days
func TestTheAuditBucketKeepsLogsForTheConfiguredDays(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The audit bucket keeps logs for the configured days",
		stage: "0-bootstrap",
		file:  "audit-bucket-retention.tftest.hcl",
	})
}

// Requirement: Every project's audit logs go to the audit bucket

// Scenario: The organization sink takes every project's audit logs
func TestTheOrganizationSinkTakesEveryProjectsAuditLogs(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The organization sink takes every project's audit logs",
		stage: "0-bootstrap",
		file:  "organization-sink.tftest.hcl",
	})
}

// Scenario: The sink's identity may only write logs to the logs project
func TestTheSinksIdentityMayOnlyWriteLogsToTheLogsProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The sink's identity may only write logs to the logs project",
		stage: "0-bootstrap",
		file:  "sink-writes-only-logs.tftest.hcl",
	})
}

// Scenario: Data-access logging is not turned on
// (An audit-log configuration is a google_<organization|folder|project>_iam_audit_config; the
// plan is read as `tofu test -verbose` prints it, with the sink in it, so the check reads a
// plan of the baseline.)
func TestDataAccessLoggingIsNotTurnedOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Data-access logging is not turned on",
		stage:   "0-bootstrap",
		file:    "data-access-logging-off.tftest.hcl",
		planRun: "plan_with_the_test_inputs",
		want:    []string{"# google_logging_organization_sink.audit will be created"},
		check: func(t *testing.T, plan string) {
			for _, m := range auditConfig.FindAllStringSubmatch(plan, -1) {
				t.Errorf("stage 0 plans %s, which changes an audit-log configuration", m[1])
			}
		},
	})
}

// auditConfig finds an object that sets the audit-log configuration of the organization, a
// folder or a project in the plan `tofu test -verbose` prints: its address on a `# <address>`
// line, in a module or not.
var auditConfig = regexp.MustCompile(`(?m)^\s*# ((?:module\.\S+\.)?google_(?:organization|folder|project)_iam_audit_config\.\S+)`)

// Requirement: The billing export has its dataset

// Scenario: The billing export dataset is in the logs project
func TestTheBillingExportDatasetIsInTheLogsProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The billing export dataset is in the logs project",
		stage: "0-bootstrap",
		file:  "billing-dataset.tftest.hcl",
	})
}

// Requirement: The configured organization policies are in force

// Scenario: Main's rules are in force
func TestMainsRulesAreInForce(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Main's rules are in force",
		stage: "0-bootstrap",
		file:  "mains-rules-in-force.tftest.hcl",
	})
}

// Scenario: A service account is used only in its own project
// (change signin-deploy-review-fixes)
func TestAServiceAccountIsUsedOnlyInItsOwnProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A service account is used only in its own project",
		stage: "0-bootstrap",
		file:  "own-project-service-accounts.tftest.hcl",
	})
}

// Scenario: A rule taken out is lifted
// (Stage 0 reads its policies with file(), so the scenario file's helper module set-policies/
// rewrites the stage copy's dataset between the apply and the plan; see
// rule-lifted.tftest.hcl. The plan is read as `tofu test -verbose` prints it: the policy for
// sql.restrictPublicIp destroyed, and nothing else added, changed or destroyed.)
func TestARuleTakenOutIsLifted(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:     "A rule taken out is lifted",
		stage:    "0-bootstrap",
		file:     "rule-lifted.tftest.hcl",
		orgSetup: "rule-lifted",
		planRun:  "plan_with_the_rule_taken_out",
		want:     []string{`# google_org_policy_policy.boolean["sql.restrictPublicIp"] will be destroyed`},
		wantRE:   []string{`Plan: 0 to add, 0 to change, 1 to destroy\.`},
	})
}

// Requirement: Only on/off and allow-list rules are configured
// (openspec/changes/config-fast-dataset/specs/organization-baseline/spec.md.)

// Scenario: A deny rule is refused
func TestADenyRuleIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A deny rule is refused",
		stage:      "0-bootstrap",
		file:       "refuse-deny-rule.tftest.hcl",
		orgSetup:   "refuse-deny-rule",
		failingRun: "deny_rule_is_refused",
		want:       []string{"config/gcp/org-setup/organization/org-policies/iam.yaml: iam.workloadIdentityPoolProviders"},
	})
}

// Scenario: A conditional rule is refused
func TestAConditionalRuleIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A conditional rule is refused",
		stage:      "0-bootstrap",
		file:       "refuse-conditional-rule.tftest.hcl",
		orgSetup:   "refuse-conditional-rule",
		failingRun: "conditional_rule_is_refused",
		want:       []string{"config/gcp/org-setup/organization/org-policies/compute.yaml: compute.requireOsLogin"},
	})
}

// Scenario: A constraint in two files is refused
func TestAConstraintInTwoFilesIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A constraint in two files is refused",
		stage:      "0-bootstrap",
		file:       "refuse-constraint-in-two-files.tftest.hcl",
		orgSetup:   "refuse-constraint-in-two-files",
		failingRun: "constraint_in_two_files_is_refused",
		want: []string{
			"sql.restrictPublicIp",
			"config/gcp/org-setup/organization/org-policies/compute.yaml",
			"config/gcp/org-setup/organization/org-policies/sql.yaml",
		},
	})
}

// Requirement: The admin groups get their configured roles, as groups only

// Scenario: Configured group roles are granted to the group
func TestConfiguredGroupRolesAreGrantedToTheGroup(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:     "Configured group roles are granted to the group",
		stage:    "0-bootstrap",
		file:     "group-roles.tftest.hcl",
		orgSetup: "group-roles",
	})
}

// Scenario: Main's groups keep their roles
func TestMainsGroupsKeepTheirRoles(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Main's groups keep their roles",
		stage: "0-bootstrap",
		file:  "mains-groups.tftest.hcl",
	})
}

// Scenario: A role for a person is refused
// (design.md, Decision 4: a group entry with a member type is refused; the message names the
// entry and where it is.)
func TestARoleForAPersonIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A role for a person is refused",
		stage:      "0-bootstrap",
		file:       "refuse-person-role.tftest.hcl",
		orgSetup:   "refuse-person-role",
		failingRun: "role_for_a_person_is_refused",
		want:       []string{"config/gcp/org-setup/organization/.config.yaml names user:alice@example.com"},
	})
}

// Scenario: An entry without a member type is refused
// (openspec/changes/config-fast-dataset/specs/organization-baseline/spec.md: a group is written
// group:<address>, as FAST writes it.)
func TestAnEntryWithoutAMemberTypeIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "An entry without a member type is refused",
		stage:      "0-bootstrap",
		file:       "refuse-bare-address.tftest.hcl",
		orgSetup:   "refuse-bare-address",
		failingRun: "bare_address_is_refused",
		want:       []string{"config/gcp/org-setup/organization/.config.yaml names admins@example.com under iam_by_principals"},
	})
}

// Scenario: A group outside the organization and the billing account is refused
// (openspec/changes/config-fast-dataset/specs/organization-baseline/spec.md: once with the seed
// project's file, once with the units folder's.)
func TestAGroupOutsideTheOrganizationAndTheBillingAccountIsRefused(t *testing.T) {
	t.Parallel()
	for dataset, file := range map[string]string{
		"group-on-seed-project": "config/gcp/org-setup/projects/core/iac-0.yaml",
		"group-on-units-folder": "config/gcp/org-setup/folders/units/.config.yaml",
	} {
		t.Run(dataset, func(t *testing.T) {
			t.Parallel()
			runScenario(t, scenario{
				name:       "A group outside the organization and the billing account is refused",
				stage:      "0-bootstrap",
				file:       "refuse-misplaced-group.tftest.hcl",
				orgSetup:   dataset,
				failingRun: "misplaced_group_is_refused",
				want:       []string{file + " names group:admins@example.com"},
			})
		})
	}
}

// Requirement: Google's mail goes to the configured contacts

// Scenario: The alert address gets main's kinds of mail
func TestTheAlertAddressGetsMainsKindsOfMail(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The alert address gets main's kinds of mail",
		stage: "0-bootstrap",
		file:  "alert-contact.tftest.hcl",
	})
}

// Scenario: An address in the configuration is refused
// (design.md, Decision 4: alerts is the only contact; the message names the entry.)
func TestAnAddressInTheConfigurationIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "An address in the configuration is refused",
		stage:      "0-bootstrap",
		file:       "refuse-contact-address.tftest.hcl",
		orgSetup:   "refuse-contact-address",
		failingRun: "address_in_the_configuration_is_refused",
		want:       []string{"config/gcp/org-setup/organization/.config.yaml names alice@example.com under contacts"},
	})
}

// Requirement: The alert address is needed and never shown

// Scenario: A plan without the alert address fails
// (design.md, Decision 2: the contact refuses a plan without the address. The message itself
// must name the input, not only the source line OpenTofu quotes beside an error.)
func TestAPlanWithoutTheAlertAddressFails(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A plan without the alert address fails",
		stage:      "0-bootstrap",
		file:       "no-alert-address.tftest.hcl",
		failingRun: "plan_without_the_alert_address_fails",
		want:       []string{"stage 0 needs the input alert_email"},
	})
}

// Scenario: The plan doesn't show the address
// (design.md, Decision 2: alert_email is sensitive, so the plan's text shows the contact's
// address as a sensitive value and never the address itself.)
func TestThePlanDoesntShowTheAddress(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The plan doesn't show the address",
		stage:   "0-bootstrap",
		file:    "address-not-shown.tftest.hcl",
		planRun: "plan_does_not_show_the_address",
		wantRE:  []string{`# google_essential_contacts_contact\.org\["alerts"\] will be created \+ resource "google_essential_contacts_contact" "org" \{ [^}]*?\+ email = \(sensitive value\)`},
		check: func(t *testing.T, plan string) {
			if strings.Contains(plan, "alerts@example.com") {
				t.Errorf("Scenario %q: the plan shows the alert address alerts@example.com:\n%s", "The plan doesn't show the address", plan)
			}
		},
	})
}

// Requirement: The baseline's grants name no Tackler identity

// Scenario: Only groups and the sink get the baseline's grants
// (Every planned grant whose address isn't one of stage-access's in grantAddresses, code_test.go,
// must name a group of the repository's configuration, config/gcp/org-setup/, or the sink's
// identity, the stand-in the scenario file gives it.)
func TestOnlyGroupsAndTheSinkGetTheBaselinesGrants(t *testing.T) {
	t.Parallel()
	name := "Only groups and the sink get the baseline's grants"
	allowed := map[string]bool{
		"group:gcp-organization-admins@tunnel49.net":                                     true,
		"group:gcp-billing-admins@tunnel49.net":                                          true,
		"serviceAccount:service-org-100000000001@gcp-sa-logging.iam.gserviceaccount.com": true,
	}
	runScenario(t, scenario{
		name:    name,
		stage:   "0-bootstrap",
		file:    "baseline-grants.tftest.hcl",
		planRun: "only_groups_and_the_sink_get_the_baselines_grants",
		check: func(t *testing.T, plan string) {
			seen := 0
			for _, g := range plannedGrants(plan) {
				if grantAddresses[strings.SplitN(g.addr, "[", 2)[0]] == "stage-access" {
					continue
				}
				seen++
				if m := g.attrs["member"]; !allowed[m] {
					t.Errorf("Scenario %q: %s is planned for %s, neither a configured group nor the sink's identity", name, g.addr, m)
				}
			}
			if seen == 0 {
				t.Errorf("Scenario %q: the plan holds no grant of the baseline:\n%s", name, plan)
			}
		},
	})
}

// plannedObject is a resource a plan creates: its address and the attributes the plan shows
// for it (quotes taken off).
type plannedObject struct {
	addr  string
	attrs map[string]string
}

// plannedGrants reads, from a plan as `tofu test -verbose` prints it, each IAM member resource
// planned.
func plannedGrants(plan string) []plannedObject {
	grant := regexp.MustCompile(`^google_\w+_iam_member\.`)
	var grants []plannedObject
	for _, o := range plannedObjects(plan) {
		if grant.MatchString(o.addr) {
			grants = append(grants, o)
		}
	}
	return grants
}

// plannedObjects reads, from a plan as `tofu test -verbose` prints it, each resource planned
// to be created.
func plannedObjects(plan string) []plannedObject {
	head := regexp.MustCompile(`^\s*# ([\w.]+(?:\[.*\])?) will be created`)
	attr := regexp.MustCompile(`^\s*\+ (\w+)\s+= (.*)$`)
	var objects []plannedObject
	var cur *plannedObject
	for _, line := range strings.Split(plan, "\n") {
		if m := head.FindStringSubmatch(line); m != nil {
			objects = append(objects, plannedObject{addr: m[1], attrs: map[string]string{}})
			cur = &objects[len(objects)-1]
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "# ") {
			cur = nil
			continue
		}
		if m := attr.FindStringSubmatch(line); m != nil && cur != nil {
			cur.attrs[m[1]] = strings.Trim(m[2], `"`)
		}
	}
	return objects
}

// baselineAddresses are the resources of the organization baseline (spec organization-baseline;
// main's addresses, tofu/0-bootstrap/organization.tf), which are outside the seed project.
var baselineAddresses = map[string]bool{
	"google_folder.foundation":                   true,
	"random_string.logs":                         true,
	"google_project.logs":                        true,
	"google_project_service.logs":                true,
	"google_logging_project_bucket_config.audit": true,
	"google_logging_organization_sink.audit":     true,
	"google_project_iam_member.audit_sink":       true,
	"google_bigquery_dataset.billing":            true,
	"google_org_policy_policy.boolean":           true,
	"google_org_policy_policy.list":              true,
	"google_organization_iam_member.groups":      true,
	"google_billing_account_iam_member.groups":   true,
	"google_essential_contacts_contact.org":      true,
}
