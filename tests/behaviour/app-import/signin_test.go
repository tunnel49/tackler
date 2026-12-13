package appimport_test

import (
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"os"
	"path/filepath"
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

// signinApp is the conversion of a code for the sign-in App as its manifest defines it.
func signinApp(t *testing.T) githubapi.Conversion {
	return described(t, "signin", githubapi.Conversion{
		Slug: "t49-tackler-signin", Name: "t49-tackler-signin", ClientID: "Iv23liSignInClient", Owner: org,
		Permissions: map[string]string{"organization_administration": "read", "metadata": "read"}, Events: []string{},
		PEM: pemOf(key(t)), ClientSecret: "signin-client-secret-0123456789", WebhookSecret: "webhook-secret-example-789",
	})
}

// signinRun is a valid run for the sign-in App.
func signinRun(t *testing.T) importRun {
	c := signinApp(t)
	return importRun{conversion: &c, manifests: []string{"labels", "signin"}, app: "t49-tackler-signin"}
}

// versionAdds are the calls that add a version to a secret.
func versionAdds(res inproc.Result) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range res.Calls {
		if c.Is("gcloud", "secrets", "versions", "add") {
			out = append(out, c)
		}
	}
	return out
}

// Scenario: The sign-in App's client secret is stored
func TestTheSignInAppsClientSecretIsStored(t *testing.T) {
	res, _ := runImport(t, signinRun(t))
	if res.Code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	adds := versionAdds(res)
	if len(adds) != 1 {
		t.Fatalf("%d secret versions added, want 1: %v", len(adds), res.Calls)
	}
	line := adds[0].Line()
	if !strings.Contains(line, "versions add console-github-client-secret") || !strings.Contains(line, "--project=t49-seedaa") {
		t.Errorf("the version went elsewhere: %s", line)
	}
	if got := string(adds[0].ArgFileContents["--data-file="]); got != signinApp(t).ClientSecret {
		t.Errorf("the new version holds %d bytes, not the client secret", len(got))
	}
	if n := len(imports(res)); n != 0 {
		t.Errorf("%d key imports for the sign-in App, want none", n)
	}
	for name, text := range map[string]string{"run summary": res.Summary, "log": res.Stdout} {
		for _, w := range []string{"t49-tackler-signin", "version 3", "Iv23liSignInClient", "config/github/apps/signin.client-id",
			"https://github.com/apps/t49-tackler-signin/installations/new"} {
			if !strings.Contains(text, w) {
				t.Errorf("the %s doesn't name %q:\n%s", name, w, text)
			}
		}
	}
}

// Scenario: The client secret is never shown or kept
func TestTheClientSecretIsNeverShownOrKept(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	res, _ := runImport(t, signinRun(t))
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	app := signinApp(t)
	secrets := []string{app.ClientSecret, app.WebhookSecret}
	for _, line := range strings.Split(strings.TrimSpace(app.PEM), "\n") {
		if !strings.HasPrefix(line, "-----") {
			secrets = append(secrets, line)
		}
	}
	for name, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "run summary": res.Summary} {
		for _, s := range secrets {
			if strings.Contains(text, s) {
				t.Errorf("the %s holds a secret of the App (%.12s…)", name, s)
			}
		}
	}
	for _, root := range []string{tmp, res.Dir} {
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			data, _ := os.ReadFile(path)
			if strings.Contains(string(data), app.ClientSecret) || strings.Contains(string(data), secrets[2]) {
				t.Errorf("%s still holds the client secret or the private key", path)
			}
			return nil
		})
	}
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("left behind in the temporary directory: %v", entries)
	}
}

// Scenario: A missing client secret keeps the code
func TestAMissingClientSecretKeepsTheCode(t *testing.T) {
	r := signinRun(t)
	r.secretFails = true
	res, api := runImport(t, r)
	stopsWithoutImport(t, res, secretDenied)
	for _, w := range []string{"stage 0", "same code"} {
		if !strings.Contains(res.Stderr, w) {
			t.Errorf("the error doesn't say %q:\n%s", w, res.Stderr)
		}
	}
	keepsTheCode(t, api)
	if n := len(versionAdds(res)); n != 0 {
		t.Errorf("%d secret versions added", n)
	}
}

// Scenario: Google refuses the new version
func TestGoogleRefusesTheNewVersion(t *testing.T) {
	r := signinRun(t)
	r.addFails = true
	res, _ := runImport(t, r)
	if res.Code == 0 {
		t.Fatalf("exit 0, want a stop")
	}
	for _, w := range []string{addDenied, "create it again"} {
		if !strings.Contains(res.Stderr, w) {
			t.Errorf("the error doesn't say %q:\n%s", w, res.Stderr)
		}
	}
}
