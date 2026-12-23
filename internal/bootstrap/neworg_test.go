package bootstrap_test

import (
	"bytes"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// The new-organization run's mechanics (design.md Decisions 4, 6, 8 and 9 of
// bootstrap-runs-stage-0): exact calls, in order, against fakecli's gcloud and a stand-in
// release served locally.

const (
	uProject = "t49-abc123"
	uNumber  = "123456789012"
	// The buckets stage 0 labels iac-org-state and iac-stage-state.
	uOrgState   = "t49-orgsta"
	uStageState = "t49-stgsta"
)

type unitRun struct {
	fake  *fakecli.Fake
	clone string
	home  string
	srv   *httptest.Server
}

func newUnitRun(t *testing.T) *unitRun {
	t.Helper()
	fake := fakecli.InProcess(t)
	archive, sum := fakecli.TofuArchive(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v9.9.9/tofu_9.9.9_linux_amd64.tar.gz" {
			http.NotFound(w, r)
			return
		}
		w.Write(archive)
	}))
	t.Cleanup(srv.Close)
	clone := t.TempDir()
	files := map[string]string{
		bootstrap.PinFile:                         "TOFU_VERSION: \"9.9.9\"\nTOFU_SHA256: " + sum + "\n",
		"tofu/0-org-setup/versions.tf":            "terraform {}\n",
		"tofu/0-org-setup/.terraform/providers/x": "cached\n",
		"tofu/0-org-setup/.terraform.lock.hcl":    "lock\n",
		"tofu/0-org-setup/state-place.json":       `{"bucket": "iac-org-state", "prefix": "0-org-setup", "accounts": "iac-org"}`,
		"tofu/2-project-factory/state-place.json": `{"bucket": "iac-stage-state", "prefix": "2-project-factory", "accounts": "iac-pf"}`,
		"tofu/2-github/state-place.json":          `{"bucket": "iac-stage-state", "prefix": "2-github", "accounts": "iac-github"}`,
		"tofu/3-weave/state-place.json":           `{"bucket": "iac-stage-state", "prefix": "3-weave", "accounts": "iac-weave"}`,
		"config/gcp/org-setup/cicd.yaml":          "approver_github_id: 1\n",
	}
	for name, content := range files {
		p := filepath.Join(clone, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &unitRun{fake: fake, clone: clone, home: t.TempDir(), srv: srv}
}

func (u *unitRun) work() string { return filepath.Join(u.home, ".tackler-bootstrap", uProject) }

// reads answers the reads of a new organization; inBucket is whether the moved state exists.
func (u *unitRun) reads(t *testing.T, inBucket bool) {
	ok := func(s string) fakecli.Answer { return fakecli.Answer{Stdout: s} }
	object := ok("{}\n")
	if !inBucket {
		object = fakecli.Answer{Stderr: "ERROR: gs://b/0-org-setup/default.tfstate not found: 404.\n", Exit: 1}
	}
	u.fake.Answer(t,
		fakecli.Prefix(ok(uOrgState+"\n"), "gcloud", "storage", "buckets", "list", "--project="+uProject, "--filter=labels.tackler-role=iac-org-state"),
		fakecli.Prefix(ok(uStageState+"\n"), "gcloud", "storage", "buckets", "list", "--project="+uProject, "--filter=labels.tackler-role=iac-stage-state"),
		fakecli.Prefix(ok(""), "gcloud", "storage", "buckets", "list"),
		fakecli.Prefix(fakecli.Answer{Stderr: "NOT_FOUND: Requested entity was not found.\n", Exit: 1}, "gcloud", "iam", "workload-identity-pools", "describe"),
		fakecli.Prefix(ok(""), "gcloud", "iam", "service-accounts", "list"),
		fakecli.Prefix(ok(uNumber+"\n"), "gcloud", "projects", "describe"),
		fakecli.Prefix(ok("ya29.token\n"), "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(object, "gcloud", "storage", "objects", "describe"),
	)
}

// stagesMissing answers that the states of the later stages are missing; added
// before reads, it wins over their answer for stage 0's object.
func (u *unitRun) stagesMissing(t *testing.T) {
	for _, object := range []string{"gs://" + uStageState + "/2-project-factory/default.tfstate", "gs://" + uStageState + "/2-github/default.tfstate", "gs://" + uStageState + "/3-weave/default.tfstate"} {
		u.fake.Answer(t, fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: " + object + " not found: 404.\n", Exit: 1},
			"gcloud", "storage", "objects", "describe", object))
	}
}

// listed is the call that finds the bucket labelled tackler-role=label.
func listed(label string) string {
	return "gcloud storage buckets list --project=" + uProject + " --filter=labels.tackler-role=" + label + " --format=value(name)"
}

// startCalls are the calls that look up and start the later stages' states.
func startCalls() []string {
	out := []string{listed("iac-stage-state")}
	for _, st := range []string{"2-project-factory", "2-github", "3-weave"} {
		out = append(out,
			"gcloud storage objects describe gs://"+uStageState+"/"+st+"/default.tfstate --format=json",
			"tofu init -input=false -no-color -backend-config=bucket="+uStageState+" -backend-config=prefix="+st,
			"tofu apply -input=false -no-color -auto-approve",
			"tofu state list")
	}
	return out
}

func (u *unitRun) run(t *testing.T, plan bool) (int, string, string) {
	t.Helper()
	env := []string{"PROJECT=" + uProject, "ORG=100", "BILLING=AAAAAA-BBBBBB-CCCCCC", "REPO_ID=11", "OWNER_ID=22", "ALERT_EMAIL=a@example.com",
		"HOME=" + u.home, "TACKLER_TOFU_RELEASES=" + u.srv.URL}
	if plan {
		env = append(env, "PLAN=1")
	}
	var out, errb bytes.Buffer
	code := bootstrap.Main(u.fake.Runner(), u.clone, nil, env, &out, &errb)
	return code, out.String(), errb.String()
}

// lines are the calls as "<program> <args>", tofu's with the work directory as <work>.
func (u *unitRun) lines(t *testing.T) []string {
	var out []string
	for _, c := range u.fake.Calls(t) {
		out = append(out, strings.ReplaceAll(c.Line(), u.work(), "<work>"))
	}
	return out
}

var newOrgReads = []string{
	"gcloud storage buckets list --project=" + uProject + " --filter=labels.tackler-role=state --format=value(name)",
	"gcloud iam workload-identity-pools describe github --project=" + uProject + " --location=global --format=json",
	"gcloud iam service-accounts list --project=" + uProject + " --filter=email~^tackler- --format=value(email)",
}

var tokenReads = []string{
	"gcloud projects describe " + uProject + " --format=value(projectNumber)",
	"gcloud auth print-access-token",
}

// Scenario: The state ends in the bucket, readable with the stage's key alone (Decision 8:
// steps 1 to 6 of a fresh run).
func TestNewOrgRunCalls(t *testing.T) {
	u := newUnitRun(t)
	// The names drawn ahead (as a preview does), so the stages' objects can be answered.
	os.MkdirAll(u.work(), 0o700)
	if _, err := bootstrap.NamesIn(u.work(), rand.Reader, uProject); err != nil {
		t.Fatal(err)
	}
	u.stagesMissing(t)
	u.reads(t, true)
	u.fake.Answer(t,
		fakecli.Prefix(fakecli.Answer{Files: map[string]string{"../../../terraform.tfstate": "{}"}}, "tofu", "apply").In("code/tofu/0-org-setup"),
		fakecli.Prefix(fakecli.Answer{}, "tofu"))
	code, out, errb := u.run(t, false)
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out, errb)
	}
	want := append(append(append([]string{}, newOrgReads...), tokenReads...),
		"tofu init -input=false -no-color",
		"tofu plan -input=false -no-color -out=<work>/bootstrap.tfplan",
		"tofu apply -input=false -no-color <work>/bootstrap.tfplan",
		listed("iac-org-state"),
		"tofu init -input=false -no-color -migrate-state -force-copy -backend-config=bucket="+uOrgState+" -backend-config=prefix=0-org-setup",
		"tofu state list",
		"gcloud storage objects describe gs://"+uOrgState+"/0-org-setup/default.tfstate --format=json",
	)
	// The states of 2-project-factory and 2-github (change bootstrap-starts-stage-states).
	want = append(want, startCalls()...)
	if got := u.lines(t); !reflect.DeepEqual(got, want) {
		t.Errorf("calls\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	stateDir := "" // the directory of the state the last tofu init started
	for _, c := range u.fake.Calls(t) {
		inStage := c.Dir == filepath.Join(u.work(), "code", "tofu", "0-org-setup")
		for _, s := range []string{"2-project-factory", "2-github", "3-weave"} {
			if strings.Contains(c.Line(), "prefix="+s) {
				stateDir = filepath.Join(u.work(), "code", "states", s)
			}
		}
		if stateDir != "" { // every tofu call after a stage's state was started is that state's
			inStage = c.Dir == stateDir
		}
		if c.Program == "tofu" && !inStage {
			t.Errorf("%s ran in %s", c.Line(), c.Dir)
		}
	}
	entries, _ := os.ReadDir(u.work())
	var left []string
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if want := []string{"bin", "done", "names.json", "tofu-9.9.9.tar.gz"}; !reflect.DeepEqual(left, want) {
		t.Errorf("work directory holds %v, want %v", left, want)
	}
}

// Scenario: The preview shows the plan and applies nothing (Decision 8: step 2 without -out).
func TestNewOrgPreviewCalls(t *testing.T) {
	u := newUnitRun(t)
	u.reads(t, false)
	u.fake.Answer(t, fakecli.Prefix(fakecli.Answer{}, "tofu"))
	code, out, errb := u.run(t, true)
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out, errb)
	}
	want := append(append(append([]string{}, newOrgReads...), tokenReads...),
		"tofu init -input=false -no-color",
		"tofu plan -input=false -no-color",
	)
	if got := u.lines(t); !reflect.DeepEqual(got, want) {
		t.Errorf("calls\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if _, err := os.Stat(filepath.Join(u.work(), "passphrase")); err == nil {
		t.Errorf("the preview kept a passphrase")
	}
	for _, want := range []string{"PLAN=1: nothing will be changed in Google Cloud.", "Run it again without PLAN=1 to apply."} {
		if !strings.Contains(out, want) {
			t.Errorf("output doesn't say %q:\n%s", want, out)
		}
	}
}

