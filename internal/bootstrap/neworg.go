package bootstrap

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/stage"
)

// TofuReleases is where OpenTofu's releases are downloaded from, unless TACKLER_TOFU_RELEASES
// names another base (tests only; design.md Decision 3).
const TofuReleases = "https://github.com/opentofu/opentofu/releases/download"

// NewOrgSettings are the new-organization run's settings (change bootstrap-runs-stage-0,
// design.md Decision 2): the sweep's, plus the repository's and owner's GitHub IDs and the
// essential contacts' address (change bootstrap-whole-stage), which is never printed.
type NewOrgSettings struct {
	Settings
	RepoID, OwnerID, AlertEmail string
	// Releases is the base URL of OpenTofu's releases; Home is the operator's home directory.
	Releases, Home string
}

// NewOrgSettingsFrom reads the new run's settings from environ. A missing or malformed setting
// is an error naming each one.
func NewOrgSettingsFrom(environ []string) (NewOrgSettings, error) {
	get := func(name string) string { return getenv(environ, name) }
	s := NewOrgSettings{
		Settings: Settings{Project: get("PROJECT"), Org: get("ORG"), Billing: get("BILLING"), Repo: get("REPO"), Plan: get("PLAN") == "1"},
		RepoID:   get("REPO_ID"), OwnerID: get("OWNER_ID"), AlertEmail: get("ALERT_EMAIL"), Releases: get("TACKLER_TOFU_RELEASES"), Home: get("HOME"),
	}
	var bad []string
	for _, c := range []struct{ value, name string }{
		{s.Project, "PROJECT (the seed project ID)"},
		{s.Org, "ORG (the organization ID)"},
		{s.Billing, "BILLING (the billing account ID)"},
		{s.AlertEmail, "ALERT_EMAIL (the essential contacts' address, as the repository variable GCP_ALERT_EMAIL)"},
	} {
		if c.value == "" {
			bad = append(bad, c.name)
		}
	}
	for _, c := range []struct{ value, name string }{
		{s.RepoID, "REPO_ID (the repository's GitHub ID, digits)"},
		{s.OwnerID, "OWNER_ID (the repository owner's GitHub ID, digits)"},
	} {
		if !digits(c.value) {
			bad = append(bad, c.name)
		}
	}
	if len(bad) > 0 {
		return s, fmt.Errorf("set first: %s; docs/bootstrap.md reads them with gcloud and gh", strings.Join(bad, ", "))
	}
	if s.Repo == "" {
		s.Repo = "tunnel49/tackler"
	}
	if s.Releases == "" {
		s.Releases = TofuReleases
	}
	return s, nil
}

func digits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func getenv(environ []string, name string) string {
	value := ""
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok && k == name {
			value = v
		}
	}
	return value
}

// newOrgMain is the new-organization run (gcp-bootstrap with no argument).
func newOrgMain(runner run.Runner, dir string, environ []string, stdout, stderr io.Writer) int {
	s, err := NewOrgSettingsFrom(environ)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	r := &newRun{s: s, runner: runner, clone: dir, environ: environ, stdout: stdout, stderr: stderr, g: newGcloud(runner, dir, environ, s.Project)}
	if err := r.run(); err != nil {
		return stopped(stderr, err)
	}
	return 0
}

// stage0 is the stage the run applies; startedStages are those whose empty states it starts.
// Stage 1, 1-resman, folded into stage 0: only its key is still made (StateKeyStages).
const stage0 = "0-org-setup"

var startedStages = []string{"2-project-factory", "2-workloads"}

// WorkDir is the run's work directory for a seed project under home (design.md Decision 6).
func WorkDir(home, project string) string {
	return filepath.Join(home, ".tackler-bootstrap", project)
}

// newRun is one new-organization run.
type newRun struct {
	s              NewOrgSettings
	runner         run.Runner
	environ        []string
	stdout, stderr io.Writer
	g              gcloud

	// clone is the clone the run is started in; work its work directory.
	clone, work string
	pin         Pin
	names       Names
	number      string
	token       string
	tofu        string
	passphrase  string
	// places are the stages' state places, as Plan reads them; buckets the names of the
	// labelled buckets found so far, by label.
	places  map[string]stage.Place
	buckets map[string]string
}

