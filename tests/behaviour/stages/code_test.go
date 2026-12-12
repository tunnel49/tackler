// Behaviour tests for the rules every stage's code follows, one per scenario of the stage-code
// spec (openspec/specs/stage-code/spec.md): with stand-in providers
// (stages_test.go) and, where the scenario is about the code itself, by reading tofu/0-bootstrap/
// as text (design.md, Decision 7).
package stages_test

import (
	"regexp"
	"strings"
	"testing"
)

// Requirement: A stage reads nothing live while it is planned

// Scenario: Stage 0 has no data source
func TestStage0HasNoDataSource(t *testing.T) {
	t.Parallel()
	live := regexp.MustCompile(`^(google|google-beta|github|gandi|tackler)_`)
	for _, b := range blocks(readStage(t, "0-bootstrap")) {
		if b.kind == "data" && live.MatchString(b.typ) {
			t.Errorf("%s:%d: data %q %q reads a live object while the stage is planned", b.file, b.line, b.typ, b.name)
		}
	}
}

// Scenario: The seed project's number comes from an input
func TestTheSeedProjectsNumberComesFromAnInput(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The seed project's number comes from an input",
		stage: "0-bootstrap",
		file:  "seed-number-from-input.tftest.hcl",
	})
}

// Scenario: A missing input stops the plan
func TestAMissingInputStopsThePlan(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A missing input stops the plan",
		stage:      "0-bootstrap",
		file:       "missing-input.tftest.hcl",
		failingRun: "missing_input_stops_the_plan",
		want:       []string{"seed_project_number"},
	})
}

// Requirement: Kept objects are named from inputs, never anew

// Scenario: Keys, ring, bucket and project come from the inputs
func TestKeysRingBucketAndProjectComeFromTheInputs(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Keys, ring, bucket and project come from the inputs",
		stage: "0-bootstrap",
		file:  "named-from-inputs.tftest.hcl",
	})
}

// Scenario: Keys, ring, bucket and project come from the inputs
// (the requirement's "the stage SHALL generate no random name": design.md, Decision 7, no
// random_ resource in stage 0).
func TestKeysRingBucketAndProjectComeFromTheInputsNotFromRandom(t *testing.T) {
	t.Parallel()
	for _, b := range blocks(readStage(t, "0-bootstrap")) {
		if strings.HasPrefix(b.typ, "random_") {
			t.Errorf("%s:%d: %s %q %q generates a name: kept objects are named from inputs", b.file, b.line, b.kind, b.typ, b.name)
		}
	}
}

// Scenario: Accounts, pool, provider and secrets have main's names
func TestAccountsPoolProviderAndSecretsHaveMainsNames(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Accounts, pool, provider and secrets have main's names",
		stage: "0-bootstrap",
		file:  "main-names.tftest.hcl",
	})
}

// Scenario: A key name that is not opaque is refused
func TestAKeyNameThatIsNotOpaqueIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A key name that is not opaque is refused",
		stage:      "0-bootstrap",
		file:       "key-name-not-opaque.tftest.hcl",
		failingRun: "key_name_that_is_not_opaque_is_refused",
		want:       []string{"state_keys"},
	})
}

// Scenario: Objects are marked as stage 0's
func TestObjectsAreMarkedAsStage0s(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Objects are marked as stage 0's",
		stage: "0-bootstrap",
		file:  "marked-as-stage-0.tftest.hcl",
	})
}

