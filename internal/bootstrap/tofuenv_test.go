package bootstrap_test

import (
	"reflect"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

var testNames = bootstrap.Names{
	KeyRing:   "t49-ring00",
	StateKeys: map[string]string{"0-org-setup": "t49-st0000", "1-resman": "t49-st1000", "2-workloads": "t49-st2000"},
	AppKeys:   map[string]string{"readonly": "t49-apprdo", "repos": "t49-apprep", "labels": "t49-applab", "planning": "t49-applan"},
	Bucket:    "t49-tackler-state-bkt000",
}

var testSettings = bootstrap.NewOrgSettings{
	Settings: bootstrap.Settings{Project: "t49-abc123", Org: "100", Billing: "AAAAAA-BBBBBB-CCCCCC", Repo: "o/r"},
	RepoID:   "11", OwnerID: "22", AlertEmail: "a@example.com",
}

// Scenario: Stage 0 is applied whole (design.md Decision 8 of bootstrap-runs-stage-0: the inputs).
func TestStage0Inputs(t *testing.T) {
	want := []string{
		"TF_VAR_seed_project=t49-abc123",
		"TF_VAR_seed_project_number=123",
		"TF_VAR_state_bucket=t49-tackler-state-bkt000",
		"TF_VAR_kms_key_ring=projects/t49-abc123/locations/europe-north1/keyRings/t49-ring00",
		`TF_VAR_state_keys={"0-org-setup" = "t49-st0000", "1-resman" = "t49-st1000", "2-workloads" = "t49-st2000"}`,
		`TF_VAR_app_keys={"labels" = "t49-applab", "planning" = "t49-applan", "readonly" = "t49-apprdo", "repos" = "t49-apprep"}`,
		"TF_VAR_repo=o/r",
		"TF_VAR_repo_id=11",
		"TF_VAR_owner_id=22",
		"TF_VAR_org_id=100",
		"TF_VAR_billing_account=AAAAAA-BBBBBB-CCCCCC",
		"TF_VAR_alert_email=a@example.com",
	}
	if got := bootstrap.Stage0Inputs(testSettings, "123", testNames); !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// Scenario: The bootstrap tests run without credentials (design.md Decision 8: tofu's
// environment is cleaned as cmd/stage cleans it, then given the operator's token).
func TestTofuEnvironment(t *testing.T) {
	environ := []string{"HOME=/h", "PATH=/p", "GOOGLE_APPLICATION_CREDENTIALS=/c", "CLOUDSDK_CONFIG=/x",
		"TF_CLI_ARGS_plan=-refresh=false", "TF_VAR_seed_project=other", "TF_ENCRYPTION=x", "TF_IN_AUTOMATION=0",
		"TF_INPUT=1", "GITHUB_TOKEN=t", "GH_TOKEN=t", "GANDI_PERSONAL_ACCESS_TOKEN=t", "PLAN=1"}
	got := bootstrap.TofuEnvironment(environ, "tok", "t49-abc123", "ENC", []string{"TF_VAR_a=1"})
	want := []string{"HOME=/h", "PATH=/p", "PLAN=1",
		"GOOGLE_OAUTH_ACCESS_TOKEN=tok", "GOOGLE_BILLING_PROJECT=t49-abc123", "USER_PROJECT_OVERRIDE=true",
		"TF_ENCRYPTION=ENC", "TF_IN_AUTOMATION=1", "TF_INPUT=0", "TF_VAR_a=1"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}
