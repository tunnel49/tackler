package signin_test

import (
	"bytes"
	"net/http"
	"net/url"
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

// labelsSetupManifest is the labels App's manifest of the scenarios as the setup page offers it.
const labelsSetupManifest = `{"name":"t49-tackler-labels","url":"https://tackler.example","public":false,"default_permissions":{"issues":"write"},"redirect_url":"https://tackler.example/setup"}`

// Scenario: The Create form of another App
func TestTheCreateFormOfAnotherApp(t *testing.T) {
	s := start(t)
	p := s.get(t, "/setup?app=t49-tackler-labels")
	if p.status != 200 {
		t.Fatalf("GET /setup?app=t49-tackler-labels = %d with\n%s\nwant 200", p.status, p.body)
	}
	f := formOf(t, p)
	state := f.state(t)
	want := s.github.WebURL() + "/organizations/tunnel49/settings/apps/new?state=" + url.QueryEscape(state)
	if f.method != "post" || f.action != want || state == "" {
		t.Errorf("the form posts by %q to %q, want post to %s with a state", f.method, f.action, want)
	}
	if !sameJSON(t, f.manifest, labelsSetupManifest) {
		t.Errorf("the field manifest holds %s, want %s", f.manifest, labelsSetupManifest)
	}
	if cookieNamed(p, setupCookie) == nil {
		t.Errorf("no %s cookie", setupCookie)
	}
	if n := s.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// Scenario: An App that isn't Tackler's
func TestAnAppThatIsntTacklers(t *testing.T) {
	s := start(t)
	p := s.get(t, "/setup?app=someone-else")
	if p.status != 404 || !strings.Contains(p.body, `href="/setup"`) || cookieNamed(p, setupCookie) != nil {
		t.Errorf("GET /setup?app=someone-else = %d with\n%s\nwant 404 linking to /setup, without a setup cookie", p.status, p.body)
	}
	if n := s.requests(); n != 0 {
		t.Errorf("%d requests reached the fakes, want none", n)
	}
}

// startSetupOf asks for GET /setup?app=name and gives its form's state and the setup cookie.
func (s *service) startSetupOf(t *testing.T, name string) (string, *http.Cookie) {
	t.Helper()
	p := s.get(t, "/setup?app="+name)
	c := cookieNamed(p, setupCookie)
	if c == nil {
		t.Fatalf("GET /setup?app=%s sets no %s cookie", name, setupCookie)
	}
	return formOf(t, p).state(t), c
}

// Scenario: The return names the App
func TestTheReturnNamesTheApp(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetupOf(t, "t49-tackler-labels")
	p := s.get(t, setupBack(state), cookie)
	if p.status != 200 || !strings.Contains(p.body, "t49-tackler-labels:c0de-setup") {
		t.Errorf("the return = %d with\n%s\nwant 200 holding t49-tackler-labels:c0de-setup", p.status, p.body)
	}
	if want := `href="https://github.com/apps/t49-tackler-labels/installations/new"`; !strings.Contains(p.body, want) {
		t.Errorf("the return's page doesn't hold %s:\n%s", want, p.body)
	}
}

// Scenario: The return's address can't change the App
func TestTheReturnsAddressCantChangeTheApp(t *testing.T) {
	s := start(t)
	state, cookie := s.startSetupOf(t, "t49-tackler-labels")
	p := s.get(t, setupBack(state)+"&app=t49-tackler-signin", cookie)
	if !strings.Contains(p.body, "t49-tackler-labels:c0de-setup") || strings.Contains(p.body, "t49-tackler-signin:c0de-setup") {
		t.Errorf("the return = %d with\n%s\nwant t49-tackler-labels:c0de-setup only", p.status, p.body)
	}
}
