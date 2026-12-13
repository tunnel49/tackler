package gcpbootstrap_test

// The fixture of the cut-over (`gcp-bootstrap cutover`; change cutover-takes-over-main,
// openspec/specs/cutover/spec.md). The cut-over is run through the code's API,
// bootstrap.Main, in this process with fakecli's in-process runner: its working directory is a
// fixture clone (as the new-organization run's, prepareClone), HOME a temporary directory. The
// program downloads the stand-in release served by an httptest server named by
// TACKLER_TOFU_RELEASES, and the runner answers the tofu it extracts as the fake tofu.
//
// The organization is one set up from main: the seven keys stage 0 finds by label, the six
// identities, the state bucket (versioned, no lock), and the states of 0-bootstrap and 1-resman.
// The fake tofu reads a stage's state in a working directory named after the stage.
//
// The runner (bucketRunner) keeps the state objects a run writes: a tofu `state push` or `apply`
// (but a refresh-only one) that succeeds writes a stand-in encrypted state, naming the
// TF_ENCRYPTION it was made with and holding the plain state a push was given, to
// terraform.tfstate in its directory (the local backend's default path), and a `gcloud storage cp <file> gs://…` that succeeds keeps the file's content
// as the object's. The fake tofu keeps the entries of the state in each directory: those a state
// list answers there, those of the state last pulled with the same text (or else the same
// lineage and serial) for a push, none for an
// apply, changed by a state mv, a state rm and an import; as OpenTofu, it refuses an apply, plan
// or import in a directory with no .tf file; a stand-in state holds them, and a state
// list through the gcs backend at a prefix whose object was written answers them from that
// object. A refresh-only `tofu apply` that succeeds stands for the live objects: after
// it, a `tofu state pull` in the same directory prints its state with the live attributes of
// cutoverOrg.live over its entries'. Main's states, not written by a run, can't be read with a
// stage's encryption alone. A state object of cutoverOrg.movedAfterRead's stage is
// written by someone else once the run has read it: each later read of its generation answers a
// newer one. A copy to the object of cutoverOrg.failCopy's stage fails; one
// with --if-generation-match fails (HTTP 412) unless it names the generation the last describe of
// the object answered ("0" when it answered none), and always for cutoverOrg.writtenBeforeCopy's
// stage; cutoverOrg.objects are
// the objects an earlier run left in the bucket.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	cmdrun "github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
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

// alertEmail is the cut-over's setting ALERT_EMAIL: the address stage 0's essential contact gets.
const alertEmail = "alerts-7f3a@example.com"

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
	// live are attributes of live objects that differ from main's state, by address: what a
	// refresh-only apply finds.
	live map[string]map[string]any
	// unreadable names a stage whose state in the bucket can't be read with the stage's
	// encryption alone: every tofu call but init that reads it so fails.
	unreadable string
	// altered changes the entries of a stage's state on their way to the bucket: the object
	// written holds what it returns.
	altered map[string]func([]string) []string
	// movedAfterRead names a stage whose state object is written by someone else after the run
	// first reads its generation.
	movedAfterRead string
	// failCopy names a stage whose state object can't be written: the gcloud storage copy to
	// it fails.
	failCopy string
	// writtenBeforeCopy names a stage whose state object someone else writes right before the
	// run's copy to it: as Cloud Storage, a copy with --if-generation-match fails then (HTTP
	// 412), and one without it writes over theirs.
	writtenBeforeCopy string
	// realTofu, when set, runs the real OpenTofu for the tofu calls in the directories it
	// names (cutover_realtofu_test.go).
	realTofu *realTofu
	// objects are state objects already in the bucket, written by an earlier run, by gs:// URL:
	// their content (newRun.objects).
	objects map[string]string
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
		fakecli.Prefix(ok(""), "gcloud", "storage", "cp"),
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
	fake := fakecli.InProcess(t)
	archive, sum := tofuArchive(t)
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
		"ALERT_EMAIL":           alertEmail,
		"HOME":                  home,
		"TACKLER_TOFU_RELEASES": srv.URL,
	}
	if r.preview {
		env["PLAN"] = "1"
	}
	for k, v := range r.env {
		env[k] = v
	}

	args := r.args
	if args == nil {
		args = []string{"cutover"}
	}
	objects := map[string]string{}
	for k, v := range r.objects {
		objects[k] = v
	}
	runner := &bucketRunner{fixtureRunner: newFixtureRunner(t, fake, false), objects: objects, failCopy: r.failCopy,
		live: r.live, refreshed: map[string]bool{}, unreadable: r.unreadable, prefix: map[string]string{},
		entries: map[string][]string{}, pulled: map[string][]string{}, altered: r.altered,
		movedAfterRead: r.movedAfterRead, writtenBeforeCopy: r.writtenBeforeCopy, generation: map[string]string{}}
	var run cmdrun.Runner = runner
	if r.realTofu != nil {
		r.realTofu.bucket = runner
		run = r.realTofu
	}
	res := inproc.Invoke(t, inproc.Invocation{
		Env:     env,
		Unset:   append([]string{"GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"}, r.unset...),
		Prepare: prepareClone(root, sum),
		Fake:    fake,
	}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return bootstrap.Main(run, dir, args, env, stdout, stderr)
	})

	mu.Lock()
	defer mu.Unlock()
	return newRun{Result: res, home: home, downloads: append([]string(nil), downloads...), tofuNotFromRelease: runner.tofuNotFromRelease(),
		objects: runner.written()}
}