// Scenario: Objects are marked as stage 0's
// (the labels every object takes from the provider's default_labels, design.md Decision 2,
// which mock_provider doesn't apply to planned objects: read from the code).
func TestObjectsAreMarkedAsStage0sByTheProvider(t *testing.T) {
	t.Parallel()
	files := readStage(t, "0-bootstrap")
	var text strings.Builder
	for _, f := range files {
		text.WriteString(strings.Join(f.lines, "\n"))
		text.WriteString("\n")
	}
	code := text.String()
	if strings.Contains(code, "tackler-root") {
		t.Errorf("tofu/0-bootstrap/ still names the label tackler-root")
	}
	provider := providerBlock(code, "google")
	if provider == "" {
		t.Fatalf(`tofu/0-bootstrap/ has no provider "google" block`)
	}
	if !regexp.MustCompile(`\bdefault_labels\s*=`).MatchString(provider) {
		t.Errorf(`provider "google" sets no default_labels`)
	}
	for _, label := range []struct{ key, value string }{{"managed-by", "tackler"}, {"tackler-stage", "0-bootstrap"}} {
		re := regexp.MustCompile(`"?` + regexp.QuoteMeta(label.key) + `"?\s*=\s*"` + regexp.QuoteMeta(label.value) + `"`)
		if !re.MatchString(provider) && !re.MatchString(code) {
			t.Errorf("tofu/0-bootstrap/ does not label its objects %s=%s", label.key, label.value)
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
			stage:      "0-bootstrap",
			file:       "destroy-state-key.tftest.hcl",
			failingRun: "plan_with_a_state_key_renamed",
			wantRE:     []string{`Resource instance google_kms_crypto_key\.state\[[^\]]+\] has prevent_destroy set, but the plan calls for it to be destroyed`},
		})
	})
	t.Run("the bucket", func(t *testing.T) {
		t.Parallel()
		runScenario(t, scenario{
			name:       "Destroying a key or the bucket fails",
			stage:      "0-bootstrap",
			file:       "destroy-bucket.tftest.hcl",
			failingRun: "plan_with_the_bucket_renamed",
			wantRE:     []string{`Resource instance google_storage_bucket\.state has prevent_destroy set, but the plan calls for it to be destroyed`},
		})
	})
}

// Requirement: A stage's access is tested without Google Cloud

// Scenario: The stage tests run without credentials
//
// Google credentials are put in this process's environment; tofu must not see them, and stage
// 0's planned access is still tested and passes. Not parallel: it sets environment variables.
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
	runScenario(t, scenario{
		name:  "The stage tests run without credentials",
		stage: "0-bootstrap",
		file:  "without-credentials.tftest.hcl",
	})
}

// grantAddresses are design.md Decision 6's grant resources: the stage's test interface, with
// google_kms_key_ring_iam_member.list_keys from openspec/changes/archive/2026-12-12-plan-finds-keys-by-label
// (design.md, Decision 3).
var grantAddresses = map[string]bool{
	"google_service_account_iam_member.impersonate": true,
	"google_kms_crypto_key_iam_member.state":        true,
	"google_kms_crypto_key_iam_member.app_sign":     true,
	"google_kms_crypto_key_iam_member.app_import":   true,
	"google_storage_bucket_iam_member.state":        true,
	"google_storage_bucket_iam_member.outputs":      true,
	"google_kms_key_ring_iam_member.find_keys":      true,
	"google_kms_key_ring_iam_member.app_import":     true,
	"google_kms_key_ring_iam_member.list_keys":      true,
	"google_secret_manager_secret_iam_member.gandi": true,
	"google_project_iam_member.stage":               true,
	"google_organization_iam_member.stage":          true,
	"google_folder_iam_member.stage":                true,
	"google_billing_account_iam_member.stage":       true,
}

// Scenario: The stage tests run without credentials
// (design.md, Decision 7: every grant resource of stage 0 is one the stage tests read, so no
// grant escapes them.)
func TestTheStageTestsRunWithoutCredentialsCoverEveryGrant(t *testing.T) {
	t.Parallel()
	grant := regexp.MustCompile(`^google_.+_iam_(member|binding|policy|audit_config)$`)
	for _, b := range blocks(readStage(t, "0-bootstrap")) {
		if b.kind != "resource" || !grant.MatchString(b.typ) {
			continue
		}
		if addr := b.typ + "." + b.name; !grantAddresses[addr] {
			t.Errorf("%s:%d: grant %s is not one of design.md Decision 6's addresses, so no stage test reads it", b.file, b.line, addr)
		}
	}
}
