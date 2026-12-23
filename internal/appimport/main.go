// Package appimport imports a GitHub App's private key into Cloud KMS from the one-time code
// the App bootstrap page shows, or, for the sign-in App, its client ID and secret into the
// Secret Manager secret github-app-signin (openspec/specs/app-key-import).
package appimport

import (
	"bytes"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"github.com/tunnel49/tackler/internal/annotate"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/runpage"
)

// appsDir holds each App's manifest, <role>.json.
const appsDir = "config/github/apps"

// signinRole is the sign-in App's role: it has no Cloud KMS key, its client ID and secret go
// into a Secret Manager secret.
const signinRole = "signin"

// signinSecret is the Secret Manager secret, in the key ring's project, that holds the
// sign-in App's client ID and secret.
const signinSecret = "github-app-signin"

var (
	codeForm    = regexp.MustCompile(`^[A-Za-z0-9]+$`)
	keyringForm = regexp.MustCompile(`^projects/([^/]+)/locations/([^/]+)/keyRings/([^/]+)$`)
	roleForm    = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

// wait is how long to wait between looks at a new import job, and how many looks to take.
var wait, looks = 5 * time.Second, 60

// Main imports the key of the App whose code is in the manual run's input `code`
// (GITHUB_EVENT_PATH), the setup page's string <App name>:<code>, in working directory dir with environment env, and returns the exit
// code.
func Main(r run.Runner, dir string, env []string, stdout, stderr io.Writer) int {
	get := lookup(env)
	input, err := readCode(get("GITHUB_EVENT_PATH"))
	if err != nil {
		return stop(stderr, err.Error())
	}
	named, code, found := strings.Cut(input, ":")
	if !found || named == "" {
		return stop(stderr, "that isn't the string from the setup page: copy the whole string from the setup page, <App name>:<code>")
	}
	if !tacklers(dir, named) {
		return stop(stderr, fmt.Sprintf("the string names the App %s, which isn't one of Tackler's Apps (named in %s/<role>.json): copy the whole string from the setup page", named, appsDir))
	}
	fmt.Fprintf(stdout, "Importing the code for %s.\n", named)
	if !codeForm.MatchString(code) {
		return stop(stderr, "the string's code part, after the colon, isn't a code from GitHub (letters and digits only): copy the whole string from the setup page")
	}
	ring := keyringForm.FindStringSubmatch(get("KEYRING"))
	if ring == nil {
		return stop(stderr, "KEYRING must be projects/<project>/locations/<location>/keyRings/<ring> (bootstrap.env on the branch environment)")
	}
	owner, api := get("GITHUB_REPOSITORY_OWNER"), strings.TrimSuffix(get("GITHUB_API_URL"), "/")
	if owner == "" || api == "" {
		return stop(stderr, "GITHUB_REPOSITORY_OWNER and GITHUB_API_URL must be set")
	}

	// Everything that can fail on Google's side is checked before GitHub redeems the one-time
	// code, so a failed run leaves the code usable.
	k := kms{r: r, dir: dir, env: env, project: ring[1], location: ring[2], ring: ring[3]}
	keys, err := k.appKeys(dir)
	if err != nil {
		return stop(stderr, err.Error()+keepCode)
	}
	job, err := k.importJob(get("GITHUB_RUN_ID"))
	if err != nil {
		return stop(stderr, err.Error()+keepCode)
	}
	sm := secrets{api: strings.TrimSuffix(get("SECRETMANAGER_API_URL"), "/"), project: ring[1]}
	if sm.api == "" {
		sm.api = "https://secretmanager.googleapis.com"
	}
	if sm.token, err = k.accessToken(); err != nil {
		return stop(stderr, err.Error()+keepCode)
	}
	fmt.Fprintln(stdout, "::add-mask::"+sm.token)
	if err := sm.mayAddVersion(signinSecret); err != nil {
		return stop(stderr, err.Error()+keepCode)
	}

	app, err := convert(api, code)
	if err != nil {
		return stop(stderr, err.Error())
	}
	role, err := app.check(dir, owner)
	if err != nil {
		return stop(stderr, err.Error())
	}
	var report, stored string
	if role == signinRole {
		value, _ := json.Marshal(struct {
			ClientID     string `json:"client_id"`
			ClientSecret string `json:"client_secret"`
		}{app.ClientID, app.ClientSecret})
		version, err := sm.addVersion(signinSecret, value)
		if err != nil {
			return stop(stderr, err.Error()+". The code is used up: delete the App and create it again from the bootstrap page")
		}
		stored = "client ID and secret are stored"
		report = fmt.Sprintf(`## %s: client ID and secret stored

The client ID and client secret are now version %s of Secret Manager secret %s (project %s). They were never stored in GitHub; the App's private key and webhook secret were dropped, never stored.

1. Install the App on the organization: https://github.com/apps/%s/installations/new
`, app.Slug, version, signinSecret, sm.project, app.Slug)
	} else {
		der, err := app.pkcs8()
		if err != nil {
			return stop(stderr, err.Error())
		}
		label := "tackler-role=app-" + role
		key := keys[role]
		version, err := k.importKey(key, job, der)
		if err != nil {
			return stop(stderr, err.Error())
		}
		stored = "key is imported"
		report = fmt.Sprintf(`## %s: key imported

The private key is now version %s of Cloud KMS key %s (label %s). It was never stored in GitHub.

1. Install the App on all repositories: https://github.com/apps/%s/installations/new
2. Add the file config/github/apps/%s.client-id holding %s (in a PR).
`, app.Slug, version, key, label, app.Slug, role, app.ClientID)
	}
	if named != app.Slug {
		report += fmt.Sprintf("\nThe string named %s, but the code was for %s. %s's %s (above); for %s, create it from the setup page and run the import again.\n", named, app.Slug, app.Slug, stored, named)
	}
	// The report is in the log as plain text, and on the run page when there is one.
	if path := get("GITHUB_STEP_SUMMARY"); path == "" {
		_ = runpage.Log(stdout, report)
	} else if err := runpage.Append(path, stdout, report); err != nil {
		return stop(stderr, "the "+stored+", but the run summary can't be written; the log above has the same lines")
	}
	if named != app.Slug {
		return stop(stderr, fmt.Sprintf("the string named %s, but the code was for %s: %s's %s, nothing for %s", named, app.Slug, app.Slug, stored, named))
	}
	return 0
}

// readCode is the manual run's input `code`, from the event file, without white space.
func readCode(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", errors.New("the run's event (GITHUB_EVENT_PATH) can't be read")
	}
	var event struct {
		Inputs struct {
			Code string `json:"code"`
		} `json:"inputs"`
	}
	if json.Unmarshal(data, &event) != nil {
		return "", errors.New("the run's event (GITHUB_EVENT_PATH) is not JSON")
	}
	return strings.Join(strings.Fields(event.Inputs.Code), ""), nil
}

