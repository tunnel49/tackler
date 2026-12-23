// Behaviour tests for `plan-id`, one per scenario of the plan-id spec
// (openspec/changes/seal-the-plan/specs/plan-id/spec.md). They call the commands' API
// in-process, each in a fresh working directory: planid.Main with a fake GitHub API
// (internal/testsupport/githubapi), and, to make "a sealed plan", stage.Main's `plan-run` with
// the in-process fake gcloud and tofu (fakecli.InProcess), whose sealed-plan/ is copied into the
// next run's fetched/ and whose plan ID is read from its run page. They never compute a hash
// but to reseal a changed record (resealed, change sealed-untaint).
// planid.Main is given a fake git; onlyGit checks that it runs nothing else.
//
// This file holds the conventions of the spec (a valid check, a sealed plan, a valid open,
// refused) as helpers.
package planid_test

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// --- Running a command in-process (internal/testsupport/inproc) ---

// planIDCommand is `plan-id` with args, running programs through r.
func planIDCommand(r run.Runner, args []string) inproc.Entry {
	return func(dir string, env []string, stdout, stderr io.Writer) int {
		return planid.Main(r, dir, args, env, stdout, stderr)
	}
}

const (
	commit      = "aaaabbbbccccddddeeeeffff0000111122223333"
	tree        = "bbbbccccddddeeeeffff00001111222233334444"
	otherTree   = "2222333344445555666677778888999900001111"
	otherCommit = "1111222233334444555566667777888899990000"
	repo        = "tunnel49/tackler"
	ghToken     = "ghs_example"
	checkID     = "main:555:0123456789abcdef"
	usage       = "usage: plan-id check-run | plan-id open <dir>"
)

// treeIs answers git's read of the checkout's tree.
func treeIs(sha string) fakecli.Rule {
	return fakecli.Exact(fakecli.Answer{Stdout: sha + "\n"}, "git", "rev-parse", "--verify", "HEAD^{tree}")
}

// noTree is git failing to read it.
var noTree = fakecli.Prefix(fakecli.Answer{Stderr: "fatal: not a git repository\n", Exit: 128}, "git")

// gitCheckout is a fake git in Apply's checkout: it answers with git, by default the tree.
func gitCheckout(t *testing.T, git *fakecli.Rule) *fakecli.Fake {
	fake := fakecli.InProcess(t)
	if git == nil {
		r := treeIs(tree)
		git = &r
	}
	fake.Answer(t, *git)
	return fake
}

// acceptableRun is run 555 of the repository as the spec's conventions describe it.
func acceptableRun() githubapi.Run {
	return githubapi.Run{
		ID:         555,
		Path:       ".github/workflows/plan.yaml",
		HeadBranch: "main",
		HeadSHA:    commit,
		HeadTree:   tree,
		Event:      "push",
		Status:     "completed",
		Conclusion: "success",
	}
}

// --- A valid check ---

// check describes one `plan-id check-run`: a valid check unless changed.
type check struct {
	args   []string // default: check-run
	planID *string  // default: checkID
	run    *githubapi.Run
	noRun  bool // GitHub has no run 555
	env    map[string]string
	unset  []string
	output string
	// fail makes the fake API answer every request with this status and body.
	failStatus int
	failBody   string
	git        *fakecli.Rule // git's answer; default: the tree
}

func ptr(s string) *string { return &s }

func rule(r fakecli.Rule) *fakecli.Rule { return &r }

// runCheck makes the check and returns its result and the fake API.
func runCheck(t *testing.T, c check) (inproc.Result, *githubapi.Server) {
	t.Helper()
	api := githubapi.New(t)
	if !c.noRun {
		r := acceptableRun()
		if c.run != nil {
			r = *c.run
		}
		api.SetRun(repo, r)
	}
	if c.failStatus != 0 {
		api.Fail(c.failStatus, c.failBody)
	}
	if c.args == nil {
		c.args = []string{"check-run"}
	}
	id := checkID
	if c.planID != nil {
		id = *c.planID
	}
	env := map[string]string{
		"PLAN_ID":           id,
		"GITHUB_REPOSITORY": repo,
		"GITHUB_API_URL":    api.URL(),
		"GITHUB_TOKEN":      ghToken,
	}
	for k, v := range c.env {
		env[k] = v
	}
	fake := gitCheckout(t, c.git)
	res := inproc.Invoke(t, inproc.Invocation{Env: env, Unset: c.unset, Output: c.output, Fake: fake}, planIDCommand(fake.Runner(), c.args))
	return res, api
}

