// Behaviour tests for `plan-id`, one per scenario of the plan-id spec
// (openspec/changes/seal-the-plan/specs/plan-id/spec.md). They call the commands' API
// in-process, each in a fresh working directory: planid.Main with a fake GitHub API
// (internal/testsupport/githubapi), and, to make "a sealed plan", stage.Main's `plan-run` with
// the in-process fake gcloud and tofu (fakecli.InProcess), whose sealed-plan/ is copied into the
// next run's fetched/ and whose plan ID is read from its run page. They never compute a hash.
// planid.Main is given no runner; noProgram checks that its package can't start a program.
//
// This file holds the conventions of the spec (a valid check, a sealed plan, a valid open,
// refused) as helpers.
package planid_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// --- Running a command in-process ---

// invocation describes one call of a command's entry point.
type invocation struct {
	// env is the whole environment besides GITHUB_OUTPUT and GITHUB_STEP_SUMMARY (temporary
	// files outside the working directory), which an entry here replaces; unset removes any.
	env   map[string]string
	unset []string
	// dirs and files are made in the working directory first (relative paths).
	dirs  []string
	files map[string]string
	// output and summary are the initial contents of GITHUB_OUTPUT and GITHUB_STEP_SUMMARY.
	output, summary string
	// prepare, when set, is called with the working directory after dirs and files are made.
	prepare func(t testing.TB, dir string)
}

// result is what a call left.
type result struct {
	Code            int
	Stdout, Stderr  string
	Output, Summary string // GITHUB_OUTPUT's and GITHUB_STEP_SUMMARY's contents afterwards
	Calls           []fakecli.Call
	Dir             string // the working directory
}

// Path is the absolute path of rel inside the working directory.
func (r result) Path(rel string) string { return filepath.Join(r.Dir, filepath.FromSlash(rel)) }

// Exists reports whether rel exists in the working directory.
func (r result) Exists(rel string) bool {
	_, err := os.Stat(r.Path(rel))
	return err == nil
}

// entry is a command's entry point, bound to everything but its working directory,
// environment and streams.
type entry func(dir string, env []string, stdout, stderr io.Writer) int

