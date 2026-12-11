package stage_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func TestTofuEnvironmentDropsAmbientGoogleCredentials(t *testing.T) {
	got := stage.TofuEnvironment([]string{
		"PATH=/bin", "GOOGLE_APPLICATION_CREDENTIALS=/c.json", "GOOGLE_OAUTH_ACCESS_TOKEN=other",
		"CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE=/o", "ACTIONS_ID_TOKEN_REQUEST_URL=u", "ACTIONS_ID_TOKEN_REQUEST_TOKEN=t",
	}, "tok", "key")
	for _, kv := range got {
		if kv != "GOOGLE_OAUTH_ACCESS_TOKEN=tok" && (slices.Contains([]string{"GOOGLE_", "CLOUDSDK_", "ACTIONS_ID_TOKEN_REQUEST_"}, prefix(kv))) {
			t.Errorf("kept %s", kv)
		}
	}
	if !slices.Contains(got, "PATH=/bin") || !slices.Contains(got, "GOOGLE_OAUTH_ACCESS_TOKEN=tok") {
		t.Errorf("%v", got)
	}
}

func prefix(kv string) string {
	for _, p := range []string{"GOOGLE_", "CLOUDSDK_", "ACTIONS_ID_TOKEN_REQUEST_"} {
		if len(kv) >= len(p) && kv[:len(p)] == p {
			return p
		}
	}
	return ""
}

func TestTofuEnvironmentDropsArgumentVariables(t *testing.T) {
	for _, kv := range stage.TofuEnvironment([]string{"TF_CLI_ARGS=-refresh=true", "TF_CLI_ARGS_plan=-refresh-only", "TF_LOG=x"}, "tok", "key") {
		if len(kv) >= 11 && kv[:11] == "TF_CLI_ARGS" {
			t.Errorf("kept %s", kv)
		}
	}
}

func TestTofuEnvironmentSetsEnforcedEncryptionWithTheStageKey(t *testing.T) {
	want := `key_provider "gcp_kms" "stage" {
  kms_encryption_key = "projects/p/locations/l/keyRings/r/cryptoKeys/k"
  key_length         = 32
}
method "aes_gcm" "stage" {
  keys = key_provider.gcp_kms.stage
}
state {
  method   = method.aes_gcm.stage
  enforced = true
}
plan {
  method   = method.aes_gcm.stage
  enforced = true
}
`
	var enc []string
	for _, kv := range stage.TofuEnvironment([]string{"TF_ENCRYPTION=caller's"}, "tok", "projects/p/locations/l/keyRings/r/cryptoKeys/k") {
		if len(kv) > 14 && kv[:14] == "TF_ENCRYPTION=" {
			enc = append(enc, kv[14:])
		}
	}
	if len(enc) != 1 || enc[0] != want {
		t.Errorf("%q", enc)
	}
}

func TestTofuEnvironmentRunsOpenTofuNonInteractively(t *testing.T) {
	got := stage.TofuEnvironment([]string{"TF_INPUT=1"}, "tok", "key")
	if !slices.Contains(got, "TF_IN_AUTOMATION=1") || !slices.Contains(got, "TF_INPUT=0") || slices.Contains(got, "TF_INPUT=1") {
		t.Errorf("%v", got)
	}
}

func TestTofuEnvironmentSetsTokenPlaceholdersOverAnyInherited(t *testing.T) {
	got := stage.TofuEnvironment([]string{
		"TF_VAR_token_repos=real", "TF_VAR_token_org=real", "GANDI_PERSONAL_ACCESS_TOKEN=real",
		"GITHUB_TOKEN=real", "GH_TOKEN=real", "TF_VAR_token_gandi=real", "TF_VAR_token_repos=dup",
		"STATE_KEY=k", "STATE_KEY_2_WORKLOADS=k2", "HOME=/h",
	}, "tok", "key")
	for _, kv := range got {
		if strings.Contains(kv, "real") || strings.Contains(kv, "dup") || strings.HasPrefix(kv, "STATE_KEY") {
			t.Errorf("kept %s", kv)
		}
	}
	for _, v := range []string{"TF_VAR_token_repos", "TF_VAR_token_labels", "TF_VAR_token_planning", "TF_VAR_token_gandi"} {
		n := 0
		for _, kv := range got {
			if strings.HasPrefix(kv, v+"=") {
				n++
				if kv != v+"=none" {
					t.Errorf("%s", kv)
				}
			}
		}
		if n != 1 {
			t.Errorf("%s set %d times", v, n)
		}
	}
	if !slices.Contains(got, "HOME=/h") {
		t.Errorf("dropped HOME: %v", got)
	}
}