// --- A sealed plan ---

const (
	seed     = "example-seed"
	bucket   = "example-state"
	provider = ".terraform/providers/registry.opentofu.org/hashicorp/google/6.0.0/linux_amd64/terraform-provider-google_v6.0.0"
	lockFile = ".terraform.lock.hcl"
	mainTF   = "# the stage's configuration, as checked out\n"
)

var stages = []string{"0-org-setup", "2-project-factory", "2-github"}

// generation is each stage's state generation: 170000000000000<n+1> for stage n, 1700000000000002
// for 2-project-factory (stage 1's, before stage 1 folded into stage 0).
var generation = map[string]string{"0-org-setup": "1700000000000001", "2-project-factory": "1700000000000002",
	"2-github": "1700000000000003"}

// moduleChange is a resource change in a module; module "" is outside any module.
type moduleChange struct {
	module string
	action string
}

func showJSON(changes []moduleChange) string {
	type ch struct {
		Actions []string `json:"actions"`
	}
	type rc struct {
		Address       string `json:"address"`
		ModuleAddress string `json:"module_address,omitempty"`
		Change        ch     `json:"change"`
	}
	doc := struct {
		FormatVersion   string `json:"format_version"`
		ResourceChanges []rc   `json:"resource_changes"`
	}{FormatVersion: "1.2", ResourceChanges: []rc{}}
	for i, c := range changes {
		addr := fmt.Sprintf("example_thing.t%d", i)
		if c.module != "" {
			addr = c.module + "." + addr
		}
		doc.ResourceChanges = append(doc.ResourceChanges, rc{Address: addr, ModuleAddress: c.module, Change: ch{[]string{c.action}}})
	}
	data, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// seal describes the `stage plan-run` that makes a sealed plan.
type seal struct {
	stage   string         // the stage with changes; default 2-project-factory
	changes []moduleChange // default: modules labels and repos
	// untaint, when set, are the objects to untaint in the stage (change sealed-untaint): the
	// run is given them, and the stage's state holds them tainted.
	untaint []string
}

// taintedState is a state, as `tofu state pull` prints it, holding the service
// google_cloud_run_v2_service.tackler and the label module.labels.github_label.this["tackler/bug"],
// both tainted.
const taintedState = `{"version": 4, "serial": 7, "lineage": "l", "outputs": {}, "resources": [
  {"mode": "managed", "type": "google_cloud_run_v2_service", "name": "tackler",
   "instances": [{"status": "tainted", "attributes": {"name": "tackler"}}]},
  {"module": "module.labels", "mode": "managed", "type": "github_label", "name": "this", "each": "map",
   "instances": [{"index_key": "tackler/bug", "status": "tainted", "attributes": {"name": "bug"}}]}
]}
`

// untaintRules answer for an untaint in s's stage: its state, then the untainted copy wherever
// the command makes it (tried after planRunRules).
func untaintRules(s seal) (first, last []fakecli.Rule) {
	if len(s.untaint) == 0 {
		return nil, nil
	}
	first = []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: taintedState}, "tofu", "state", "pull").In("tofu/" + s.stage)}
	plan := fakecli.Answer{Stdout: "No changes. Your infrastructure matches the configuration.\n", Files: map[string]string{"plan.tfplan": "saved plan of the untainted copy"}}
	if len(s.changes) > 0 {
		plan = fakecli.Answer{Stdout: "Plan: 1 to add, 0 to change, 0 to destroy.\n", Exit: 2, Files: map[string]string{"plan.tfplan": "saved plan of the untainted copy"}}
	}
	last = []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: "OpenTofu has been successfully initialized!\n"}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "state", "push"),
		fakecli.Prefix(plan, "tofu", "plan"),
	}
	return first, last
}

func short(stage string) string { return stage[strings.Index(stage, "-")+1:] }

