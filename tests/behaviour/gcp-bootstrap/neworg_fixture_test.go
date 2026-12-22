package gcpbootstrap_test

// The fixture of the new-organization run (change
// bootstrap-runs-stage-0, design.md Decisions 2 to 11). Each run gets:
//
//   - a fixture clone as its working directory: the repository's own tofu/0-org-setup/ and
//     config/, tofu/2-project-factory/ with its state place only, and .github/actions/install-toolchain/action.yaml with
//     TOFU_SHA256 replaced by the SHA-256 of the stand-in release (Decision 3, 11);
//   - HOME, a temporary directory that a test may share between runs (a stopped run picked up
//     by running it again);
//   - bootstrap.Main called in this process with fakecli's in-process runner (fixtureRunner),
//     whose gcloud answers the reads of Decisions 2, 4, 8 and 9;
//   - a stand-in release archive (fakecli's TofuArchive), served by an httptest server named by
//     TACKLER_TOFU_RELEASES; the runner answers the tofu the program extracts from it as the
//     fake tofu, and notes any other tofu it is asked to run.
//
// gcloud answers are what `--format=value(...)` prints (one name per line, nothing when there
// is none), except the pool, which is JSON; tofu answers write the local state on apply where
// Decision 6 puts it (the work directory, three levels above code/tofu/0-org-setup/).

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	cmdrun "github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// Values of the new organization (the spec's own example where it gives one).
const (
	newSeed   = "t49-abc123"
	newNumber = "123456789012"
	otherSeed = "t49-def456"
	// orgState and stageState are the buckets stage 0 labels tackler-role=iac-org-state and
	// iac-stage-state, whose names it picks.
	orgState   = "t49-orgsta"
	stageState = "t49-stgsta"
	repoID     = "900000000001"
	ownerID    = "900000000002"
	// alertEmail is ALERT_EMAIL, the essential contacts' address.
	alertEmail  = "alerts@example.com"
	newRepo     = "example/tackler"
	accessToken = "ya29.fake-operator-access-token"
	planMarker  = "Plan: 23 to add, 0 to change, 0 to destroy."
	orgID       = "100000000001"
	billing     = "AAAAAA-BBBBBB-CCCCCC"
	location    = "europe-north1"
	// bucket is the state bucket of an organization that already has Tackler's objects.
	bucket      = "t49-tackler-state-aaaaaa"
	applyMarker = "Apply complete! Resources: 23 added, 0 changed, 0 destroyed."
)

// tofuArchive is the stand-in OpenTofu release packed by fakecli, with its SHA-256 in hex: a
// .tar.gz holding `tofu` (fakecli.StandInTofu) at its root, as tofu_<version>_linux_amd64.tar.gz
// does. The program runs the tofu it extracts through the runner it is given, which answers
// it as fake's tofu.
func tofuArchive(t *testing.T) ([]byte, string) {
	t.Helper()
	return fakecli.TofuArchive(t)
}

// pinnedVersion is TOFU_VERSION in the repository's install-toolchain action.
func pinnedVersion(t *testing.T) string {
	t.Helper()
	data := readRepo(t, ".github/actions/install-toolchain/action.yaml")
	m := regexp.MustCompile(`TOFU_VERSION:\s*"?([0-9][0-9.]*)"?`).FindStringSubmatch(data)
	if m == nil {
		t.Fatal("no TOFU_VERSION in .github/actions/install-toolchain/action.yaml")
	}
	return m[1]
}

// releasePath is where the pinned release lives under the releases base (Decision 3).
func releasePath(version string) string {
	return "/v" + version + "/tofu_" + version + "_linux_amd64.tar.gz"
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func readRepo(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// copyTree copies the repository's directory or file rel into dst/rel, without .terraform/.
func copyTree(t testing.TB, root, rel, dst string) {
	t.Helper()
	src := filepath.Join(root, filepath.FromSlash(rel))
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".terraform" {
			return filepath.SkipDir
		}
		r, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, r)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copying %s: %v", rel, err)
	}
}

