package stage

import (
	"fmt"
	"strings"
)

// dropped are the prefixes of variables OpenTofu must not see: other Google credentials, and the
// runner's OIDC endpoint, through which it could mint one, and argument variables, through
// which a caller could add -refresh=true.
var dropped = []string{"GOOGLE_", "CLOUDSDK_", "ACTIONS_ID_TOKEN_REQUEST_", "TF_CLI_ARGS"}

// TofuEnvironment is the environment every tofu call gets: env without other credentials or a
// caller's encryption configuration, plus the stage's access token and encryption.
func TofuEnvironment(env []string, token, stateKey string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if !hasAnyPrefix(name, dropped) && name != "TF_ENCRYPTION" {
			out = append(out, kv)
		}
	}
	return append(out, "GOOGLE_OAUTH_ACCESS_TOKEN="+token, "TF_ENCRYPTION="+encryption(stateKey))
}

// encryption makes OpenTofu encrypt state and plan with the stage key, and refuse plaintext.
func encryption(stateKey string) string {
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