func (r *newRun) path(name string) string { return filepath.Join(r.work, name) }

func (r *newRun) code() string { return filepath.Join(r.work, "code", "tofu", stage0) }

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (r *newRun) run() error {
	if r.s.Home == "" {
		return errors.New("HOME is not set: the run keeps its work directory under it")
	}
	pinText, err := os.ReadFile(filepath.Join(r.clone, PinFile))
	if err != nil {
		return fmt.Errorf("run it from the root of a clone of the repository: %v", err)
	}
	if r.pin, err = ParsePin(string(pinText)); err != nil {
		return err
	}
	r.work = WorkDir(r.s.Home, r.s.Project)
	r.places, r.buckets = map[string]stage.Place{}, map[string]string{}
	for _, st := range append([]string{stage0}, startedStages...) {
		if r.places[st], err = stage.ReadPlace(filepath.Join(r.clone, "tofu", st), st); err != nil {
			return err
		}
	}

	// Decision 9: what the work directory and the bucket hold.
	if exists(r.path("done")) {
		return r.finished()
	}
	local := exists(r.path("terraform.tfstate"))
	kept := exists(r.path("passphrase"))
	if local && !kept {
		return fmt.Errorf("the local state %s is kept but its passphrase %s is missing: without it the state can't be read; don't delete either while a run is under way (docs/bootstrap.md)",
			r.path("terraform.tfstate"), r.path("passphrase"))
	}
	inBucket := false
	if local {
		if r.names, err = r.keptNames(); err != nil {
			return err
		}
		if inBucket, err = r.objectInBucket(stage0); err != nil {
			return err
		}
	} else if err := r.checkNewOrganization(); err != nil {
		return err
	}

	if r.s.Plan {
		fmt.Fprintln(r.stdout, "PLAN=1: nothing will be changed in Google Cloud.")
	}
	if err := os.MkdirAll(r.work, 0o700); err != nil {
		return err
	}
	for _, d := range []string{filepath.Dir(r.work), r.work} {
		if err := os.Chmod(d, 0o700); err != nil {
			return err
		}
	}
	if r.names, err = NamesIn(r.work, rand.Reader, r.s.Project); err != nil {
		return err
	}
	r.printNames()
	if err := r.readNumberAndToken(); err != nil {
		return err
	}
	if r.tofu, err = InstallTofu(r.pin, r.s.Releases, r.work); err != nil {
		return err
	}
	if err := r.preparePassphrase(kept); err != nil {
		return err
	}
	if err := r.copyCode(!inBucket); err != nil {
		return err
	}

	if r.s.Plan {
		return r.preview(local, inBucket)
	}
	if !inBucket {
		if err := r.applyAndMove(); err != nil {
			return err
		}
	} else {
		fmt.Fprintln(r.stdout, "\nThe state is already in "+r.where(stage0)+": it is not moved again, only read back.")
		backend, err := r.backend(stage0)
		if err != nil {
			return err
		}
		if err := r.tofuStep("reading the state in "+r.where(stage0)+" with the state key", StageEncryption(r.stateKey()),
			append([]string{"init", "-input=false", "-no-color", "-reconfigure"}, backend...)...); err != nil {
			return err
		}
	}
	if err := r.readBack(); err != nil {
		return err
	}
	for _, st := range startedStages {
		there, err := r.objectInBucket(st)
		if err != nil {
			return err
		}
		if there {
			fmt.Fprintln(r.stdout, "\nThe state of "+st+" is already in "+r.where(st)+": it is left as it is.")
			continue
		}
		if err := r.startState(st); err != nil {
			return err
		}
	}
	if err := r.cleanUp(); err != nil {
		return err
	}
	fmt.Fprintln(r.stdout, "\nState moved into "+r.where(stage0)+".")
	r.printVariables()
	fmt.Fprintln(r.stdout, "\nNext: set the variables above, then run Setup · Plan for stage 0 (docs/bootstrap.md).")
	return nil
}

func (r *newRun) stateKey() string { return StateKeyPath(r.s.Project, r.names, stage0) }

