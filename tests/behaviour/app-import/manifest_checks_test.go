// Behaviour tests of the checks of GitHub's answer against the App's manifest (review finding
// M3), scenarios of the app-key-import spec as changed by
// openspec/changes/signin-app-secret/specs/app-key-import/spec.md.
package appimport_test

import (
	"encoding/json"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Requirement: Only Tackler's Apps, as their manifests define them, get a key imported

// Scenario: A public App is refused
func TestAPublicAppIsRefused(t *testing.T) {
	public := true
	app := labelsApp(t)
	app.Public = &public
	res, _ := runImport(t, importRun{conversion: &app})
	stopsWithoutImport(t, res, "GitHub shows the App as public")
	if res.Code != 1 {
		t.Errorf("exit %d, want 1", res.Code)
	}
	stopsWithoutImport(t, res, "create it again from the bootstrap page")
}

// Scenario: A public App is refused (the sign-in App)
func TestAPublicSignInAppIsRefused(t *testing.T) {
	public := true
	r := signinRun(t)
	r.conversion.Public = &public
	res, _, sm := runImportWith(t, r)
	stopsWithoutImport(t, res, "GitHub shows the App as public")
	if res.Code != 1 {
		t.Errorf("exit %d, want 1", res.Code)
	}
	if n := len(sm.Versions(seedProject, "github-app-signin")); n != 0 {
		t.Errorf("%d secret versions added, want none", n)
	}
}

// Scenario: An App with a webhook URL is refused
func TestAnAppWithAWebhookURLIsRefused(t *testing.T) {
	const hook = "https://hooks.example.test/github"
	t.Run("labels", func(t *testing.T) {
		app := labelsApp(t)
		app.HookAttributes = &githubapi.HookAttributes{URL: hook}
		res, _ := runImport(t, importRun{conversion: &app})
		stopsWithoutImport(t, res, hook)
		stopsWithoutImport(t, res, "create it again from the bootstrap page")
	})
	t.Run("sign-in", func(t *testing.T) {
		r := signinRun(t)
		r.conversion.HookAttributes = &githubapi.HookAttributes{URL: hook}
		res, _, sm := runImportWith(t, r)
		stopsWithoutImport(t, res, hook)
		stopsWithoutImport(t, res, "create it again from the bootstrap page")
		if n := len(sm.Versions(seedProject, "github-app-signin")); n != 0 {
			t.Errorf("%d secret versions added, want none", n)
		}
	})
}

// Scenario: An App whose callback address differs from its manifest is refused
func TestAnAppWhoseCallbackAddressDiffersFromItsManifestIsRefused(t *testing.T) {
	const elsewhere = "https://elsewhere.example.test/callback"
	var m struct {
		CallbackURLs []string `json:"callback_urls"`
	}
	if err := json.Unmarshal([]byte(manifest(t, "signin")), &m); err != nil || len(m.CallbackURLs) != 1 {
		t.Fatalf("config/github/apps/signin.json has not one callback URL: %v", err)
	}
	r := signinRun(t)
	r.conversion.CallbackURLs = []string{elsewhere}
	res, _, sm := runImportWith(t, r)
	stopsWithoutImport(t, res, elsewhere)
	stopsWithoutImport(t, res, m.CallbackURLs[0])
	if n := len(sm.Versions(seedProject, "github-app-signin")); n != 0 {
		t.Errorf("%d secret versions added, want none", n)
	}
}

// Scenario: An App with a callback address its manifest has not is refused
func TestAnAppWithACallbackAddressItsManifestHasNotIsRefused(t *testing.T) {
	const there = "https://there.example.test/callback"
	t.Run("callback URL", func(t *testing.T) {
		app := labelsApp(t)
		app.CallbackURLs = []string{there}
		res, _ := runImport(t, importRun{conversion: &app})
		stopsWithoutImport(t, res, there)
	})
	t.Run("redirect URL", func(t *testing.T) {
		app := labelsApp(t)
		app.RedirectURL = there
		res, _ := runImport(t, importRun{conversion: &app})
		stopsWithoutImport(t, res, there)
	})
}
