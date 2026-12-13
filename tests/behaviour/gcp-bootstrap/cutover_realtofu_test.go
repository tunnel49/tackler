package gcpbootstrap_test

// The cut-over's local OpenTofu steps run with the real OpenTofu (`tofu` on PATH; providers
// from the registry, or from the filesystem mirror a local TF_CLI_CONFIG_FILE names), where the
// fake tofu would hide what OpenTofu refuses. gcloud stays fake, and so does every tofu call
// through the gcs backend (reading main's states, reading a written state back): those need
// Google Cloud. What the real OpenTofu runs:
//
//   - stage 0's rehearsal (TestCutoverRehearsalWithRealOpenTofu): the rebuild's stage 0 code with
//     the local backend override and the program's inputs, `init`, a refresh-only `apply` and
//     `plan -refresh=false`, against a missing stage 0 state; an entry in the state would make
//     the refresh call Google Cloud, so main's entries, their moves and imports aren't covered;
//   - the writes (TestCutoverWritesWithRealOpenTofu): starting a missing state, and pushing main's
//     state into a new local state and moving its entries. The rebuild's encryption needs Cloud
//     KMS, so the runner gives OpenTofu a passphrase provider of the same name instead (the
//     program's configuration otherwise unchanged); a state copied to the bucket is read with
//     the real OpenTofu and handed to the fixture's bucket as the entries it holds.
//
// Every call but `init` gets proxies pointed at a closed port: nothing reaches the network. The
// inputs reach Go's test cache key: the code through the test binary and the fixture clone's
// files, the environment through cachekey; the tofu binary and the mirror are outside the
// module and don't.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	cmdrun "github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/cachekey"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// deadProxy is a proxy at a closed port: a call through it fails at once.
const deadProxy = "http://127.0.0.1:9"

// realTofu is the cut-over's runner when a test runs the real OpenTofu: the tofu calls in the
// directories in names run the real tofu, the rest go to the fixture's bucketRunner.
type realTofu struct {
	t      testing.TB
	tofu   string
	in     func(dir string) bool
	cache  string
	bucket *bucketRunner

	mu    sync.Mutex
	calls []realCall
}

// realCall is a call the real OpenTofu answered.
type realCall struct {
	Args           []string
	Dir            string
	Env            []string
	Code           int
	Stdout, Stderr string
}

func (c realCall) line() string { return "tofu " + strings.Join(c.Args, " ") }

// newRealTofu is a realTofu running the tofu on PATH for the directories in names; the test is
// skipped when there is none.
func newRealTofu(t *testing.T, in func(dir string) bool) *realTofu {
	t.Helper()
	tofu, err := exec.LookPath("tofu")
	if err != nil {
		t.Skip("no tofu on PATH")
	}
	return &realTofu{t: t, tofu: tofu, in: in, cache: t.TempDir()}
}

// stageKMS is the rebuild's key provider in TF_ENCRYPTION (internal/stage.Encryption).
var stageKMS = regexp.MustCompile(`key_provider "gcp_kms" "(\w+)" \{[^}]*\}`)

// withoutKMS is enc with each Cloud KMS key provider replaced by a passphrase provider of the
// same name.
func withoutKMS(enc string) string {
	enc = stageKMS.ReplaceAllString(enc, `key_provider "pbkdf2" "$1" {
  passphrase = "a passphrase standing in for Cloud KMS"
}`)
	return regexp.MustCompile(`key_provider\.gcp_kms\.`).ReplaceAllString(enc, "key_provider.pbkdf2.")
}

// realEnv is the program's environment for the real tofu: Cloud KMS replaced, proxies closed but
// for init, the plugin cache added.
func (r *realTofu) realEnv(env []string, init bool) []string {
	var out []string
	for _, kv := range env {
		name, value, _ := strings.Cut(kv, "=")
		switch {
		case name == "TF_ENCRYPTION":
			kv = name + "=" + withoutKMS(value)
		case proxyName(name):
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "TF_PLUGIN_CACHE_DIR="+r.cache, "CHECKPOINT_DISABLE=1")
	if init {
		for _, name := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "NO_PROXY", "no_proxy", "SSL_CERT_FILE"} {
			if v, ok := os.LookupEnv(name); ok {
				out = append(out, name+"="+v)
			}
		}
		return out
	}
	for _, name := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		out = append(out, name+"="+deadProxy)
	}
	return out
}

func proxyName(name string) bool {
	switch strings.ToLower(name) {
	case "https_proxy", "http_proxy", "all_proxy", "no_proxy":
		return true
	}
	return false
}