// invoke makes a fresh working directory and calls main in it.
func invoke(t testing.TB, inv invocation, main entry) result {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	work, results := filepath.Join(root, "work"), filepath.Join(root, "results")
	for _, d := range append([]string{work, results}, inv.dirs...) {
		if !filepath.IsAbs(d) {
			d = filepath.Join(work, filepath.FromSlash(d))
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range inv.files {
		path := filepath.Join(work, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if inv.prepare != nil {
		inv.prepare(t, work)
	}
	output, summary := filepath.Join(results, "github-output"), filepath.Join(results, "github-step-summary")
	for path, content := range map[string]string{output: inv.output, summary: inv.summary} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"GITHUB_OUTPUT": output, "GITHUB_STEP_SUMMARY": summary}
	for k, v := range inv.env {
		env[k] = v
	}
	for _, k := range inv.unset {
		delete(env, k)
	}
	var environ []string
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}
	var stdout, stderr bytes.Buffer
	code := main(work, environ, &stdout, &stderr)
	return result{Code: code, Stdout: stdout.String(), Stderr: stderr.String(),
		Output: readIfExists(t, output), Summary: readIfExists(t, summary), Dir: work}
}

func readIfExists(t testing.TB, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// planIDCommand is `plan-id` with args.
func planIDCommand(args []string) entry {
	return func(dir string, env []string, stdout, stderr io.Writer) int {
		return planid.Main(dir, args, env, stdout, stderr)
	}
}

const (
	commit      = "aaaabbbbccccddddeeeeffff0000111122223333"
	otherCommit = "1111222233334444555566667777888899990000"
	repo        = "tunnel49/tackler"
	ghToken     = "ghs_example"
	checkID     = "555-0123456789abcdef"
	usage       = "usage: plan-id check-run | plan-id open <dir>"
)

// acceptableRun is run 555 of the repository as the spec's conventions describe it.
func acceptableRun() githubapi.Run {
	return githubapi.Run{
		ID:         555,
		Path:       ".github/workflows/plan.yaml",
		HeadBranch: "main",
		HeadSHA:    commit,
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
}

func ptr(s string) *string { return &s }

// runCheck makes the check and returns its result and the fake API.
func runCheck(t *testing.T, c check) (result, *githubapi.Server) {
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
		"GITHUB_SHA":        commit,
		"GITHUB_API_URL":    api.URL(),
		"GITHUB_TOKEN":      ghToken,
	}
	for k, v := range c.env {
		env[k] = v
	}
	res := invoke(t, invocation{env: env, unset: c.unset, output: c.output}, planIDCommand(c.args))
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

var stages = []string{"0-bootstrap", "1-resman", "2-workloads"}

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
	stage   string         // the stage with changes; default 1-resman
	changes []moduleChange // default: modules labels and repos
}

func short(stage string) string { return stage[strings.Index(stage, "-")+1:] }

// planRunRules answer as the fakes of a valid `stage plan-run` do (spec plan-run): each stage's
// read-only access, its state at generation 170000000000000<n+1>, the object stage 0 hands on,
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
			fakecli.Prefix(fakecli.Answer{Stdout: fmt.Sprintf("170000000000000%d\n", n+1)}, "gcloud", "storage", "objects", "describe", "gs://"+bucket+"/"+st+"/default.tfstate"),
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
		// Stage 0 has handed on: the object exists (change stage-0-hands-on-units).
		fakecli.Prefix(fakecli.Answer{Stdout: "1700000000000009\n"}, "gcloud", "storage", "objects", "describe", "gs://"+bucket+"/outputs/0-bootstrap.json"),
		// Stage 1 has handed on: the object exists (change stage-2-unit-projects).
		fakecli.Prefix(fakecli.Answer{Stdout: "1700000000000010\n"}, "gcloud", "storage", "objects", "describe", "gs://"+bucket+"/outputs/1-resman.json"),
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

var planIDLine = regexp.MustCompile("^Plan ID: `([0-9]+-[0-9a-f]{16})`$")

// sealedPlan runs a valid `stage plan-run` with run number 555 at the commit and returns the
// directory sealed-plan/ it left and its plan ID, as its run page shows it.
func sealedPlan(t *testing.T, s seal) (dir, id string) {
	t.Helper()
	if s.stage == "" {
		s.stage = "1-resman"
	}
	if s.changes == nil {
		s.changes = []moduleChange{{"module.repos", "create"}, {"module.labels", "update"}}
	}
	env := map[string]string{
		"SEED_PROJECT":  seed,
		"STATE_BUCKET":  bucket,
		"KEYRING":       keyring,
		"GITHUB_RUN_ID": "555",
		"GITHUB_SHA":    commit,
	}
	fake := fakecli.InProcess(t)
	fake.Answer(t, planRunRules(s)...)
	res := invoke(t, invocation{env: env, dirs: []string{"tofu/0-bootstrap", "tofu/1-resman", "tofu/2-workloads"}},
		func(dir string, env []string, stdout, stderr io.Writer) int {
			return stage.Main(fake.Runner(), dir, []string{"plan-run"}, env, stdout, stderr)
		})
	res.Calls = fake.Calls(t)
	if res.Code != 0 {
		t.Fatalf("making a sealed plan: stage plan-run exited %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	var ids []string
	for _, l := range strings.Split(res.Summary, "\n") {
		if m := planIDLine.FindStringSubmatch(l); m != nil {
			ids = append(ids, m[1])
		}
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
	// files replace the checkout (default: tofu/1-resman/main.tf).
	files map[string]string
	// change changes the copy of the sealed plan in fetched/ (dir is the working directory).
	change func(t testing.TB, dir string)
	// noFetched leaves fetched/ out; emptyFetched makes it empty.
	noFetched, emptyFetched bool
}

// opened is a valid open's result, with what it was made from.
type opened struct {
	result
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
		o.files = map[string]string{"tofu/1-resman/main.tf": mainTF}
	}
	planID := id
	if o.planID != nil {
		planID = o.planID(id)
	}
	api := githubapi.New(t)
	api.SetRun(repo, acceptableRun())
	env := map[string]string{
		"PLAN_ID":           planID,
		"GITHUB_SHA":        commit,
		"GITHUB_REPOSITORY": repo,
		"GITHUB_API_URL":    api.URL(),
		"GITHUB_TOKEN":      ghToken,
	}
	for k, v := range o.env {
		env[k] = v
	}
	res := invoke(t, invocation{
		env:    env,
		unset:  o.unset,
		files:  o.files,
		output: o.output,
		prepare: func(t testing.TB, dir string) {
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
	}, planIDCommand(o.args))
	return opened{result: res, sealed: sealed, id: id, before: o.files, api: api}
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
func refused(t *testing.T, res result, initial string, checkout map[string]string) string {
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
func tofuAsItWas(t *testing.T, res result, checkout map[string]string) {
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

// noProgram checks that plan-id ran no program: planid.Main takes no runner, and its package
// can't start a program any other way (no os/exec, syscall or Tackler package among its
// imports, no os.StartProcess).
func noProgram(t *testing.T, res result) {
	t.Helper()
	for _, c := range res.Calls {
		t.Errorf("program run: %s", c.Line())
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "internal", "planid", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("internal/planid's source: %v %v", files, err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if path == "os/exec" || path == "syscall" || strings.HasPrefix(path, "github.com/tunnel49/tackler/") {
				t.Errorf("a program could be run: %s imports %s", filepath.Base(name), path)
			}
		}
		if bytes.Contains(src, []byte("os.StartProcess")) {
			t.Errorf("a program could be run: %s calls os.StartProcess", filepath.Base(name))
		}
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

func succeeded(t *testing.T, res result) {
	t.Helper()
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
}
