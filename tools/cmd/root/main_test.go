package main

// Behaviour tests: the command as the workflows run it, with GitHub's environment and a fake
// gcloud and tofu.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/tools/internal/run"
)

const stateKey = "projects/seed/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000"

// actions is a GitHub Actions job: a workspace with the roots, and its output files.
func actions(t *testing.T, extra map[string]string) (func(string) string, string) {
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
	return func(k string) string { return env[k] }, ws
}

func fake(more ...run.Response) *run.Fake {
	return &run.Fake{Responses: append([]run.Response{
		{Prefix: "gcloud kms keys list", Result: run.Result{Stdout: stateKey + "\n"}},
		{Prefix: "gcloud auth print-access-token", Result: run.Result{Stdout: "ya29.token\n"}},
	}, more...)}
}

func TestUsage(t *testing.T) {
	var out strings.Builder
	if code := cli(context.Background(), []string{"plan"}, func(string) string { return "" }, &run.Fake{}, &out); code != 2 || !strings.Contains(out.String(), "usage") {
		t.Fatalf("code %d, %q", code, out.String())
	}
}

func TestMissingSettingIsAnnotated(t *testing.T) {
	getenv, _ := actions(t, map[string]string{"KEYRING": ""})
	var out strings.Builder
	f := &run.Fake{}
	if code := cli(context.Background(), []string{"plan", "1-resman"}, getenv, f, &out); code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(out.String(), "::error title=root::KEYRING is not set") || len(f.Calls) != 0 {
		t.Errorf("out %q, calls %v", out.String(), f.Lines())
	}
}

func TestPlanThenApply(t *testing.T) {
	getenv, ws := actions(t, nil)
	var out strings.Builder
	f := fake(
		run.Response{Prefix: "gcloud storage objects describe", Result: run.Result{Stdout: "41\n"}},
		run.Response{Prefix: "tofu plan", Result: run.Result{Code: 2}},
		run.Response{Prefix: "tofu show -json", Result: run.Result{Stdout: `{"resource_changes":[{"module_address":"module.unit[\"weave\"]","change":{"actions":["create"]}}]}`}},
		run.Response{Prefix: "tofu show -no-color", Result: run.Result{Stdout: "+ project"}},
	)
	if code := cli(context.Background(), []string{"plan", "2-workloads"}, getenv, f, &out); code != 0 {
		t.Fatalf("plan: code %d, %s", code, out.String())
	}
	if !strings.Contains(out.String(), "::add-mask::ya29.token") {
		t.Error("token not masked in the log")
	}
	outputs, _ := os.ReadFile(filepath.Join(ws, "out"))
	if string(outputs) != "changes=true\ngeneration=41\nmodules=[\"unit\"]\nrefresh=state\n" {
		t.Errorf("outputs: %q", outputs)
	}

	// Apply, as the workflow calls it with the plan's generation.
	getenv2 := func(k string) string {
		if k == "PLANNED_GENERATION" {
			return "41"
		}
		return getenv(k)
	}
	out.Reset()
	f = fake(run.Response{Prefix: "gcloud storage objects describe", Result: run.Result{Stdout: "41\n"}})
	if code := cli(context.Background(), []string{"apply", "2-workloads"}, getenv2, f, &out); code != 0 {
		t.Fatalf("apply: code %d, %s", code, out.String())
	}
	lines := f.Lines()
	if !strings.Contains(lines[1], "tackler-workloads-rw@seed") || lines[len(lines)-1] != "tofu apply -input=false plan.tfplan" {
		t.Errorf("apply calls: %v", lines)
	}
}

func TestDriftInApplyStopsAsWriter(t *testing.T) {
	getenv, ws := actions(t, map[string]string{"IDENTITY": "rw"})
	var out strings.Builder
	f := fake(
		run.Response{Prefix: "tofu plan -refresh-only", Result: run.Result{Code: 2}},
		run.Response{Prefix: "tofu show -no-color", Result: run.Result{Stdout: "~ folder renamed"}},
	)
	if code := cli(context.Background(), []string{"drift", "1-resman"}, getenv, f, &out); code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(f.Lines()[1], "tackler-resman-rw@seed") {
		t.Errorf("identity: %s", f.Lines()[1])
	}
	if !strings.Contains(out.String(), "::error title=1-resman: drift::") {
		t.Errorf("annotation: %q", out.String())
	}
	if b, _ := os.ReadFile(filepath.Join(ws, "summary")); !strings.Contains(string(b), "~ folder renamed") {
		t.Errorf("summary: %q", b)
	}
}

func TestUnknownRootAnnotated(t *testing.T) {
	getenv, _ := actions(t, nil)
	var out strings.Builder
	if code := cli(context.Background(), []string{"plan", "3-extra"}, getenv, &run.Fake{}, &out); code != 1 || !strings.Contains(out.String(), `unknown root "3-extra"`) {
		t.Fatalf("code %d, %q", code, out.String())
	}
}
