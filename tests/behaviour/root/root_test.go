package behaviour_test

// Behaviour tests: the built command as the workflows run it, with GitHub's environment and
// a fake gcloud and tofu on PATH (internal/testsupport/clitest).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

const stateKey = "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000"

// job is a GitHub Actions job: a workspace with the roots, its output files and settings.
func job(t *testing.T, extra map[string]string) (map[string]string, string) {
	t.Helper()
	ws := t.TempDir()
	for _, r := range []string{"0-bootstrap", "1-resman", "2-workloads"} {
		_ = os.MkdirAll(filepath.Join(ws, "tofu", r), 0o755)
	}
	env := map[string]string{
		"GITHUB_ACTIONS":      "true",
		"GITHUB_WORKSPACE":    ws,
		"GITHUB_OUTPUT":       filepath.Join(ws, "out"),
		"GITHUB_STEP_SUMMARY": filepath.Join(ws, "summary"),
		"STATE_BUCKET":        "t49-tackler-state-abc123",
		"KEYRING":             "projects/seed/locations/europe-north1/keyRings/t49-r1ng00",
		"SEED_PROJECT":        "seed",
	}
	for k, v := range extra {
		env[k] = v
	}
	return env, ws
}

func fake(t *testing.T, more ...clitest.Rule) *clitest.Fake {
	return clitest.NewFake(t, false, append([]clitest.Rule{
		{Prefix: "gcloud kms keys list", Stdout: stateKey + "\n"},
		{Prefix: "gcloud auth print-access-token", Stdout: "ya29.token\n"},
	}, more...)...)
}

func read(p string) string {
	b, _ := os.ReadFile(p)
	return string(b)
}

func TestUsage(t *testing.T) {
	bin := clitest.Build(t, "./cmd/root")
	res := fake(t).Run(bin, t.TempDir(), nil, "plan")
	if res.Code != 2 || !strings.Contains(res.Output, "usage") {
		t.Fatalf("%+v", res)
	}
}

func TestMissingSettingStopsBeforeAnyCall(t *testing.T) {
	bin := clitest.Build(t, "./cmd/root")
	env, ws := job(t, map[string]string{"KEYRING": ""})
	f := fake(t)
	res := f.Run(bin, ws, env, "plan", "1-resman")
	if res.Code != 1 || !strings.Contains(res.Output, "::error title=root::KEYRING is not set") {
		t.Fatalf("%+v", res)
	}
	if len(f.Calls()) != 0 {
		t.Errorf("ran %v", f.Lines())
	}
}

func TestPlanAgainstStateThenApply(t *testing.T) {
	bin := clitest.Build(t, "./cmd/root")
	env, ws := job(t, nil)
	f := fake(t,
		clitest.Rule{Prefix: "gcloud storage objects describe", Stdout: "41\n"},
		clitest.Rule{Prefix: "tofu plan", Code: 2},
		clitest.Rule{Prefix: "tofu show -json", Stdout: `{"resource_changes":[{"module_address":"module.unit[\"weave\"]","change":{"actions":["create"]}}]}`},
		clitest.Rule{Prefix: "tofu show -no-color", Stdout: "+ project"},
	)
	res := f.Run(bin, ws, env, "plan", "2-workloads")
	if res.Code != 0 {
		t.Fatalf("plan: %+v", res)
	}
	if !strings.Contains(res.Output, "::add-mask::ya29.token") {
		t.Error("token not masked in the log")
	}
	if !f.Has("gcloud auth print-access-token --impersonate-service-account=tackler-workloads-ro@seed.iam.gserviceaccount.com") {
		t.Errorf("plan identity: %v", f.Lines())
	}
	if !f.Has("tofu plan -input=false -lock=false -detailed-exitcode -out=plan.tfplan -refresh=false") {
		t.Errorf("plan is not state-only: %v", f.Lines())
	}
	for _, c := range f.Calls() {
		if strings.HasPrefix(c.Line, "tofu") {
			if c.Env["GOOGLE_OAUTH_ACCESS_TOKEN"] != "ya29.token" || !strings.Contains(c.Env["TF_ENCRYPTION"], "cryptoKeys/t49-k3y000") {
				t.Errorf("tofu without the root's credentials: %s", c.Line)
			}
			if c.Dir != filepath.Join(ws, "tofu", "2-workloads") {
				t.Errorf("tofu ran in %s", c.Dir)
			}
		}
	}
	if got := read(env["GITHUB_OUTPUT"]); got != "changes=true\ngeneration=41\nmodules=[\"unit\"]\nrefresh=state\n" {
		t.Errorf("outputs: %q", got)
	}
	if !strings.Contains(read(env["GITHUB_STEP_SUMMARY"]), "+ project") {
		t.Error("plan not on the run page")
	}

	// Apply, as the workflow calls it with the plan's generation.
	env["PLANNED_GENERATION"] = "41"
	f = fake(t, clitest.Rule{Prefix: "gcloud storage objects describe", Stdout: "41\n"})
	if res := f.Run(bin, ws, env, "apply", "2-workloads"); res.Code != 0 {
		t.Fatalf("apply: %+v", res)
	}
	lines := f.Lines()
	if !f.Has("gcloud auth print-access-token --impersonate-service-account=tackler-workloads-rw@seed.iam.gserviceaccount.com") || lines[len(lines)-1] != "tofu apply -input=false plan.tfplan" {
		t.Errorf("apply calls: %v", lines)
	}
}

func TestApplyRefusesMovedState(t *testing.T) {
	bin := clitest.Build(t, "./cmd/root")
	env, ws := job(t, map[string]string{"PLANNED_GENERATION": "41"})
	f := fake(t, clitest.Rule{Prefix: "gcloud storage objects describe", Stdout: "42\n"})
	res := f.Run(bin, ws, env, "apply", "1-resman")
	if res.Code != 1 || !strings.Contains(res.Output, "::error title=1-resman: state changed::") {
		t.Fatalf("%+v", res)
	}
	if f.HasPrefix("tofu") {
		t.Errorf("ran tofu after the state moved: %v", f.Lines())
	}
}

func TestDriftInApplyStopsAsWriter(t *testing.T) {
	bin := clitest.Build(t, "./cmd/root")
	env, ws := job(t, map[string]string{"IDENTITY": "rw"})
	f := fake(t,
		clitest.Rule{Prefix: "tofu plan -refresh-only", Code: 2},
		clitest.Rule{Prefix: "tofu show -json drift.tfplan", Stdout: `{"resource_drift":[{"address":"google_folder.units","change":{"actions":["update"],"before":{"display_name":"units"},"after":{"display_name":"renamed"}}}]}`},
		clitest.Rule{Prefix: "tofu show -no-color drift.tfplan", Stdout: "~ folder renamed"},
	)
	res := f.Run(bin, ws, env, "drift", "1-resman")
	if res.Code != 1 || !strings.Contains(res.Output, "::error title=1-resman: drift::") {
		t.Fatalf("%+v", res)
	}
	if !f.Has("gcloud auth print-access-token --impersonate-service-account=tackler-resman-rw@seed.iam.gserviceaccount.com") {
		t.Errorf("identity: %v", f.Lines())
	}
	if f.HasPrefix("tofu apply") {
		t.Error("applied after drift")
	}
	if !strings.Contains(read(env["GITHUB_STEP_SUMMARY"]), "~ folder renamed") || read(env["GITHUB_OUTPUT"]) != "drift=true\n" {
		t.Errorf("summary %q, outputs %q", read(env["GITHUB_STEP_SUMMARY"]), read(env["GITHUB_OUTPUT"]))
	}
}

func TestChangedOutputIsNotDrift(t *testing.T) {
	bin := clitest.Build(t, "./cmd/root")
	env, ws := job(t, map[string]string{"IDENTITY": "rw"})
	f := fake(t,
		clitest.Rule{Prefix: "tofu plan -refresh-only", Code: 2},
		clitest.Rule{Prefix: "tofu show -json drift.tfplan", Stdout: `{"resource_drift":[],"output_changes":{"x":{"actions":["update"]}}}`},
	)
	if res := f.Run(bin, ws, env, "drift", "0-bootstrap"); res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	if read(env["GITHUB_OUTPUT"]) != "drift=false\n" {
		t.Errorf("outputs %q", read(env["GITHUB_OUTPUT"]))
	}
}

// What root 0's first apply left behind looks like drift to a bare refresh-only plan but isn't:
// policy etags that moved as Tackler added more bindings to the same policies, a bucket's
// updated time, and maps the API returns as empty where the state had none.
func TestNoiseIsNotDrift(t *testing.T) {
	bin := clitest.Build(t, "./cmd/root")
	env, ws := job(t, map[string]string{"IDENTITY": "rw"})
	f := fake(t,
		clitest.Rule{Prefix: "tofu plan -refresh-only", Code: 2},
		clitest.Rule{Prefix: "tofu show -json drift.tfplan", Stdout: `{"resource_drift":[` +
			`{"address":"google_project_iam_member.seed[\"bootstrap-ro roles/viewer\"]","type":"google_project_iam_member","change":{"actions":["update"],` +
			`"before":{"etag":"BwZiYTB9kt0=","member":"serviceAccount:ro","role":"roles/viewer","condition":[]},` +
			`"after":{"etag":"BwZiYTD7S7g=","member":"serviceAccount:ro","role":"roles/viewer","condition":[]}}},` +
			`{"address":"google_storage_bucket.state","type":"google_storage_bucket","change":{"actions":["update"],` +
			`"before":{"name":"b","updated":"2026-12-11T18:35:39.739Z"},"after":{"name":"b","updated":"2026-12-11T20:05:11.533Z"}}},` +
			`{"address":"google_secret_manager_secret.gandi[\"gandi-read\"]","type":"google_secret_manager_secret","change":{"actions":["update"],` +
			`"before":{"secret_id":"gandi-read","labels":null,"annotations":null},"after":{"secret_id":"gandi-read","labels":{},"annotations":{}}}}` +
			`]}`},
	)
	if res := f.Run(bin, ws, env, "drift", "0-bootstrap"); res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	if read(env["GITHUB_OUTPUT"]) != "drift=false\n" {
		t.Errorf("outputs %q", read(env["GITHUB_OUTPUT"]))
	}
}

func TestDailyDriftCheckIsReadOnly(t *testing.T) {
	bin := clitest.Build(t, "./cmd/root")
	env, ws := job(t, nil)
	f := fake(t)
	if res := f.Run(bin, ws, env, "drift", "0-bootstrap"); res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	if !f.Has("gcloud auth print-access-token --impersonate-service-account=tackler-bootstrap-ro@seed.iam.gserviceaccount.com") {
		t.Errorf("identity: %v", f.Lines())
	}
	if read(env["GITHUB_OUTPUT"]) != "drift=false\n" {
		t.Errorf("outputs %q", read(env["GITHUB_OUTPUT"]))
	}
}