func (r *realTofu) Run(c cmdrun.Command) (cmdrun.Result, error) {
	if filepath.Base(c.Name) == "tofu" && r.in(c.Dir) {
		cmd := c
		cmd.Name = r.tofu
		cmd.Env = r.realEnv(c.Env, len(c.Args) > 0 && c.Args[0] == "init")
		res, err := cmdrun.Exec{}.Run(cmd)
		r.mu.Lock()
		r.calls = append(r.calls, realCall{Args: c.Args, Dir: c.Dir, Env: c.Env, Code: res.Code, Stdout: res.Stdout, Stderr: res.Stderr})
		r.mu.Unlock()
		return res, err
	}
	if p := copyPaths(fakecli.Call{Program: filepath.Base(c.Name), Args: c.Args}); len(p) == 2 && r.in(filepath.Dir(p[0])) {
		if err := r.asStandIn(p[0]); err != nil {
			return cmdrun.Result{}, err
		}
	}
	return r.bucket.Run(c)
}

// asStandIn reads the state OpenTofu wrote to file, with the real tofu and the encryption of the
// directory it was written in, and replaces it with the fixture's stand-in state holding its
// entries, so that the fixture's bucket answers its read-back.
func (r *realTofu) asStandIn(file string) error {
	// The environment of the last real call in the directory: its encryption.
	var env []string
	for _, c := range r.realCalls() {
		if filepath.Clean(c.Dir) == filepath.Dir(file) {
			env = c.Env
		}
	}
	dir := r.t.TempDir()
	config := fmt.Sprintf("terraform {\n  backend \"local\" {\n    path = %q\n  }\n}\n", file)
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(config), 0o600); err != nil {
		return err
	}
	var enc string
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "TF_ENCRYPTION="); ok {
			enc = v
		}
	}
	list := ""
	for _, args := range [][]string{{"init", "-input=false", "-no-color"}, {"state", "list"}} {
		res, err := cmdrun.Exec{}.Run(cmdrun.Command{Name: r.tofu, Args: args, Dir: dir, Env: r.realEnv(env, args[0] == "init")})
		if err != nil || res.Code != 0 {
			return fmt.Errorf("reading %s with the real tofu: tofu %s: %v %s", file, args[0], err, res.Stderr)
		}
		list = res.Stdout
	}
	s := standInState{EncryptedData: "written by the real OpenTofu", Encryption: enc}
	for _, l := range strings.Split(list, "\n") {
		if a := strings.TrimSpace(l); a != "" {
			s.Entries = append(s.Entries, a)
		}
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o600)
}

// realCalls are the calls the real OpenTofu answered.
func (r *realTofu) realCalls() []realCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}

// realTofuEnv is the cut-over's environment for a run with the real OpenTofu: the CLI
// configuration naming a provider mirror, when the test process has one.
func realTofuEnv() map[string]string {
	cachekey.Getenv("TF_CLI_CONFIG_FILE", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "NO_PROXY", "no_proxy", "SSL_CERT_FILE")
	env := map[string]string{}
	if v := os.Getenv("TF_CLI_CONFIG_FILE"); v != "" {
		env["TF_CLI_CONFIG_FILE"] = v
	}
	return env
}

// under reports whether a directory is under a directory named name in the cut-over's work
// directory.
func under(name string) func(string) bool {
	return func(dir string) bool {
		return strings.Contains(filepath.ToSlash(dir)+"/", "/cutover/"+name+"/")
	}
}

// nothingLive are the fake gcloud's answers for an organization where none of stage 0's
// objects is live but those the cut-over finds first (keys, accounts, bucket).
func nothingLive() []fakecli.Rule {
	empty := fakecli.Answer{}
	noPolicy := fakecli.Answer{Stdout: "{}\n"}
	return []fakecli.Rule{
		fakecli.Prefix(empty, "gcloud", "resource-manager", "folders", "list"),
		fakecli.Prefix(empty, "gcloud", "projects", "list"),
		fakecli.Prefix(empty, "gcloud", "services", "list"),
		fakecli.Prefix(empty, "gcloud", "org-policies", "list"),
		fakecli.Prefix(fakecli.Answer{Stdout: "[]\n"}, "gcloud", "essential-contacts", "list"),
		fakecli.Prefix(notFoundAnswer("sink"), "gcloud", "logging", "sinks", "describe"),
		fakecli.Prefix(notFoundAnswer("secret"), "gcloud", "secrets", "describe"),
		fakecli.Prefix(notFoundAnswer("pool"), "gcloud", "iam", "workload-identity-pools"),
		fakecli.Prefix(notFoundAnswer("role"), "gcloud", "iam", "roles", "describe"),
		fakecli.Prefix(noPolicy, "gcloud", "projects", "get-iam-policy"),
		fakecli.Prefix(noPolicy, "gcloud", "organizations", "get-iam-policy"),
		fakecli.Prefix(noPolicy, "gcloud", "billing", "accounts", "get-iam-policy"),
		fakecli.Prefix(noPolicy, "gcloud", "iam", "service-accounts", "get-iam-policy"),
		fakecli.Prefix(noPolicy, "gcloud", "kms", "keyrings", "get-iam-policy"),
		fakecli.Prefix(noPolicy, "gcloud", "kms", "keys", "get-iam-policy"),
		fakecli.Prefix(noPolicy, "gcloud", "storage", "buckets", "get-iam-policy"),
		fakecli.Prefix(noPolicy, "gcloud", "secrets", "get-iam-policy"),
	}
}

