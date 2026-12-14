// Behaviour tests for the sign-in App, scenarios of the app-key-import spec as changed by
// openspec/changes/signin-app-secret/specs/app-key-import/spec.md.
package appimport_test

import (
	"bytes"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/secretmanager"
)

// Requirement: The sign-in App's client ID and secret become a version of its secret

// signinCallback is Cloud Run's address of the service tackler in europe-north1, by the seed
// project's number.
var signinCallback = regexp.MustCompile(`^https://tackler-[0-9]+\.europe-north1\.run\.app/callback$`)

// signinApp is the conversion of a code for the sign-in App as its manifest defines it, its
// callback URL included, so that the import compares it with the manifest's.
func signinApp(t *testing.T) githubapi.Conversion {
	return githubapi.Conversion{
		Slug: "t49-tackler-signin", Name: "t49-tackler-signin", ClientID: "Iv23liSignInClient", Owner: org,
		Permissions: map[string]string{"organization_administration": "read", "metadata": "read"}, Events: []string{},
		PEM: pemOf(key(t)), ClientSecret: "signin-client-secret-789", WebhookSecret: "signin-webhook-secret-012",
		CallbackURLs: signinCallbacks(t),
	}
}

// signinCallbacks are the callback URLs of config/github/apps/signin.json.
func signinCallbacks(t *testing.T) []string {
	t.Helper()
	var m struct {
		CallbackURLs []string `json:"callback_urls"`
	}
	if err := json.Unmarshal([]byte(manifest(t, "signin")), &m); err != nil || len(m.CallbackURLs) == 0 {
		t.Fatalf("config/github/apps/signin.json has no callback URL: %v", err)
	}
	return m.CallbackURLs
}

// signinRun is a valid import run for the sign-in App, with every App's manifest.
func signinRun(t *testing.T) importRun {
	c := signinApp(t)
	return importRun{conversion: &c, app: c.Slug, manifests: []string{"labels", "planning", "readonly", "repos", "signin"}}
}

// Scenario: A sign-in code becomes a secret version (GitHub's answer holds the manifest's
// callback URL, which passes the comparison)
func TestASignInCodeBecomesASecretVersion(t *testing.T) {
	res, _, sm := runImportWith(t, signinRun(t))
	if res.Code != 0 {
		t.Errorf("exit %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	versions := sm.Versions(seedProject, "github-app-signin")
	if len(versions) != 1 {
		t.Fatalf("%d versions added to github-app-signin, want 1", len(versions))
	}
	var got map[string]any
	if err := json.Unmarshal(versions[0], &got); err != nil {
		t.Fatalf("the version is not a JSON object: %v", err)
	}
	app := signinApp(t)
	if want := map[string]any{"client_id": app.ClientID, "client_secret": app.ClientSecret}; !maps.Equal(got, want) {
		t.Errorf("the version holds %d fields (%v), want exactly client_id and client_secret, equal to GitHub's answer", len(got), slices.Sorted(maps.Keys(got)))
	}
	for _, c := range imports(res) {
		t.Errorf("Cloud KMS key version imported for the sign-in App: %s", c.Line())
	}
	for name, text := range map[string]string{"run summary": res.Summary, "log": res.Stdout} {
		for _, w := range []string{app.Slug, "github-app-signin", "version 1", "https://github.com/apps/" + app.Slug + "/installations/new"} {
			if !strings.Contains(text, w) {
				t.Errorf("the %s doesn't name %q:\n%s", name, w, text)
			}
		}
		if strings.Contains(text, "client-id") {
			t.Errorf("the %s asks for a client-id file:\n%s", name, text)
		}
	}
}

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

// Requirement: The sign-in App's private key and secrets are never shown or kept

// signinSecrets are the parts of the sign-in App's answer that must stay out of sight: the
// client secret, the webhook secret and each line of the private key.
func signinSecrets(t *testing.T) []string {
	app := signinApp(t)
	secrets := []string{app.ClientSecret, app.WebhookSecret}
	for _, line := range strings.Split(strings.TrimSpace(app.PEM), "\n") {
		if !strings.HasPrefix(line, "-----") {
			secrets = append(secrets, line)
		}
	}
	return secrets
}

// Scenario: The sign-in App's key and secrets stay out of sight
func TestTheSignInAppsKeyAndSecretsStayOutOfSight(t *testing.T) {
	res, _, _ := runImportWith(t, signinRun(t))
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	texts := map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "run summary": res.Summary}
	for i, c := range res.Calls {
		texts[fmt.Sprintf("the arguments of call %d (%s)", i+1, c.Program)] = strings.Join(c.Args, "\n")
		texts[fmt.Sprintf("the environment of call %d (%s)", i+1, c.Program)] = strings.Join(c.Env, "\n")
	}
	for name, text := range texts {
		for _, s := range signinSecrets(t) {
			if strings.Contains(text, s) {
				t.Errorf("%s holds a secret of the sign-in App (%.12s…)", name, s)
			}
		}
	}
}

// Scenario: The sign-in App's key and secrets stay out of sight (no file, nothing to a program)
func TestTheSignInAppsKeyAndSecretsAreNeitherKeptNorGivenToAProgram(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	res, _, _ := runImportWith(t, signinRun(t))
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	app := signinApp(t)
	der, _ := x509.MarshalPKCS8PrivateKey(key(t))
	pkcs1 := x509.MarshalPKCS1PrivateKey(key(t))
	kept := map[string][]byte{"the private key (PEM)": []byte(app.PEM), "the private key (PKCS #8)": der,
		"the private key (PKCS #1)": pkcs1, "the client secret": []byte(app.ClientSecret)}
	for _, root := range []string{tmp, res.Dir} {
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			data, _ := os.ReadFile(path)
			for what, b := range kept {
				if bytes.Contains(data, b) {
					t.Errorf("%s still holds %s", path, what)
				}
			}
			return nil
		})
	}
	entries, _ := os.ReadDir(tmp)
	for _, e := range entries {
		t.Errorf("left behind in the temporary directory: %s", e.Name())
	}
	given := map[string][]byte{"the private key (PEM)": []byte(app.PEM), "the private key (PKCS #8)": der,
		"the private key (PKCS #1)": pkcs1, "the webhook secret": []byte(app.WebhookSecret)}
	for i, c := range res.Calls {
		for _, data := range c.ArgFileContents {
			for what, b := range given {
				if bytes.Contains(data, b) {
					t.Errorf("call %d (%s) was given %s in a file", i+1, c.Program, what)
				}
			}
		}
	}
}