// tacklers says whether name is the name of one of the manifests in dir.
func tacklers(dir, name string) bool {
	paths, _ := filepath.Glob(filepath.Join(dir, filepath.FromSlash(appsDir), "*.json"))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var m struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(data, &m) == nil && m.Name == name {
			return true
		}
	}
	return false
}

// app is what GitHub's manifest conversion returns. The key and secrets are only ever in memory
// and, for the key of an App but the sign-in App, in one private file the import removes. The
// sign-in App's key and the webhook secret are never used.
type app struct {
	Slug     string `json:"slug"`
	ClientID string `json:"client_id"`
	Owner    struct {
		Login string `json:"login"`
	} `json:"owner"`
	Permissions map[string]string `json:"permissions"`
	Events      []string          `json:"events"`
	PEM         string            `json:"pem"`
	// ClientSecret is kept only for the sign-in App, whose secret version holds it.
	ClientSecret string `json:"client_secret"`
	// Public is compared with the manifest only when GitHub's answer holds it (it isn't in
	// GitHub's documented answer).
	Public *bool `json:"public"`
	// HookAttributes is the App's webhook, compared only when GitHub's answer holds it.
	HookAttributes *struct {
		URL string `json:"url"`
	} `json:"hook_attributes"`
	// CallbackURLs are compared only when GitHub's answer holds them.
	CallbackURLs []string `json:"callback_urls"`
	// RedirectURL is compared only when GitHub's answer holds one.
	RedirectURL string `json:"redirect_url"`
}