// bucketsLabelled are the seed project's buckets labelled tackler-role=label.
func (r *newRun) bucketsLabelled(label string) ([]string, error) {
	out, err := r.g.call("storage", "buckets", "list", "--project="+r.s.Project, "--filter=labels.tackler-role="+label, "--format=value(name)")
	if err != nil {
		return nil, fmt.Errorf("reading the seed project's buckets: %v", err)
	}
	return strings.Fields(out), nil
}

// bucketOf is the name of the bucket of st's state place, "" when stage 0 hasn't made it yet:
// the state bucket the run names, or the one bucket with the place's label.
func (r *newRun) bucketOf(st string) (string, error) {
	label := r.places[st].Bucket
	if label == stage.StateLabel {
		return r.names.Bucket, nil
	}
	if name := r.buckets[label]; name != "" {
		return name, nil
	}
	found, err := r.bucketsLabelled(label)
	if err != nil {
		return "", err
	}
	switch len(found) {
	case 0:
		return "", nil
	case 1:
		r.buckets[label] = found[0]
		return found[0], nil
	}
	return "", r.wrongBuckets(st, len(found))
}

func (r *newRun) wrongBuckets(st string, n int) error {
	return fmt.Errorf("the place of stage %s's state: the seed project %s has %d buckets labelled tackler-role=%s, want exactly one; %s",
		st, r.s.Project, n, r.places[st].Bucket, r.keptNote())
}

// backend are tofu init's arguments that name st's state place, whose bucket must exist.
func (r *newRun) backend(st string) ([]string, error) {
	bucket, err := r.bucketOf(st)
	if err != nil {
		return nil, err
	}
	if bucket == "" {
		return nil, r.wrongBuckets(st, 0)
	}
	return []string{"-backend-config=bucket=" + bucket, "-backend-config=prefix=" + r.places[st].Prefix}, nil
}

// where names st's state place for the operator: by its bucket's label until the bucket is
// found.
func (r *newRun) where(st string) string {
	p := r.places[st]
	bucket := r.buckets[p.Bucket]
	if p.Bucket == stage.StateLabel {
		bucket = r.names.Bucket
	}
	if bucket == "" {
		return p.Prefix + "/ in the bucket labelled tackler-role=" + p.Bucket
	}
	return "gs://" + bucket + "/" + p.Prefix + "/"
}

func (r *newRun) keptNames() (Names, error) {
	var n Names
	data, err := os.ReadFile(r.path("names.json"))
	if err == nil {
		err = json.Unmarshal(data, &n)
	}
	if err != nil {
		return n, fmt.Errorf("the names of the run under way: %v", err)
	}
	return n, nil
}

// finished is a run where an earlier one finished: it reads, prints and changes nothing.
func (r *newRun) finished() error {
	var err error
	if r.names, err = r.keptNames(); err != nil {
		return err
	}
	number, err := r.g.call("projects", "describe", r.s.Project, "--format=value(projectNumber)")
	if err != nil {
		return fmt.Errorf("reading the seed project's number: %v", err)
	}
	r.number = strings.TrimSpace(number)
	done, err := os.ReadFile(r.path("done"))
	if err != nil {
		return err
	}
	fmt.Fprintln(r.stdout, "Already set up: "+strings.TrimSpace(string(done))+" ("+r.path("done")+"). Nothing to do.")
	r.printVariables()
	return nil
}

// checkNewOrganization refuses a seed project that already holds Tackler's objects
// (Decision 4).
func (r *newRun) checkNewOrganization() error {
	p := "--project=" + r.s.Project
	var found []string
	buckets, err := r.bucketsLabelled(stage.StateLabel)
	if err != nil {
		return err
	}
	for _, b := range buckets {
		found = append(found, "state bucket "+b+" (labelled tackler-role=state)")
	}
	pool, err := r.g.call("iam", "workload-identity-pools", "describe", "github", p, "--location=global", "--format=json")
	var ge gcloudError
	switch {
	case err == nil:
		var desc struct{ State string }
		json.Unmarshal([]byte(pool), &desc)
		what := "identity pool github"
		if desc.State != "" {
			what += " (" + desc.State + ")"
		}
		if desc.State == "DELETED" {
			what += ", whose ID stays taken until it is purged 30 days after its deletion"
		}
		found = append(found, what)
	case errors.As(err, &ge) && IsNotFound(ge.stderr):
	default:
		return fmt.Errorf("reading the identity pool github: %v", err)
	}
	accounts, err := r.g.call("iam", "service-accounts", "list", p, "--filter=email~^tackler-", "--format=value(email)")
	if err != nil {
		return fmt.Errorf("reading the seed project's service accounts: %v", err)
	}
	for _, a := range strings.Fields(accounts) {
		found = append(found, "service account "+a)
	}
	if len(found) > 0 {
		return fmt.Errorf("the seed project %s already holds Tackler's objects: %s. This run is for a new organization only; an organization set up from main comes in through adoption (tunnel49/tackler#48)",
			r.s.Project, strings.Join(found, "; "))
	}
	return nil
}

