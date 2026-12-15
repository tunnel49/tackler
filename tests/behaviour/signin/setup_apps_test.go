package signin_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/signin"
)

// Scenario: Manifests that aren't a list of named Apps
func TestManifestsThatArentAListOfNamedApps(t *testing.T) {
	for name, value := range map[string]string{
		"not an array":    `{"name":"t49-tackler-labels"}`,
		"no name":         `[{"url":"x"}]`,
		"a bad name":      `[{"name":"a b"}]`,
		"a repeated name": `[{"name":"t49-tackler-labels"},{"name":"t49-tackler-labels"}]`,
		"the sign-in App": `[{"name":"t49-tackler-signin"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newFakes(t)
			env := settings()
			env["APP_MANIFESTS"] = value
			var log bytes.Buffer
			svc, err := signin.New(config(f, env, &log))
			if err == nil || svc != nil {
				t.Fatalf("New with APP_MANIFESTS %s = %v, %v; want an error and no service", value, svc, err)
			}
			if !strings.Contains(log.String(), "APP_MANIFESTS") {
				t.Errorf("the log doesn't name APP_MANIFESTS:\n%s", log.String())
			}
			if n := f.requests(); n != 0 {
				t.Errorf("%d requests reached the fakes, want none", n)
			}
		})
	}
}

// Scenario: The setup page links to each App
func TestTheSetupPageLinksToEachApp(t *testing.T) {
	s := start(t)
	p := s.get(t, "/setup")
	if want := `href="/setup?app=t49-tackler-labels"`; !strings.Contains(p.body, want) {
		t.Errorf("GET /setup = %d, the page doesn't hold %s:\n%s", p.status, want, p.body)
	}
}