// Scenario: A failed apply stops it before the state moves (Decisions 6 and 8: the copy of the
// code, its override, and the work directory's modes).
func TestNewOrgStoppedApplyKeepsWorkDirectory(t *testing.T) {
	u := newUnitRun(t)
	u.reads(t, false)
	u.fake.Answer(t,
		fakecli.Prefix(fakecli.Answer{Exit: 1, Files: map[string]string{"../../../terraform.tfstate": "{}"}}, "tofu", "apply"),
		fakecli.Prefix(fakecli.Answer{}, "tofu"))
	code, _, errb := u.run(t, false)
	if code != 1 || !strings.Contains(errb, "apply") {
		t.Fatalf("code %d, stderr %s", code, errb)
	}
	code0 := filepath.Join(u.work(), "code", "tofu", "0-org-setup")
	override, err := os.ReadFile(filepath.Join(code0, "bootstrap_override.tf"))
	want := "terraform {\n  backend \"local\" {\n    path = \"" + filepath.Join(u.work(), "terraform.tfstate") + "\"\n  }\n}\n"
	if err != nil || string(override) != want {
		t.Errorf("override = %q %v, want %q", override, err, want)
	}
	for _, p := range []string{"versions.tf", ".terraform.lock.hcl", "../../config/gcp/org-setup/cicd.yaml"} {
		if _, err := os.Stat(filepath.Join(code0, p)); err != nil {
			t.Errorf("not copied: %s", p)
		}
	}
	if _, err := os.Stat(filepath.Join(code0, ".terraform")); err == nil {
		t.Errorf(".terraform/ was copied")
	}
	for p, mode := range map[string]os.FileMode{"": 0o700, "passphrase": 0o600, "names.json": 0o600} {
		fi, err := os.Stat(filepath.Join(u.work(), p))
		if err != nil || fi.Mode().Perm() != mode {
			t.Errorf("%s: %v %v, want mode %v", p, fi, err, mode)
		}
	}
	pass, _ := os.ReadFile(filepath.Join(u.work(), "passphrase"))
	if len(strings.TrimSpace(string(pass))) != 64 {
		t.Errorf("passphrase %q is not 32 bytes in hex", pass)
	}
}

