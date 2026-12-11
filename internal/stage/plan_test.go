package stage_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/stage"
)

const key = "projects/p/locations/europe-north1/keyRings/r/cryptoKeys/t49-k3y000"

type call struct {
	line string
	o    run.Opts
}

// fake answers commands by line prefix, first match wins, and records them.
type fake struct {
	answers []answer
	calls   []call
	onCall  func(line string, o run.Opts)
}

type answer struct {
	prefix string
	res    run.Result
	err    error
}

func (f *fake) Run(_ context.Context, name string, args []string, o run.Opts) (run.Result, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, call{line, o})
	if f.onCall != nil {
		f.onCall(line, o)
	}
	for _, a := range f.answers {
		if strings.HasPrefix(line, a.prefix) {
			return a.res, a.err
		}
	}
	return run.Result{}, nil
}

func (f *fake) ran(prefix string) []call {
	var out []call
	for _, c := range f.calls {
		if strings.HasPrefix(c.line, prefix) {
			out = append(out, c)
		}
	}
	return out
}

const planJSON = `{"resource_changes":[{"module_address":"module.unit[\"weave\"]","change":{"actions":["create"]}}]}`

func changes(more ...answer) *fake {
	return &fake{answers: append(more,
		answer{"gcloud kms keys list", run.Result{Stdout: key + "\n"}, nil},
		answer{"gcloud auth print-access-token", run.Result{Stdout: "tok\n"}, nil},
		answer{"gcloud storage objects describe", run.Result{Stdout: "41\n"}, nil},
		answer{"tofu plan", run.Result{Code: 2}, nil},
		answer{"tofu show -json", run.Result{Stdout: planJSON}, nil},
		answer{"tofu show -no-color", run.Result{Stdout: "+ project"}, nil},
	)}
}

// job is a valid config with a repository and the GitHub files in a temporary directory.
func job(t *testing.T) stage.Config {
	t.Helper()
	repo := t.TempDir()
	c := valid()
	c.RepoDir = repo
	c.OutputFile = filepath.Join(repo, "out")
	c.SummaryFile = filepath.Join(repo, "summary")
	if err := os.MkdirAll(filepath.Join(repo, "tofu", c.Stage), 0o755); err != nil {
		t.Fatal(err)
	}
	return c
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, _ := os.ReadFile(p)
	return string(b)
}

func title(err error) string {
	var e *stage.Error
	if errors.As(err, &e) {
		return e.Title
	}
	return ""
}

