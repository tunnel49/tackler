package plancompare

import (
	"path/filepath"
	"strings"
)

// deadProxy is a closed local port: any HTTP request `tofu test` tries fails at once.
const deadProxy = "http://127.0.0.1:9"

// throwawayEncryption is TF_ENCRYPTION for the comparison (design.md, Decision 3): the stages'
// key provider and method names, with a fixed passphrase; `tofu test` writes no state.
const throwawayEncryption = `key_provider "pbkdf2" "stage" {
  passphrase = "tackler-plan-compare-only-not-a-secret"
}
method "aes_gcm" "stage" {
  keys = key_provider.pbkdf2.stage
}
state {
  method   = method.aes_gcm.stage
  enforced = true
}
plan {
  method   = method.aes_gcm.stage
  enforced = true
}`

// tofuEnv is tofu's environment: env without credentials, inputs or settings that would change
// what tofu does, plus a plugin cache under work and the throwaway encryption.
func tofuEnv(env []string, work string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if dropped(name) {
			continue
		}
		out = append(out, kv)
	}
	return append(out,
		"TF_PLUGIN_CACHE_DIR="+filepath.Join(work, "plugins"),
		"TF_ENCRYPTION="+throwawayEncryption,
		"TF_IN_AUTOMATION=1",
		"TF_INPUT=0",
		"CHECKPOINT_DISABLE=1",
	)
}

// offline is env with every proxy at a closed port, for `tofu test`.
func offline(env []string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		switch strings.ToLower(name) {
		case "https_proxy", "http_proxy", "all_proxy", "no_proxy":
			continue
		}
		out = append(out, kv)
	}
	return append(out,
		"HTTPS_PROXY="+deadProxy, "https_proxy="+deadProxy,
		"HTTP_PROXY="+deadProxy, "http_proxy="+deadProxy,
		"ALL_PROXY="+deadProxy, "all_proxy="+deadProxy,
	)
}

// dropped reports whether tofu must not see the variable: Google, GitHub and Gandi
// credentials and settings, inputs and tofu settings.
func dropped(name string) bool {
	for _, p := range []string{"GOOGLE_", "CLOUDSDK_", "TF_VAR_", "TF_CLI_ARGS", "TF_DATA_DIR", "TF_WORKSPACE", "TF_ENCRYPTION", "TF_PLUGIN_CACHE_DIR", "GANDI_", "GITHUB_TOKEN", "GH_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN", "ACTIONS_"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}
