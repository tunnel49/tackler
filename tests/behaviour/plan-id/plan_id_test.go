package behaviour_test

// Behaviour tests: the built command as plan.yaml and apply.yaml run it.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

const sha = "aaaabbbbccccddddeeeeffff0000111122223333"

func output(t *testing.T, file string) map[string]string {
	t.Helper()
	b, _ := os.ReadFile(file)
	out := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		k, v, _ := strings.Cut(l, "=")
		out[k] = v
	}
	return out
}

// Plan seals; Apply checks the run, then opens the same files under that ID.
func TestSealCheckOpen(t *testing.T) {
	bin := clitest.Build(t, "./cmd/plan-id")
	f := clitest.NewFake(t, false)
	ws := t.TempDir()
	tofu := filepath.Join(ws, "tofu")
	_ = os.MkdirAll(filepath.Join(tofu, "2-workloads", ".terraform"), 0o755)
	_ = os.WriteFile(filepath.Join(tofu, "2-workloads", "plan.tfplan"), []byte("plan"), 0o644)
	sealOut, summary := filepath.Join(ws, "seal.out"), filepath.Join(ws, "summary.md")
	res := f.Run(bin, ws, map[string]string{
		"GITHUB_RUN_ID": "555", "GITHUB_SHA": sha, "REFRESH": "state", "CHANGES_2": "true", "GENERATION_2": "9",
		"MODULES": `["repos","dns"]`, "GITHUB_OUTPUT": sealOut, "GITHUB_STEP_SUMMARY": summary,
		"GITHUB_SERVER_URL": "https://github.com", "GITHUB_REPOSITORY": "tunnel49/tackler",
	}, "seal", "tofu")
	id := output(t, sealOut)["id"]
	if res.Code != 0 || !strings.HasPrefix(id, "555-") {
		t.Fatalf("%+v id %q", res, id)
	}
	if b, _ := os.ReadFile(summary); !strings.Contains(string(b), id) || !strings.Contains(string(b), "https://github.com/tunnel49/tackler/actions/workflows/apply.yaml") {
		t.Errorf("summary: %s", b)
	}

	run := filepath.Join(ws, "run.json")
	_ = os.WriteFile(run, []byte(`{"id":555,"path":".github/workflows/plan.yaml","head_branch":"main","head_sha":"`+sha+`","event":"push","status":"completed","conclusion":"success","repository":{"full_name":"tunnel49/tackler"}}`), 0o644)
	applyOut := filepath.Join(ws, "apply.out")
	applyEnv := map[string]string{"PLAN_ID": id, "GITHUB_SHA": sha, "GITHUB_REPOSITORY": "tunnel49/tackler", "GITHUB_OUTPUT": applyOut}
	if res := f.Run(bin, ws, applyEnv, "check-run", run); res.Code != 0 {
		t.Fatalf("check-run: %+v", res)
	}
	if res := f.Run(bin, ws, applyEnv, "open", "tofu"); res.Code != 0 {
		t.Fatalf("open: %+v", res)
	}
	got := output(t, applyOut)
	for k, v := range map[string]string{"run": "555", "refresh": "state", "changes_0": "false", "changes_2": "true", "generation_2": "9", "modules": `["repos","dns"]`} {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}

	// A swapped plan, or a commit after the plan, is refused.
	_ = os.WriteFile(filepath.Join(tofu, "2-workloads", "plan.tfplan"), []byte("other plan"), 0o644)
	if res := f.Run(bin, ws, applyEnv, "open", "tofu"); res.Code != 1 || !strings.Contains(res.Output, "::error title=plan ID::") {
		t.Errorf("opened a swapped plan: %+v", res)
	}
	applyEnv["GITHUB_SHA"] = strings.Repeat("9", 40)
	if res := f.Run(bin, ws, applyEnv, "check-run", run); res.Code != 1 || !strings.Contains(res.Output, "main has moved") {
		t.Errorf("accepted a plan of an older commit: %+v", res)
	}
}

func TestBadPlanID(t *testing.T) {
	bin := clitest.Build(t, "./cmd/plan-id")
	f := clitest.NewFake(t, false)
	res := f.Run(bin, t.TempDir(), map[string]string{"PLAN_ID": "yes please"}, "check-run", "run.json")
	if res.Code != 1 || !strings.Contains(res.Output, "is not a plan ID") {
		t.Fatalf("%+v", res)
	}
}
