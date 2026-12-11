package root_test

import (
	"github.com/tunnel49/tackler/internal/root"

	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
)

func cfg(t *testing.T, mode, name string) root.Config {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "tofu", name), 0o755); err != nil {
		t.Fatal(err)
	}
	return root.Config{
		Mode: mode, Root: name,
		Bucket: "t49-st4te1", KeyRing: "projects/seed/locations/europe-north1/keyRings/t49-r1ng00", SeedProject: "seed",
		RepoDir:     dir,
		OutputFile:  filepath.Join(dir, "out"),
		SummaryFile: filepath.Join(dir, "summary"),
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, _ := os.ReadFile(p)
	return string(b)
}

func TestChangedModules(t *testing.T) {
	var p root.PlanJSON
	for _, rc := range []struct {
		addr    string
		actions []string
	}{
		{"module.labels", []string{"create"}},
		{`module.labels.module.inner["x"]`, []string{"update"}},
		{`module.unit["weave"]`, []string{"delete", "create"}},
		{"module.dns", []string{"no-op"}},
		{"module.repos", []string{"read"}},
		{"", []string{"create"}},
	} {
		p.ResourceChanges = append(p.ResourceChanges, struct {
			ModuleAddress string `json:"module_address"`
			Change        struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		}{ModuleAddress: rc.addr})
		p.ResourceChanges[len(p.ResourceChanges)-1].Change.Actions = rc.actions
	}
	if got := root.ChangedModules(p); !reflect.DeepEqual(got, []string{"labels", "unit"}) {
		t.Fatalf("got %v", got)
	}
	if got := root.ChangedModules(root.PlanJSON{}); len(got) != 0 {
		t.Fatalf("empty plan: got %v", got)
	}
}

