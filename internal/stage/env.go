package stage

import "strings"

// dropped are the prefixes of variables OpenTofu must not see: other Google credentials, and the
// runner's OIDC endpoint, through which it could mint one, and argument variables, through
// which a caller could add -refresh=true.
var dropped = []string{"GOOGLE_", "CLOUDSDK_", "ACTIONS_ID_TOKEN_REQUEST_", "TF_CLI_ARGS"}

// TofuEnvironment is the environment every tofu call gets: env without other credentials, plus
// the stage's access token.
func TofuEnvironment(env []string, token, stateKey string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if !hasAnyPrefix(name, dropped) {
			out = append(out, kv)
		}
	}
	return append(out, "GOOGLE_OAUTH_ACCESS_TOKEN="+token)
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
