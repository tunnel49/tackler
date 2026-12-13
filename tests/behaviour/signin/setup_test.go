// Behaviour tests for the sign-in App's setup page and its manifest setting, one per scenario of
// the web-sign-in spec added by openspec/changes/signin-setup-page.
package signin_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/signin"
)

// checkRefusesToStart starts the service with SIGNIN_MANIFEST set to value and fails the test
// unless it stops before listening, with a log that holds each of want, and no request reached
// any fake.
func checkRefusesToStart(t *testing.T, value string, want ...string) {
	t.Helper()
	f := newFakes(t)
	env := settings()
	env["SIGNIN_MANIFEST"] = value
	var log bytes.Buffer
	svc, err := signin.New(config(f, env, &log))
	if err == nil || svc != nil {
		t.Fatalf("New with SIGNIN_MANIFEST=%s = %v, %v; want an error and no service", value, svc, err)
	}
	for _, w := range want {
		if !strings.Contains(log.String(), w) {
			t.Errorf("the log doesn't hold %q:\n%s", w, log.String())
		}
	}
	if n := f.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// Scenario: A manifest that isn't a JSON object
func TestAManifestThatIsntAJSONObject(t *testing.T) {
	for what, value := range map[string]string{
		"not JSON":         `{"name":`,
		"JSON, not object": `["t49-tackler-signin"]`,
	} {
		t.Run(what, func(t *testing.T) {
			checkRefusesToStart(t, value, "SIGNIN_MANIFEST", "isn't a JSON object")
		})
	}
}

// Scenario: A manifest for another address
func TestAManifestForAnotherAddress(t *testing.T) {
	for what, value := range map[string]string{
		"another address": `{"name":"t49-tackler-signin","url":"https://tackler.example","callback_urls":["https://elsewhere.example/callback"],"public":false}`,
		"two addresses":   `{"name":"t49-tackler-signin","url":"https://tackler.example","callback_urls":["https://tackler.example/callback","https://elsewhere.example/callback"],"public":false}`,
		"no address":      `{"name":"t49-tackler-signin","url":"https://tackler.example","public":false}`,
	} {
		t.Run(what, func(t *testing.T) {
			checkRefusesToStart(t, value, "SIGNIN_MANIFEST", "https://tackler.example/callback")
		})
	}
}