// Scenario: The alert address reaches stage 0 and is never printed
func TestCutoverRehearsalWithRealOpenTofu(t *testing.T) {
	real := newRealTofu(t, under("rehearsal"))
	// Main left no state of stage 0: the rehearsal plans stage 0 from an empty copy, which needs
	// no call to Google Cloud.
	res := runCutover(t, cutoverOrg{preview: true, realTofu: real, env: realTofuEnv(),
		states: map[string][]string{"1-resman": mainStates["1-resman"]},
		first: append([]fakecli.Rule{fakecli.Prefix(notFoundAnswer(stateObject("0-bootstrap")),
			"gcloud", "storage", "objects", "describe", stateObject("0-bootstrap"))}, nothingLive()...),
	})
	calls := real.realCalls()
	for _, step := range [][]string{{"init"}, {"apply", "-refresh-only"}, {"plan"}, {"show", "-json"}} {
		i := slices.IndexFunc(calls, func(c realCall) bool {
			return c.Args[0] == step[0] && (len(step) == 1 || slices.Contains(c.Args, step[1]))
		})
		if i < 0 {
			t.Errorf("the real OpenTofu ran no %s in the rehearsal\nstdout:\n%s\nstderr:\n%s", strings.Join(step, " "), res.Stdout, res.Stderr)
			continue
		}
		if calls[i].Code != 0 {
			t.Errorf("%s exited %d:\n%s", calls[i].line(), calls[i].Code, calls[i].Stderr)
		}
		if step[0] == "plan" || step[0] == "apply" {
			if v, _ := (fakecli.Call{Env: calls[i].Env}).Getenv("TF_VAR_alert_email"); v != alertEmail {
				t.Errorf("%s is given alert_email %q, not ALERT_EMAIL", calls[i].line(), v)
			}
		}
	}
	if strings.Contains(output(res.Result), alertEmail) {
		t.Errorf("prints the alert address\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	// With no state of main's, every object of stage 0 is a create, each of a type the cut-over
	// looks up live (task 1.51): none stops it as one it can't look up. The keys it found are
	// imported, and an import reads Google Cloud, which this test can't reach: the run stops
	// there, changing nothing.
	stoppedChangingNothing(t, res)
	if strings.Contains(output(res.Result), "can't look up") {
		t.Errorf("a create of stage 0's is of a type the cut-over can't look up\nstderr:\n%s", res.Stderr)
	}
	mentions(t, res.Result, "tofu import")
	if _, err := os.Stat(filepath.Join(bootstrapWorkDir(res), "rehearsal")); !os.IsNotExist(err) {
		t.Errorf("the rehearsal's copy is left behind (%v)", err)
	}
}

// Scenario: A missing state is started
func TestCutoverWritesWithRealOpenTofu(t *testing.T) {
	real := newRealTofu(t, under("write"))
	// Main's state of 1-resman, as OpenTofu pulls it: the folder weave and two of its grants.
	resman := `{"version": 4, "terraform_version": "1.13.11", "serial": 7, "lineage": "6f1c3c1e-6a43-4b8e-9d55-1a2b3c4d5e6f", "outputs": {}, "resources": [
  {"mode": "managed", "type": "google_folder", "name": "unit", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"index_key": "weave", "schema_version": 0, "attributes": {"id": "folders/300000000001", "display_name": "weave"}}]},
  {"mode": "managed", "type": "google_folder_iam_member", "name": "workloads", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [
    {"index_key": "weave rw roles/resourcemanager.projectCreator", "schema_version": 0, "attributes": {"id": "folders/300000000001/roles/resourcemanager.projectCreator/serviceAccount:tackler-workloads-rw@` + seed + `.iam.gserviceaccount.com"}},
    {"index_key": "weave ro roles/browser", "schema_version": 0, "attributes": {"id": "folders/300000000001/roles/browser/serviceAccount:tackler-workloads-ro@` + seed + `.iam.gserviceaccount.com"}}]}
]}
`
	empty := `{"version": 4, "terraform_version": "1.13.11", "serial": 3, "lineage": "0d4e5f60-1111-4222-8333-944455556666", "outputs": {}, "resources": []}` + "\n"
	r := cutoverOrg{realTofu: real, env: realTofuEnv(),
		// Stage 0's state of main's is empty (its rehearsal stays fake: refreshing entries needs
		// Google Cloud); 1-resman's holds weave; 2-workloads has none.
		states: map[string][]string{"0-bootstrap": {}, "1-resman": mainStates["1-resman"]},
		first: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: resman}, "tofu", "state", "pull").In("1-resman"),
			fakecli.Prefix(fakecli.Answer{Stdout: empty}, "tofu", "state", "pull"),
		},
	}
	r.home = t.TempDir()
	r.preview = true
	preview := runCutover(t, r)
	exitZero(t, preview.Result)
	r.preview = false
	res := runCutover(t, r)
	exitZero(t, res.Result)

	for _, c := range real.realCalls() {
		if c.Code != 0 {
			t.Errorf("%s in %s exited %d:\n%s", c.line(), filepath.Base(c.Dir), c.Code, c.Stderr)
		}
	}
	wanted := map[string][]string{
		"0-bootstrap": nil,
		"1-resman": {
			`google_folder.unit["weave"]`,
			`google_folder_iam_member.unit["weave roles/resourcemanager.projectCreator"]`,
			`google_folder_iam_member.workloads["weave ro roles/browser"]`,
		},
		"2-workloads": nil,
	}
	for stage, want := range wanted {
		data, ok := res.objects[stateObject(stage)]
		if !ok {
			t.Errorf("%s was not written\nstdout:\n%s\nstderr:\n%s", stateObject(stage), res.Stdout, res.Stderr)
			continue
		}
		var s standInState
		if err := json.Unmarshal([]byte(data), &s); err != nil {
			t.Fatal(err)
		}
		got := slices.Sorted(slices.Values(s.Entries))
		if !slices.Equal(got, slices.Sorted(slices.Values(want))) {
			t.Errorf("the state of %s the real OpenTofu wrote holds %q, want %q", stage, got, want)
		}
	}
	if !strings.Contains(output(res.Result), "states are taken over") {
		t.Errorf("doesn't say the states are taken over\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// bootstrapWorkDir is the cut-over's work directory of a run of the fixture.
func bootstrapWorkDir(res newRun) string {
	return filepath.Join(res.home, ".tackler-bootstrap", seed, "cutover")
}

// Scenario: A stopped run is picked up
func TestCutoverRehearsalIgnoresACopyLeftBehind(t *testing.T) {
	real := newRealTofu(t, under("rehearsal"))
	home := t.TempDir()
	// A rehearsal copy left by an earlier run, which no passphrase of this run's decrypts.
	left := filepath.Join(home, ".tackler-bootstrap", seed, "cutover", "rehearsal")
	if err := os.MkdirAll(left, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(left, "terraform.tfstate"), []byte(`{"version": 4, "serial": 9, "lineage": "earlier-run", "resources": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	res := runCutover(t, cutoverOrg{home: home, preview: true, realTofu: real, env: realTofuEnv(),
		states: map[string][]string{"1-resman": mainStates["1-resman"]},
		first: append([]fakecli.Rule{fakecli.Prefix(notFoundAnswer(stateObject("0-bootstrap")),
			"gcloud", "storage", "objects", "describe", stateObject("0-bootstrap"))}, nothingLive()...),
	})
	for _, c := range real.realCalls() {
		if c.Args[0] == "init" && c.Code != 0 {
			t.Errorf("the rehearsal's %s exited %d on the copy an earlier run left:\n%s", c.line(), c.Code, c.Stderr)
		}
	}
	if !slices.ContainsFunc(real.realCalls(), func(c realCall) bool { return c.Args[0] == "plan" }) {
		t.Errorf("the rehearsal didn't get to its plan\nstderr:\n%s", res.Stderr)
	}
}
