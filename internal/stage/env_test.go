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
	}, "tok", stage.Keys{State: "key"}, nil)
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
	for _, kv := range stage.TofuEnvironment([]string{"TF_CLI_ARGS=-refresh=true", "TF_CLI_ARGS_plan=-refresh-only", "TF_LOG=x"}, "tok", stage.Keys{State: "key"}, nil) {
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
	for _, kv := range stage.TofuEnvironment([]string{"TF_ENCRYPTION=caller's"}, "tok", stage.Keys{State: "projects/p/locations/l/keyRings/r/cryptoKeys/k"}, nil) {
		if len(kv) > 14 && kv[:14] == "TF_ENCRYPTION=" {
			enc = append(enc, kv[14:])
		}
	}
	if len(enc) != 1 || enc[0] != want {
		t.Errorf("%q", enc)
	}
}

func TestTofuEnvironmentRunsOpenTofuNonInteractively(t *testing.T) {
	got := stage.TofuEnvironment([]string{"TF_INPUT=1"}, "tok", stage.Keys{State: "key"}, nil)
	if !slices.Contains(got, "TF_IN_AUTOMATION=1") || !slices.Contains(got, "TF_INPUT=0") || slices.Contains(got, "TF_INPUT=1") {
		t.Errorf("%v", got)
	}
}

func TestTofuEnvironmentSetsTokenPlaceholdersOverAnyInherited(t *testing.T) {
	got := stage.TofuEnvironment([]string{
		"TF_VAR_token_repos=real", "TF_VAR_token_org=real", "GANDI_PERSONAL_ACCESS_TOKEN=real",
		"GITHUB_TOKEN=real", "GH_TOKEN=real", "TF_VAR_token_repos=dup",
		"STATE_KEY=k", "STATE_KEY_2_WORKLOADS=k2", "HOME=/h",
	}, "tok", stage.Keys{State: "key"}, nil)
	for _, kv := range got {
		if strings.Contains(kv, "real") || strings.Contains(kv, "dup") || strings.HasPrefix(kv, "STATE_KEY") {
			t.Errorf("kept %s", kv)
		}
	}
	for _, v := range []string{"TF_VAR_token_repos", "TF_VAR_token_labels", "TF_VAR_token_planning"} {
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

func TestTofuEnvironmentGivesEachCredentialToItsOwnInputOnly(t *testing.T) {
	creds := map[string]string{"TF_VAR_token_labels": "ghs_labels_w", "TF_VAR_token_repos": "ghs_repos_w"}
	got := stage.TofuEnvironment([]string{
		"TF_VAR_token_labels=ambient", "TF_VAR_token_org=ghs_org", "GITHUB_TOKEN=ghs_ambient", "GH_TOKEN=gho", "GANDI_PERSONAL_ACCESS_TOKEN=pat",
		"GOOGLE_OAUTH_ACCESS_TOKEN=ya29.other", "CLOUDSDK_CONFIG=/c", "ACTIONS_ID_TOKEN_REQUEST_TOKEN=r", "TF_CLI_ARGS=-x", "STATE_KEY_2_WORKLOADS=k",
	}, "tok", stage.Keys{State: "key"}, creds)
	want := map[string]string{"TF_VAR_token_labels": "ghs_labels_w", "TF_VAR_token_repos": "ghs_repos_w",
		"TF_VAR_token_planning": "none"}
	seen := map[string]int{}
	for _, kv := range got {
		name, value, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "TF_VAR_token_") {
			seen[name]++
			if want[name] != value {
				t.Errorf("%s", kv)
			}
		}
		for _, s := range []string{"ambient", "ghs_org", "gho", "pat", "ya29.other", "/c", "=r", "-x", "STATE_KEY"} {
			if strings.Contains(kv, s) {
				t.Errorf("kept %s", kv)
			}
		}
		for in, cred := range creds {
			if strings.Contains(kv, cred) && name != in {
				t.Errorf("%s holds the credential of %s", kv, in)
			}
		}
	}
	for name := range want {
		if seen[name] != 1 {
			t.Errorf("%s set %d times", name, seen[name])
		}
	}
	if len(seen) != len(want) {
		t.Errorf("token inputs %v", seen)
	}
}

func TestTofuEnvironmentTakesNoCredentialForAnotherInput(t *testing.T) {
	got := stage.TofuEnvironment(nil, "tok", stage.Keys{State: "key"}, map[string]string{"TF_VAR_token_org": "ghs_org", "GITHUB_TOKEN": "ghs_x"})
	for _, kv := range got {
		if strings.Contains(kv, "ghs_") {
			t.Errorf("kept %s", kv)
		}
	}
}

// Scenarios "A caller's key inputs are replaced" and "Other stages need and get no other key"
// (stage-plan): stage 0's key inputs come from the keys found, never from the caller.
func TestTofuEnvironmentGivesTheFoundKeyInputsOnly(t *testing.T) {
	caller := []string{"TF_VAR_state_keys={\"0-bootstrap\"=\"other\"}", "TF_VAR_app_keys={}", "TF_VAR_state_keys_x=y", "HOME=/h"}
	found := []string{`TF_VAR_state_keys={"0-bootstrap"="key-0"}`, `TF_VAR_app_keys={"repos"="app-repos"}`}
	got := stage.TofuEnvironment(caller, "tok", stage.Keys{State: "k", Inputs: found}, nil)
	var inputs []string
	for _, kv := range got {
		if strings.HasPrefix(kv, "TF_VAR_state_keys") || strings.HasPrefix(kv, "TF_VAR_app_keys") {
			inputs = append(inputs, kv)
		}
	}
	if strings.Join(inputs, "\n") != strings.Join(found, "\n") || !slices.Contains(got, "HOME=/h") {
		t.Errorf("key inputs %q, want %q", inputs, found)
	}
	for _, kv := range stage.TofuEnvironment(caller, "tok", stage.Keys{State: "k"}, nil) {
		if strings.HasPrefix(kv, "TF_VAR_state_keys") || strings.HasPrefix(kv, "TF_VAR_app_keys") {
			t.Errorf("another stage gets %s", kv)
		}
	}
}

func TestTofuEnvironmentDropsACallersConsoleImage(t *testing.T) {
	for _, kv := range stage.TofuEnvironment([]string{"TF_VAR_console_image=sha256:ff", "TF_VAR_other=x"}, "tok", stage.Keys{State: "key"}, nil) {
		if strings.HasPrefix(kv, "TF_VAR_console_image=") {
			t.Errorf("kept %s", kv)
		}
	}
}