// objectInBucket reports whether st's state is at its place.
func (r *newRun) objectInBucket(st string) (bool, error) {
	bucket, err := r.bucketOf(st)
	if err != nil || bucket == "" {
		return false, err
	}
	object := r.where(st) + "default.tfstate"
	_, err = r.g.call("storage", "objects", "describe", object, "--format=json")
	var ge gcloudError
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &ge) && IsNotFound(ge.stderr):
		return false, nil
	}
	return false, fmt.Errorf("reading %s: %v", object, err)
}

func (r *newRun) readNumberAndToken() error {
	number, err := r.g.call("projects", "describe", r.s.Project, "--format=value(projectNumber)")
	if err != nil {
		return fmt.Errorf("reading the seed project's number: %v", err)
	}
	r.number = strings.TrimSpace(number)
	token, err := r.g.call("auth", "print-access-token")
	if err != nil {
		return fmt.Errorf("getting your access token: %v", err)
	}
	r.token = strings.TrimSpace(token)
	return nil
}

// preparePassphrase reads the kept passphrase or makes one: kept in the work directory for a
// run, used once and forgotten for a preview (which writes no state).
func (r *newRun) preparePassphrase(kept bool) error {
	if kept {
		data, err := os.ReadFile(r.path("passphrase"))
		if err != nil {
			return err
		}
		r.passphrase = strings.TrimSpace(string(data))
		return nil
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	r.passphrase = hex.EncodeToString(b)
	if r.s.Plan {
		return nil
	}
	return os.WriteFile(r.path("passphrase"), []byte(r.passphrase+"\n"), 0o600)
}

// copyCode makes code/ a fresh copy of the clone's stage 0 and config/, importing the seed
// project in place of the clone's state maintenance, with the override
// that keeps the state local when local is true.
func (r *newRun) copyCode(local bool) error {
	code := filepath.Join(r.work, "code")
	if err := os.RemoveAll(code); err != nil {
		return err
	}
	for _, rel := range []string{"tofu/0-org-setup", "config"} {
		if err := copyDir(filepath.Join(r.clone, filepath.FromSlash(rel)), filepath.Join(code, filepath.FromSlash(rel))); err != nil {
			return fmt.Errorf("copying %s: %v", rel, err)
		}
	}
	// The clone's state maintenance names the live organization's objects, never a new state's
	// (design.md of change seed-project-in-stage-0, Decision 3); the run takes its own seed
	// project into stage 0 instead.
	for _, rel := range []string{"maintenance.tf", "imports"} {
		if err := os.RemoveAll(filepath.Join(r.code(), rel)); err != nil {
			return err
		}
	}
	seed := fmt.Sprintf("import {\n  to = google_project.seed\n  id = %q\n}\n", r.s.Project)
	if err := os.WriteFile(filepath.Join(r.code(), "bootstrap_import.tf"), []byte(seed), 0o600); err != nil {
		return err
	}
	if !local {
		return nil
	}
	override := fmt.Sprintf("terraform {\n  backend \"local\" {\n    path = %q\n  }\n}\n", r.path("terraform.tfstate"))
	return os.WriteFile(filepath.Join(r.code(), "bootstrap_override.tf"), []byte(override), 0o600)
}

// copyDir copies src to dst, without .terraform/ directories.
func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			if d.Name() == ".terraform" {
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o700)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o600)
	})
}

// tofuStep runs the pinned tofu in the copy of stage 0 with encryption; a failure names step.
func (r *newRun) tofuStep(step, encryption string, args ...string) error {
	return r.tofuStepIn(r.code(), step, encryption, Stage0Inputs(r.s, r.number, r.names), args...)
}

