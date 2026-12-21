// Behaviour tests for the rules every stage's code follows, one per scenario of the stage-code
// spec (openspec/specs/stage-code/spec.md): with stand-in providers
// (stages_test.go) and, where the scenario is about the code itself, by reading tofu/0-org-setup/
// as text (design.md, Decision 7).
package stages_test

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Requirement: A stage reads only its inputs and handed-on values while it is planned

// liveData matches a data source of a provider that reads a live object.
var liveData = regexp.MustCompile(`^(google|google-beta|github|tackler)_`)

// Scenario: Stage 0 has no data source
func TestStage0HasNoDataSource(t *testing.T) {
	t.Parallel()
	noLiveDataSource(t, "0-org-setup")
}

// noLiveDataSource fails the test for each data source of a provider that reads a live object
// in tofu/<stage>/, its modules included.
func noLiveDataSource(t *testing.T, stage string) {
	t.Helper()
	for _, b := range blocks(readStage(t, stage)) {
		if b.kind == "data" && liveData.MatchString(b.typ) {
			t.Errorf("%s:%d: data %q %q reads a live object while the stage is planned", b.file, b.line, b.typ, b.name)
		}
	}
}

// Scenario: Stage 2 reads only what stage 0 hands on
// (read from the code: the one live data source reads the object's content, named by a fixed
// `name`, from the bucket the stage's input outputs_bucket names (iac-outputs), once: no count or for_each; its
// modules included, since readStage reads modules/ too; Tackler's own provider's data sources
// are github_*, its local name in stage 2, which liveData matches.)
func TestStage2ReadsOnlyWhatStage0HandsOn(t *testing.T) {
	t.Parallel()
	readsOnlyHandedOn(t, "2-project-factory", "tfvars/0-org-setup.auto.tfvars.json")
}

// readsOnlyHandedOn fails the test unless tofu/<stage>/'s one live data source is a
// google_storage_bucket_object_content reading object, by its fixed name, once, from the bucket
// the stage's input outputs_bucket names.
func readsOnlyHandedOn(t *testing.T, stage, object string) {
	t.Helper()
	files := readStage(t, stage)
	reads := 0
	for _, b := range blocks(files) {
		if b.kind != "data" || !liveData.MatchString(b.typ) {
			continue
		}
		reads++
		if b.typ != "google_storage_bucket_object_content" {
			t.Errorf("%s:%d: data %q %q reads a live object: stage %s reads only %s", b.file, b.line, b.typ, b.name, stage, object)
			continue
		}
		body := blockBody(files, b)
		if regexp.MustCompile(`(?m)^\s*(count|for_each)\s*=`).MatchString(body) {
			t.Errorf("%s:%d: data %q %q reads more than one object (count or for_each)", b.file, b.line, b.typ, b.name)
		}
		if !regexp.MustCompile(`(?m)^\s*name\s*=\s*"` + regexp.QuoteMeta(object) + `"\s*$`).MatchString(body) {
			t.Errorf("%s:%d: data %q %q reads an object other than %s", b.file, b.line, b.typ, b.name, object)
		}
		if !regexp.MustCompile(`(?m)^\s*bucket\s*=\s*var\.outputs_bucket\s*$`).MatchString(body) {
			t.Errorf("%s:%d: data %q %q reads from a bucket other than the one var.outputs_bucket names", b.file, b.line, b.typ, b.name)
		}
	}
	if reads != 1 {
		t.Errorf("stage %s declares %d live data sources, want exactly 1 (%s)", stage, reads, object)
	}
}

// Scenario: The seed project's number comes from an input
func TestTheSeedProjectsNumberComesFromAnInput(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The seed project's number comes from an input",
		stage: "0-org-setup",
		file:  "seed-number-from-input.tftest.hcl",
	})
}

// Scenario: A missing input stops the plan
func TestAMissingInputStopsThePlan(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A missing input stops the plan",
		stage:      "0-org-setup",
		file:       "missing-input.tftest.hcl",
		failingRun: "missing_input_stops_the_plan",
		want:       []string{"seed_project_number"},
	})
}

// Requirement: Kept objects are named from inputs, never anew

// inLogsProject are the objects of stage 0 outside the baseline that are in the logs project:
// iac-org-rw's update of it (spec stage-access).
var inLogsProject = map[string]bool{
	"google_project_iam_custom_role.logs_updater":        true,
	"google_project_iam_member.iac_org_logs_updater":     true,
	"google_project_iam_member.iac_org_logs_role_viewer": true,
}

// Scenario: Keys, ring, bucket and project come from the inputs
// (The run checks names and labels; every planned object with a project, outside the
// organization baseline (baselineAddresses, baseline_test.go) and folder units, is in the seed
// project t49-seedaa.)
func TestKeysRingBucketAndProjectComeFromTheInputs(t *testing.T) {
	t.Parallel()
	name := "Keys, ring, bucket and project come from the inputs"
	runScenario(t, scenario{
		name:    name,
		stage:   "0-org-setup",
		file:    "named-from-inputs.tftest.hcl",
		planRun: "kept_objects_are_named_from_the_inputs",
		check: func(t *testing.T, plan string) {
			seen := 0
			for _, o := range plannedObjects(plan) {
				if baselineAddresses[strings.SplitN(o.addr, "[", 2)[0]] || o.addr == "google_folder.units" || inLogsProject[o.addr] {
					continue
				}
				project, ok := o.attrs["project"]
				if !ok {
					continue
				}
				seen++
				if strings.TrimPrefix(project, "projects/") != "t49-seedaa" {
					t.Errorf("Scenario %q: %s is planned in project %s, not the seed project t49-seedaa", name, o.addr, project)
				}
			}
			if seen == 0 {
				t.Errorf("Scenario %q: the plan holds no object with a project:\n%s", name, plan)
			}
		},
	})
}

// Scenario: Keys, ring, bucket and project come from the inputs
// (the requirement's "the stage SHALL generate no random name but the logs project's ID" and the
// state keys' kept names: design.md, Decision 7, no random_ resource in stage 0 but
// random_string.logs, main's address, stage-0-organization-baseline's design.md, Decision 1, and
// random_string.state_key, the change stage0-names-new-state-keys, and random_string.bucket, FAST's
// state buckets' names, the change fast-state-buckets).
func TestKeysRingBucketAndProjectComeFromTheInputsNotFromRandom(t *testing.T) {
	t.Parallel()
	for _, b := range blocks(readStage(t, "0-org-setup")) {
		if strings.HasPrefix(b.typ, "random_") && !slices.Contains([]string{"resource random_string.logs", "resource random_string.state_key", "resource random_string.bucket"}, b.kind+" "+b.typ+"."+b.name) {
			t.Errorf("%s:%d: %s %q %q generates a name: kept objects are named from inputs", b.file, b.line, b.kind, b.typ, b.name)
		}
	}
}

// Scenario: The logs project's ID is the only random name
// (The run checks the ID and that every state key keeps the inputs' name; the state the run
// leaves, as `tofu test -verbose` prints it, holds no object of hashicorp/random but
// random_string.logs and one random_string.state_key per stage.)
func TestTheLogsProjectsIDIsTheOnlyRandomName(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The logs project's ID is the only random name",
		stage:   "0-org-setup",
		file:    "logs-id-only-random.tftest.hcl",
		planRun: "apply_with_the_test_inputs",
		check: func(t *testing.T, state string) {
			var generated []string
			for _, m := range randomObject.FindAllStringSubmatch(state, -1) {
				generated = append(generated, m[1])
			}
			slices.Sort(generated)
			want := []string{`random_string.bucket["iac-org-state"]`, `random_string.bucket["iac-outputs"]`, `random_string.bucket["iac-stage-state"]`, "random_string.logs", `random_string.state_key["bootstrap"]`, `random_string.state_key["project-factory"]`, `random_string.state_key["resman"]`, `random_string.state_key["workloads"]`}
			if !slices.Equal(generated, want) {
				t.Errorf("stage 0 generated %v, want only %v:\n%s", generated, want, state)
			}
		},
	})
}

// Scenario: A state key the inputs don't name is named anew
func TestAStateKeyTheInputsDontNameIsNamedAnew(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A state key the inputs don't name is named anew",
		stage: "0-org-setup",
		file:  "key-named-anew.tftest.hcl",
	})
}

// randomObject finds an object of hashicorp/random in the state `tofu test -verbose` prints:
// its address on a line `# <address>:`, in a module or not.
var randomObject = regexp.MustCompile(`(?m)^\s*# ((?:module\.\S+\.)?random_[a-z_]+\.[^:\s]+):`)

// Scenario: Accounts, pool, provider and secrets have main's names
func TestAccountsPoolProviderAndSecretsHaveMainsNames(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Accounts, pool, provider and secrets have main's names",
		stage: "0-org-setup",
		file:  "main-names.tftest.hcl",
	})
}

// Scenario: The baseline's objects have main's names
func TestTheBaselinesObjectsHaveMainsNames(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The baseline's objects have main's names",
		stage: "0-org-setup",
		file:  "baseline-names.tftest.hcl",
	})
}

// Scenario: A key name that is not opaque is refused
func TestAKeyNameThatIsNotOpaqueIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A key name that is not opaque is refused",
		stage:      "0-org-setup",
		file:       "key-name-not-opaque.tftest.hcl",
		failingRun: "key_name_that_is_not_opaque_is_refused",
		want:       []string{"state_keys"},
	})
}

// Scenario: Stage 0's own key must be named
// (Each run expects its plan to fail on state_keys: tofu test passes only if both do.)
func TestStage0sOwnKeyMustBeNamed(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 0's own key must be named",
		stage: "0-org-setup",
		file:  "own-key-must-be-named.tftest.hcl",
	})
}

// Scenario: Objects are marked as stage 0's
func TestObjectsAreMarkedAsStage0s(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Objects are marked as stage 0's",
		stage: "0-org-setup",
		file:  "marked-as-stage-0.tftest.hcl",
	})
}

// Scenario: Objects are marked as stage 0's
// (the labels every object takes from the provider's default_labels, design.md Decision 2,
// which mock_provider doesn't apply to planned objects: read from the code).
func TestObjectsAreMarkedAsStage0sByTheProvider(t *testing.T) {
	t.Parallel()
	markedByTheProvider(t)
}

// markedByTheProvider checks that stage 0's provider "google" labels every object
// managed-by=tackler and tackler-stage=0-org-setup, and that no code names tackler-root.
func markedByTheProvider(t *testing.T) {
	t.Helper()
	files := readStage(t, "0-org-setup")
	var text strings.Builder
	for _, f := range files {
		text.WriteString(strings.Join(f.lines, "\n"))
		text.WriteString("\n")
	}
	code := text.String()
	if strings.Contains(code, "tackler-root") {
		t.Errorf("tofu/0-org-setup/ still names the label tackler-root")
	}
	provider := providerBlock(code, "google")
	if provider == "" {
		t.Fatalf(`tofu/0-org-setup/ has no provider "google" block`)
	}
	if !regexp.MustCompile(`\bdefault_labels\s*=`).MatchString(provider) {
		t.Errorf(`provider "google" sets no default_labels`)
	}
	for _, label := range []struct{ key, value string }{{"managed-by", "tackler"}, {"tackler-stage", "0-org-setup"}} {
		re := regexp.MustCompile(`"?` + regexp.QuoteMeta(label.key) + `"?\s*=\s*"` + regexp.QuoteMeta(label.value) + `"`)
		if !re.MatchString(provider) && !re.MatchString(code) {
			t.Errorf("tofu/0-org-setup/ does not label its objects %s=%s", label.key, label.value)
		}
	}
}

// providerBlock is the text of the first `provider "<name>" { ... }` block (braces counted).
func providerBlock(code, name string) string {
	re := regexp.MustCompile(`(?m)^\s*provider\s+"` + regexp.QuoteMeta(name) + `"\s*\{`)
	loc := re.FindStringIndex(code)
	if loc == nil {
		return ""
	}
	depth := 0
	for i := loc[1] - 1; i < len(code); i++ {
		switch code[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return code[loc[0] : i+1]
			}
		}
	}
	return code[loc[0]:]
}

// Requirement: Permanent objects can't be destroyed by a plan

// Scenario: Destroying a key or the bucket fails
func TestDestroyingAKeyOrTheBucketFails(t *testing.T) {
	t.Parallel()
	t.Run("a state key", func(t *testing.T) {
		t.Parallel()
		runScenario(t, scenario{
			name:       "Destroying a key or the bucket fails",
			stage:      "0-org-setup",
			file:       "destroy-state-key.tftest.hcl",
			failingRun: "plan_with_a_state_key_renamed",
			wantRE:     []string{`Resource instance google_kms_crypto_key\.state\[[^\]]+\] has prevent_destroy set, but the plan calls for it to be destroyed`},
		})
	})
	t.Run("the bucket", func(t *testing.T) {
		t.Parallel()
		runScenario(t, scenario{
			name:       "Destroying a key or the bucket fails",
			stage:      "0-org-setup",
			file:       "destroy-bucket.tftest.hcl",
			failingRun: "plan_with_the_bucket_renamed",
			wantRE:     []string{`Resource instance google_storage_bucket\.state has prevent_destroy set, but the plan calls for it to be destroyed`},
		})
	})
}

// Scenario: Replacing a FAST state bucket fails
func TestReplacingAFASTStateBucketFails(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "Replacing a FAST state bucket fails",
		stage:      "0-org-setup",
		file:       "replace-fast-bucket.tftest.hcl",
		failingRun: "plan_replacing_iac_org_state",
		wantRE:     []string{`Resource instance google_storage_bucket\.fast\["iac-org-state"\] has prevent_destroy set, but the plan calls for it to be destroyed`},
	})
}

// Requirement: Stage 0 makes FAST's three state buckets

// Scenario: The three buckets are planned
// (Who may reach them: requirement "FAST's IaC accounts reach their state places".)
func TestTheThreeBucketsArePlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The three buckets are planned",
		stage: "0-org-setup",
		file:  "fast-buckets.tftest.hcl",
	})
}

// Requirement: Stage 0 makes the later stages' managed folders

// Scenario: The managed folders are planned
// (The plan is read by the scenario file; stage 0's code is read for the custom role, which a
// plan can't show missing.)
func TestTheManagedFoldersArePlanned(t *testing.T) {
	t.Parallel()
	for _, f := range readStage(t, "0-org-setup") {
		for i, line := range f.lines {
			if strings.Contains(line, "storageViewer") {
				t.Errorf("%s:%d: names the custom role storageViewer, want none planned: %s", f.path, i+1, strings.TrimSpace(line))
			}
		}
	}
	runScenario(t, scenario{
		name:  "The managed folders are planned",
		stage: "0-org-setup",
		file:  "fast-iac-state-places.tftest.hcl",
	})
}

// Requirement: Stage 0 makes FAST's IaC service accounts

// Scenario: The six accounts are planned
func TestTheSixAccountsArePlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The six accounts are planned",
		stage: "0-org-setup",
		file:  "fast-iac-accounts.tftest.hcl",
	})
}

// Scenario: Their names are opaque
func TestTheirNamesAreOpaque(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Their names are opaque",
		stage: "0-org-setup",
		file:  "fast-bucket-names.tftest.hcl",
	})
}

// Scenario: Replacing foundation or the logs project fails
func TestReplacingFoundationOrTheLogsProjectFails(t *testing.T) {
	t.Parallel()
	t.Run("the folder foundation", func(t *testing.T) {
		t.Parallel()
		runScenario(t, scenario{
			name:       "Replacing foundation or the logs project fails",
			stage:      "0-org-setup",
			file:       "replace-foundation.tftest.hcl",
			failingRun: "plan_replacing_foundation",
			wantRE:     []string{`Resource instance google_folder\.foundation has prevent_destroy set, but the plan calls for it to be destroyed`},
		})
	})
	t.Run("the logs project", func(t *testing.T) {
		t.Parallel()
		runScenario(t, scenario{
			name:       "Replacing foundation or the logs project fails",
			stage:      "0-org-setup",
			file:       "replace-logs-project.tftest.hcl",
			failingRun: "plan_replacing_the_logs_project",
			wantRE:     []string{`Resource instance google_project\.logs has prevent_destroy set, but the plan calls for it to be destroyed`},
		})
	})
}

// Requirement: A stage's access is tested without Google Cloud

// Scenario: The stage tests run without credentials
//
// Google credentials are put in this process's environment; tofu must not see them, and stage
// 0's and stage 1's planned access is still tested and passes. Not parallel: it sets
// environment variables.
func TestTheStageTestsRunWithoutCredentials(t *testing.T) {
	credentials := map[string]string{
		"GOOGLE_APPLICATION_CREDENTIALS": "/nonexistent/credentials.json",
		"GOOGLE_OAUTH_ACCESS_TOKEN":      "ya29.not-a-token",
		"GOOGLE_CREDENTIALS":             "{}",
		"CLOUDSDK_AUTH_ACCESS_TOKEN":     "ya29.not-a-token",
		"GITHUB_TOKEN":                   "not-a-token",
		"GANDI_PERSONAL_ACCESS_TOKEN":    "not-a-token",
		"TF_VAR_seed_project_number":     "999999999999",
	}
	for k, v := range credentials {
		t.Setenv(k, v)
	}
	for _, test := range []bool{false, true} {
		for _, kv := range tofuEnv(t, test) {
			name, _, _ := strings.Cut(kv, "=")
			if _, ok := credentials[name]; ok || strings.HasPrefix(name, "GOOGLE_") || strings.HasPrefix(name, "CLOUDSDK_") {
				t.Fatalf("tofu's environment holds %s", name)
			}
		}
	}
	for _, stage := range []string{"0-org-setup"} {
		t.Run(stage, func(t *testing.T) {
			runScenario(t, scenario{
				name:  "The stage tests run without credentials",
				stage: stage,
				file:  "without-credentials.tftest.hcl",
			})
		})
	}
}

// grantAddresses are design.md Decision 6's grant resources: the stage's test interface, with
// google_kms_key_ring_iam_member.list_keys from openspec/changes/archive/2026-12-12-plan-finds-keys-by-label
// (design.md, Decision 3), and the organization baseline's grants
// (openspec/changes/archive/2026-12-13-stage-0-organization-baseline), each with the spec whose grants it holds.
var grantAddresses = map[string]string{
	"google_service_account_iam_member.act_as_web":        "stage-access",
	"google_service_account_iam_member.impersonate":       "stage-access",
	"google_kms_crypto_key_iam_member.state":              "stage-access",
	"google_kms_crypto_key_iam_member.app_sign":           "stage-access",
	"google_kms_crypto_key_iam_member.app_import":         "stage-access",
	"google_storage_bucket_iam_member.state":              "stage-access",
	"google_storage_bucket_iam_member.outputs":            "stage-access",
	"google_storage_bucket_iam_member.handed_on":          "stage-access",
	"google_storage_bucket_iam_member.iac":                "stage-access",
	"google_storage_managed_folder_iam_member.iac":        "stage-access",
	"google_kms_key_ring_iam_member.find_keys":            "stage-access",
	"google_kms_key_ring_iam_member.app_import":           "stage-access",
	"google_kms_key_ring_iam_member.list_keys":            "stage-access",
	"google_kms_key_ring_iam_member.web_list_keys":        "stage-access",
	"google_secret_manager_secret_iam_member.gandi":       "stage-access",
	"google_secret_manager_secret_iam_member.signin":      "stage-access",
	"google_secret_manager_secret_iam_member.web":         "stage-access",
	"google_artifact_registry_repository_iam_member.push": "stage-access",
	"google_project_iam_member.stage":                     "stage-access",
	"google_project_iam_member.run_deployer":              "stage-access",
	"google_project_iam_member.run_lister":                "stage-access",
	"google_project_iam_member.project_updater":           "stage-access",
	"google_project_iam_member.iac_org_seed_updater":      "stage-access",
	"google_project_iam_member.iac_org_logs_updater":      "stage-access",
	"google_project_iam_member.iac_org_logs_role_viewer":  "stage-access",
	"google_project_iam_member.bucket_lister":             "stage-access",
	"google_organization_iam_member.stage":                "stage-access",
	"google_folder_iam_member.stage":                      "stage-access",
	"google_billing_account_iam_member.stage":             "stage-access",
	"google_project_iam_member.audit_sink":                "organization-baseline",
	"google_organization_iam_member.groups":               "organization-baseline",
	"google_billing_account_iam_member.groups":            "organization-baseline",
}

// Scenario: The stage tests run without credentials
// (design.md, Decision 7: every grant resource of stage 0 is one the stage tests read, so no
// grant escapes them.)
func TestTheStageTestsRunWithoutCredentialsCoverEveryGrant(t *testing.T) {
	t.Parallel()
	grant := regexp.MustCompile(`^google_.+_iam_(member|binding|policy|audit_config)$`)
	for _, b := range blocks(readStage(t, "0-org-setup")) {
		if b.kind != "resource" || !grant.MatchString(b.typ) {
			continue
		}
		if addr := b.typ + "." + b.name; grantAddresses[addr] == "" {
			t.Errorf("%s:%d: grant %s is not one of design.md Decision 6's addresses, so no stage test reads it", b.file, b.line, addr)
		}
	}
}

// Requirement: Stage code grants access one member at a time

// Scenario: No stage uses an authoritative IAM or ACL resource
func TestNoStageUsesAnAuthoritativeIAMOrACLResource(t *testing.T) {
	t.Parallel()
	for _, problem := range authoritativeAccess(root) {
		t.Error(problem)
	}
}

// Scenario: No stage uses an authoritative IAM or ACL resource
// (design.md of no-whole-object-overwrites, Decision 5: the check is seen failing on a copy of
// the stages with one planted violation, one case per refused type, so it can't rot into
// reading nothing.)
func TestNoStageUsesAnAuthoritativeIAMOrACLResourceRefusesAPlantedOne(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, file, code, want string }{
		{"a whole policy", "0-org-setup/planted.tf",
			`resource "google_project_iam_policy" "planted" {}`, "google_project_iam_policy"},
		{"a whole policy, google-beta", "0-org-setup/planted.tf",
			`resource "google-beta_folder_iam_policy" "planted" {}`, "google-beta_folder_iam_policy"},
		{"every member of a role", "0-org-setup/planted.tf",
			`resource "google_project_iam_binding" "planted" {}`, "google_project_iam_binding"},
		{"every member of a role, google-beta", "0-org-setup/planted.tf",
			`resource "google-beta_organization_iam_binding" "planted" {}`, "google-beta_organization_iam_binding"},
		{"a whole audit-log configuration", "0-org-setup/planted.tf",
			`resource "google_organization_iam_audit_config" "planted" {}`, "google_organization_iam_audit_config"},
		{"the google_iam_policy data source", "0-org-setup/planted.tf",
			`data "google_iam_policy" "planted" {}`, "google_iam_policy"},
		{"a whole bucket ACL", "0-org-setup/planted.tf",
			`resource "google_storage_bucket_acl" "planted" {}`, "google_storage_bucket_acl"},
		{"a whole object ACL", "0-org-setup/planted.tf",
			`resource "google_storage_object_acl" "planted" {}`, "google_storage_object_acl"},
		{"a whole default object ACL", "0-org-setup/planted.tf",
			`resource "google_storage_default_object_acl" "planted" {}`, "google_storage_default_object_acl"},
		{"in a module", "0-org-setup/modules/planted/main.tf",
			`resource "google_kms_key_ring_iam_binding" "planted" {}`, "google_kms_key_ring_iam_binding"},
		{"in another stage", "2-workloads/modules/planted/main.tf",
			`resource "google_secret_manager_secret_iam_policy" "planted" {}`, "google_secret_manager_secret_iam_policy"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			copied := t.TempDir()
			copyTree(t, filepath.Join(root, "tofu"), filepath.Join(copied, "tofu"))
			plant(t, filepath.Join(copied, "tofu", filepath.FromSlash(c.file)), "\n  "+c.code+"\n")
			problems := authoritativeAccess(copied)
			if !mentions(problems, c.want) {
				t.Errorf("planted %s in tofu/%s; the check found %q, want a problem naming %s", c.code, c.file, problems, c.want)
			}
		})
	}
	t.Run("a commented-out block is not code", func(t *testing.T) {
		t.Parallel()
		copied := t.TempDir()
		copyTree(t, filepath.Join(root, "tofu"), filepath.Join(copied, "tofu"))
		plant(t, filepath.Join(copied, "tofu", "0-org-setup", "planted.tf"), "# resource \"google_project_iam_binding\" \"planted\" {}\n")
		if problems := authoritativeAccess(copied); len(problems) != 0 {
			t.Errorf("the check found %q in a comment, want nothing", problems)
		}
	})
}

// Scenario: No stage uses an authoritative IAM or ACL resource
// (its "AND it declares at least one grant, each of type google_*_iam_member": a check that read
// no grant in 0-org-setup fails; design.md of no-whole-object-overwrites, Decision 2.)
func TestNoStageUsesAnAuthoritativeIAMOrACLResourceFailsWithoutAGrant(t *testing.T) {
	t.Parallel()
	t.Run("0-org-setup holds no _iam_member", func(t *testing.T) {
		t.Parallel()
		copied := t.TempDir()
		plant(t, filepath.Join(copied, "tofu", "0-org-setup", "main.tf"),
			"resource \"google_service_account\" \"only\" {}\n# resource \"google_project_iam_member\" \"commented\" {}\n")
		problems := authoritativeAccess(copied)
		if !mentions(problems, "_iam_member") {
			t.Errorf("the check found %q, want a problem saying 0-org-setup declares no _iam_member grant", problems)
		}
	})
	t.Run("no stage at all", func(t *testing.T) {
		t.Parallel()
		copied := t.TempDir()
		if err := os.MkdirAll(filepath.Join(copied, "tofu"), 0o755); err != nil {
			t.Fatal(err)
		}
		if problems := authoritativeAccess(copied); len(problems) == 0 {
			t.Errorf("the check passed on a tree with no stage, want it to fail")
		}
	})
}

// authoritativeIAM are the refused resource types of design.md Decision 2
// (no-whole-object-overwrites): a whole policy, every member of a role, a whole audit-log
// configuration.
var authoritativeIAM = regexp.MustCompile(`^google(-beta)?_.+_iam_(policy|binding|audit_config)$`)

// wholeACL are the refused whole-ACL resource types (`*_access_control` is the per-entity form).
var wholeACL = map[string]bool{
	"google_storage_bucket_acl":         true,
	"google_storage_object_acl":         true,
	"google_storage_default_object_acl": true,
}

// stageDirRE is a stage directory's name: tofu/<n>-<name>/.
var stageDirRE = regexp.MustCompile(`^[0-9]+-[a-z0-9-]+$`)

// authoritativeAccess reads every tofu/<n>-<name>/ under repo (modules included; .terraform/ and
// the stage's own tests/ left out) as text, comments blanked out, and returns a problem for each
// authoritative IAM or whole-ACL block, plus one when it read no stage, a stage with no .tf
// file, or no google_*_iam_member grant in 0-org-setup.
func authoritativeAccess(repo string) []string {
	var problems []string
	entries, err := os.ReadDir(filepath.Join(repo, "tofu"))
	if err != nil {
		return []string{fmt.Sprintf("read tofu/: %v", err)}
	}
	stages := 0
	members := 0
	for _, e := range entries {
		if !e.IsDir() || !stageDirRE.MatchString(e.Name()) {
			continue
		}
		stages++
		files, err := readStageAt(repo, e.Name())
		if err != nil {
			problems = append(problems, fmt.Sprintf("read tofu/%s/: %v", e.Name(), err))
			continue
		}
		if len(files) == 0 {
			problems = append(problems, fmt.Sprintf("tofu/%s/ has no .tf file", e.Name()))
		}
		for _, b := range blocks(files) {
			switch {
			case b.kind == "resource" && authoritativeIAM.MatchString(b.typ):
				problems = append(problems, fmt.Sprintf("%s:%d: resource %q %q is authoritative: grant one member at a time (google_*_iam_member)", b.file, b.line, b.typ, b.name))
			case b.kind == "resource" && wholeACL[b.typ]:
				problems = append(problems, fmt.Sprintf("%s:%d: resource %q %q sets a whole ACL", b.file, b.line, b.typ, b.name))
			case b.kind == "data" && b.typ == "google_iam_policy":
				problems = append(problems, fmt.Sprintf("%s:%d: data %q %q builds a whole policy", b.file, b.line, b.typ, b.name))
			case b.kind == "resource" && e.Name() == "0-org-setup" && strings.HasSuffix(b.typ, "_iam_member"):
				members++
			}
		}
	}
	if stages == 0 {
		problems = append(problems, "tofu/ holds no <n>-<name>/ stage directory")
	}
	if members == 0 {
		problems = append(problems, "tofu/0-org-setup/ declares no google_*_iam_member grant: the check read no grant")
	}
	return problems
}

// readStageAt is readStage for tofu/<stage>/ under repo, returning an error instead of failing.
func readStageAt(repo, stage string) ([]codeFile, error) {
	dir := filepath.Join(repo, "tofu", stage)
	var files []codeFile
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".terraform" || (d.Name() == "tests" && filepath.Dir(path) == dir)) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".tf") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repo, path)
		files = append(files, codeFile{path: filepath.ToSlash(rel), lines: uncommented(string(data))})
		return nil
	})
	return files, err
}

// Requirement: Stage 0 hands on the `units` folder's ID

// Scenario: The units folder's ID is handed on
func TestTheUnitsFoldersIDIsHandedOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The units folder's ID is handed on",
		stage: "0-org-setup",
		file:  "units-folder-handed-on.tftest.hcl",
	})
}

// Scenario: The unit folders' IDs are handed on with it
func TestTheUnitFoldersIDsAreHandedOnWithIt(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The unit folders' IDs are handed on with it",
		stage: "0-org-setup",
		file:  "unit-folders-handed-on.tftest.hcl",
	})
}

// Scenario: The handed-on values are written to iac-outputs
func TestTheHandedOnValuesAreWrittenToIacOutputs(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The handed-on values are written to iac-outputs",
		stage: "0-org-setup",
		file:  "iac-outputs-handed-on.tftest.hcl",
	})
}

// Scenario: Stage 0 hands on nothing else
// (read from the code, since `tofu test` can't list every planned object: each
// google_storage_bucket_object stage 0 declares is one planned object, named by its `name`; the
// one under outputs/ must be outputs/0-bootstrap.json, and a check that finds no handed-on object
// at all fails, so it can't rot into reading nothing.)
func TestStage0HandsOnNothingElse(t *testing.T) {
	t.Parallel()
	files := readStage(t, "0-org-setup")
	handedOn := 0
	for _, b := range blocks(files) {
		if b.kind != "resource" || b.typ != "google_storage_bucket_object" {
			continue
		}
		body := blockBody(files, b)
		if regexp.MustCompile(`(?m)^\s*(count|for_each)\s*=`).MatchString(body) {
			t.Errorf("%s:%d: resource %q %q plans more than one object (count or for_each): stage 0 hands on one object", b.file, b.line, b.typ, b.name)
			continue
		}
		m := regexp.MustCompile(`(?m)^\s*name\s*=\s*"([^"$]*)"\s*$`).FindStringSubmatch(body)
		if m == nil {
			t.Errorf("%s:%d: resource %q %q names its object with no fixed name: can't tell it isn't under outputs/", b.file, b.line, b.typ, b.name)
			continue
		}
		switch {
		case m[1] == "outputs/0-bootstrap.json":
			handedOn++
		case strings.HasPrefix(m[1], "outputs/"):
			t.Errorf("%s:%d: resource %q %q plans %s: stage 0 hands on nothing but outputs/0-bootstrap.json", b.file, b.line, b.typ, b.name, m[1])
		}
	}
	if handedOn != 1 {
		t.Errorf("stage 0 plans %d objects outputs/0-bootstrap.json, want exactly 1", handedOn)
	}
}

// Scenario: Stage 0 writes nothing else to iac-outputs
// (read from the code, as above: each google_storage_bucket_object in the bucket iac-outputs is
// one planned object, named by its `name`, and it must be tfvars/0-org-setup.auto.tfvars.json;
// a check that finds none fails.)
func TestStage0WritesNothingElseToIacOutputs(t *testing.T) {
	t.Parallel()
	files := readStage(t, "0-org-setup")
	inOutputs := regexp.MustCompile(`(?m)^\s*bucket\s*=\s*google_storage_bucket\.fast\["iac-outputs"\]\.name\s*$`)
	found := 0
	for _, b := range blocks(files) {
		if b.kind != "resource" || b.typ != "google_storage_bucket_object" {
			continue
		}
		body := blockBody(files, b)
		if !inOutputs.MatchString(body) {
			if strings.Contains(body, `"iac-outputs"`) {
				t.Errorf("%s:%d: resource %q %q names iac-outputs other than as its bucket google_storage_bucket.fast[\"iac-outputs\"].name: can't tell what it writes there", b.file, b.line, b.typ, b.name)
			}
			continue
		}
		if regexp.MustCompile(`(?m)^\s*(count|for_each)\s*=`).MatchString(body) {
			t.Errorf("%s:%d: resource %q %q plans more than one object in iac-outputs (count or for_each)", b.file, b.line, b.typ, b.name)
			continue
		}
		m := regexp.MustCompile(`(?m)^\s*name\s*=\s*"([^"$]*)"\s*$`).FindStringSubmatch(body)
		if m == nil || m[1] != "tfvars/0-org-setup.auto.tfvars.json" {
			t.Errorf("%s:%d: resource %q %q plans an object in iac-outputs other than tfvars/0-org-setup.auto.tfvars.json", b.file, b.line, b.typ, b.name)
			continue
		}
		found++
	}
	if found != 1 {
		t.Errorf("stage 0 plans %d objects tfvars/0-org-setup.auto.tfvars.json in iac-outputs, want exactly 1", found)
	}
}

// blockBody is the text of block b, from its header line to its closing brace (braces counted).
func blockBody(files []codeFile, b block) string {
	for _, f := range files {
		if f.path != b.file {
			continue
		}
		var body strings.Builder
		depth := 0
		for _, l := range f.lines[b.line-1:] {
			body.WriteString(l)
			body.WriteString("\n")
			depth += strings.Count(l, "{") - strings.Count(l, "}")
			if depth <= 0 && strings.Contains(body.String(), "{") {
				break
			}
		}
		return body.String()
	}
	return ""
}

// plant appends text to the file at path, creating it and its directories.
func plant(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// mentions reports whether any problem holds s.
func mentions(problems []string, s string) bool {
	for _, p := range problems {
		if strings.Contains(p, s) {
			return true
		}
	}
	return false
}

// Requirement: Each GitHub module holds only its own credential

// Scenario: The labels module holds only the labels credential
// (read from the code: the module "labels" block's `providers` map, the provider "github"
// configuration it names, and the module's own source directory.)
func TestTheLabelsModuleHoldsOnlyTheLabelsCredential(t *testing.T) {
	t.Parallel()
	holdsOnlyItsCredential(t, "labels")
}

// Scenario: The repos module holds only the repos credential
// (read from the code as the labels module's.)
func TestTheReposModuleHoldsOnlyTheReposCredential(t *testing.T) {
	t.Parallel()
	holdsOnlyItsCredential(t, "repos")
}

// holdsOnlyItsCredential checks that stage 2's module named module is given exactly
// github.<module>, which no other module is given, whose token is var.token_<module> and owner
// var.owner, and that the module's source declares no provider configuration of its own.
func holdsOnlyItsCredential(t *testing.T, module string) {
	t.Helper()
	files := readStage(t, "2-workloads")
	own, inModules := stageOwnFiles(files, "2-workloads")
	alias := "github." + module
	var called *hclBlock
	for _, m := range hclBlocks(own, "module") {
		given := githubConfigs(m.body)
		if m.name == module {
			called = &m
			if len(given) != 1 || given[0] != alias {
				t.Errorf("%s:%d: module %q is given the GitHub provider configurations %q, want exactly [%s]", m.file, m.line, module, given, alias)
			}
			continue
		}
		if slices.Contains(given, alias) {
			t.Errorf("%s:%d: module %q is given %s, the %s module's configuration", m.file, m.line, m.name, alias, module)
		}
	}
	if called == nil {
		t.Fatalf("tofu/2-workloads/ calls no module %q", module)
	}
	var config *hclBlock
	for _, p := range hclBlocks(own, "provider") {
		if p.name == "github" && attr(p.body, "alias") == `"`+module+`"` {
			config = &p
		}
	}
	if config == nil {
		t.Fatalf(`tofu/2-workloads/ has no provider "github" configuration with alias %q`, module)
	}
	if got := attr(config.body, "token"); got != "var.token_"+module {
		t.Errorf("%s:%d: %s's token is %q, want var.token_%s", config.file, config.line, alias, got, module)
	}
	if got := attr(config.body, "owner"); got != "var.owner" {
		t.Errorf("%s:%d: %s's owner is %q, want var.owner", config.file, config.line, alias, got)
	}
	source := strings.Trim(attr(called.body, "source"), `"`)
	if !strings.HasPrefix(source, "./modules/") {
		t.Fatalf("%s:%d: module %q has source %q, want a directory under ./modules/", called.file, called.line, module, source)
	}
	dir := path.Join("tofu/2-workloads", source) + "/"
	read := 0
	for _, f := range inModules {
		if !strings.HasPrefix(f.path, dir) {
			continue
		}
		read++
		for _, p := range hclBlocks([]codeFile{f}, "provider") {
			t.Errorf("%s:%d: the %s module declares a provider %q configuration of its own", p.file, p.line, module, p.name)
		}
	}
	if read == 0 {
		t.Errorf("no .tf file read in %s, the %s module's source", dir, module)
	}
}

// hclBlock is a top-level block of one kind (module, provider, variable), with its first label
// and its text from header to closing brace.
type hclBlock struct {
	file, name, body string
	line             int
}

// hclBlocks returns the top-level blocks `<kind> "<name>" {` of files.
func hclBlocks(files []codeFile, kind string) []hclBlock {
	header := regexp.MustCompile(`^` + kind + `\s+"([^"]+)"\s*\{`)
	var out []hclBlock
	for _, f := range files {
		for i, l := range f.lines {
			if m := header.FindStringSubmatch(l); m != nil {
				b := block{file: f.path, line: i + 1}
				out = append(out, hclBlock{file: f.path, name: m[1], line: i + 1, body: blockBody([]codeFile{f}, b)})
			}
		}
	}
	return out
}

// stageOwnFiles splits a stage's files into its own (tofu/<stage>/*.tf) and its modules'.
func stageOwnFiles(files []codeFile, stage string) (own, inModules []codeFile) {
	for _, f := range files {
		if path.Dir(f.path) == "tofu/"+stage {
			own = append(own, f)
		} else {
			inModules = append(inModules, f)
		}
	}
	return own, inModules
}

// githubConfigs returns the GitHub provider configurations (github or github.<alias>) a module
// block's `providers` map gives it.
func githubConfigs(body string) []string {
	return providersGiven(body, "github")
}

// attr is the value of a block's one-line attribute `<name> = <value>`, trimmed, or "".
func attr(body, name string) string {
	m := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(name) + `\s*=\s*(.+?)\s*$`).FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return m[1]
}

// Scenario: Stage 2 has no default GitHub provider configuration
// (every provider "github" block under tofu/2-workloads/, modules included, has an alias, and
// the module of that name is given github.<alias>.)
func TestStage2HasNoDefaultGitHubProviderConfiguration(t *testing.T) {
	t.Parallel()
	files := readStage(t, "2-workloads")
	own, _ := stageOwnFiles(files, "2-workloads")
	given := map[string][]string{}
	for _, m := range hclBlocks(own, "module") {
		given[m.name] = githubConfigs(m.body)
	}
	configs := 0
	for _, p := range hclBlocks(files, "provider") {
		if p.name != "github" {
			continue
		}
		configs++
		alias := strings.Trim(attr(p.body, "alias"), `"`)
		if alias == "" {
			t.Errorf("%s:%d: provider \"github\" has no alias: a default configuration", p.file, p.line)
			continue
		}
		if !slices.Contains(given[alias], "github."+alias) {
			t.Errorf("%s:%d: provider github.%s is not given to a module %q", p.file, p.line, alias, alias)
		}
	}
	if configs == 0 {
		t.Errorf("tofu/2-workloads/ has no provider \"github\" configuration: the check read none")
	}
}

