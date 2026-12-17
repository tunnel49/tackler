package bootstrap

import (
	"fmt"
	"slices"
	"strings"
)

// Stage0Inputs are stage 0's inputs as TF_VAR_* (design.md Decision 8 of
// bootstrap-runs-stage-0): the settings (the alert address among them, change
// bootstrap-whole-stage: in the environment only, never an argument), the seed project's number
// and the names; location is stage 0's default.
func Stage0Inputs(s NewOrgSettings, number string, n Names) []string {
	return []string{
		"TF_VAR_seed_project=" + s.Project,
		"TF_VAR_seed_project_number=" + number,
		"TF_VAR_state_bucket=" + n.Bucket,
		"TF_VAR_kms_key_ring=" + KeyRingPath(s.Project, n.KeyRing),
		"TF_VAR_state_keys=" + hclMap(n.StateKeys),
		"TF_VAR_app_keys=" + hclMap(n.AppKeys),
		"TF_VAR_repo=" + s.Repo,
		"TF_VAR_repo_id=" + s.RepoID,
		"TF_VAR_owner_id=" + s.OwnerID,
		"TF_VAR_org_id=" + s.Org,
		"TF_VAR_billing_account=" + s.Billing,
		"TF_VAR_alert_email=" + s.AlertEmail,
	}
}

// KeyRingPath is the key ring's full name.
func KeyRingPath(project, ring string) string {
	return "projects/" + project + "/locations/" + Location + "/keyRings/" + ring
}

// StateKeyPath is the full name of stage's state key.
func StateKeyPath(project string, n Names, stage string) string {
	return KeyRingPath(project, n.KeyRing) + "/cryptoKeys/" + n.StateKeys[stage]
}

func hclMap(m map[string]string) string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var pairs []string
	for _, k := range keys {
		pairs = append(pairs, fmt.Sprintf("%q = %q", k, m[k]))
	}
	return "{" + strings.Join(pairs, ", ") + "}"
}

// tofuDropped are the prefixes of variables OpenTofu must not see from the caller (as
// cmd/stage): other Google credentials and settings, argument variables, inputs and
// encryption it gets from the program only, GitHub and Gandi credentials.
var tofuDropped = []string{"GOOGLE_", "CLOUDSDK_", "TF_CLI_ARGS", "TF_VAR_", "TF_ENCRYPTION",
	"TF_IN_AUTOMATION", "TF_INPUT", "USER_PROJECT_OVERRIDE", "GITHUB_TOKEN", "GH_TOKEN", "GANDI_"}

// TofuEnvironment is every tofu call's environment: environ without what tofuDropped names,
// plus the operator's access token, the seed project as quota project, the encryption and
// the inputs.
func TofuEnvironment(environ []string, token, project, encryption string, inputs []string) []string {
	var out []string
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if !hasPrefix(name, tofuDropped) {
			out = append(out, kv)
		}
	}
	out = append(out, "GOOGLE_OAUTH_ACCESS_TOKEN="+token, "GOOGLE_BILLING_PROJECT="+project,
		"USER_PROJECT_OVERRIDE=true", "TF_ENCRYPTION="+encryption, "TF_IN_AUTOMATION=1", "TF_INPUT=0")
	return append(out, inputs...)
}

func hasPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