// tofuStepIn runs the pinned tofu in dir with encryption and inputs; a failure names step.
func (r *newRun) tofuStepIn(dir, step, encryption string, inputs []string, args ...string) error {
	_, err := r.tofuOutputIn(dir, step, encryption, inputs, args...)
	return err
}

// tofuOutputIn is tofuStepIn that also returns what tofu wrote to its standard output.
func (r *newRun) tofuOutputIn(dir, step, encryption string, inputs []string, args ...string) (string, error) {
	env := TofuEnvironment(r.environ, r.token, r.s.Project, encryption, inputs)
	res, err := r.runner.Run(run.Command{Name: r.tofu, Args: args, Dir: dir, Env: env, Stdout: r.stdout, Stderr: r.stderr})
	if err != nil {
		return "", fmt.Errorf("%s: %v", step, err)
	}
	if res.Code != 0 {
		return "", fmt.Errorf("%s failed (tofu exited %d); %s", step, res.Code, r.keptNote())
	}
	return res.Stdout, nil
}

func (r *newRun) keptNote() string {
	if exists(r.path("terraform.tfstate")) {
		return "the local state and its passphrase are kept in " + r.work
	}
	return "the names are kept in " + r.work
}

func (r *newRun) planFile() string { return r.path("bootstrap.tfplan") }

// preview plans and says what is left (Decision 9).
func (r *newRun) preview(local, inBucket bool) error {
	// With the state already in the bucket a run plans nothing, so neither does its preview.
	if !inBucket {
		enc := LocalEncryption(r.passphrase)
		if err := r.tofuStep("tofu init", enc, "init", "-input=false", "-no-color"); err != nil {
			return err
		}
		if err := r.tofuStep("planning stage 0", enc, "plan", "-input=false", "-no-color"); err != nil {
			return err
		}
	}
	fmt.Fprintln(r.stdout)
	switch {
	case !local:
		fmt.Fprintln(r.stdout, "A run applies that plan, then moves the state into "+r.where(stage0)+",")
	case !inBucket:
		fmt.Fprintln(r.stdout, "A run stopped before the state moved: the plan above is from the kept local state. Left to do: the apply, then the move of the state into "+r.where(stage0)+",")
	default:
		fmt.Fprintln(r.stdout, "A run stopped after the state moved into "+r.where(stage0)+": only the read-back and the clean-up are left. The state is read there")
	}
	fmt.Fprintln(r.stdout, "  encrypted with the key "+r.stateKey()+" (labelled tackler-role=state-0-org-setup).")
	fmt.Fprintln(r.stdout, "\nA run starts an empty state for each of the other stages:")
	for _, st := range startedStages {
		if inBucket {
			there, err := r.objectInBucket(st)
			if err != nil {
				return err
			}
			if there {
				continue
			}
		}
		fmt.Fprintln(r.stdout, "  "+r.where(st)+", encrypted with the key "+
			StateKeyPath(r.s.Project, r.names, st)+" (labelled tackler-role=state-"+st+").")
	}
	r.printVariables()
	fmt.Fprintln(r.stdout, "\nRun it again without PLAN=1 to apply.")
	return nil
}

// applyAndMove applies the saved plan and moves the state into the bucket (Decision 8, steps
// 1 to 4).
func (r *newRun) applyAndMove() error {
	enc := LocalEncryption(r.passphrase)
	if err := r.tofuStep("tofu init", enc, "init", "-input=false", "-no-color"); err != nil {
		return err
	}
	if err := r.tofuStep("planning stage 0", enc, "plan", "-input=false", "-no-color", "-out="+r.planFile()); err != nil {
		return err
	}
	if err := r.tofuStep("applying stage 0", enc, "apply", "-input=false", "-no-color", r.planFile()); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(r.code(), "bootstrap_override.tf")); err != nil {
		return err
	}
	backend, err := r.backend(stage0)
	if err != nil {
		return err
	}
	fmt.Fprintln(r.stdout, "\nMoving the state into "+r.where(stage0)+" under the key "+r.stateKey()+".")
	return r.tofuStep("moving the state into "+r.where(stage0), MoveEncryption(r.passphrase, r.stateKey()),
		append([]string{"init", "-input=false", "-no-color", "-migrate-state", "-force-copy"}, backend...)...)
}