// Scenario: Code that would borrow a credential fails the check
// (as the authoritative-IAM check: one case per planted violation, each on a copy of
// tofu/2-workloads/, and the unchanged copy passes, so the check can't rot into reading
// nothing or refusing everything.)
func TestCodeThatWouldBorrowACredentialFailsTheCheck(t *testing.T) {
	t.Parallel()
	t.Run("the stage as it is", func(t *testing.T) {
		t.Parallel()
		copied := t.TempDir()
		copyTree(t, filepath.Join(root, "tofu"), filepath.Join(copied, "tofu"))
		if problems := borrowedCredentials(copied); len(problems) != 0 {
			t.Errorf("the check found %q in tofu/2-workloads/ as it is, want nothing", problems)
		}
	})
	for _, c := range []struct {
		name string
		edit func(t *testing.T, stage string)
		want string
	}{
		{"a github_label resource in the stage's own code", func(t *testing.T, stage string) {
			plant(t, filepath.Join(stage, "planted.tf"), "resource \"github_label\" \"planted\" {\n  name = \"x\"\n}\n")
		}, `resource "github_label" "planted"`},
		{"a module with a github_label resource called without a provider configuration", func(t *testing.T, stage string) {
			plant(t, filepath.Join(stage, "modules", "planted", "main.tf"), "resource \"github_label\" \"this\" {\n  name = \"x\"\n}\n")
			plant(t, filepath.Join(stage, "planted.tf"), "module \"planted\" {\n  source = \"./modules/planted\"\n}\n")
		}, `module "planted"`},
		{"a GitHub provider configuration without an alias", func(t *testing.T, stage string) {
			plant(t, filepath.Join(stage, "planted.tf"), "provider \"github\" {\n  owner = var.owner\n  token = var.token_labels\n}\n")
		}, `planted.tf:1: provider "github"`},
		{"the labels configuration's token set to the input token_repos", func(t *testing.T, stage string) {
			replaceIn(t, filepath.Join(stage, "providers.tf"), "var.token_labels", "var.token_repos")
		}, "github.labels"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			copied := t.TempDir()
			copyTree(t, filepath.Join(root, "tofu"), filepath.Join(copied, "tofu"))
			c.edit(t, filepath.Join(copied, "tofu", "2-workloads"))
			problems := borrowedCredentials(copied)
			if !mentions(problems, c.want) {
				t.Errorf("planted %s; the check found %q, want a problem naming %s", c.name, problems, c.want)
			}
		})
	}
}

// replaceIn replaces every old with new in the file at path, failing when there is none.
func replaceIn(t *testing.T, path, old, new string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s holds no %q to replace", path, old)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(data), old, new)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// borrowedCredentials reads tofu/2-workloads/ under repo as text and returns a problem for each
// piece of code that would let a GitHub resource borrow a credential: a GitHub resource in the
// stage's own code, a module holding GitHub resources that is not given exactly its own
// configuration github.<module>, and a GitHub provider configuration without an alias or whose
// token is not its module's input token_<alias>.
func borrowedCredentials(repo string) []string {
	const stage = "2-workloads"
	files, err := readStageAt(repo, stage)
	if err != nil {
		return []string{fmt.Sprintf("read tofu/%s/: %v", stage, err)}
	}
	own, inModules := stageOwnFiles(files, stage)
	var problems []string
	for _, b := range blocks(own) {
		if b.kind == "resource" && strings.HasPrefix(b.typ, "github_") {
			problems = append(problems, fmt.Sprintf("%s:%d: resource %q %q is in the stage's own code, outside any module", b.file, b.line, b.typ, b.name))
		}
	}
	for _, m := range hclBlocks(own, "module") {
		dir := path.Join("tofu", stage, strings.Trim(attr(m.body, "source"), `"`)) + "/"
		github := false
		for _, b := range blocks(inModules) {
			if strings.HasPrefix(b.file, dir) && b.kind == "resource" && strings.HasPrefix(b.typ, "github_") {
				github = true
			}
		}
		if given := githubConfigs(m.body); github && (len(given) != 1 || given[0] != "github."+m.name) {
			problems = append(problems, fmt.Sprintf("%s:%d: module %q holds GitHub resources and is given %q, want exactly [github.%s]", m.file, m.line, m.name, given, m.name))
		}
	}
	for _, p := range hclBlocks(files, "provider") {
		if p.name != "github" {
			continue
		}
		alias := strings.Trim(attr(p.body, "alias"), `"`)
		if alias == "" {
			problems = append(problems, fmt.Sprintf("%s:%d: provider \"github\" has no alias: a default configuration", p.file, p.line))
			continue
		}
		if token := attr(p.body, "token"); token != "var.token_"+alias {
			problems = append(problems, fmt.Sprintf("%s:%d: provider github.%s's token is %q, want var.token_%s", p.file, p.line, alias, token, alias))
		}
	}
	return problems
}

// Scenario: The projects' module holds no GitHub credential
// (read from the code: each module the stage calls, with the modules it calls in turn; the one
// whose code declares google_project makes the unit projects. It and every module it calls are
// given no GitHub provider configuration, and its code declares no GitHub resource or provider;
// a module whose code declares a GitHub resource is given no Google provider configuration.)
func TestTheProjectsModuleHoldsNoGitHubCredential(t *testing.T) {
	t.Parallel()
	const stage = "2-project-factory"
	files := readStage(t, stage)
	own, inModules := stageOwnFiles(files, stage)
	projects := 0
	for _, m := range hclBlocks(own, "module") {
		calls, code := moduleTree(m, "tofu/"+stage, inModules)
		makesProjects, github := false, false
		for _, b := range blocks(code) {
			makesProjects = makesProjects || (b.kind == "resource" && b.typ == "google_project")
			github = github || strings.HasPrefix(b.typ, "github_")
		}
		if github {
			if given := providersGiven(m.body, "google"); len(given) != 0 {
				t.Errorf("%s:%d: module %q holds GitHub resources and is given the Google provider configurations %q, want none", m.file, m.line, m.name, given)
			}
		}
		if !makesProjects {
			continue
		}
		projects++
		for _, c := range calls {
			if given := githubConfigs(c.body); len(given) != 0 {
				t.Errorf("%s:%d: module %q (the unit projects) is given the GitHub provider configurations %q, want none", c.file, c.line, c.name, given)
			}
		}
		for _, b := range blocks(code) {
			if strings.HasPrefix(b.typ, "github_") {
				t.Errorf("%s:%d: the unit projects' module declares %s %q %q", b.file, b.line, b.kind, b.typ, b.name)
			}
		}
		for _, p := range hclBlocks(code, "provider") {
			if p.name == "github" {
				t.Errorf("%s:%d: the unit projects' module declares a provider \"github\" configuration", p.file, p.line)
			}
		}
	}
	if projects == 0 {
		t.Errorf("no module of tofu/%s/ declares google_project: the check read none", stage)
	}
}

// moduleTree returns the module block m, called from dir, with the module blocks under it (the
// modules it calls, in turn), and the code of all of them, from files.
func moduleTree(m hclBlock, dir string, files []codeFile) (calls []hclBlock, code []codeFile) {
	source := path.Join(dir, strings.Trim(attr(m.body, "source"), `"`))
	calls = []hclBlock{m}
	var mine []codeFile
	for _, f := range files {
		if path.Dir(f.path) == source {
			mine = append(mine, f)
		}
	}
	code = mine
	for _, inner := range hclBlocks(mine, "module") {
		c, f := moduleTree(inner, source, files)
		calls, code = append(calls, c...), append(code, f...)
	}
	return calls, code
}

// providersGiven returns the configurations of provider name (name or name.<alias>) a module
// block's `providers` map gives it.
func providersGiven(body, name string) []string {
	providers := braced(body, regexp.MustCompile(`(?m)^\s*providers\s*=\s*\{`))
	var out []string
	for _, m := range regexp.MustCompile(`=\s*(`+regexp.QuoteMeta(name)+`(?:\.[A-Za-z0-9_-]+)?)\b`).FindAllStringSubmatch(providers, -1) {
		out = append(out, m[1])
	}
	return out
}

// Requirement: Module tokens are ephemeral inputs

// Scenario: The labels token is ephemeral
// (every variable "token_*" under tofu/2-workloads/, modules included, and token_labels among
// them.)
func TestTheLabelsTokenIsEphemeral(t *testing.T) {
	t.Parallel()
	missing := map[string]bool{"token_labels": true}
	for _, v := range hclBlocks(readStage(t, "2-workloads"), "variable") {
		if !strings.HasPrefix(v.name, "token_") {
			continue
		}
		delete(missing, v.name)
		for _, a := range []string{"ephemeral", "sensitive"} {
			if got := attr(v.body, a); got != "true" {
				t.Errorf("%s:%d: variable %q has %s = %q, want true", v.file, v.line, v.name, a, got)
			}
		}
	}
	for name := range missing {
		t.Errorf("tofu/2-workloads/ declares no variable %q", name)
	}
}

// Requirement: Stage 0 makes the sign-in App's secret, never a version

// Scenario: The sign-in secret is planned without a value
// (the run checks the secret; the plan `tofu test -verbose` prints holds no secret version.)
func TestTheSignInSecretIsPlannedWithoutAValue(t *testing.T) {
	t.Parallel()
	name := "The sign-in secret is planned without a value"
	runScenario(t, scenario{
		name:    name,
		stage:   "0-org-setup",
		file:    "signin-secret-no-value.tftest.hcl",
		planRun: "the_sign_in_secret_is_planned_without_a_value",
		check: func(t *testing.T, plan string) {
			for _, o := range plannedObjects(plan) {
				if strings.HasPrefix(o.addr, "google_secret_manager_secret_version.") {
					t.Errorf("Scenario %q: secret version %s is planned", name, o.addr)
				}
			}
		},
	})
}

// Scenario: Stage code declares no secret version
// (read from the code of tofu/0-org-setup/, modules included; seen failing on a copy with a
// planted version, or a planted input for a secret's value, so it can't rot into reading
// nothing.)
func TestStageCodeDeclaresNoSecretVersion(t *testing.T) {
	t.Parallel()
	t.Run("stage 0 as it is", func(t *testing.T) {
		t.Parallel()
		for _, problem := range secretValues(root) {
			t.Error(problem)
		}
	})
	for _, c := range []struct{ name, file, code, want string }{
		{"a secret version", "planted.tf",
			`resource "google_secret_manager_secret_version" "planted" {}`, "google_secret_manager_secret_version"},
		{"a secret version, google-beta", "planted.tf",
			`resource "google-beta_secret_manager_secret_version" "planted" {}`, "google-beta_secret_manager_secret_version"},
		{"a regional secret version", "planted.tf",
			`resource "google_secret_manager_regional_secret_version" "planted" {}`, "google_secret_manager_regional_secret_version"},
		{"a secret version in a module", "modules/planted/main.tf",
			`resource "google_secret_manager_secret_version" "planted" {}`, "google_secret_manager_secret_version"},
		{"an input for a client secret", "planted.tf",
			`variable "client_secret" {}`, "client_secret"},
		{"an input for a token", "planted.tf",
			`variable "gandi_token" {}`, "gandi_token"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			copied := t.TempDir()
			copyTree(t, filepath.Join(root, "tofu"), filepath.Join(copied, "tofu"))
			plant(t, filepath.Join(copied, "tofu", "0-org-setup", filepath.FromSlash(c.file)), "\n"+c.code+"\n")
			if problems := secretValues(copied); !mentions(problems, c.want) {
				t.Errorf("planted %s in tofu/0-org-setup/%s; the check found %q, want a problem naming %s", c.code, c.file, problems, c.want)
			}
		})
	}
}

