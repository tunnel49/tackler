package gcpbootstrap_test

// The fixture of the cut-over (`gcp-bootstrap cutover`; change cutover-takes-over-main,
// openspec/specs/cutover/spec.md). The cut-over is run through the code's API,
// bootstrap.Main, in this process: its working directory is a fixture clone (as the
// new-organization run's, prepareClone), HOME a temporary directory, and the fake gcloud first
// on PATH (the process's too, where Go looks programs up). The fake tofu is only inside the
// stand-in release served by an httptest server named by TACKLER_TOFU_RELEASES.
//
// The organization is one set up from main: the seven keys stage 0 finds by label, the six
// identities, the state bucket (versioned, no lock), and the states of 0-bootstrap and 1-resman.
// The fake tofu reads a stage's state in a working directory named after the stage.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// The cut-over's keys: name by label.
var cutoverKeys = map[string]string{
	"state-0-bootstrap": "t49-stboot",
	"state-1-resman":    "t49-stresm",
	"state-2-workloads": "t49-stwork",
	"app-readonly":      "t49-apprdo",
	"app-repos":         "t49-apprep",
	"app-labels":        "t49-applab",
	"app-planning":      "t49-apppla",
}

// cutoverOrg describes one cut-over run.
type cutoverOrg struct {
	// args are the program's arguments; nil is ["cutover"].
	args    []string
	home    string
	preview bool
	env     map[string]string
	unset   []string
	// first are rules tried before the fixture's.
	first []fakecli.Rule
	// keys are the keys found in the ring (name, label); nil is cutoverKeys.
	keys []struct{ name, role string }
	// accounts are the identities found; nil is all six.
	accounts []string
	// pin replaces the pinned SHA-256.
	pin string
	// states are the addresses main's state of each stage holds; nil is mainStates.
	states map[string][]string
}

// mainStates are the addresses main's states hold in an organization set up from main: some of
// each kind of stage 0's entries (openspec/changes/cutover-takes-over-main/design.md
// Decision 3), and stage 1's folder with two of its grants.
var mainStates = map[string][]string{
	"0-bootstrap": {
		`data.google_project.seed`,
		`google_folder.units`,
		`google_kms_crypto_key.state["bootstrap"]`,
		`google_kms_crypto_key.state["resman"]`,
		`google_storage_bucket.state`,
		`google_project_service.seed["iam.googleapis.com"]`,
		`google_kms_crypto_key_iam_member.app_sign["labels apply"]`,
		`google_kms_crypto_key_iam_member.app_sign["readonly plan"]`,
		`google_secret_manager_secret_iam_member.gandi["gandi-write apply"]`,
		`google_project_iam_member.seed["bootstrap-rw roles/iam.serviceAccountAdmin"]`,
		`google_project_iam_member.seed["bootstrap-ro roles/viewer"]`,
		`google_folder.foundation`,
		`google_project.logs`,
		`google_org_policy_policy.boolean["iam.disableServiceAccountKeyCreation"]`,
		`google_organization_iam_member.groups["gcp-organization-admins roles/resourcemanager.organizationAdmin"]`,
		`google_project_service.seed["logging.googleapis.com"]`,
		`random_string.key["state-1-resman"]`,
	},
	"1-resman": {
		`google_folder.unit["weave"]`,
		`google_folder_iam_member.workloads["weave rw roles/resourcemanager.projectCreator"]`,
		`google_folder_iam_member.workloads["weave ro roles/browser"]`,
	},
}

// stateList is the fake tofu's answer to state list for stage's state.
func stateList(r cutoverOrg, stage string) fakecli.Rule {
	states := r.states
	if states == nil {
		states = mainStates
	}
	out := ""
	for _, a := range states[stage] {
		out += a + "\n"
	}
	return fakecli.Prefix(fakecli.Answer{Stdout: out}, "tofu", "state", "list").In(stage)
}

func allKeys() []struct{ name, role string } {
	var out []struct{ name, role string }
	for _, role := range []string{"state-0-bootstrap", "state-1-resman", "state-2-workloads", "app-readonly", "app-repos", "app-labels", "app-planning"} {
		out = append(out, struct{ name, role string }{cutoverKeys[role], role})
	}
	return out
}

func allAccounts() []string {
	var out []string
	for _, n := range []string{"bootstrap", "resman", "workloads"} {
		for _, k := range []string{"ro", "rw"} {
			out = append(out, "tackler-"+n+"-"+k+"@"+seed+".iam.gserviceaccount.com")
		}
	}
	return out
}

