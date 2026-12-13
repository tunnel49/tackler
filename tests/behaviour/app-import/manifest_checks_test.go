// Behaviour tests of the checks of GitHub's answer against the App's manifest (review finding
// M3), scenarios of the app-key-import spec as changed by
// openspec/changes/signin-app-secret/specs/app-key-import/spec.md.
package appimport_test

import (
	"testing"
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