// readBack reads the state in the bucket with the state key alone and checks the object is
// there (Decision 8, step 5).
func (r *newRun) readBack() error {
	if err := r.tofuStep("reading the moved state back with the state key", StageEncryption(r.stateKey()), "state", "list"); err != nil {
		return err
	}
	in, err := r.objectInBucket(stage0)
	if err != nil {
		return err
	}
	if !in {
		return fmt.Errorf("reading the moved state back: no %sdefault.tfstate; %s", r.where(stage0), r.keptNote())
	}
	return nil
}

// startState writes the stage's state as an empty state: a configuration with no resource,
// applied with the gcs backend at the stage's place and the encryption Plan gives that stage
// (design.md of bootstrap-starts-stage-states).
func (r *newRun) startState(st string) error {
	backend, err := r.backend(st)
	if err != nil {
		return err
	}
	dir := filepath.Join(r.work, "code", "states", st)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("terraform {\n  backend \"gcs\" {}\n}\n"), 0o600); err != nil {
		return err
	}
	enc := StageEncryption(StateKeyPath(r.s.Project, r.names, st))
	if err := r.tofuStepIn(dir, "starting the state of "+st+": tofu init", enc, nil, append([]string{"init", "-input=false", "-no-color"}, backend...)...); err != nil {
		return err
	}
	if err := r.tofuStepIn(dir, "starting the state of "+st+": tofu apply", enc, nil, "apply", "-input=false", "-no-color", "-auto-approve"); err != nil {
		return err
	}
	held, err := r.tofuOutputIn(dir, "reading the state of "+st+" back with its stage's key", enc, nil, "state", "list")
	if err != nil {
		return err
	}
	if strings.TrimSpace(held) != "" {
		return fmt.Errorf("reading the state of %s back: it holds resources, where a started state holds none; %s", st, r.keptNote())
	}
	return nil
}

// cleanUp removes the local state, its passphrase, the plan and the code, and marks the run
// done (Decision 8, step 6).
func (r *newRun) cleanUp() error {
	for _, name := range []string{"passphrase", "terraform.tfstate", "terraform.tfstate.backup", "bootstrap.tfplan", "code"} {
		if err := os.RemoveAll(r.path(name)); err != nil {
			return err
		}
	}
	return os.WriteFile(r.path("done"), []byte("stage 0's state is in "+r.where(stage0)+"\n"), 0o600)
}

func (r *newRun) printNames() {
	n := r.names
	fmt.Fprintln(r.stdout, "Names (kept in "+r.path("names.json")+"):")
	fmt.Fprintf(r.stdout, "  %-24s %s\n", "key ring", n.KeyRing)
	for _, s := range StateKeyStages {
		fmt.Fprintf(r.stdout, "  %-24s %s\n", "state key "+s, n.StateKeys[s])
	}
	for _, a := range AppKeyRoles {
		fmt.Fprintf(r.stdout, "  %-24s %s\n", "App key "+a, n.AppKeys[a])
	}
	fmt.Fprintf(r.stdout, "  %-24s %s\n\n", "state bucket", n.Bucket)
}

// Variables are the repository variables to set, in order (Decision 10).
func Variables(s Settings, number string, n Names) [][2]string {
	return [][2]string{
		{"GCP_WIF_PROVIDER", "projects/" + number + "/locations/global/workloadIdentityPools/github/providers/tackler"},
		{"GCP_SEED_PROJECT", s.Project},
		{"GCP_STATE_BUCKET", n.Bucket},
		{"GCP_KMS_KEYRING", KeyRingPath(s.Project, n.KeyRing)},
		{"GCP_SEED_PROJECT_NUMBER", number},
		{"GCP_ORG_ID", s.Org},
		{"GCP_BILLING_ACCOUNT", s.Billing},
	}
}

func (r *newRun) printVariables() {
	fmt.Fprintln(r.stdout, "\nRepository variables. In GitHub: "+r.s.Repo+" → Settings → Secrets and variables → Actions → Variables, once for each line (none is secret):")
	for _, v := range Variables(r.s.Settings, r.number, r.names) {
		fmt.Fprintf(r.stdout, "  %s %s\n", v[0], v[1])
	}
}