// convert turns the code into the App's details and private key.
func convert(api, code string) (app, error) {
	refused := errors.New("GitHub refused the code: it works once, and only for an hour after the App was created. Delete the App and create it again from the bootstrap page")
	req, err := http.NewRequest(http.MethodPost, api+"/app-manifests/"+code+"/conversions", nil)
	if err != nil {
		return app{}, fmt.Errorf("the request to convert the code can't be made: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return app{}, fmt.Errorf("GitHub can't be reached to convert the code: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		// GitHub's own answer to a refused code is an error message, never the App's key.
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4<<10))
		return app{}, fmt.Errorf("%s. GitHub answered %s: %s", refused, res.Status, strings.TrimSpace(string(body)))
	}
	var a app
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&a); err != nil || a.Slug == "" || a.PEM == "" {
		if err == nil {
			err = errors.New("no slug or no key in it")
		}
		return app{}, fmt.Errorf("GitHub's answer for the code is not an App with a key: %w", err)
	}
	return a, nil
}

// check is the App's role when it is one of Tackler's Apps (the name of a manifest
// config/github/apps/<role>.json), owned by owner, with exactly that manifest's permissions and
// events, not public, with no webhook URL and that manifest's callback and redirect URLs. A
// field GitHub's answer doesn't hold is not compared.
func (a app) check(dir, owner string) (string, error) {
	notOurs := fmt.Errorf("App %s (owner %s) is not one of Tackler's Apps (named in %s/<role>.json, owned by %s)", a.Slug, a.Owner.Login, appsDir, owner)
	if !strings.EqualFold(a.Owner.Login, owner) {
		return "", notOurs
	}
	paths, _ := filepath.Glob(filepath.Join(dir, filepath.FromSlash(appsDir), "*.json"))
	for _, path := range paths {
		role := strings.TrimSuffix(filepath.Base(path), ".json")
		data, err := os.ReadFile(path)
		if err != nil || !roleForm.MatchString(role) {
			continue
		}
		var m struct {
			Name        string            `json:"name"`
			Permissions map[string]string `json:"default_permissions"`
			Events      []string          `json:"default_events"`
			Callbacks   []string          `json:"callback_urls"`
			Redirect    string            `json:"redirect_url"`
		}
		if json.Unmarshal(data, &m) != nil || m.Name != a.Slug {
			continue
		}
		if !maps.Equal(withMetadata(m.Permissions), withMetadata(a.Permissions)) || !slices.Equal(sorted(m.Events), sorted(a.Events)) {
			return "", fmt.Errorf("App %s has permissions or events that differ from %s/%s.json. "+recreate, a.Slug, appsDir, role)
		}
		if a.Public != nil && *a.Public {
			return "", fmt.Errorf("App %s: GitHub shows the App as public (public: true); Tackler's Apps are private. "+recreate, a.Slug)
		}
		if a.HookAttributes != nil && a.HookAttributes.URL != "" {
			return "", fmt.Errorf("App %s: GitHub's answer holds the webhook URL %s; Tackler's Apps have no webhook. "+recreate, a.Slug, a.HookAttributes.URL)
		}
		if a.CallbackURLs != nil && !slices.Equal(sorted(a.CallbackURLs), sorted(m.Callbacks)) {
			return "", fmt.Errorf("App %s: GitHub's answer holds the callback URLs %v, %s/%s.json has %v. "+recreate, a.Slug, a.CallbackURLs, appsDir, role, m.Callbacks)
		}
		if a.RedirectURL != "" && a.RedirectURL != m.Redirect {
			return "", fmt.Errorf("App %s: GitHub's answer holds the redirect URL %s, %s/%s.json has %q. "+recreate, a.Slug, a.RedirectURL, appsDir, role, m.Redirect)
		}
		return role, nil
	}
	return "", notOurs
}

// recreate ends a refusal of an App whose settings differ from its manifest.
const recreate = "Delete the App and create it again from the bootstrap page"

// withMetadata is p with metadata read, which every App has.
func withMetadata(p map[string]string) map[string]string {
	out := map[string]string{"metadata": "read"}
	maps.Copy(out, p)
	return out
}

func sorted(s []string) []string {
	out := slices.Clone(s)
	slices.Sort(out)
	return out
}

// pkcs8 is the App's private key as Cloud KMS imports it: PKCS #8, DER.
func (a app) pkcs8() ([]byte, error) {
	bad := fmt.Errorf("GitHub's key for %s is not an RSA private key", a.Slug)
	block, _ := pem.Decode([]byte(a.PEM))
	if block == nil {
		return nil, bad
	}
	if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return x509.MarshalPKCS8PrivateKey(k)
	}
	if _, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		return block.Bytes, nil
	}
	return nil, bad
}

// kms runs gcloud on one key ring.
type kms struct {
	r                       run.Runner
	dir                     string
	env                     []string // the job's environment: its Google sign-in, CLOUDSDK_PYTHON
	project, location, ring string
}

func (k kms) gcloud(args ...string) (run.Result, error) {
	args = append(args, "--project="+k.project, "--location="+k.location, "--keyring="+k.ring)
	return k.r.Run(run.Command{Name: "gcloud", Args: args, Dir: k.dir, Env: k.env})
}

// keepCode ends an error that stops the import before GitHub redeems the code.
const keepCode = ". The code was not used: once this is fixed, run the import again with the same code (it expires an hour after the App was created)"

// appKeys is the name of the one key labelled tackler-role=app-<role> for each App manifest
// config/github/apps/<role>.json but the sign-in App's (role -> key name).
func (k kms) appKeys(dir string) (map[string]string, error) {
	paths, _ := filepath.Glob(filepath.Join(dir, filepath.FromSlash(appsDir), "*.json"))
	if len(paths) == 0 {
		return nil, fmt.Errorf("no App manifest in %s", appsDir)
	}
	keys := map[string]string{}
	for _, p := range paths {
		role := strings.TrimSuffix(filepath.Base(p), ".json")
		if role == signinRole {
			continue
		}
		label := "tackler-role=app-" + role
		res, err := k.gcloud("kms", "keys", "list", "--filter=labels."+label, "--format=value(name)")
		if f := res.Failed(err); f != nil {
			return nil, fmt.Errorf("the keys of key ring %s can't be listed: %w", k.ring, f)
		}
		names := strings.Fields(res.Stdout)
		if len(names) != 1 {
			return nil, fmt.Errorf("expected one Cloud KMS key labelled %s on key ring %s, found %d; stage 0 makes it", label, k.ring, len(names))
		}
		keys[role] = names[0][strings.LastIndex(names[0], "/")+1:]
	}
	return keys, nil
}

// accessToken is the job's Google access token, for the Secret Manager API.
func (k kms) accessToken() (string, error) {
	res, err := k.r.Run(run.Command{Name: "gcloud", Args: []string{"auth", "print-access-token"}, Dir: k.dir, Env: k.env})
	token := strings.TrimSpace(res.Stdout)
	if f := res.Failed(err); f != nil {
		return "", fmt.Errorf("no Google access token to check secret %s: %w", signinSecret, f)
	}
	if token == "" {
		return "", fmt.Errorf("no Google access token to check secret %s: gcloud printed none", signinSecret)
	}
	return token, nil
}

// importJob makes a new import job on the ring and waits until it is active.
func (k kms) importJob(runID string) (string, error) {
	if runID == "" {
		runID = time.Now().UTC().Format("20060102150405")
	}
	job := "import-" + runID
	res, err := k.gcloud("kms", "import-jobs", "create", job, "--import-method=rsa-oaep-3072-sha1-aes-256", "--protection-level=software")
	if f := res.Failed(err); f != nil {
		return "", fmt.Errorf("import job %s can't be created: %w", job, f)
	}
	for i := 0; ; i++ {
		res, err := k.gcloud("kms", "import-jobs", "describe", job, "--format=value(state)")
		if f := res.Failed(err); f != nil {
			return "", fmt.Errorf("import job %s can't be read: %w", job, f)
		}
		if strings.TrimSpace(res.Stdout) == "ACTIVE" {
			return job, nil
		}
		if i == looks-1 {
			return "", fmt.Errorf("import job %s did not become active (state %s)", job, strings.TrimSpace(res.Stdout))
		}
		time.Sleep(wait)
	}
}