// Requirement: A version the sign-in secret refuses says the code is used

// Scenario: Google refuses the new version
func TestGoogleRefusesTheNewVersion(t *testing.T) {
	r := signinRun(t)
	r.addRefused = "Permission 'secretmanager.versions.add' denied for resource 'projects/t49-seedaa/secrets/github-app-signin'."
	res, _, sm := runImportWith(t, r)
	if res.Code == 0 {
		t.Errorf("exit 0, want a stop")
	}
	var errLine string
	for _, l := range strings.Split(res.Stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			errLine = l
		}
	}
	for _, w := range []string{r.addRefused, "PERMISSION_DENIED", "create it again from the bootstrap page"} {
		if !strings.Contains(errLine, w) {
			t.Errorf("the ::error:: line doesn't hold %q:\n%s", w, res.Stderr)
		}
	}
	if n := len(sm.Versions(seedProject, "github-app-signin")); n != 0 {
		t.Errorf("%d versions added, want none", n)
	}
	for name, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "run summary": res.Summary} {
		if strings.Contains(text, signinApp(t).ClientSecret) {
			t.Errorf("the %s holds the client secret", name)
		}
	}
}

// Scenario: Google's answer names no new version
func TestGooglesAnswerNamesNoNewVersion(t *testing.T) {
	r := signinRun(t)
	r.addUnnamed = true
	res, _ := runImport(t, r)
	if res.Code != 1 {
		t.Errorf("exit %d, want 1", res.Code)
	}
	var errLine string
	for _, l := range strings.Split(res.Stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			errLine = l
		}
	}
	for _, w := range []string{"names no version", "github-app-signin", "create it again from the bootstrap page"} {
		if !strings.Contains(errLine, w) {
			t.Errorf("the ::error:: line doesn't hold %q:\n%s", w, res.Stderr)
		}
	}
	for name, text := range map[string]string{"log": res.Stdout, "run summary": res.Summary} {
		if strings.Contains(text, "stored") {
			t.Errorf("the %s reports the client ID and secret stored:\n%s", name, text)
		}
	}
	for name, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "run summary": res.Summary} {
		if strings.Contains(text, signinApp(t).ClientSecret) {
			t.Errorf("the %s holds the client secret", name)
		}
	}
}

// Requirement: The job's Google access token is masked in the log

// Scenario: The Google access token is masked before it can show
func TestTheGoogleAccessTokenIsMaskedBeforeItCanShow(t *testing.T) {
	for name, r := range map[string]importRun{
		"labels App":  {manifests: []string{"labels", "signin"}},
		"sign-in App": signinRun(t),
	} {
		t.Run(name, func(t *testing.T) {
			res, _ := runImport(t, r)
			if res.Code != 0 {
				t.Fatalf("exit %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
			}
			masked := false
			for _, line := range strings.Split(res.Stdout, "\n") {
				if !strings.Contains(line, secretmanager.Token) {
					continue
				}
				if !masked && line == "::add-mask::"+secretmanager.Token {
					masked = true
					continue
				}
				if masked {
					t.Errorf("the token is written again after its mask: %q", line)
				} else {
					t.Errorf("a line holds the token before its ::add-mask:: line: %q", line)
				}
			}
			if !masked {
				t.Errorf("the output holds no ::add-mask:: line for the token:\n%s", res.Stdout)
			}
			for name, text := range map[string]string{"standard error": res.Stderr, "run summary": res.Summary} {
				if strings.Contains(text, secretmanager.Token) {
					t.Errorf("the %s holds the token", name)
				}
			}
		})
	}
}
