package appimport_test

import (
	"strings"
	"testing"
)

// Scenario: No key is looked for the sign-in App
func TestNoKeyIsLookedForTheSignInApp(t *testing.T) {
	res, _ := runImport(t, importRun{manifests: []string{"labels", "signin"}})
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range res.Calls {
		if c.Is("gcloud", "kms", "keys", "list") && strings.Contains(c.Line(), "app-signin") {
			t.Errorf("a key was looked for the sign-in App: %s", c.Line())
		}
	}
}