// planRunRules answer as the fakes of a valid `stage plan-run` do (spec plan-run): each stage's
// read-only access, its state at its generation, the object stage 0 hands on,
// and OpenTofu, whose init leaves a dependency lock and a provider binary that name the stage.
func planRunRules(s seal) []fakecli.Rule {
	var rules []fakecli.Rule
	for n, st := range stages {
		account := "tackler-" + short(st) + "-ro@" + seed + ".iam.gserviceaccount.com"
		saved := map[string]string{"plan.tfplan": "saved plan of " + st}
		plan := fakecli.Answer{Stdout: "No changes. Your infrastructure matches the configuration.\n", Files: saved}
		if st == s.stage {
			plan = fakecli.Answer{Stdout: "Plan: 1 to add, 0 to change, 0 to destroy.\n", Exit: 2, Files: saved}
		}
		rules = append(rules,
			fakecli.Prefix(fakecli.Answer{Stdout: generation[st] + "\n"}, "gcloud", "storage", "objects", "describe", "gs://"+bucket+"/"+st+"/default.tfstate"),
			fakecli.Prefix(fakecli.Answer{Stdout: fmt.Sprintf("ya29.token-%d\n", n)}, "gcloud", "auth", "print-access-token", "--impersonate-service-account="+account),
			fakecli.Prefix(fakecli.Answer{Stdout: "OpenTofu has been successfully initialized!\n", Files: map[string]string{
				lockFile: "lock of " + st,
				provider: "provider binary of " + st,
			}}, "tofu", "init").In("tofu/"+st),
			fakecli.Prefix(plan, "tofu", "plan").In("tofu/"+st),
			fakecli.Prefix(fakecli.Answer{Stdout: showJSON(s.changes)}, "tofu", "show").In("tofu/"+st),
		)
	}
	return append(rules,
		treeIs(tree),
		// Stage 0 has handed on: the object exists in iac-outputs, t49-outabc (changes
		// stage-0-hands-on-units, project-factory-reads-iac-outputs).
		fakecli.Prefix(fakecli.Answer{Stdout: `[{"name": "example-state", "labels": {"tackler-role": "example-state"}}, {"name": "t49-outabc", "labels": {"tackler-role": "iac-outputs"}}]` + "\n"}, "gcloud", "storage", "buckets", "list"),
		fakecli.Prefix(fakecli.Answer{Stdout: "1700000000000009\n"}, "gcloud", "storage", "objects", "describe", "gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json"),
		fakecli.Prefix(fakecli.Answer{Stdout: ringListing()}, "gcloud", "kms", "keys", "list"),
		fakecli.Exact(fakecli.Answer{Stdout: "ya29.job-token\n"}, "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: PERMISSION_DENIED\n", Exit: 1}, "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(fakecli.Answer{Stdout: "principal://iam.googleapis.com/projects/123456789/locations/global/workloadIdentityPools/github/subject/repo:tunnel49/tackler:environment:plan\n"}, "gcloud", "auth", "list"),
	)
}

// keyring is the valid run's key ring (spec plan-run, design.md of plan-finds-keys-by-label,
// Decision 1).
const keyring = "projects/example-seed/locations/europe-north1/keyRings/example-ring"

// ringListing is the key ring's listing in a valid run: each stage's key and each App's,
// labelled tackler-role=state-<stage> or app-<role>.
func ringListing() string {
	var entries []string
	for n, st := range stages {
		entries = append(entries, fmt.Sprintf(`{"name": "%s/cryptoKeys/key-%d", "labels": {"managed-by": "tackler", "tackler-role": "state-%s"}}`, keyring, n, st))
	}
	for _, role := range []string{"readonly", "repos", "labels", "planning"} {
		entries = append(entries, fmt.Sprintf(`{"name": "%s/cryptoKeys/app-%s", "labels": {"managed-by": "tackler", "tackler-role": "app-%s"}}`, keyring, role, role))
	}
	return "[" + strings.Join(entries, ",") + "]"
}

// planIDBlock is how the run page shows a plan ID: the line `Plan ID:`, an empty line, and the
// ID alone in its own fenced code block (change plan-id-copy-and-apply-link).
var planIDBlock = regexp.MustCompile("(?m)^Plan ID:\n\n```\n([^\\s:]+:[0-9]+:[0-9a-f]{16})\n```$")

