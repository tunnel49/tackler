package stage

import (
	"fmt"
	"slices"
	"strings"
)

// set are the variables the command sets itself, replacing a caller's.
var set = []string{"TF_ENCRYPTION", "TF_IN_AUTOMATION", "TF_INPUT"}

// dropped are the prefixes of variables OpenTofu must not see: other Google credentials, the
// runner's OIDC endpoint, through which it could mint one, argument variables, through which a
// caller could add -refresh=true, GitHub and Gandi credentials, main's state key settings,
// stage 0's key inputs, which only the key ring's listing gives, and the console image, which
// only the command gives (console.go).
var dropped = []string{"GOOGLE_", "CLOUDSDK_", "ACTIONS_ID_TOKEN_REQUEST_", "TF_CLI_ARGS",
	"TF_VAR_token_", "GANDI_", "GITHUB_TOKEN", "GH_TOKEN", "STATE_KEY", "TF_VAR_state_keys", "TF_VAR_app_keys",
	"TF_VAR_" + consoleInput}

// placeholders are the module token variables: each is "none" unless the command
// gives that input a credential (stage 2 at Apply), whatever the caller's environment held.
var placeholders = []string{"TF_VAR_token_repos", "TF_VAR_token_labels", "TF_VAR_token_planning"}

// TofuEnvironment is the environment every tofu call gets: env without other credentials or a
// caller's encryption configuration, plus the stage's access token and encryption, and creds
// (token input -> module credential) in place of those inputs' placeholders. A credential for
// any other name is not passed on. Encryption uses keys' state key; keys' inputs (stage 0's) are
// passed on.
func TofuEnvironment(env []string, token string, keys Keys, creds map[string]string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if !hasAnyPrefix(name, dropped) && !slices.Contains(set, name) {
			out = append(out, kv)
		}
	}
	out = append(out, "GOOGLE_OAUTH_ACCESS_TOKEN="+token, "TF_ENCRYPTION="+Encryption(keys.State),
		"TF_IN_AUTOMATION=1", "TF_INPUT=0")
	out = append(out, keys.Inputs...)
	for _, p := range placeholders {
		value := "none"
		if c, ok := creds[p]; ok {
			value = c
		}
		out = append(out, p+"="+value)
	}
	return out
}

// GcloudEnvironment is the environment every gcloud call gets: the job's, with its sign-in, but
// without any state key setting.
func GcloudEnvironment(env []string) []string {
	var out []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, "STATE_KEY") {
			out = append(out, kv)
		}
	}
	return out
}

// Encryption is the TF_ENCRYPTION configuration of every stage: state and plan encrypted with
// the stage's state key (key provider and method both named stage, which the state's metadata
// records), plaintext refused. The bootstrap program reads stage 0's moved state with it.
func Encryption(stateKey string) string {
	return fmt.Sprintf(`key_provider "gcp_kms" "stage" {
  kms_encryption_key = %q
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
`, stateKey)
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