// importKey imports der as a new version of key through job, and returns the version's number.
// The key is in a private file only while gcloud reads it.
func (k kms) importKey(key, job string, der []byte) (string, error) {
	tmp, err := os.MkdirTemp("", "app-import-")
	if err != nil {
		return "", fmt.Errorf("no private directory for the key: %w", err)
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, "key.der")
	if err := os.WriteFile(file, der, 0o600); err != nil {
		return "", fmt.Errorf("the key can't be written to a private file: %w", err)
	}
	res, err := k.gcloud("kms", "keys", "versions", "import", "--key="+key, "--import-job="+job,
		"--algorithm=rsa-sign-pkcs1-2048-sha256", "--target-key-file="+file, "--format=value(name)")
	if f := res.Failed(err); f != nil {
		return "", fmt.Errorf("Cloud KMS did not import the key into %s: %w", key, f)
	}
	name := strings.TrimSpace(res.Stdout)
	return name[strings.LastIndex(name, "/")+1:], nil
}

// secrets calls the Secret Manager API on one project.
type secrets struct {
	api, project, token string
}

// mayAddVersion asks Google whether the run may add a version to secret, without adding one.
func (s secrets) mayAddVersion(secret string) error {
	const add = "secretmanager.versions.add"
	body, err := s.call(secret, "testIamPermissions", map[string]any{"permissions": []string{add}}, "check")
	if err != nil {
		return err
	}
	var answer struct {
		Permissions []string `json:"permissions"`
	}
	_ = json.Unmarshal(body, &answer)
	if !slices.Contains(answer.Permissions, add) {
		return fmt.Errorf("this run may not add a version to secret %s in project %s; stage 0 makes it and lets environment app-import add versions", secret, s.project)
	}
	return nil
}

// addVersion adds value as a new version of secret and returns the version's number.
func (s secrets) addVersion(secret string, value []byte) (string, error) {
	body, err := s.call(secret, "addVersion", map[string]any{"payload": map[string][]byte{"data": value}}, "add a version to")
	if err != nil {
		return "", err
	}
	var v struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(body, &v) != nil || v.Name == "" {
		return "", fmt.Errorf("Secret Manager's answer to adding a version to secret %s in project %s names no version, so whether it holds the client ID and secret is unknown", secret, s.project)
	}
	return v.Name[strings.LastIndex(v.Name, "/")+1:], nil
}

// call posts request to secret's method and returns Google's answer; what names the call in
// its errors ("check", "add a version to"). The request is never part of an error.
func (s secrets) call(secret, method string, request any, what string) ([]byte, error) {
	sent, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("the request to %s secret %s can't be made: %w", what, secret, err)
	}
	req, err := http.NewRequest(http.MethodPost, s.api+"/v1/projects/"+s.project+"/secrets/"+secret+":"+method, bytes.NewReader(sent))
	if err != nil {
		return nil, fmt.Errorf("the request to %s secret %s can't be made: %w", what, secret, err)
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("Secret Manager can't be reached to %s secret %s: %w", what, secret, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Secret Manager refused to %s secret %s in project %s: %s", what, secret, s.project, googleMessage(res.Status, body))
	}
	return body, nil
}

// googleMessage is Google's own status and message in an error answer ({"error": {"status",
// "message"}}), or the whole answer when it holds no message.
func googleMessage(status string, body []byte) string {
	var answer struct {
		Error struct {
			Status  string `json:"status"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &answer) == nil && answer.Error.Message != "" {
		if answer.Error.Status != "" {
			status += " " + answer.Error.Status
		}
		return status + ": " + answer.Error.Message
	}
	return status + ": " + strings.TrimSpace(string(body))
}

func lookup(env []string) func(string) string {
	m := map[string]string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

// stop reports why the import stops and returns exit code 1.
func stop(stderr io.Writer, msg string) int {
	annotate.Error(stderr, msg)
	return 1
}