// sealedPlan runs a valid `stage plan-run` with run number 555 at the commit and returns the
// directory sealed-plan/ it left and its plan ID, as its run page shows it.
func sealedPlan(t *testing.T, s seal) (dir, id string) {
	t.Helper()
	if s.stage == "" {
		s.stage = "2-project-factory"
	}
	if s.changes == nil {
		s.changes = []moduleChange{{"module.repos", "create"}, {"module.labels", "update"}}
	}
	env := map[string]string{
		"SEED_PROJECT":  seed,
		"STATE_BUCKET":  bucket,
		"KEYRING":       keyring,
		"GITHUB_RUN_ID": "555",
		// The repository's address (change plan-id-copy-and-apply-link).
		"GITHUB_SERVER_URL": "https://github.com",
		"GITHUB_REPOSITORY": "tunnel49/tackler",
		"GITHUB_REF":        "refs/heads/main",
	}
	if len(s.untaint) > 0 {
		env["UNTAINT_STAGE"] = s.stage
		env["UNTAINT"] = strings.Join(s.untaint, " ")
	}
	first, last := untaintRules(s)
	fake := fakecli.InProcess(t)
	fake.Answer(t, first...)
	fake.Answer(t, planRunRules(s)...)
	fake.Answer(t, last...)
	// Stage 2's Apps have no files here, so it leaves out every module, whose reasons link to the
	// sign-in page: its address comes from the sign-in App's manifest (change manual-steps-issue).
	files := map[string]string{"config/github/apps/signin.json": `{"name":"t49-tackler-signin","callback_urls":["https://signin.example/callback"]}`}
	for _, st := range []string{"0-org-setup", "2-project-factory", "2-github"} {
		_, name, _ := strings.Cut(st, "-")
		files["tofu/"+st+"/state-place.json"] = `{"bucket": "example-state", "prefix": "` + st + `", "accounts": "tackler-` + name + `"}`
	}
	res := inproc.Invoke(t, inproc.Invocation{Env: env, Dirs: []string{"tofu/0-org-setup", "tofu/2-project-factory", "tofu/2-github"}, Files: files, Fake: fake},
		func(dir string, env []string, stdout, stderr io.Writer) int {
			return stage.Main(fake.Runner(), "", dir, []string{"plan-run"}, env, stdout, stderr)
		})
	if res.Code != 0 {
		t.Fatalf("making a sealed plan: stage plan-run exited %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	var ids []string
	for _, m := range planIDBlock.FindAllStringSubmatch(res.Summary, -1) {
		ids = append(ids, m[1])
	}
	if len(ids) != 1 {
		t.Fatalf("making a sealed plan: the run page of stage plan-run shows %d plan IDs, want 1\nsummary:\n%s", len(ids), res.Summary)
	}
	if !res.Exists("sealed-plan") {
		t.Fatalf("making a sealed plan: stage plan-run left no sealed-plan/")
	}
	return res.Path("sealed-plan"), ids[0]
}

// copyTree copies the regular files under src to dst with their bytes, as an artifact download
// would (modes are not kept).
func copyTree(t testing.TB, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copying %s: %v", src, err)
	}
}

// --- A valid open ---

// open describes one `plan-id open fetched`: a valid open unless changed.
type open struct {
	seal   seal
	args   []string               // default: open fetched
	planID func(id string) string // changes the sealed plan's ID; default: as is
	env    map[string]string
	unset  []string
	output string
	git    *fakecli.Rule // git's answer; default: the tree
	// files replace the checkout (default: tofu/2-project-factory/main.tf).
	files map[string]string
	// change changes the copy of the sealed plan in fetched/ (dir is the working directory).
	change func(t testing.TB, dir string)
	// noFetched leaves fetched/ out; emptyFetched makes it empty.
	noFetched, emptyFetched bool
}

// opened is a valid open's result, with what it was made from.
type opened struct {
	inproc.Result
	sealed string // the sealed-plan/ that was copied
	id     string // its plan ID
	before map[string]string
	api    *githubapi.Server
}

func runOpen(t *testing.T, o open) opened {
	t.Helper()
	sealed, id := sealedPlan(t, o.seal)
	return runOpenOf(t, o, sealed, id)
}

func runOpenOf(t *testing.T, o open, sealed, id string) opened {
	t.Helper()
	if o.args == nil {
		o.args = []string{"open", "fetched"}
	}
	if o.files == nil {
		o.files = map[string]string{"tofu/2-project-factory/main.tf": mainTF}
	}
	planID := id
	if o.planID != nil {
		planID = o.planID(id)
	}
	api := githubapi.New(t)
	api.SetRun(repo, acceptableRun())
	env := map[string]string{
		"PLAN_ID":           planID,
		"GITHUB_REPOSITORY": repo,
		"GITHUB_API_URL":    api.URL(),
		"GITHUB_TOKEN":      ghToken,
	}
	for k, v := range o.env {
		env[k] = v
	}
	fake := gitCheckout(t, o.git)
	res := inproc.Invoke(t, inproc.Invocation{
		Env:    env,
		Unset:  o.unset,
		Files:  o.files,
		Output: o.output,
		Prepare: func(t testing.TB, dir string) {
			fetched := filepath.Join(dir, "fetched")
			switch {
			case o.noFetched:
				return
			case o.emptyFetched:
				if err := os.Mkdir(fetched, 0o755); err != nil {
					t.Fatal(err)
				}
				return
			}
			copyTree(t, sealed, fetched)
			if o.change != nil {
				o.change(t, dir)
			}
		},
		Fake: fake,
	}, planIDCommand(fake.Runner(), o.args))
	return opened{Result: res, sealed: sealed, id: id, before: o.files, api: api}
}

// --- Outcomes ---

// listFiles lists the files (anything not a directory) under dir, relative and
// slash-separated, sorted; nil when dir doesn't exist.
func listFiles(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("listing %s: %v", dir, err)
	}
	sort.Strings(out)
	return out
}