// Scenario: A state already in the bucket is never overwritten (Decision 9: steps 5 and 6 only;
// then the stages' states the stopped run didn't start, as in A failed creation is picked up).
func TestNewOrgPickUpWithStateInBucketCalls(t *testing.T) {
	u := newUnitRun(t)
	u.reads(t, false)
	u.fake.Answer(t,
		fakecli.Prefix(fakecli.Answer{Exit: 1}, "tofu", "state", "list"),
		fakecli.Prefix(fakecli.Answer{Files: map[string]string{"../../../terraform.tfstate": "{}"}}, "tofu", "apply"),
		fakecli.Prefix(fakecli.Answer{}, "tofu"))
	if code, _, errb := u.run(t, false); code != 1 || !strings.Contains(errb, "read") {
		t.Fatalf("code %d, stderr %s", code, errb)
	}

	u2 := *u
	u2.fake = fakecli.InProcess(t)
	u2.stagesMissing(t)
	u2.reads(t, true)
	u2.fake.Answer(t, fakecli.Prefix(fakecli.Answer{}, "tofu"))
	code, out, errb := u2.run(t, false)
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out, errb)
	}
	object := "gcloud storage objects describe gs://" + uOrgState + "/0-org-setup/default.tfstate --format=json"
	want := append([]string{listed("iac-org-state"), object}, tokenReads...)
	want = append(want,
		"tofu init -input=false -no-color -reconfigure -backend-config=bucket="+uOrgState+" -backend-config=prefix=0-org-setup",
		"tofu state list",
		object,
	)
	want = append(want, startCalls()...)
	if got := u2.lines(t); !reflect.DeepEqual(got, want) {
		t.Errorf("calls\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Scenario: The preview of a stopped run shows what is left (Decision 9: with the state already
// in the bucket only the read-back and the clean-up are left; the preview plans nothing, as the
// run doesn't, and changes nothing).
func TestNewOrgPreviewWithStateInBucketPlansNothing(t *testing.T) {
	u := newUnitRun(t)
	u.reads(t, true)
	work := u.work()
	os.MkdirAll(work, 0o700)
	if _, err := bootstrap.NamesIn(work, rand.Reader, uProject); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(work, "terraform.tfstate"), []byte("{}"), 0o600)
	os.WriteFile(filepath.Join(work, "passphrase"), []byte("p\n"), 0o600)
	code, out, errb := u.run(t, true)
	if code != 0 {
		t.Fatalf("code %d\n%s\n%s", code, out, errb)
	}
	object := "gcloud storage objects describe gs://" + uOrgState + "/0-org-setup/default.tfstate --format=json"
	want := append([]string{listed("iac-org-state"), object}, tokenReads...)
	// It looks up the other stages' states, to name only the missing ones.
	want = append(want, listed("iac-stage-state"),
		"gcloud storage objects describe gs://"+uStageState+"/2-project-factory/default.tfstate --format=json",
		"gcloud storage objects describe gs://"+uStageState+"/2-github/default.tfstate --format=json",
		"gcloud storage objects describe gs://"+uStageState+"/3-weave/default.tfstate --format=json")
	if got := u.lines(t); !reflect.DeepEqual(got, want) {
		t.Errorf("calls\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !strings.Contains(out, "only the read-back and the clean-up are left") {
		t.Errorf("output doesn't say what is left:\n%s", out)
	}
	for _, f := range []string{"terraform.tfstate", "passphrase"} {
		if !exists(filepath.Join(work, f)) {
			t.Errorf("%s is gone", f)
		}
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }
