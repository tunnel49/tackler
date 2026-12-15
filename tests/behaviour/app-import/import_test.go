// Behaviour tests for the App import, one per scenario of the app-key-import spec
// (openspec/specs/app-key-import/spec.md). They call the command's API
// in-process, appimport.Main with a fake gcloud (fakecli) and the fake GitHub API
// (githubapi), whose manifest conversion stands in for GitHub's.
package appimport_test

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/tunnel49/tackler/internal/appimport"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/secretmanager"
)

const (
	org         = "tunnel49"
	repo        = org + "/tackler"
	code        = "a1b2c3d4e5"
	seedProject = "t49-seedaa"
	keyring     = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
	keyName     = "t49-applab"
	clientID    = "Iv23liExampleClient"
	keyPath     = keyring + "/cryptoKeys/" + keyName
	jobName     = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/importJobs/"
)

var (
	keyOnce sync.Once
	appKey  *rsa.PrivateKey
)

// key is one RSA key for every test, made once (2048 bits, as GitHub's App keys).
func key(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	keyOnce.Do(func() {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			panic(err)
		}
		appKey = k
	})
	return appKey
}

// pemOf is the key as GitHub sends it: PKCS #1 in PEM.
func pemOf(k *rsa.PrivateKey) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}))
}

// manifest reads the repository's config/github/apps/<role>.json.
func manifest(t *testing.T, role string) string {
	t.Helper()
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "config", "github", "apps", role+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// labelsName is the labels App's name, from its manifest.
func labelsName(t *testing.T) string {
	t.Helper()
	var m struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(manifest(t, "labels")), &m); err != nil || m.Name == "" {
		t.Fatalf("config/github/apps/labels.json has no name: %v", err)
	}
	return m.Name
}

// labelsApp is the conversion of a code for the labels App as its manifest defines it.
func labelsApp(t *testing.T) githubapi.Conversion {
	return githubapi.Conversion{
		Slug: labelsName(t), Name: labelsName(t), ClientID: clientID, Owner: org,
		Permissions: map[string]string{"issues": "write", "metadata": "read"}, Events: []string{},
		PEM: pemOf(key(t)), ClientSecret: "client-secret-example-123", WebhookSecret: "webhook-secret-example-456",
	}
}

// importRun describes one run: a valid import unless changed.
type importRun struct {
	code       string                // the code part of the copied string; "" is the valid one
	input      string                // the whole copied string in the event; "" is <app>:<code>
	conversion *githubapi.Conversion // what the code converts into; nil is labelsApp
	noConvert  bool                  // GitHub refuses the code
	keys       string                // the keys labelled tackler-role=app-labels, one per line; "" is one
	noKeys     bool
	listFails  bool   // Google refuses to list the key ring
	listStderr string // what gcloud prints then; "" is denied
	app        string // the App chosen when starting the run; "" is the labels App
	jobFails   bool   // Google refuses to make an import job
	// manifests are the roles whose config/github/apps/<role>.json the run's checkout holds;
	// nil is labels only. The ring holds one key for each but the sign-in App.
	manifests []string
	// secretPermissions are what the run holds on github-app-signin; nil is
	// secretmanager.versions.add.
	secretPermissions []string
	noSecret          bool   // github-app-signin doesn't exist
	checkRefused      string // Google refuses the secret check with this message (403)
	tokenRefused      string // gcloud prints no access token, this on standard error
	addRefused        string // Google refuses the new secret version with this message (403)
	addUnnamed        bool   // Google adds the secret version but its answer names none
}

// credFile is where google-github-actions/auth leaves the job's sign-in.
const credFile = "/home/runner/work/tackler/tackler/gha-creds-example.json"

// denied is Google's own refusal, as gcloud prints it.
const denied = "ERROR: (gcloud.kms) PERMISSION_DENIED: Permission 'cloudkms.cryptoKeys.list' denied"

func ok(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }

func runImport(t *testing.T, r importRun) (inproc.Result, *githubapi.Server) {
	t.Helper()
	res, api, _ := runImportWith(t, r)
	return res, api
}