func errorLines(stderr string) []string {
	var out []string
	for _, l := range strings.Split(stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			out = append(out, l)
		}
	}
	return out
}

// refused checks "Refused" as the spec's conventions define it and returns the ::error:: line:
// exit code 1, one ::error:: line on stderr, GITHUB_OUTPUT as it was (initial), and tofu/ as
// it was (checkout: path -> content; nil for no tofu/ at all).
func refused(t *testing.T, res inproc.Result, initial string, checkout map[string]string) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (refused)\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	if res.Output != initial {
		t.Errorf("GITHUB_OUTPUT = %q, want it unchanged (%q)", res.Output, initial)
	}
	tofuAsItWas(t, res, checkout)
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}

// tofuAsItWas checks that tofu/ holds exactly the checkout's files, unchanged.
func tofuAsItWas(t *testing.T, res inproc.Result, checkout map[string]string) {
	t.Helper()
	var want []string
	for p := range checkout {
		if strings.HasPrefix(p, "tofu/") {
			want = append(want, strings.TrimPrefix(p, "tofu/"))
		}
	}
	sort.Strings(want)
	got := listFiles(t, res.Path("tofu"))
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("tofu/ holds %q, want only %q", got, want)
	}
	for p, content := range checkout {
		if data, err := os.ReadFile(res.Path(p)); err == nil && string(data) != content {
			t.Errorf("%s changed: %q, want %q", p, data, content)
		}
	}
}

func mentions(t *testing.T, msg string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(msg, p) {
			t.Errorf("message %q does not contain %q", msg, p)
		}
	}
}

func noRequest(t *testing.T, api *githubapi.Server) {
	t.Helper()
	for _, r := range api.Requests() {
		t.Errorf("request made to GitHub: %s %s", r.Method, r.Path)
	}
}

// onlyGit checks that plan-id ran no program but git, once.
func onlyGit(t *testing.T, res inproc.Result) {
	t.Helper()
	if len(res.Calls) != 1 || res.Calls[0].Program != "git" {
		t.Errorf("programs run: %+v, want git once", res.Calls)
	}
}

// outputLines are the lines of a results file, without the trailing newline.
func outputLines(s string) []string {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// sameLines checks that text holds exactly the given lines (in any order).
func sameLines(t *testing.T, name, text string, want ...string) {
	t.Helper()
	got := outputLines(text)
	g := append([]string(nil), got...)
	w := append([]string(nil), want...)
	sort.Strings(g)
	sort.Strings(w)
	if strings.Join(g, "\n") != strings.Join(w, "\n") {
		t.Errorf("%s holds lines %q, want exactly %q", name, got, want)
	}
}

func succeeded(t *testing.T, res inproc.Result) {
	t.Helper()
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
}