// prepareClone makes dir a clone of this repository as the program needs it, pinning sum.
func prepareClone(root, sum string) func(t testing.TB, dir string) {
	return func(t testing.TB, dir string) {
		t.Helper()
		copyTree(t, root, "tofu/0-org-setup", dir)
		copyTree(t, root, "config", dir)
		copyTree(t, root, "tofu/2-project-factory/state-place.json", dir)
		copyTree(t, root, "tofu/2-github/state-place.json", dir)
		action := ".github/actions/install-toolchain/action.yaml"
		data, err := os.ReadFile(filepath.Join(root, action))
		if err != nil {
			t.Fatal(err)
		}
		re := regexp.MustCompile(`(TOFU_SHA256:\s*)[0-9a-f]{64}`)
		if !re.Match(data) {
			t.Fatalf("no TOFU_SHA256 in %s", action)
		}
		data = re.ReplaceAll(data, []byte("${1}"+sum))
		target := filepath.Join(dir, filepath.FromSlash(action))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// found is what the seed project already holds before a new-organization run.
type found struct {
	bucket, pool, poolDeleted, accounts bool
}

// fromMain is an organization set up from main, or the objects a run of its own created.
var fromMain = found{bucket: true, pool: true, accounts: true}

// stopAt is the step at which the fake tofu fails.
type stopAt int

const (
	stopNone     stopAt = iota
	stopApply           // the apply fails (having written a local state, as OpenTofu does)
	stopMove            // `tofu init -migrate-state` fails (Decision 8, step 4)
	stopReadBack        // `tofu state list` with the state key fails (step 5)
)

// inBucket is whether stage 0's state is in the bucket.
type inBucket int

const (
	// movedByThisRun: found (a fresh run looks only after its own move, Decision 8 step 5).
	movedByThisRun inBucket = iota
	// notInBucket: not found.
	notInBucket
	// alreadyInBucket: found (an earlier run moved it).
	alreadyInBucket
	// afterMove: not found until a `tofu init -migrate-state` call was made in this run, found
	// after (a stopped run picked up: looked for before the move and after it).
	afterMove
)

// newOrg describes one new-organization run.
type newOrg struct {
	// home is HOME; "" makes a fresh one. Share it to run again where a run stopped.
	home    string
	preview bool
	args    []string
	project string // PROJECT; "" is newSeed
	env     map[string]string
	unset   []string
	found   found
	// bucket is what gs://<orgState>/0-org-setup/default.tfstate is.
	bucket inBucket
	fail   stopAt
	// first are rules tried before the fixture's.
	first []fakecli.Rule
	// pin replaces the pinned SHA-256; serve replaces the served archive.
	pin   string
	serve []byte
	// plant are files written into the clone (path from its top -> content).
	plant map[string]string
	// lack are files left out of the clone.
	lack []string
}

// newRun is what a new-organization run gave.
type newRun struct {
	inproc.Result
	home string
	// downloads are the paths the release server was asked for.
	downloads []string
	// tofuNotFromRelease are the tofu programs the run ran that aren't the served release's.
	tofuNotFromRelease []string
}

// gcloudReads are the fake gcloud's answers for the new-organization run's reads.
func gcloudReads(r newOrg, project string) []fakecli.Rule {
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	var rules []fakecli.Rule
	rules = append(rules,
		fakecli.Prefix(ok(accessToken+"\n"), "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(ok(newNumber+"\n"), "gcloud", "projects", "describe"),
	)
	// Stage 0 makes the labelled buckets, so a preview of a new organization finds none.
	for label, name := range map[string]string{"iac-org-state": orgState, "iac-stage-state": stageState} {
		if r.preview && !r.found.bucket {
			name = ""
		}
		rules = append(rules, fakecli.Prefix(ok(name+"\n"), "gcloud", "storage", "buckets", "list", "--project="+project, "--filter=labels.tackler-role="+label))
	}
	if r.found.bucket {
		rules = append(rules, fakecli.Prefix(ok(bucket+"\n"), "gcloud", "storage", "buckets", "list"))
	} else {
		rules = append(rules, fakecli.Prefix(ok(""), "gcloud", "storage", "buckets", "list"))
	}
	poolName := "projects/" + newNumber + "/locations/global/workloadIdentityPools/github"
	switch {
	case r.found.poolDeleted:
		rules = append(rules, fakecli.Prefix(ok(`{"name": "`+poolName+`", "state": "DELETED"}`+"\n"),
			"gcloud", "iam", "workload-identity-pools", "describe"))
	case r.found.pool:
		rules = append(rules, fakecli.Prefix(ok(`{"name": "`+poolName+`", "state": "ACTIVE"}`+"\n"),
			"gcloud", "iam", "workload-identity-pools", "describe"))
	default:
		rules = append(rules, fakecli.Prefix(fakecli.Answer{
			Stderr: "ERROR: (gcloud.iam.workload-identity-pools.describe) NOT_FOUND: Requested entity was not found.\n",
			Exit:   1,
		}, "gcloud", "iam", "workload-identity-pools", "describe"))
	}
	if r.found.accounts {
		var emails []string
		for _, n := range []string{"bootstrap", "resman", "workloads"} {
			for _, k := range []string{"ro", "rw"} {
				emails = append(emails, "tackler-"+n+"-"+k+"@"+project+".iam.gserviceaccount.com")
			}
		}
		rules = append(rules, fakecli.Prefix(ok(strings.Join(emails, "\n")+"\n"), "gcloud", "iam", "service-accounts", "list"))
	} else {
		rules = append(rules, fakecli.Prefix(ok(""), "gcloud", "iam", "service-accounts", "list"))
	}
	stateFound := ok(`{"name": "0-org-setup/default.tfstate", "size": 4096}` + "\n")
	notFound := fakecli.Answer{
		Stderr: "ERROR: (gcloud.storage.objects.describe) gs://bucket/0-org-setup/default.tfstate not found: 404.\n",
		Exit:   1,
	}
	// The other stages' states are not in the bucket unless a test's first rules say so (the
	// gcloud wrapper looks them up from stageObjectsDir).
	rules = append(rules, fakecli.Prefix(fakecli.Answer{
		Stderr: "ERROR: (gcloud.storage.objects.describe) gs://bucket/<stage>/default.tfstate not found: 404.\n",
		Exit:   1,
	}, "gcloud", "storage", "objects", "describe").In(stageObjectsDir))
	switch r.bucket {
	case afterMove:
		rules = append(rules,
			fakecli.Prefix(stateFound, "gcloud", "storage", "objects", "describe").In(afterMoveDir),
			fakecli.Prefix(notFound, "gcloud", "storage", "objects", "describe"))
	case notInBucket:
		rules = append(rules, fakecli.Prefix(notFound, "gcloud", "storage", "objects", "describe"))
	default:
		rules = append(rules, fakecli.Prefix(stateFound, "gcloud", "storage", "objects", "describe"))
	}
	return rules
}

// encryptedState is what the fake apply leaves as the local state: an encrypted state file.
const encryptedState = `{"serial":1,"lineage":"00000000-0000-0000-0000-000000000000","meta":{"key_provider.pbkdf2.bootstrap":"eyJzYWx0Ijoi"},"encrypted_data":"c3RhbmQtaW4=","encryption_version":"v0"}` + "\n"

// planText is the fake plan's output.
const planText = "OpenTofu will perform the following actions:\n\n" +
	"  # google_storage_bucket.state will be created\n" +
	"  + resource \"google_storage_bucket\" \"state\" {}\n\n" + planMarker + "\n"

// stage0Dir is where the run's copy of stage 0's code ends: only an apply there writes the
// local state.
const stage0Dir = "code/tofu/0-org-setup"

// tofuRules are the fake tofu's answers: r's failure, then success for every step.
func tofuRules(r newOrg) []fakecli.Rule {
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	// The local state, where Decision 6 puts it, relative to code/tofu/0-org-setup/.
	state := map[string]string{"../../../terraform.tfstate": encryptedState}
	var rules []fakecli.Rule
	switch r.fail {
	case stopApply:
		rules = append(rules, fakecli.Prefix(fakecli.Answer{
			Stderr: "Error: Error creating KeyRing: googleapi: Error 403: permission denied (apply refused)\n",
			Exit:   1,
			Files:  state,
		}, "tofu", "apply").In(stage0Dir))
	case stopMove:
		rules = append(rules, fakecli.Prefix(fakecli.Answer{
			Stderr: "Error: Error copying state to the new backend: permission denied (move refused)\n",
			Exit:   1,
		}, "tofu", "init", "-input=false", "-no-color", "-migrate-state"))
	case stopReadBack:
		rules = append(rules, fakecli.Prefix(fakecli.Answer{
			Stderr: "Error: decrypting the state: permission denied (read-back refused)\n",
			Exit:   1,
		}, "tofu", "state", "list"))
	}
	rules = append(rules,
		fakecli.Prefix(ok("OpenTofu has been successfully initialized!\n"), "tofu", "init"),
		fakecli.Prefix(ok(planText), "tofu", "plan"),
		fakecli.Prefix(ok(planText), "tofu", "show"),
		fakecli.Prefix(fakecli.Answer{Stdout: applyMarker + "\n", Files: state}, "tofu", "apply").In(stage0Dir),
		// A started state of another stage holds no resource; stage 0's state holds its own.
		fakecli.Prefix(ok(""), "tofu", "state", "list").In("2-project-factory"),
		fakecli.Prefix(ok(""), "tofu", "state", "list").In("2-github"),
		fakecli.Prefix(ok("google_storage_bucket.state\ngoogle_kms_key_ring.tackler\n"), "tofu", "state", "list"),
		fakecli.Prefix(ok("OpenTofu v1.13.11\non linux_amd64\n"), "tofu", "version"),
		// Any other tofu call (mechanics the specs leave open) succeeds quietly.
		fakecli.Prefix(ok(""), "tofu"),
	)
	return rules
}

// afterMoveDir is the working directory in which the fixture's runner runs the fake gcloud
// once a move was made, so that a rule .In(afterMoveDir) answers.
const afterMoveDir = "after-move"

// stageObjectsDir is the working directory in which the fixture's runner runs the fake gcloud to
// look up any state but stage 0's at its place, so that a rule .In(stageObjectsDir)
// answers for the objects of a bucket whose name the run draws.
const stageObjectsDir = "stage-objects"

// fixtureRunner is the runner the fixture gives bootstrap.Main: fake's Runner, which also
// notes every tofu it is asked to run that isn't the served release's (StandInTofu), and,
// when objectDirs is set, runs gcloud's `storage objects describe` of another stage's state
// from stageObjectsDir and that of stage 0's from afterMoveDir once fake has recorded a
// `-migrate-state` call.
type fixtureRunner struct {
	t           testing.TB
	fake        *fakecli.Fake
	objectDirs  bool
	moved, rest string

	mu sync.Mutex
	// notFromRelease are the tofu programs run that aren't the served release's tofu.
	notFromRelease []string
}

func newFixtureRunner(t *testing.T, fake *fakecli.Fake, objectDirs bool) *fixtureRunner {
	t.Helper()
	f := &fixtureRunner{t: t, fake: fake, objectDirs: objectDirs}
	if objectDirs {
		f.moved = filepath.Join(t.TempDir(), afterMoveDir)
		f.rest = filepath.Join(t.TempDir(), stageObjectsDir)
		for _, d := range []string{f.moved, f.rest} {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return f
}

func (f *fixtureRunner) Run(c cmdrun.Command) (cmdrun.Result, error) {
	if filepath.Base(c.Name) == "tofu" {
		if data, err := os.ReadFile(c.Name); err != nil || string(data) != fakecli.StandInTofu {
			f.mu.Lock()
			f.notFromRelease = append(f.notFromRelease, c.Name)
			f.mu.Unlock()
		}
	}
	if f.objectDirs && c.Name == "gcloud" && len(c.Args) > 3 && c.Args[0] == "storage" && c.Args[1] == "objects" && c.Args[2] == "describe" {
		if c.Args[3] == stageObject(orgState, "0-org-setup") {
			if f.migrated() {
				c.Dir = f.moved
			}
		} else {
			c.Dir = f.rest
		}
	}
	return f.fake.Runner().Run(c)
}

// migrated reports whether fake has recorded a call with a -migrate-state argument.
func (f *fixtureRunner) migrated() bool {
	for _, call := range f.fake.Calls(f.t) {
		for _, a := range call.Args {
			if strings.Contains(a, "-migrate-state") {
				return true
			}
		}
	}
	return false
}

// tofuNotFromRelease are the tofu programs run that aren't the served release's tofu.
func (f *fixtureRunner) tofuNotFromRelease() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.notFromRelease...)
}

// runNew runs bootstrap.Main in this process as the new-organization run (no argument unless
// r.args).
func runNew(t *testing.T, r newOrg) newRun {
	t.Helper()
	root := repoRoot(t)
	version := pinnedVersion(t)
	fake := fakecli.InProcess(t)
	archive, sum := tofuArchive(t)
	if r.pin != "" {
		sum = r.pin
	}
	served := archive
	if r.serve != nil {
		served = r.serve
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
		w.Write(served)
	}))
	defer srv.Close()

	home := r.home
	if home == "" {
		home = t.TempDir()
	}
	project := r.project
	if project == "" {
		project = newSeed
	}
	fake.Answer(t, r.first...)
	fake.Answer(t, gcloudReads(r, project)...)
	fake.Answer(t, tofuRules(r)...)

	env := map[string]string{
		"PROJECT":               project,
		"ORG":                   orgID,
		"BILLING":               billing,
		"REPO":                  newRepo,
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
	runner := newFixtureRunner(t, fake, true)
	res := inproc.Invoke(t, inproc.Invocation{
		Env:   env,
		Unset: append([]string{"GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"}, r.unset...),
		Prepare: func(t testing.TB, dir string) {
			prepareClone(root, sum)(t, dir)
			for _, rel := range r.lack {
				if err := os.Remove(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
					t.Fatal(err)
				}
			}
			for rel, content := range r.plant {
				p := filepath.Join(dir, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		},
		Fake: fake,
	}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return bootstrap.Main(runner, dir, r.args, env, stdout, stderr)
	})
	mu.Lock()
	defer mu.Unlock()
	return newRun{Result: res, home: home, downloads: append([]string(nil), downloads...), tofuNotFromRelease: runner.tofuNotFromRelease()}
}

// Calls of one program.
func callsOf(res newRun, program string) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range res.Calls {
		if c.Program == program {
			out = append(out, c)
		}
	}
	return out
}

// hasArg reports whether c has an argument equal to a or starting with a+"=".
func hasArg(c fakecli.Call, a string) bool {
	for _, x := range c.Args {
		if x == a || strings.HasPrefix(x, a+"=") {
			return true
		}
	}
	return false
}

// argValue is the value of the flag name (-name=value or -name value).
func argValue(c fakecli.Call, name string) (string, bool) {
	for i, x := range c.Args {
		if v, ok := strings.CutPrefix(x, name+"="); ok {
			return v, true
		}
		if x == name && i+1 < len(c.Args) {
			return c.Args[i+1], true
		}
	}
	return "", false
}

func isMove(c fakecli.Call) bool  { return c.Program == "tofu" && hasArg(c, "-migrate-state") }
func isApply(c fakecli.Call) bool { return c.Is("tofu", "apply") }
func isPlan(c fakecli.Call) bool  { return c.Is("tofu", "plan") }

// firstCall is the first call of res that matches, and its index (-1 if none).
func firstCall(res newRun, match func(fakecli.Call) bool) (fakecli.Call, int) {
	for i, c := range res.Calls {
		if match(c) {
			return c, i
		}
	}
	return fakecli.Call{}, -1
}

func noTofu(t *testing.T, res newRun) {
	t.Helper()
	for _, c := range callsOf(res, "tofu") {
		t.Errorf("a tofu call was made: %s", c.Line())
	}
}

func noCalls(t *testing.T, res newRun) {
	t.Helper()
	for _, c := range res.Calls {
		t.Errorf("a program was run: %s", c.Line())
	}
}

func noDownload(t *testing.T, res newRun) {
	t.Helper()
	for _, d := range res.downloads {
		t.Errorf("downloaded %s", d)
	}
}

func noApplyNoMove(t *testing.T, res newRun) { t.Helper(); noApplyNoMoveIn(t, res, "") }

// noApplyNoMoveIn checks only the calls made in a working directory ending with dir ("" is
// any): noApplyNoMoveIn(t, res, stage0Dir) is about stage 0's state alone.
func noApplyNoMoveIn(t *testing.T, res newRun, dir string) {
	t.Helper()
	for _, c := range res.Calls {
		if dir != "" && !strings.HasSuffix(filepath.ToSlash(c.Dir), "/"+dir) {
			continue
		}
		if isApply(c) || isMove(c) || c.Is("tofu", "state", "push") {
			t.Errorf("applied or moved the state: %s", c.Line())
		}
	}
}

// noUnscriptedGcloud checks that every gcloud call was one the fixture scripted.
func noUnscriptedGcloud(t *testing.T, res newRun) {
	t.Helper()
	for _, c := range callsOf(res, "gcloud") {
		if c.Unscripted {
			t.Errorf("unscripted gcloud call (no answer for it in the fixture): %s", c.Line())
		}
	}
}

// mentionsFold checks that the output names each part, ignoring case.
func mentionsFold(t *testing.T, res inproc.Result, parts ...string) {
	t.Helper()
	out := strings.ToLower(output(res))
	for _, p := range parts {
		if !strings.Contains(out, strings.ToLower(p)) {
			t.Errorf("output doesn't say %q\nstdout:\n%s\nstderr:\n%s", p, res.Stdout, res.Stderr)
		}
	}
}

// findUnder is every regular file named name under dir.
func findUnder(t *testing.T, dir, name string) []string {
	t.Helper()
	var out []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == name {
			out = append(out, p)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// localState and passphrases are the local state and its passphrase under HOME (Decision 6's names).
func localState(t *testing.T, home string) []string  { return findUnder(t, home, "terraform.tfstate") }
func passphrases(t *testing.T, home string) []string { return findUnder(t, home, "passphrase") }

// keptLocal checks that the local state and the passphrase are still under HOME.
func keptLocal(t *testing.T, home string) {
	t.Helper()
	if len(localState(t, home)) == 0 {
		t.Errorf("the local state (terraform.tfstate) is not kept under HOME")
	}
	if len(passphrases(t, home)) == 0 {
		t.Errorf("the passphrase is not kept under HOME")
	}
}

// goneLocal checks that neither the local state nor the passphrase is left under HOME.
func goneLocal(t *testing.T, home string) {
	t.Helper()
	for _, p := range append(localState(t, home), passphrases(t, home)...) {
		t.Errorf("left behind: %s", p)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// names are the names a run gave stage 0, read from a tofu call's TF_VAR_* (Decision 8).
type names struct {
	ring, ringPath, bucket string
	state, app             map[string]string
}

var hclPair = regexp.MustCompile(`"?([A-Za-z0-9_-]+)"?\s*[=:]\s*"([^"]*)"`)

func hclMap(s string) map[string]string {
	m := map[string]string{}
	for _, p := range hclPair.FindAllStringSubmatch(s, -1) {
		m[p[1]] = p[2]
	}
	return m
}

func namesOf(t *testing.T, c fakecli.Call) names {
	t.Helper()
	get := func(k string) string {
		v, ok := c.Getenv("TF_VAR_" + k)
		if !ok {
			t.Errorf("%s gets no TF_VAR_%s", c.Line(), k)
		}
		return v
	}
	n := names{ringPath: get("kms_key_ring"), bucket: get("state_bucket")}
	n.ring = path.Base(n.ringPath)
	n.state = hclMap(get("state_keys"))
	n.app = hclMap(get("app_keys"))
	return n
}

// all is every name: the ring, the state keys, the App keys, the bucket.
func (n names) all() []string {
	out := []string{n.ring}
	for _, m := range []map[string]string{n.state, n.app} {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			out = append(out, m[k])
		}
	}
	return append(out, n.bucket)
}

// stateKey is the full name of stage 0's state key.
func (n names) stateKey(project string) string {
	return "projects/" + project + "/locations/" + location + "/keyRings/" + n.ring + "/cryptoKeys/" + n.state["0-org-setup"]
}

// planNames are the names given to the first plan of res.
func planNames(t *testing.T, res newRun) names {
	t.Helper()
	c, i := firstCall(res, isPlan)
	if i < 0 {
		t.Fatalf("no tofu plan call\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	return namesOf(t, c)
}

// encryption is a TF_ENCRYPTION configuration, read loosely (Decision 7's shape).
type encryption struct {
	raw string
	// providers are key provider type by "type.name"; providerBody their bodies.
	providers    map[string]string
	providerBody map[string]string
	// methods are the key provider ("type.name") of each method name; methodType its type.
	methods    map[string]string
	methodType map[string]string
	// state's method and fallback method names, and whether it is enforced.
	statePrimary, stateFallback string
	stateEnforced               bool
}

var (
	blockHead  = regexp.MustCompile(`(key_provider|method)\s+"([A-Za-z0-9_-]+)"\s+"([A-Za-z0-9_-]+)"\s*\{`)
	stateHead  = regexp.MustCompile(`(?:^|\n)\s*state\s*\{`)
	keysRef    = regexp.MustCompile(`keys\s*=\s*key_provider\.([A-Za-z0-9_-]+)\.([A-Za-z0-9_-]+)`)
	methodRef  = regexp.MustCompile(`method\s*=\s*method\.[A-Za-z0-9_-]+\.([A-Za-z0-9_-]+)`)
	fallbackRe = regexp.MustCompile(`fallback\s*\{`)
	enforcedRe = regexp.MustCompile(`enforced\s*=\s*true`)
	passRe     = regexp.MustCompile(`passphrase\s*=\s*"([^"]*)"`)
)

// body is the text inside the block whose opening brace ends at open (exclusive of braces).
func body(s string, open int) string {
	depth := 1
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[open:i]
			}
		}
	}
	return s[open:]
}

func parseEncryption(raw string) encryption {
	e := encryption{raw: raw, providers: map[string]string{}, providerBody: map[string]string{},
		methods: map[string]string{}, methodType: map[string]string{}}
	for _, m := range blockHead.FindAllStringSubmatchIndex(raw, -1) {
		kind, typ, name := raw[m[2]:m[3]], raw[m[4]:m[5]], raw[m[6]:m[7]]
		b := body(raw, m[1])
		if kind == "key_provider" {
			e.providers[typ+"."+name] = typ
			e.providerBody[typ+"."+name] = b
			continue
		}
		e.methodType[name] = typ
		if k := keysRef.FindStringSubmatch(b); k != nil {
			e.methods[name] = k[1] + "." + k[2]
		}
	}
	if loc := stateHead.FindStringIndex(raw); loc != nil {
		sb := body(raw, loc[1])
		primary := sb
		if f := fallbackRe.FindStringIndex(sb); f != nil {
			fb := body(sb, f[1])
			if m := methodRef.FindStringSubmatch(fb); m != nil {
				e.stateFallback = m[1]
			}
			primary = sb[:f[0]] + sb[f[1]+len(fb):]
		}
		if m := methodRef.FindStringSubmatch(primary); m != nil {
			e.statePrimary = m[1]
		}
		e.stateEnforced = enforcedRe.MatchString(primary)
	}
	return e
}

// providerOf is the key provider type ("pbkdf2", "gcp_kms") of a method name.
func (e encryption) providerOf(method string) string { return e.providers[e.methods[method]] }

// passphrase is the passphrase of the config's pbkdf2 key provider ("" without one).
func (e encryption) passphrase() string {
	for k, typ := range e.providers {
		if typ == "pbkdf2" {
			if m := passRe.FindStringSubmatch(e.providerBody[k]); m != nil {
				return m[1]
			}
		}
	}
	return ""
}

// kmsBodies are the bodies of the config's gcp_kms key providers.
func (e encryption) kmsBodies() []string {
	var out []string
	for k, typ := range e.providers {
		if typ == "gcp_kms" {
			out = append(out, e.providerBody[k])
		}
	}
	return out
}

func (e encryption) hasProvider(typ string) bool {
	for _, p := range e.providers {
		if p == typ {
			return true
		}
	}
	return false
}

func encryptionOf(t *testing.T, c fakecli.Call) encryption {
	t.Helper()
	raw, ok := c.Getenv("TF_ENCRYPTION")
	if !ok {
		t.Errorf("no TF_ENCRYPTION for %s", c.Line())
	}
	return parseEncryption(raw)
}

// readsLocalState reports whether a tofu call reads or writes the local state (Decision 7: the
// local phase's init, plan, apply and show, and state commands before the move).
func readsLocalState(c fakecli.Call) bool {
	for _, w := range []string{"init", "plan", "apply", "show", "state", "refresh", "import"} {
		if c.Is("tofu", w) {
			return true
		}
	}
	return false
}

// wantVariables checks that the output gives each repository variable its value, on a line.
func wantVariables(t *testing.T, res inproc.Result, project string, n names) {
	t.Helper()
	want := [][2]string{
		{"GCP_WIF_PROVIDER", "projects/" + newNumber + "/locations/global/workloadIdentityPools/github/providers/tackler"},
		{"GCP_SEED_PROJECT", project},
		{"GCP_SEED_PROJECT_NUMBER", newNumber},
		{"GCP_STATE_BUCKET", n.bucket},
		{"GCP_KMS_KEYRING", "projects/" + project + "/locations/" + location + "/keyRings/" + n.ring},
		{"GCP_ORG_ID", orgID},
		{"GCP_BILLING_ACCOUNT", billing},
	}
	for _, w := range want {
		if !variableLine(output(res), w[0], w[1]) {
			t.Errorf("output doesn't give %s as %s\nstdout:\n%s", w[0], w[1], res.Stdout)
		}
	}
}

// variableLine reports whether a line of out holds the name and then the value, as words.
func variableLine(out, name, value string) bool {
	for _, l := range strings.Split(out, "\n") {
		words := strings.Fields(strings.NewReplacer("=", " ", ": ", " ").Replace(l))
		for i, w := range words {
			if strings.TrimSuffix(w, ":") != name {
				continue
			}
			for _, g := range words[i+1:] {
				if g == value {
					return true
				}
			}
		}
	}
	return false
}

// sha is the hex SHA-256 of data.
func sha(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

// onlyReads checks that every gcloud call of res only reads.
func onlyReads(t *testing.T, res newRun) {
	t.Helper()
	reads := []string{"describe", "list", "print-access-token", "get-iam-policy"}
	for _, c := range callsOf(res, "gcloud") {
		if c.Refused || isChanging(c) {
			t.Errorf("a gcloud call that changes something: %s", c.Line())
			continue
		}
		read := false
		for _, a := range c.Args {
			for _, r := range reads {
				read = read || a == r
			}
		}
		if !read {
			t.Errorf("a gcloud call that isn't a read: %s", c.Line())
		}
	}
}