func TestValidate(t *testing.T) {
	good := cfg(t, "plan", "1-resman")
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(*root.Config){
		"mode":       func(c *root.Config) { c.Mode = "destroy" },
		"root":       func(c *root.Config) { c.Root = "3-extra" },
		"bucket":     func(c *root.Config) { c.Bucket = "" },
		"keyring":    func(c *root.Config) { c.KeyRing = "projects/seed/keyRings/tackler" },
		"generation": func(c *root.Config) { c.Mode = "apply" },
		"refresh":    func(c *root.Config) { c.Refresh = "partial" },
	} {
		c := good
		mut(&c)
		if err := c.Validate(); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestServiceAccountAndEncryption(t *testing.T) {
	c := cfg(t, "apply", "2-workloads")
	if got := c.ServiceAccount(); got != "tackler-workloads-rw@seed.iam.gserviceaccount.com" {
		t.Fatal(got)
	}
	c.Mode = "drift"
	if got := c.ServiceAccount(); got != "tackler-workloads-ro@seed.iam.gserviceaccount.com" {
		t.Fatal("daily drift check:", got)
	}
	c.Writer = true
	if got := c.ServiceAccount(); got != "tackler-workloads-rw@seed.iam.gserviceaccount.com" {
		t.Fatal("drift check in Apply:", got)
	}
	if e := root.Encryption("projects/seed/locations/l/keyRings/r/cryptoKeys/t49-abc123"); !strings.Contains(e, `kms_encryption_key = "projects/seed/locations/l/keyRings/r/cryptoKeys/t49-abc123"`) {
		t.Fatal(e)
	}
}

func TestPlanWithChanges(t *testing.T) {
	c := cfg(t, "plan", "2-workloads")
	f := &run.Fake{Responses: []run.Response{
		{Prefix: "gcloud kms keys list --project=seed --location=europe-north1 --keyring=t49-r1ng00 --filter=labels.tackler-role=state-", Result: run.Result{Stdout: "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000\n"}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok\n"}},
		{Prefix: "gcloud storage objects describe", Result: run.Result{Stdout: "17\n"}},
		{Prefix: "tofu plan", Result: run.Result{Code: 2}},
		{Prefix: "tofu show -json", Result: run.Result{Stdout: `{"resource_changes":[{"module_address":"module.labels","change":{"actions":["create"]}}]}`}},
		{Prefix: "tofu show -no-color", Result: run.Result{Stdout: "+ label"}},
	}}
	var masked string
	c.Mask = func(s string) { masked = s }
	if err := root.Run(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	if masked != "tok" {
		t.Errorf("token not masked: %q", masked)
	}
	lines := f.Lines()
	if lines[1] != "gcloud auth print-access-token --impersonate-service-account=tackler-workloads-ro@seed.iam.gserviceaccount.com" {
		t.Errorf("identity: %s", lines[1])
	}
	if !slicesContain(lines, "tofu init -input=false -backend-config=bucket=t49-st4te1") {
		t.Errorf("init: %v", lines)
	}
	if !slicesContain(lines, "tofu plan -input=false -lock=false -detailed-exitcode -out=plan.tfplan -refresh=false") {
		t.Errorf("plan: %v", lines)
	}
	for _, call := range f.Calls {
		if call.Name == "tofu" && (call.Opts.Env["GOOGLE_OAUTH_ACCESS_TOKEN"] != "tok" || !strings.Contains(call.Opts.Env["TF_ENCRYPTION"], "cryptoKeys/t49-k3y000")) {
			t.Errorf("tofu without the root's credentials: %s", call.Line())
		}
		if call.Name == "tofu" && call.Opts.Dir != filepath.Join(c.RepoDir, "tofu", "2-workloads") {
			t.Errorf("tofu in %s", call.Opts.Dir)
		}
	}
	if got := read(t, c.OutputFile); got != "changes=true\ngeneration=17\nmodules=[\"labels\"]\nrefresh=state\n" {
		t.Errorf("outputs: %q", got)
	}
	if !strings.Contains(read(t, c.SummaryFile), "## Root 2-workloads\n\n_Planned against the state only; live objects are compared after approval._\n\n```\n+ label\n```") {
		t.Errorf("summary: %q", read(t, c.SummaryFile))
	}
}

func TestPlanNoChangesFirstRun(t *testing.T) {
	c := cfg(t, "plan", "0-bootstrap")
	f := &run.Fake{Responses: []run.Response{
		{Prefix: "gcloud kms keys list --project=seed --location=europe-north1 --keyring=t49-r1ng00 --filter=labels.tackler-role=state-", Result: run.Result{Stdout: "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000\n"}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
		{Prefix: "gcloud storage objects describe", Result: run.Result{Code: 1, Stderr: "not found"}},
	}}
	if err := root.Run(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	if got := read(t, c.OutputFile); got != "changes=false\ngeneration=none\nmodules=[]\nrefresh=state\n" {
		t.Errorf("outputs: %q", got)
	}
}

func TestPlanFails(t *testing.T) {
	c := cfg(t, "plan", "1-resman")
	f := &run.Fake{Responses: []run.Response{
		{Prefix: "gcloud kms keys list --project=seed --location=europe-north1 --keyring=t49-r1ng00 --filter=labels.tackler-role=state-", Result: run.Result{Stdout: "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000\n"}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
		{Prefix: "gcloud storage objects describe", Result: run.Result{Code: 1, Stderr: "ERROR: (gcloud.storage.objects.describe) gs://b/x/default.tfstate not found: 404."}},
		{Prefix: "tofu plan", Result: run.Result{Code: 1}},
	}}
	var e *root.Error
	if err := root.Run(context.Background(), f, c); !errors.As(err, &e) || e.Title != "1-resman: plan failed" {
		t.Fatalf("got %v", err)
	}
}

func TestNoIdentity(t *testing.T) {
	c := cfg(t, "plan", "1-resman")
	f := &run.Fake{Responses: []run.Response{
		{Prefix: "gcloud kms keys list --project=seed --location=europe-north1 --keyring=t49-r1ng00 --filter=labels.tackler-role=state-", Result: run.Result{Stdout: "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000\n"}},
		{Prefix: "gcloud auth", Result: run.Result{Code: 1}},
	}}
	if err := root.Run(context.Background(), f, c); err == nil || !strings.Contains(err.Error(), "tackler-resman-ro@seed") {
		t.Fatalf("got %v", err)
	}
	if len(f.Calls) != 2 {
		t.Errorf("ran more after failing to get an identity: %v", f.Lines())
	}
}

func TestApplyRefusesMovedState(t *testing.T) {
	c := cfg(t, "apply", "2-workloads")
	c.PlannedGeneration = "17"
	f := &run.Fake{Responses: []run.Response{
		{Prefix: "gcloud kms keys list --project=seed --location=europe-north1 --keyring=t49-r1ng00 --filter=labels.tackler-role=state-", Result: run.Result{Stdout: "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000\n"}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
		{Prefix: "gcloud storage objects describe", Result: run.Result{Stdout: "18"}},
	}}
	var e *root.Error
	if err := root.Run(context.Background(), f, c); !errors.As(err, &e) || e.Title != "2-workloads: state changed" {
		t.Fatalf("got %v", err)
	}
	for _, l := range f.Lines() {
		if strings.HasPrefix(l, "tofu") {
			t.Errorf("ran %s after the state moved", l)
		}
	}
}

func TestApply(t *testing.T) {
	c := cfg(t, "apply", "0-bootstrap")
	c.PlannedGeneration = "none"
	bin := filepath.Join(c.RepoDir, "tofu", "0-bootstrap", ".terraform", "providers", "x", "provider")
	_ = os.MkdirAll(filepath.Dir(bin), 0o755)
	_ = os.WriteFile(bin, nil, 0o644)
	f := &run.Fake{Responses: []run.Response{
		{Prefix: "gcloud kms keys list --project=seed --location=europe-north1 --keyring=t49-r1ng00 --filter=labels.tackler-role=state-", Result: run.Result{Stdout: "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000\n"}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
		{Prefix: "gcloud storage objects describe", Result: run.Result{Code: 1, Stderr: "ERROR: (gcloud.storage.objects.describe) gs://b/x/default.tfstate not found: 404."}},
	}}
	if err := root.Run(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	if lines := f.Lines(); lines[1] != "gcloud auth print-access-token --impersonate-service-account=tackler-bootstrap-rw@seed.iam.gserviceaccount.com" || lines[len(lines)-1] != "tofu apply -input=false plan.tfplan" {
		t.Errorf("calls: %v", lines)
	}
	if got := f.Calls[len(f.Calls)-1].Opts.Env["TF_VAR_bootstrap_state_key"]; got != "t49-k3y000" {
		t.Errorf("root 0 not told its state key: %q", got)
	}
	if st, _ := os.Stat(bin); st.Mode().Perm()&0o100 == 0 {
		t.Error("provider binary not made executable")
	}
}

func slicesContain(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestStateKeyMustBeUnique(t *testing.T) {
	f := &run.Fake{Responses: []run.Response{{Prefix: "gcloud kms keys list", Result: run.Result{Stdout: "a\nb\n"}}}}
	if _, err := root.StateKey(context.Background(), f, "projects/p/locations/l/keyRings/r", "1-resman"); err == nil || !strings.Contains(err.Error(), "found 2") {
		t.Fatalf("got %v", err)
	}
	f = &run.Fake{}
	if _, err := root.StateKey(context.Background(), f, "projects/p/locations/l/keyRings/r", "1-resman"); err == nil || !strings.Contains(err.Error(), "found 0") {
		t.Fatalf("got %v", err)
	}
}

const keyList = "gcloud kms keys list --project=seed --location=europe-north1 --keyring=t49-r1ng00 --filter=labels.tackler-role=state-"
const keyName = "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000\n"

func TestPlanRefreshKinds(t *testing.T) {
	for refresh, want := range map[string]string{
		"full": "tofu plan -input=false -lock=false -detailed-exitcode -out=plan.tfplan",
		"only": "tofu plan -input=false -lock=false -detailed-exitcode -out=plan.tfplan -refresh-only",
	} {
		c := cfg(t, "plan", "1-resman")
		c.Refresh = refresh
		f := &run.Fake{Responses: []run.Response{
			{Prefix: keyList, Result: run.Result{Stdout: keyName}},
			{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
			{Prefix: "gcloud storage objects describe", Result: run.Result{Code: 1, Stderr: "ERROR: (gcloud.storage.objects.describe) gs://b/x/default.tfstate not found: 404."}},
		}}
		if err := root.Run(context.Background(), f, c); err != nil {
			t.Fatal(err)
		}
		if !slicesContain(f.Lines(), want) {
			t.Errorf("%s: %v", refresh, f.Lines())
		}
		if !strings.HasSuffix(read(t, c.OutputFile), "refresh="+refresh+"\n") {
			t.Errorf("%s: outputs %q", refresh, read(t, c.OutputFile))
		}
	}
}

// In Apply the root arrives initialised: the drift check runs read-only, without init.
func TestDriftNone(t *testing.T) {
	c := cfg(t, "drift", "1-resman")
	_ = os.MkdirAll(filepath.Join(c.RepoDir, "tofu", "1-resman", ".terraform"), 0o755)
	f := &run.Fake{Responses: []run.Response{
		{Prefix: keyList, Result: run.Result{Stdout: keyName}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
	}}
	if err := root.Run(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	lines := f.Lines()
	if lines[1] != "gcloud auth print-access-token --impersonate-service-account=tackler-resman-ro@seed.iam.gserviceaccount.com" {
		t.Errorf("identity: %s", lines[1])
	}
	if want := []string{"tofu plan -refresh-only -input=false -lock=false -detailed-exitcode -out=drift.tfplan"}; !reflect.DeepEqual(lines[2:], want) {
		t.Errorf("calls: %v", lines[2:])
	}
	if got := read(t, c.OutputFile); got != "drift=false\n" {
		t.Errorf("outputs: %q", got)
	}
}

func TestDriftFound(t *testing.T) {
	c := cfg(t, "drift", "2-workloads")
	dir := filepath.Join(c.RepoDir, "tofu", "2-workloads")
	f := &run.Fake{Responses: []run.Response{
		{Prefix: keyList, Result: run.Result{Stdout: keyName}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
		{Prefix: "tofu plan", Result: run.Result{Code: 2}},
		{Prefix: "tofu show -json drift.tfplan", Result: run.Result{Stdout: `{"resource_drift":[{"address":"google_folder.units","change":{"actions":["update"],"before":{"display_name":"units"},"after":{"display_name":"renamed"}}}]}`}},
		{Prefix: "tofu show -no-color drift.tfplan", Result: run.Result{Stdout: "~ description changed"}},
	}}
	f.OnRun = func(call run.Call) {
		if call.Name == "tofu" && call.Args[0] == "plan" {
			_ = os.WriteFile(filepath.Join(dir, "drift.tfplan"), nil, 0o644)
		}
	}
	var e *root.Error
	if err := root.Run(context.Background(), f, c); !errors.As(err, &e) || e.Title != "2-workloads: drift" {
		t.Fatalf("got %v", err)
	}
	if !slicesContain(f.Lines(), "tofu init -input=false -backend-config=bucket=t49-st4te1") {
		t.Errorf("a checkout must be initialised: %v", f.Lines())
	}
	for _, l := range f.Lines() {
		if strings.HasPrefix(l, "tofu apply") {
			t.Errorf("drift check applied: %s", l)
		}
	}
	if got := read(t, c.OutputFile); got != "drift=true\n" {
		t.Errorf("outputs: %q", got)
	}
	report := read(t, filepath.Join(dir, "drift.md"))
	if !strings.Contains(report, "## Root 2-workloads: drift") || !strings.Contains(report, "~ description changed") {
		t.Errorf("drift.md: %q", report)
	}
	if read(t, c.SummaryFile) != report {
		t.Error("summary differs from drift.md")
	}
	if _, err := os.Stat(filepath.Join(dir, "drift.tfplan")); err == nil {
		t.Error("the refresh-only plan was left behind")
	}
}

func TestDriftCheckFails(t *testing.T) {
	c := cfg(t, "drift", "0-bootstrap")
	f := &run.Fake{Responses: []run.Response{
		{Prefix: keyList, Result: run.Result{Stdout: keyName}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
		{Prefix: "tofu plan", Result: run.Result{Code: 1}},
	}}
	var e *root.Error
	if err := root.Run(context.Background(), f, c); !errors.As(err, &e) || e.Title != "0-bootstrap: drift check failed" {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(c.RepoDir, "tofu", "0-bootstrap", "drift.md")); err == nil {
		t.Error("a failed check wrote a drift report")
	}
}

// Only a missing state object means "no state yet"; any other failure stops the run, so apply
// never runs over a state it couldn't read.
func TestUnreadableStateStops(t *testing.T) {
	c := cfg(t, "plan", "1-resman")
	f := &run.Fake{Responses: []run.Response{
		{Prefix: keyList, Result: run.Result{Stdout: keyName}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "tok"}},
		{Prefix: "gcloud storage objects describe", Result: run.Result{Code: 1, Stderr: "ERROR: 403 permission denied"}},
	}}
	var e *root.Error
	if err := root.Run(context.Background(), f, c); !errors.As(err, &e) || e.Title != "1-resman: can't read the state" {
		t.Fatalf("got %v", err)
	}
	for _, l := range f.Lines() {
		if strings.HasPrefix(l, "tofu plan") {
			t.Errorf("planned without knowing the state: %s", l)
		}
	}
}

func TestDrifted(t *testing.T) {
	var p root.DriftJSON
	js := `{"resource_drift":[
		{"address":"a.etag","type":"google_project_iam_member","change":{"actions":["update"],"before":{"etag":"1","role":"r"},"after":{"etag":"2","role":"r"}}},
		{"address":"a.empty","change":{"actions":["update"],"before":{"labels":null,"tags":[]},"after":{"labels":{},"tags":null}}},
		{"address":"a.real","type":"google_project_iam_member","change":{"actions":["update"],"before":{"etag":"1","description":"x"},"after":{"etag":"2","description":"y"}}},
		{"address":"a.updated","type":"google_storage_bucket","change":{"actions":["update"],"before":{"updated":"1"},"after":{"updated":"2"}}},
		{"address":"a.otheretag","type":"google_folder","change":{"actions":["update"],"before":{"etag":"1"},"after":{"etag":"2"}}},
		{"address":"a.nested","change":{"actions":["update"],"before":{"versioning":[{"enabled":true}]},"after":{"versioning":[{"enabled":false}]}}},
		{"address":"a.gone","change":{"actions":["delete"],"before":{"role":"r"},"after":null}},
		{"address":"a.read","change":{"actions":["read"]}}
	]}`
	if err := json.Unmarshal([]byte(js), &p); err != nil {
		t.Fatal(err)
	}
	if got, want := p.Drifted(), []string{"a.real", "a.otheretag", "a.nested", "a.gone"}; !reflect.DeepEqual(got, want) {
		t.Errorf("drifted %v, want %v", got, want)
	}
}