// Scenario: The key is found by label
func TestKeyIsListedByLabelAndUsedForStateAndPlan(t *testing.T) {
	f, c := changes(), job(t)
	if err := stage.Plan(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	if got := f.calls[0].line; got != "gcloud kms keys list --project=p --location=europe-north1 --keyring=r --filter=labels.tackler-role=state-2-workloads --format=value(name)" {
		t.Errorf("first call %q", got)
	}
	if len(f.calls[0].o.Env) != 0 {
		t.Errorf("key lookup got %v; it runs as the job's identity", f.calls[0].o.Env)
	}
	for _, tc := range f.ran("tofu") {
		enc := tc.o.Env["TF_ENCRYPTION"]
		if !strings.Contains(enc, `kms_encryption_key = "`+key+`"`) || !strings.Contains(enc, "state {") || !strings.Contains(enc, "plan {") {
			t.Errorf("%s: TF_ENCRYPTION %q", tc.line, enc)
		}
	}
}

// Scenario: No key or more than one
func TestNotExactlyOneKeyStopsBeforeOpenTofu(t *testing.T) {
	for n, out := range map[int]string{0: "", 2: key + "\n" + key + "2\n"} {
		f := changes(answer{"gcloud kms keys list", run.Result{Stdout: out}, nil})
		err := stage.Plan(context.Background(), f, job(t))
		if err == nil || !strings.Contains(err.Error(), "found "+string(rune('0'+n))) || len(f.ran("tofu")) != 0 {
			t.Errorf("%d keys: %v, ran %v", n, err, f.calls)
		}
	}
}

// Scenario: OpenTofu runs with the stage's read-only token
func TestTofuRunsAsTheReadOnlyAccountInTheStageDirectory(t *testing.T) {
	f, c := changes(), job(t)
	if err := stage.Plan(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	if len(f.ran("gcloud auth print-access-token --impersonate-service-account=tackler-workloads-ro@seed.iam.gserviceaccount.com")) != 1 {
		t.Errorf("%v", f.calls)
	}
	tofu := f.ran("tofu")
	if len(tofu) != 4 {
		t.Fatalf("tofu calls %v", tofu)
	}
	for _, tc := range tofu {
		if tc.o.Env["GOOGLE_OAUTH_ACCESS_TOKEN"] != "tok" || tc.o.Dir != filepath.Join(c.RepoDir, "tofu", "2-workloads") {
			t.Errorf("%s: %+v", tc.line, tc.o)
		}
		if !slicesHas(tc.o.Drop, "GOOGLE_") {
			t.Errorf("%s inherits other Google credentials: drop %v", tc.line, tc.o.Drop)
		}
	}
}

func slicesHas(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// Scenario: The token is masked
func TestTokenIsMaskedBeforeOpenTofu(t *testing.T) {
	f, c := changes(), job(t)
	masked := ""
	c.Mask = func(s string) { masked = s }
	f.onCall = func(line string, _ run.Opts) {
		if strings.HasPrefix(line, "tofu") && masked != "tok" {
			t.Errorf("%s before the token was masked", line)
		}
	}
	if err := stage.Plan(context.Background(), f, c); err != nil || masked != "tok" {
		t.Fatal(err, masked)
	}
}

// Scenario: The identity can't be used
func TestNoTokenStopsBeforeTheStateAndOpenTofu(t *testing.T) {
	for name, a := range map[string]answer{
		"fails": {"gcloud auth", run.Result{Code: 1, Stderr: "denied"}, nil},
		"empty": {"gcloud auth", run.Result{Stdout: "\n"}, nil},
	} {
		f := changes(a)
		err := stage.Plan(context.Background(), f, job(t))
		if err == nil || !strings.Contains(err.Error(), "tackler-workloads-ro@seed.iam.gserviceaccount.com") || len(f.ran("tofu")) != 0 || len(f.ran("gcloud storage")) != 0 {
			t.Errorf("%s: %v, ran %v", name, err, f.calls)
		}
	}
}

// Scenario: Refresh is off and no lock is taken
func TestPlanIsStateOnlyWithoutLock(t *testing.T) {
	f, c := changes(), job(t)
	if err := stage.Plan(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	if len(f.ran("tofu init -input=false -backend-config=bucket=b")) != 1 {
		t.Errorf("%v", f.calls)
	}
	p := f.ran("tofu plan")
	if len(p) != 1 || p[0].line != "tofu plan -input=false -lock=false -refresh=false -detailed-exitcode -out=plan.tfplan" {
		t.Errorf("%v", p)
	}
}

// Scenario: A state exists
func TestGenerationIsReadAsTheReadOnlyAccount(t *testing.T) {
	f, c := changes(), job(t)
	if err := stage.Plan(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	g := f.ran("gcloud storage objects describe gs://b/2-workloads/default.tfstate --format=value(generation)")
	if len(g) != 1 || g[0].o.Env["CLOUDSDK_AUTH_ACCESS_TOKEN"] != "tok" {
		t.Errorf("%v", f.calls)
	}
	if !strings.Contains(read(t, c.OutputFile), "generation=41\n") {
		t.Errorf("outputs %q", read(t, c.OutputFile))
	}
}

// Scenario: No state yet
func TestMissingStateIsGenerationNone(t *testing.T) {
	for _, stderr := range []string{"ERROR: gs://b/2-workloads/default.tfstate Not Found", "HTTPError 404: No such object"} {
		f, c := changes(answer{"gcloud storage", run.Result{Code: 1, Stderr: stderr}, nil}), job(t)
		if err := stage.Plan(context.Background(), f, c); err != nil || !strings.Contains(read(t, c.OutputFile), "generation=none\n") {
			t.Errorf("%q: %v %q", stderr, err, read(t, c.OutputFile))
		}
	}
}

// Scenario: The state can't be read
func TestUnreadableStateStopsBeforePlanning(t *testing.T) {
	for name, a := range map[string]answer{
		"denied":     {"gcloud storage", run.Result{Code: 1, Stderr: "403 Forbidden"}, nil},
		"not number": {"gcloud storage", run.Result{Stdout: "abc\n"}, nil},
		"empty":      {"gcloud storage", run.Result{}, nil},
	} {
		f := changes(a)
		err := stage.Plan(context.Background(), f, job(t))
		if title(err) != "2-workloads: can't read the state" || len(f.ran("tofu")) != 0 {
			t.Errorf("%s: %v, ran %v", name, err, f.calls)
		}
	}
}

// Scenario: A plan with changes
func TestPlanWithChangesReportsAndKeepsThePlan(t *testing.T) {
	c := job(t)
	dir := filepath.Join(c.RepoDir, "tofu", c.Stage)
	f := changes()
	f.onCall = func(line string, o run.Opts) {
		if strings.HasPrefix(line, "tofu plan") {
			_ = os.WriteFile(filepath.Join(o.Dir, "plan.tfplan"), []byte("x"), 0o644)
		}
	}
	if err := stage.Plan(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	if got := read(t, c.OutputFile); got != "changes=true\ngeneration=41\nmodules=[\"unit\"]\n" {
		t.Errorf("outputs %q", got)
	}
	if s := read(t, c.SummaryFile); !strings.Contains(s, "## Stage 2-workloads\n") || !strings.Contains(s, "```\n+ project\n```") {
		t.Errorf("summary %q", s)
	}
	if _, err := os.Stat(filepath.Join(dir, "plan.tfplan")); err != nil {
		t.Error("plan.tfplan removed")
	}
}

// Scenario: A plan without changes
func TestPlanWithoutChangesRemovesThePlan(t *testing.T) {
	c := job(t)
	dir := filepath.Join(c.RepoDir, "tofu", c.Stage)
	f := changes(answer{"tofu plan", run.Result{Code: 0}, nil})
	f.onCall = func(line string, o run.Opts) {
		if strings.HasPrefix(line, "tofu plan") {
			_ = os.WriteFile(filepath.Join(o.Dir, "plan.tfplan"), []byte("x"), 0o644)
		}
	}
	if err := stage.Plan(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	if got := read(t, c.OutputFile); got != "changes=false\ngeneration=41\nmodules=[]\n" {
		t.Errorf("outputs %q", got)
	}
	if s := read(t, c.SummaryFile); !strings.Contains(s, "## Stage 2-workloads\n") || !strings.Contains(s, "No changes.") {
		t.Errorf("summary %q", s)
	}
	if len(f.ran("tofu show")) != 0 {
		t.Errorf("showed a plan without changes")
	}
	if _, err := os.Stat(filepath.Join(dir, "plan.tfplan")); !os.IsNotExist(err) {
		t.Error("plan.tfplan left behind")
	}
}

// Scenario: Plan text too long for the run page
func TestLongPlanTextIsCut(t *testing.T) {
	c := job(t)
	long := strings.Repeat("a", 300_000) + "TAIL"
	f := changes(answer{"tofu show -no-color", run.Result{Stdout: long}, nil})
	if err := stage.Plan(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	s := read(t, c.SummaryFile)
	if strings.Contains(s, "TAIL") || !strings.Contains(s, strings.Repeat("a", 300_000)) || !strings.Contains(strings.ToLower(s), "cut") {
		t.Errorf("summary of %d characters", len(s))
	}
}

// Scenario: OpenTofu fails
func TestOpenTofuFailureWritesNoOutputs(t *testing.T) {
	for want, a := range map[string]answer{
		"2-workloads: init failed": {"tofu init", run.Result{Code: 1}, nil},
		"2-workloads: plan failed": {"tofu plan", run.Result{Code: 1}, nil},
	} {
		c := job(t)
		err := stage.Plan(context.Background(), changes(a), c)
		if title(err) != want || read(t, c.OutputFile) != "" {
			t.Errorf("%s: %v, outputs %q", want, err, read(t, c.OutputFile))
		}
	}
}

func TestNoGitHubFilesOutsideActions(t *testing.T) {
	c := job(t)
	c.OutputFile, c.SummaryFile = "", ""
	if err := stage.Plan(context.Background(), changes(), c); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidConfigCallsNothing(t *testing.T) {
	c := job(t)
	c.Bucket = ""
	f := changes()
	if err := stage.Plan(context.Background(), f, c); err == nil || len(f.calls) != 0 {
		t.Fatal(err, f.calls)
	}
}