// runImportWith is runImport that also gives the fake Secret Manager.
func runImportWith(t *testing.T, r importRun) (inproc.Result, *githubapi.Server, *secretmanager.Server) {
	t.Helper()
	api := githubapi.New(t)
	if !r.noConvert {
		c := labelsApp(t)
		if r.conversion != nil {
			c = *r.conversion
		}
		api.SetConversion(code, c)
	}
	sm := secretmanager.New(t)
	perms := r.secretPermissions
	if perms == nil {
		perms = []string{"secretmanager.versions.add"}
	}
	if r.addRefused != "" {
		sm.RefuseAdd(403, r.addRefused)
	}
	if r.addUnnamed {
		sm.AnswerAddWithoutName()
	}
	if r.checkRefused != "" {
		sm.Fail(403, "PERMISSION_DENIED", r.checkRefused)
	}
	if !r.noSecret {
		sm.SetSecret(seedProject, "github-app-signin", perms...)
	}
	keys := keyPath + "\n"
	if r.noKeys {
		keys = ""
	} else if r.keys != "" {
		keys = r.keys
	}
	list, job := ok(keys), ok("")
	if r.listFails {
		msg := r.listStderr
		if msg == "" {
			msg = denied + "\n"
		}
		list = fakecli.Answer{Stderr: msg, Exit: 1}
	}
	if r.jobFails {
		job = fakecli.Answer{Stderr: denied + "\n", Exit: 1}
	}
	fake := fakecli.InProcess(t)
	token := ok(secretmanager.Token + "\n")
	if r.tokenRefused != "" {
		token = fakecli.Answer{Stderr: r.tokenRefused + "\n", Exit: 1}
	}
	fake.Answer(t,
		fakecli.Exact(token, "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(ok(""), "gcloud", "kms", "keys", "list", "--filter=labels.tackler-role=app-signin"),
		fakecli.Prefix(list, "gcloud", "kms", "keys", "list"),
		fakecli.Prefix(job, "gcloud", "kms", "import-jobs", "create"),
		fakecli.Prefix(ok("ACTIVE\n"), "gcloud", "kms", "import-jobs", "describe"),
		fakecli.Rule{Program: "gcloud", Args: []string{"kms", "keys", "versions", "import"}, Prefix: true,
			Answer: fakecli.Answer{Stdout: keyPath + "/cryptoKeyVersions/1\n", ReadArgFiles: []string{"--target-key-file="}}},
	)
	c := r.code
	if c == "" {
		c = code
	}
	in := r.input
	if in == "" {
		in = chosen(t, r) + ":" + c
	}
	event, _ := json.Marshal(map[string]any{"inputs": map[string]string{"code": in}})
	eventPath := filepath.Join(t.TempDir(), "event.json")
	if err := os.WriteFile(eventPath, event, 0o600); err != nil {
		t.Fatal(err)
	}
	var runner run.Runner = fake.Runner()
	res := inproc.Invoke(t, inproc.Invocation{
		Env: map[string]string{
			"GITHUB_EVENT_PATH":                      eventPath,
			"GITHUB_API_URL":                         api.URL(),
			"GITHUB_REPOSITORY":                      repo,
			"GITHUB_REPOSITORY_OWNER":                org,
			"KEYRING":                                keyring,
			"SECRETMANAGER_API_URL":                  sm.URL(),
			"APP":                                    chosen(t, r),
			"CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE": credFile,
			"CLOUDSDK_PYTHON":                        "/usr/bin/python3",
		},
		Files: manifestFiles(t, r.manifests),
		Fake:  fake,
	}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return appimport.Main(runner, dir, env, stdout, stderr)
	})
	return res, api, sm
}

// manifestFiles are the repository's manifests of roles (labels when none), as checkout files.
func manifestFiles(t *testing.T, roles []string) map[string]string {
	t.Helper()
	if roles == nil {
		roles = []string{"labels"}
	}
	files := map[string]string{}
	for _, role := range roles {
		files["config/github/apps/"+role+".json"] = manifest(t, role)
	}
	return files
}

// imports are the calls that import a key version.
func imports(res inproc.Result) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range res.Calls {
		if c.Is("gcloud", "kms", "keys", "versions", "import") {
			out = append(out, c)
		}
	}
	return out
}

func kmsCalls(res inproc.Result) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range res.Calls {
		if c.Program == "gcloud" {
			out = append(out, c)
		}
	}
	return out
}