// bucketRunner is the cut-over's runner: fixtureRunner, keeping the state objects a run writes
// (see the top of this file).
type bucketRunner struct {
	*fixtureRunner
	mu      sync.Mutex
	objects map[string]string
	// live are the live attributes a refresh-only apply finds; refreshed the directories it ran in.
	live      map[string]map[string]any
	refreshed map[string]bool
	// unreadable is cutoverOrg.unreadable; prefix the gcs backend's prefix, by directory a tofu
	// init set it up in.
	unreadable string
	prefix     map[string]string
	// entries are the entries of the state in each directory; pulled the entries of each state
	// pulled, by the text pulled; altered is cutoverOrg.altered.
	entries map[string][]string
	pulled  map[string][]string
	altered map[string]func([]string) []string
	// movedAfterRead is cutoverOrg.movedAfterRead; generationReads counts the reads of its
	// object's generation.
	movedAfterRead  string
	generationReads int
	// failCopy is cutoverOrg.failCopy; writtenBeforeCopy cutoverOrg.writtenBeforeCopy.
	failCopy          string
	writtenBeforeCopy string
	// generation is the generation of each object, by gs:// URL, as the last describe of it
	// answered ("0" for none).
	generation map[string]string
}

// standInState is the stand-in encrypted state the fake tofu writes.
type standInState struct {
	EncryptedData string `json:"encrypted_data"`
	// Encryption is the TF_ENCRYPTION it was written with.
	Encryption string `json:"encryption"`
	// Pushed is the plain state a state push was given.
	Pushed json.RawMessage `json:"pushed,omitempty"`
	// Entries are the addresses it holds.
	Entries []string `json:"entries"`
}

func (b *bucketRunner) Run(c cmdrun.Command) (cmdrun.Result, error) {
	res, err := b.fixtureRunner.Run(c)
	if err != nil || res.Code != 0 {
		return res, err
	}
	args := c.Args
	switch filepath.Base(c.Name) {
	case "tofu":
		// As OpenTofu, an apply, plan or import needs configuration: a .tf file in its directory.
		if len(args) > 0 && (args[0] == "apply" || args[0] == "plan" || args[0] == "import") {
			if tf, _ := filepath.Glob(filepath.Join(c.Dir, "*.tf")); len(tf) == 0 {
				return cmdrun.Result{Code: 1, Stderr: "Error: No configuration files\n\n" + strings.ToUpper(args[0][:1]) + args[0][1:] +
					" requires configuration to be present.\n"}, nil
			}
		}
		if len(args) > 0 && args[0] == "init" {
			for _, a := range args {
				if p, ok := strings.CutPrefix(a, "-backend-config=prefix="); ok {
					b.mu.Lock()
					b.prefix[filepath.Clean(c.Dir)] = p
					b.mu.Unlock()
				}
			}
		} else {
			b.mu.Lock()
			prefix := b.prefix[filepath.Clean(c.Dir)]
			_, written := b.objects[stateObject(prefix)]
			b.mu.Unlock()
			enc, _ := fakecli.Call{Env: c.Env}.Getenv("TF_ENCRYPTION")
			if e := parseEncryption(enc); prefix != "" && (prefix == b.unreadable || !written) && len(e.providers) == 1 && e.stateFallback == "" {
				return cmdrun.Result{Code: 1, Stderr: "Error: decrypting the state: cipher: message authentication failed\n"}, nil
			}
		}
		if len(args) > 0 && args[0] == "apply" && slices.Contains(args, "-refresh-only") {
			b.mu.Lock()
			b.refreshed[filepath.Clean(c.Dir)] = true
			b.mu.Unlock()
		}
		b.mu.Lock()
		refreshed := b.refreshed[filepath.Clean(c.Dir)]
		b.mu.Unlock()
		if refreshed && len(args) > 1 && args[0] == "state" && args[1] == "pull" {
			out, err := withLive(res.Stdout, b.live)
			if err != nil {
				return res, err
			}
			res.Stdout = out
		}
		dir := filepath.Clean(c.Dir)
		if err := b.keepEntries(dir, args, &res); err != nil {
			return res, err
		}
		push := len(args) > 1 && args[0] == "state" && args[1] == "push"
		apply := len(args) > 0 && args[0] == "apply" && !slices.Contains(args, "-refresh-only")
		if push || apply {
			call := fakecli.Call{Env: c.Env}
			enc, _ := call.Getenv("TF_ENCRYPTION")
			written := standInState{EncryptedData: "stand-in", Encryption: enc}
			b.mu.Lock()
			b.entries[dir] = nil
			b.mu.Unlock()
			if push && c.Stdin != nil {
				pushed, err := io.ReadAll(c.Stdin)
				if err != nil {
					return res, err
				}
				if json.Valid(pushed) {
					written.Pushed = pushed
				}
				b.mu.Lock()
				entries, ok := b.pulled[string(pushed)]
				if !ok {
					entries = b.pulled[lineageSerial(string(pushed))]
				}
				b.entries[dir] = slices.Clone(entries)
				b.mu.Unlock()
			}
			b.mu.Lock()
			written.Entries = slices.Clone(b.entries[dir])
			b.mu.Unlock()
			data, err := json.Marshal(written)
			if err != nil {
				return res, err
			}
			if err := os.WriteFile(filepath.Join(c.Dir, "terraform.tfstate"), data, 0o600); err != nil {
				return res, err
			}
		}
	case "gcloud":
		if len(args) > 3 && args[0] == "storage" && args[1] == "objects" && args[2] == "describe" {
			var o struct {
				Generation string `json:"generation"`
			}
			b.mu.Lock()
			if json.Unmarshal([]byte(res.Stdout), &o) == nil && o.Generation != "" {
				b.generation[args[3]] = o.Generation
			}
			b.mu.Unlock()
		}
		if b.movedAfterRead != "" && len(args) > 3 && args[0] == "storage" && args[1] == "objects" && args[2] == "describe" &&
			args[3] == stateObject(b.movedAfterRead) {
			b.mu.Lock()
			b.generationReads++
			later := b.generationReads > 1
			b.mu.Unlock()
			if later {
				res.Stdout = `{"name": "` + b.movedAfterRead + `/default.tfstate", "generation": "1700000000000099"}` + "\n"
			}
		}
		if len(args) < 2 || args[0] != "storage" || args[1] != "cp" {
			break
		}
		var paths []string
		for _, a := range args[2:] {
			if !strings.HasPrefix(a, "-") {
				paths = append(paths, a)
			}
		}
		if len(paths) == 2 && b.failCopy != "" && paths[1] == stateObject(b.failCopy) {
			return cmdrun.Result{Code: 1, Stderr: "ERROR: HTTPError 503: writing " + paths[1] + " failed.\n"}, nil
		}
		precondition := ""
		for _, a := range args {
			if g, ok := strings.CutPrefix(a, "--if-generation-match="); ok {
				precondition = g
			}
		}
		b.mu.Lock()
		current, described := b.generation[paths[len(paths)-1]]
		b.mu.Unlock()
		if !described {
			current = "0"
		}
		if len(paths) == 2 && precondition != "" &&
			((b.writtenBeforeCopy != "" && paths[1] == stateObject(b.writtenBeforeCopy)) || precondition != current) {
			return cmdrun.Result{Code: 1, Stderr: "ERROR: HTTPError 412: At least one of the pre-conditions you specified did not hold.\n"}, nil
		}
		if len(paths) == 2 && strings.HasPrefix(paths[1], "gs://") {
			if data, err := os.ReadFile(paths[0]); err == nil {
				stage := strings.TrimSuffix(strings.TrimPrefix(paths[1], "gs://"+bucket+"/"), "/default.tfstate")
				var s standInState
				if alter := b.altered[stage]; alter != nil && json.Unmarshal(data, &s) == nil {
					s.Entries = alter(s.Entries)
					if data, err = json.Marshal(s); err != nil {
						return res, err
					}
				}
				b.mu.Lock()
				b.objects[paths[1]] = string(data)
				b.mu.Unlock()
			}
		}
	}
	return res, nil
}

// keepEntries keeps the entries of the state in dir through a successful tofu call with args
// (see the top of this file), answering a state list through the gcs backend from the object
// written at its prefix.
func (b *bucketRunner) keepEntries(dir string, args []string, res *cmdrun.Result) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(args) < 2 {
		return nil
	}
	changed := true
	switch {
	case args[0] == "state" && args[1] == "list":
		changed = false
		if data, ok := b.objects[stateObject(b.prefix[dir])]; ok && b.prefix[dir] != "" {
			var s standInState
			if err := json.Unmarshal([]byte(data), &s); err != nil {
				return err
			}
			res.Stdout = ""
			for _, a := range s.Entries {
				res.Stdout += a + "\n"
			}
		} else {
			b.entries[dir] = nil
			for _, line := range strings.Split(res.Stdout, "\n") {
				if a := strings.TrimSpace(line); a != "" {
					b.entries[dir] = append(b.entries[dir], a)
				}
			}
		}
	case args[0] == "state" && args[1] == "pull":
		changed = false
		b.pulled[res.Stdout] = slices.Clone(b.entries[dir])
		b.pulled[lineageSerial(res.Stdout)] = slices.Clone(b.entries[dir])
	case args[0] == "state" && args[1] == "mv" && len(args) == 4:
		if i := slices.Index(b.entries[dir], args[2]); i >= 0 {
			b.entries[dir][i] = args[3]
		}
	case args[0] == "state" && args[1] == "rm" && len(args) == 3:
		b.entries[dir] = slices.DeleteFunc(b.entries[dir], func(a string) bool { return a == args[2] })
	case args[0] == "import":
		b.entries[dir] = append(b.entries[dir], args[len(args)-2])
	default:
		changed = false
	}
	if !changed {
		return nil
	}
	// A stand-in state already in dir holds the entries changed.
	file := filepath.Join(dir, "terraform.tfstate")
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var s standInState
	if json.Unmarshal(data, &s) != nil || s.EncryptedData == "" {
		return nil
	}
	s.Entries = slices.Clone(b.entries[dir])
	if data, err = json.Marshal(s); err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o600)
}

// lineageSerial keys a plain state by its lineage and serial: a state the program changed
// between its pull and its push keeps both.
func lineageSerial(plain string) string {
	var s struct {
		Lineage string `json:"lineage"`
		Serial  int    `json:"serial"`
	}
	json.Unmarshal([]byte(plain), &s)
	return fmt.Sprintf("lineage %s serial %d", s.Lineage, s.Serial)
}

// written are the state objects written, by gs:// URL: their content.
func (b *bucketRunner) written() map[string]string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]string{}
	for k, v := range b.objects {
		out[k] = v
	}
	return out
}

// withLive is the plain state with the live attributes over those of its entries, by address.
func withLive(plain string, live map[string]map[string]any) (string, error) {
	if len(live) == 0 {
		return plain, nil
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(plain), &doc); err != nil {
		return plain, nil
	}
	resources, _ := doc["resources"].([]any)
	for _, r := range resources {
		r, _ := r.(map[string]any)
		a := fmt.Sprintf("%v.%v", r["type"], r["name"])
		if r["mode"] == "data" {
			a = "data." + a
		}
		instances, _ := r["instances"].([]any)
		for _, i := range instances {
			i, _ := i.(map[string]any)
			addr := a
			switch k := i["index_key"].(type) {
			case nil:
			case string:
				addr += `["` + k + `"]`
			default:
				addr += fmt.Sprintf("[%v]", k)
			}
			attrs, _ := i["attributes"].(map[string]any)
			if attrs == nil {
				attrs = map[string]any{}
				i["attributes"] = attrs
			}
			for k, v := range live[addr] {
				attrs[k] = v
			}
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}