// secretVersion is a Secret Manager secret version resource type, regional or not, of either
// Google provider.
var secretVersion = regexp.MustCompile(`^google(-beta)?_secret_manager_(regional_)?secret_version$`)

// secretInput is the name of an input that would hold a secret's value (state_keys and app_keys
// name keys, they hold no key material).
var secretInput = regexp.MustCompile(`secret|token|password|passphrase|private`)

// secretValues reads tofu/0-org-setup/ under repo (modules included) as text, comments blanked
// out, and returns a problem for each secret version resource and each input named for a
// secret's value, plus one when it read no .tf file.
func secretValues(repo string) []string {
	files, err := readStageAt(repo, "0-org-setup")
	if err != nil {
		return []string{fmt.Sprintf("read tofu/0-org-setup/: %v", err)}
	}
	if len(files) == 0 {
		return []string{"tofu/0-org-setup/ has no .tf file"}
	}
	var problems []string
	for _, b := range blocks(files) {
		if b.kind == "resource" && secretVersion.MatchString(b.typ) {
			problems = append(problems, fmt.Sprintf("%s:%d: resource %q %q puts a secret's value in the plan and state", b.file, b.line, b.typ, b.name))
		}
	}
	for _, v := range hclBlocks(files, "variable") {
		if secretInput.MatchString(v.name) {
			problems = append(problems, fmt.Sprintf("%s:%d: variable %q would hold a secret's value", v.file, v.line, v.name))
		}
	}
	return problems
}

// Requirement: Stage 0 holds the seed project and gives it FAST's display name

// Scenario: The seed project is planned with FAST's display name
// (managed-by and tackler-stage come from the provider's default_labels, which mock_provider
// doesn't apply: read from the stage's provider block.)
func TestTheSeedProjectIsPlannedWithFASTsDisplayName(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The seed project is planned with FAST's display name",
		stage: "0-org-setup",
		file:  "seed-project-planned.tftest.hcl",
	})
	markedByTheProvider(t)
}

// Scenario: Replacing the seed project fails
func TestReplacingTheSeedProjectFails(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "Replacing the seed project fails",
		stage:      "0-org-setup",
		file:       "replace-seed-project.tftest.hcl",
		failingRun: "plan_replacing_the_seed_project",
		wantRE:     []string{`Resource instance google_project\.seed has prevent_destroy set, but the plan calls for it to be destroyed`},
	})
}
