// Behaviour tests for the sign-in App, scenarios of the app-key-import spec as changed by
// openspec/changes/signin-app-secret/specs/app-key-import/spec.md.
package appimport_test

import (
	"encoding/json"
	"maps"
	"regexp"
	"testing"
)

// Requirement: The sign-in App's client ID and secret become a version of its secret

// signinCallback is Cloud Run's address of the service tackler in europe-north1, by the seed
// project's number.
var signinCallback = regexp.MustCompile(`^https://tackler-[0-9]+\.europe-north1\.run\.app/callback$`)

// Scenario: The sign-in App's manifest is what the import checks
func TestTheSignInAppsManifestIsWhatTheImportChecks(t *testing.T) {
	t.Parallel()
	var m map[string]any
	if err := json.Unmarshal([]byte(manifest(t, "signin")), &m); err != nil {
		t.Fatalf("config/github/apps/signin.json is not JSON: %v", err)
	}
	if m["name"] != "t49-tackler-signin" {
		t.Errorf("name = %v, want t49-tackler-signin", m["name"])
	}
	perms, _ := m["default_permissions"].(map[string]any)
	if want := map[string]any{"organization_administration": "read", "metadata": "read"}; !maps.Equal(perms, want) {
		t.Errorf("default_permissions = %v, want %v", m["default_permissions"], want)
	}
	if events, ok := m["default_events"].([]any); !ok || len(events) != 0 {
		t.Errorf("default_events = %v, want []", m["default_events"])
	}
	if hook, ok := m["hook_attributes"]; ok {
		t.Errorf("hook_attributes = %v, want none (no webhook)", hook)
	}
	if m["public"] != false {
		t.Errorf("public = %v, want false", m["public"])
	}
	urls, _ := m["callback_urls"].([]any)
	if len(urls) != 1 || !signinCallback.MatchString(urls[0].(string)) {
		t.Errorf("callback_urls = %v, want one https://tackler-<seed project number>.europe-north1.run.app/callback", m["callback_urls"])
	}
}
