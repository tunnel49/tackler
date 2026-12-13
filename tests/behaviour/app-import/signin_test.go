// Behaviour tests for the sign-in App, scenarios of the app-key-import spec as changed by
// openspec/changes/signin-app-secret/specs/app-key-import/spec.md.
package appimport_test

import (
	"encoding/json"
	"maps"
	"regexp"
	"strings"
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

// Requirement: Google's side is checked before the code is used

// Scenario: No key is looked for the sign-in App
func TestNoKeyIsLookedForTheSignInApp(t *testing.T) {
	res, _ := runImport(t, importRun{manifests: []string{"labels", "planning", "readonly", "repos", "signin"}})
	if res.Code != 0 {
		t.Fatalf("exit %d, want 0 (the sign-in App has no key)\nstderr:\n%s", res.Code, res.Stderr)
	}
	if n := len(imports(res)); n != 1 {
		t.Errorf("%d key imports, want 1 (the labels App's)", n)
	}
}

// Scenario: A sign-in secret the run can't add to keeps the code
func TestASignInSecretTheRunCantAddToKeepsTheCode(t *testing.T) {
	t.Run("may not add a version", func(t *testing.T) {
		res, api := runImport(t, importRun{secretPermissions: []string{}})
		stopsWithoutImport(t, res, "github-app-signin")
		if !strings.Contains(res.Stderr, "same code") {
			t.Errorf("the error doesn't say the code can be used again:\n%s", res.Stderr)
		}
		keepsTheCode(t, api)
	})
	t.Run("the secret doesn't exist", func(t *testing.T) {
		res, api := runImport(t, importRun{noSecret: true})
		stopsWithoutImport(t, res, "github-app-signin")
		want := "Secret [projects/" + seedProject + "/secrets/github-app-signin] not found."
		if !strings.Contains(res.Stderr, want) || !strings.Contains(res.Stderr, "same code") {
			t.Errorf("the error doesn't hold Google's reason %q and say the code can be used again:\n%s", want, res.Stderr)
		}
		keepsTheCode(t, api)
	})
	for name, r := range map[string]importRun{
		"the check refused": {checkRefused: "Permission denied on resource project t49-seedaa (VPC Service Controls)."},
		"no access token":   {tokenRefused: "ERROR: (gcloud.auth.print-access-token) There was a problem refreshing your current auth tokens"},
	} {
		t.Run(name, func(t *testing.T) {
			res, api := runImport(t, r)
			stopsWithoutImport(t, res, "github-app-signin")
			reason := r.checkRefused + r.tokenRefused
			if !strings.Contains(res.Stderr, "::error::") || !strings.Contains(res.Stderr, reason) || !strings.Contains(res.Stderr, "same code") {
				t.Errorf("the error doesn't hold Google's reason %q and say the code can be used again:\n%s", reason, res.Stderr)
			}
			keepsTheCode(t, api)
		})
	}
}