// Scenario: A code becomes a key version (given as the copied string t49-tackler-labels:<code>)
func TestACodeBecomesAKeyVersion(t *testing.T) {
	res, _ := runImport(t, importRun{})
	if res.Code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	im := imports(res)
	if len(im) != 1 {
		t.Fatalf("%d key imports, want 1: %v", len(im), res.Calls)
	}
	if v, _ := lookup(im[0].Args, "--key="); v != keyName {
		t.Errorf("imported into key %q, want %s (the one labelled tackler-role=app-labels): %s", v, keyName, im[0].Line())
	}
	got := im[0].ArgFileContents["--target-key-file="]
	want, err := x509.MarshalPKCS8PrivateKey(key(t))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("the imported key file is not the App's private key (PKCS #8, DER): %d bytes, want %d", len(got), len(want))
	}
	for name, text := range map[string]string{"run summary": res.Summary, "log": res.Stdout} {
		for _, w := range []string{labelsName(t), "version 1", clientID, "config/github/apps/labels.client-id",
			"https://github.com/apps/" + labelsName(t) + "/installations/new"} {
			if !strings.Contains(text, w) {
				t.Errorf("the %s doesn't name %q:\n%s", name, w, text)
			}
		}
	}
}

// lookup is the value of the first argument with prefix.
func lookup(args []string, prefix string) (string, bool) {
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, prefix); ok {
			return v, true
		}
	}
	return "", false
}

// Scenario: The private key is never shown or kept
func TestThePrivateKeyIsNeverShownOrKept(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	res, _ := runImport(t, importRun{})
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	app := labelsApp(t)
	der, _ := x509.MarshalPKCS8PrivateKey(key(t))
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
			if bytes.Contains(data, der) || bytes.Contains(data, []byte(app.PEM)) {
				t.Errorf("%s still holds the App's private key", path)
			}
			return nil
		})
	}
	entries, _ := os.ReadDir(tmp)
	for _, e := range entries {
		t.Errorf("left behind in the temporary directory: %s", e.Name())
	}
}

// stopsWithoutImport checks that the run stopped with an error naming want and imported no key.
func stopsWithoutImport(t *testing.T, res inproc.Result, want string) {
	t.Helper()
	if res.Code == 0 {
		t.Errorf("exit 0, want a stop")
	}
	if !strings.Contains(res.Stderr, want) {
		t.Errorf("the error doesn't say %q:\n%s", want, res.Stderr)
	}
	for _, c := range imports(res) {
		t.Errorf("key imported though the run stopped: %s", c.Line())
	}
}

// keepsTheCode checks that GitHub was never asked to redeem the code.
func keepsTheCode(t *testing.T, api *githubapi.Server) {
	t.Helper()
	for _, r := range api.Requests() {
		t.Errorf("GitHub called, so the one-time code is used up: %v", r)
	}
}

// Scenario: An App that isn't Tackler's is refused
func TestAnAppThatIsntTacklersIsRefused(t *testing.T) {
	other := labelsApp(t)
	other.Slug, other.Name = "someone-else", "someone-else"
	res, _ := runImport(t, importRun{conversion: &other})
	stopsWithoutImport(t, res, "someone-else")

	foreign := labelsApp(t)
	foreign.Owner = "mallory"
	res, _ = runImport(t, importRun{conversion: &foreign})
	stopsWithoutImport(t, res, labelsName(t))
}

// Scenario: An App with other permissions is refused
func TestAnAppWithOtherPermissionsIsRefused(t *testing.T) {
	more := labelsApp(t)
	more.Permissions = map[string]string{"issues": "write", "metadata": "read", "contents": "write"}
	res, _ := runImport(t, importRun{conversion: &more})
	stopsWithoutImport(t, res, "create it again from the bootstrap page")
}

// Scenario: A malformed code stops before any call (the code part of the copied string)
func TestAMalformedCodeStopsBeforeAnyCall(t *testing.T) {
	res, api := runImport(t, importRun{code: "abc/../x"})
	stopsWithoutImport(t, res, "copy the whole string from the setup page")
	for _, c := range kmsCalls(res) {
		t.Errorf("Cloud KMS call for a malformed code: %s", c.Line())
	}
	if n := len(api.Requests()); n != 0 {
		t.Errorf("%d requests to GitHub, want none", n)
	}
}

// Scenario: A code GitHub refuses stops
func TestACodeGitHubRefusesStops(t *testing.T) {
	res, _ := runImport(t, importRun{noConvert: true})
	stopsWithoutImport(t, res, "create it again from the bootstrap page")
}