func cutoverKeysJSON(ks []struct{ name, role string }) string {
	type key struct {
		Name   string            `json:"name"`
		Labels map[string]string `json:"labels"`
	}
	out := []key{}
	for _, k := range ks {
		out = append(out, key{
			Name:   "projects/" + seed + "/locations/" + location + "/keyRings/" + ring + "/cryptoKeys/" + k.name,
			Labels: map[string]string{"tackler-role": k.role, "managed-by": "tackler"},
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

func notFoundAnswer(what string) fakecli.Answer {
	return fakecli.Answer{Stderr: "ERROR: " + what + " not found: 404.\n", Exit: 1}
}

// stateObject and lockObject are a stage's state and lock in the fixture's bucket.
func stateObject(stage string) string { return "gs://" + bucket + "/" + stage + "/default.tfstate" }
func lockObject(stage string) string  { return "gs://" + bucket + "/" + stage + "/default.tflock" }

// cutoverGcloud are the fake gcloud's answers for an organization set up from main.
func cutoverGcloud(r cutoverOrg) []fakecli.Rule {
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	keys := r.keys
	if keys == nil {
		keys = allKeys()
	}
	accounts := r.accounts
	if accounts == nil {
		accounts = allAccounts()
	}
	accountList := ""
	for _, a := range accounts {
		accountList += a + "\n"
	}
	rules := []fakecli.Rule{
		fakecli.Prefix(ok(accessToken+"\n"), "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(ok(projectNumber+"\n"), "gcloud", "projects", "describe"),
		fakecli.Prefix(ok(ring+"\n"), "gcloud", "kms", "keyrings", "list"),
		fakecli.Prefix(ok(cutoverKeysJSON(keys)), "gcloud", "kms", "keys", "list"),
		fakecli.Prefix(ok(accountList), "gcloud", "iam", "service-accounts", "list"),
		fakecli.Prefix(ok(bucket+"\n"), "gcloud", "storage", "buckets", "list"),
		fakecli.Prefix(ok("True\n"), "gcloud", "storage", "buckets", "describe"),
	}
	for _, stage := range []string{"0-bootstrap", "1-resman", "2-workloads"} {
		rules = append(rules, fakecli.Prefix(notFoundAnswer(lockObject(stage)), "gcloud", "storage", "objects", "describe", lockObject(stage)))
	}
	for _, stage := range []string{"0-bootstrap", "1-resman"} {
		rules = append(rules, fakecli.Prefix(ok(`{"name": "`+stage+`/default.tfstate", "generation": "1700000000000001"}`+"\n"),
			"gcloud", "storage", "objects", "describe", stateObject(stage)))
	}
	return append(rules, fakecli.Prefix(notFoundAnswer(stateObject("2-workloads")), "gcloud", "storage", "objects", "describe"))
}

// backendState is what tofu init leaves in .terraform/: the backend's settings, with a lineage.
const backendState = `{"version": 3, "serial": 1, "lineage": "0c0ffee0-0000-4000-8000-000000000000", "backend": {"type": "gcs", "config": {"bucket": "` + bucket + `"}}}` + "\n"

// cutoverTofu are the fake tofu's answers: every step succeeds; init leaves its backend state
// behind, as OpenTofu does; state list answers with r's states.
func cutoverTofu(r cutoverOrg) []fakecli.Rule {
	return []fakecli.Rule{
		stateList(r, "0-bootstrap"),
		stateList(r, "1-resman"),
		stateList(r, "2-workloads"),
		// main's state as tofu state pull prints it (the program only hands it on).
		fakecli.Prefix(fakecli.Answer{Stdout: `{"version": 4, "serial": 7, "lineage": "main-lineage", "resources": []}` + "\n"}, "tofu", "state", "pull"),
		// the rehearsal's plan of stage 0: no change unless a test scripts one.
		fakecli.Prefix(fakecli.Answer{Stdout: tofuplan.Plan{}.JSON()}, "tofu", "show", "-json"),
		fakecli.Prefix(fakecli.Answer{
			Stdout: "OpenTofu has been successfully initialized!\n",
			Files:  map[string]string{".terraform/terraform.tfstate": backendState},
		}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{}, "tofu"),
	}
}

// runCutover runs bootstrap.Main in this process as the cut-over (args "cutover" unless r.args).
func runCutover(t *testing.T, r cutoverOrg) newRun {
	t.Helper()
	root := repoRoot(t)
	version := pinnedVersion(t)
	fake := fakecli.New(t)
	if err := os.Remove(filepath.Join(fake.BinDir(), "tofu")); err != nil {
		t.Fatal(err)
	}
	archive, sum := tofuArchive(t, fake)
	if r.pin != "" {
		sum = r.pin
	}

	var mu sync.Mutex
	var downloads []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		downloads = append(downloads, req.URL.Path)
		mu.Unlock()
		if req.URL.Path != releasePath(version) {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(archive)
	}))
	defer srv.Close()

	home := r.home
	if home == "" {
		home = t.TempDir()
	}
	fake.Answer(t, r.first...)
	fake.Answer(t, cutoverGcloud(r)...)
	fake.Answer(t, cutoverTofu(r)...)

	env := map[string]string{
		"PROJECT":               seed,
		"ORG":                   orgID,
		"BILLING":               billing,
		"REPO":                  repo,
		"REPO_ID":               repoID,
		"OWNER_ID":              ownerID,
		"HOME":                  home,
		"TACKLER_TOFU_RELEASES": srv.URL,
		"PATH":                  fake.BinDir(),
	}
	if r.preview {
		env["PLAN"] = "1"
	}
	for k, v := range r.env {
		env[k] = v
	}
	for _, k := range r.unset {
		delete(env, k)
	}
	var environ []string
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}

	clone, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	prepareClone(root, sum)(t, clone)
	t.Chdir(clone)
	t.Setenv("PATH", env["PATH"]) // Go looks programs up on the process's PATH

	args := r.args
	if args == nil {
		args = []string{"cutover"}
	}
	var stdout, stderr bytes.Buffer
	code := bootstrap.Main(args, environ, &stdout, &stderr)

	mu.Lock()
	defer mu.Unlock()
	res := clitest.Result{Code: code, Stdout: stdout.String(), Stderr: stderr.String(), Calls: fake.Calls(t), Dir: clone}
	return newRun{Result: res, home: home, downloads: append([]string(nil), downloads...)}
}
