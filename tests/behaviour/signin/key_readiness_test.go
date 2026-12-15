package signin_test

// Scenarios of openspec/changes/app-key-readiness/specs/web-sign-in/spec.md.

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/signin"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: APP_KEYS doesn't name every App
func TestAppKeysDoesntNameEveryApp(t *testing.T) {
	for _, value := range []string{`["app-labels"]`, `{}`, `{"t49-tackler-labels":""}`,
		`{"t49-tackler-labels":"app-labels","t49-tackler-repos":"app-repos"}`} {
		t.Run(value, func(t *testing.T) {
			f := newFakes(t)
			env := settings()
			env["APP_KEYS"] = value
			var log bytes.Buffer
			svc, err := signin.New(config(f, env, &log))
			if err == nil || svc != nil {
				t.Fatalf("New with APP_KEYS %s = %v, %v; want an error and no service", value, svc, err)
			}
			if !strings.Contains(log.String(), "APP_KEYS") {
				t.Errorf("the log doesn't name APP_KEYS:\n%s", log.String())
			}
			if n := f.requests(); n != 0 {
				t.Errorf("%d requests reached the fakes, want none", n)
			}
		})
	}
}

// labelsInstalled is t49-tackler-labels installed on all repositories with its manifest's
// permissions, beside the sign-in App.
var labelsInstalled = []githubapi.Installation{
	{ID: 2, AppSlug: "t49-tackler-signin", RepositorySelection: "selected", CreatedAt: "2026-12-10T16:30:00Z"},
	{ID: 7, AppSlug: "t49-tackler-labels", RepositorySelection: "all", CreatedAt: "2026-12-01T10:00:00Z",
		Permissions: map[string]string{"issues": "write", "metadata": "read"}},
}

// labelsSettings is the labels App's advanced settings page, where it is deleted.
const labelsSettings = `href="https://github.com/organizations/tunnel49/settings/apps/t49-tackler-labels/advanced"`

// homeAndKMS is the signed-in page with the installed Apps list, the Apps GitHub knows, and the
// fakes changed by setup, and the service, to read its fakes.
func homeAndKMS(t *testing.T, list []githubapi.Installation, setup func(fakes), known ...string) (page, *service) {
	t.Helper()
	s := start(t, func(f fakes, _ *signin.Config) {
		f.github.SetInstallations("tunnel49", list)
		f.github.SetKnownApps(known...)
		setup(f)
	})
	return s.get(t, "/", s.signedIn(t)), s
}

// Scenario: An installed App whose key isn't imported
func TestAnInstalledAppWhoseKeyIsntImported(t *testing.T) {
	p, _ := homeAndKMS(t, labelsInstalled, func(f fakes) { f.kms.SetKey(labelsKey, "app-labels", "DISABLED") })
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Key imported": "✗", "Installed": "✓"})
	if !rowWith(p.body, "t49-tackler-labels", `href="`+importPage+`"`, labelsSettings) {
		t.Errorf("t49-tackler-labels's row doesn't link to the import and settings pages:\n%s", p.body)
	}
	if rowWith(p.body, "t49-tackler-labels", "installations/") {
		t.Errorf("t49-tackler-labels's row links to an installation:\n%s", p.body)
	}
}

// Scenario: An App not installed whose key isn't imported
func TestAnAppNotInstalledWhoseKeyIsntImported(t *testing.T) {
	p, _ := homeAndKMS(t, labelsInstalled[:1], func(f fakes) { f.kms.SetKey(labelsKey, "app-labels") }, "t49-tackler-labels")
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Key imported": "✗", "Installed": "✗"})
	if rowWith(p.body, "t49-tackler-labels", "/installations/new") {
		t.Errorf("t49-tackler-labels's row links to its install page:\n%s", p.body)
	}
}

// Scenario: The key is read as the service's own identity
func TestTheKeyIsReadAsTheServicesOwnIdentity(t *testing.T) {
	_, s := homeAndKMS(t, labelsInstalled, func(fakes) {})
	listed := false
	for _, r := range s.kms.Requests() {
		if r.Method != "GET" || r.Token != googleToken {
			t.Errorf("Cloud KMS got %s %s with the token %q, want GET with %s", r.Method, r.Path, r.Token, googleToken)
		}
		if r.Path == "/v1/"+keyRing+"/cryptoKeys" && strings.Contains(r.Query, "tackler-role%3Dapp-labels") {
			listed = true
		}
	}
	if !listed {
		t.Errorf("no request listed the ring's keys labelled tackler-role=app-labels: %+v", s.kms.Requests())
	}
}

// Scenario: The sign-in App's key isn't asked
func TestTheSignInAppsKeyIsntAsked(t *testing.T) {
	_, s := homeAndKMS(t, labelsInstalled, func(fakes) {})
	if len(s.kms.Requests()) == 0 {
		t.Fatal("Cloud KMS got no request, so the check read nothing")
	}
	for _, r := range s.kms.Requests() {
		if strings.Contains(r.Path+r.Query, "app-signin") || strings.Contains(r.Path+r.Query, "t49-tackler-signin") {
			t.Errorf("Cloud KMS was asked about the sign-in App: %s?%s", r.Path, r.Query)
		}
	}
}

// Scenario: Cloud KMS can't tell
func TestCloudKMSCantTell(t *testing.T) {
	p, _ := homeAndKMS(t, labelsInstalled, func(f fakes) { f.kms.Fail(403, "PERMISSION_DENIED", "example-denied") })
	marked(t, p.body, "t49-tackler-labels", map[string]string{"Key imported": "? …"})
	if !strings.Contains(cells(p.body, "t49-tackler-labels")["Key imported"], "example-denied") || !rowWith(p.body, "t49-tackler-labels", `href="`+importPage+`"`) {
		t.Errorf("t49-tackler-labels's Key imported cell doesn't hold example-denied, or the row doesn't link to the import page:\n%s", p.body)
	}
}