// Scenario: No key, or more than one, labelled for the App stops
func TestNoKeyOrMoreThanOneLabelledForTheAppStops(t *testing.T) {
	for name, r := range map[string]importRun{
		"none": {noKeys: true},
		"two":  {keys: keyPath + "\n" + keyring + "/cryptoKeys/t49-other\n"},
	} {
		t.Run(name, func(t *testing.T) {
			res, api := runImport(t, r)
			keepsTheCode(t, api)
			if res.Code == 0 {
				t.Errorf("exit 0, want a stop")
			}
			if !strings.Contains(res.Stderr, "tackler-role=app-labels") {
				t.Errorf("the error doesn't name the label:\n%s", res.Stderr)
			}
			if n := len(imports(res)); n != 0 {
				t.Errorf("%d key imports, want none", n)
			}
		})
	}
}

// Scenario: A key ring Google won't open keeps the code
func TestAKeyRingGoogleWontOpenKeepsTheCode(t *testing.T) {
	for name, r := range map[string]importRun{
		"listing refused":    {listFails: true},
		"import job refused": {jobFails: true},
	} {
		t.Run(name, func(t *testing.T) {
			res, api := runImport(t, r)
			stopsWithoutImport(t, res, denied)
			if !strings.Contains(res.Stderr, "same code") {
				t.Errorf("the error doesn't say the code can be used again:\n%s", res.Stderr)
			}
			keepsTheCode(t, api)
		})
	}
}

// Scenario: Google's refusal reaches the log (upstream-errors)
func TestGooglesRefusalReachesTheLog(t *testing.T) {
	res, _ := runImport(t, importRun{listFails: true})
	if res.Code == 0 || !strings.Contains(res.Stderr, "::error::") || !strings.Contains(res.Stderr, denied) {
		t.Errorf("exit %d; stderr doesn't hold gcloud's message %q:\n%s", res.Code, denied, res.Stderr)
	}
}

// Scenario: A message of several lines stays whole (upstream-errors)
func TestAMessageOfSeveralLinesStaysWhole(t *testing.T) {
	res, _ := runImport(t, importRun{listFails: true, listStderr: "ERROR: first line\nsecond line\n"})
	var lines []string
	for _, l := range strings.Split(res.Stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "ERROR: first line%0Asecond line") {
		t.Errorf("want one ::error:: line with both lines, the break escaped as %%0A:\n%s", res.Stderr)
	}
}

// Scenario: The import acts as the job's Google sign-in
func TestTheImportActsAsTheJobsGoogleSignIn(t *testing.T) {
	res, _ := runImport(t, importRun{})
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	calls := kmsCalls(res)
	if len(calls) == 0 {
		t.Fatal("no gcloud call")
	}
	for _, c := range calls {
		for name, want := range map[string]string{"CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE": credFile, "CLOUDSDK_PYTHON": "/usr/bin/python3"} {
			if got := c.Lookup(name); len(got) != 1 || got[0] != want {
				t.Errorf("%s runs with %s=%q, want %q (the job's sign-in)", c.Line(), name, got, want)
			}
		}
	}
}

// chosen is the App the run was started for.
func chosen(t *testing.T, r importRun) string {
	if r.app != "" {
		return r.app
	}
	return labelsName(t)
}

// Scenario: An App other than the one chosen is imported and the run says so
func TestAnAppOtherThanTheOneChosenIsImportedAndTheRunSaysSo(t *testing.T) {
	res, _ := runImport(t, importRun{app: "t49-tackler-repos", manifests: []string{"labels", "repos"}})
	if res.Code == 0 {
		t.Errorf("exit 0, want a stop: the run is named after another App")
	}
	if n := len(imports(res)); n != 1 {
		t.Errorf("%d key imports, want 1: the code is used, so its App gets its key", n)
	}
	for _, w := range []string{labelsName(t), "t49-tackler-repos"} {
		if !strings.Contains(res.Stderr, w) {
			t.Errorf("the error doesn't name %s:\n%s", w, res.Stderr)
		}
	}
	if !strings.Contains(res.Stdout, "config/github/apps/labels.client-id") {
		t.Errorf("the report is missing:\n%s", res.Stdout)
	}
}
