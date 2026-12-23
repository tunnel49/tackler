package stage_test

// Unit tests of the run's part in sealing (design.md Decisions 1 and 2; tasks.md 2.6): when
// sealed-plan/ is removed and when it is written, relative to planning and the results.

import (
	"os"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

const runTree = "bbbbccccddddeeeeffff00001111222233334444" // the run's checkout's git tree

func runSettings() map[string]string {
	return map[string]string{"SEED_PROJECT": seed, "STATE_BUCKET": bucket, "KEYRING": ring, "GITHUB_RUN_ID": "555",
		"GITHUB_SERVER_URL": "https://github.com", "GITHUB_REPOSITORY": "tunnel49/tackler", "GITHUB_REF": "refs/heads/main"}
}

// sealFake is runFake with extra answers tried first.
func sealFake(t *testing.T, changed string, extra ...fakecli.Rule) *fakecli.Fake {
	f := fakecli.InProcess(t)
	f.Answer(t, extra...)
	f.Answer(t, runRules(changed)...)
	return f
}

type sealCase struct {
	changed string
	env     map[string]string
	unset   []string
	extra   []fakecli.Rule
}

func sealRunOf(t *testing.T, c sealCase) inproc.Result {
	env := runSettings()
	for k, v := range c.env {
		env[k] = v
	}
	files := appFiles(t)
	files["sealed-plan/plan-meta.json"], files["sealed-plan/2-project-factory/plan.tfplan"] = "stale", "stale"
	return runStage(t, sealFake(t, c.changed, c.extra...), options{Args: []string{"plan-run"}, Invocation: inproc.Invocation{
		Env: env, Unset: c.unset, Dirs: []string{"tofu/0-org-setup", "tofu/2-project-factory", "tofu/2-project-factory", "tofu/2-github", "tofu/3-weave"}, Files: files}})
}

// Scenario: The stage to apply is sealed
func TestARunWithChangesSealsAfterPlanning(t *testing.T) {
	res := sealRunOf(t, sealCase{changed: "2-project-factory"})
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	data, err := os.ReadFile(res.Path("sealed-plan/2-project-factory/plan.tfplan"))
	if err != nil || string(data) != "plan of 2-project-factory" {
		t.Errorf("sealed plan %q %v", data, err)
	}
	record, err := os.ReadFile(res.Path("sealed-plan/plan-meta.json"))
	if err != nil || !strings.Contains(string(record), `"run_id": "555"`) || !strings.Contains(string(record), `"stage": "2-project-factory"`) {
		t.Errorf("record %s %v", record, err)
	}
}

// Scenarios: No plan ID when nothing changed; No plan ID when the run stops
func TestNothingIsSealedWithoutAStageToApply(t *testing.T) {
	cases := map[string]struct {
		c    sealCase
		code int
	}{
		"nothing changed":   {sealCase{}, 0},
		"settings stop":     {sealCase{unset: []string{"SEED_PROJECT"}}, 1},
		"plan fails":        {sealCase{changed: "2-project-factory", extra: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Exit: 1}, "tofu", "plan").In("tofu/2-project-factory")}}, 1},
		"key listing stop":  {sealCase{changed: "2-project-factory", extra: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stdout: "[]"}, "gcloud", listCall...)}}, 1},
		"output unwritable": {sealCase{changed: "2-project-factory", env: map[string]string{"GITHUB_OUTPUT": "/"}}, 1},
		"page unwritable":   {sealCase{changed: "2-project-factory", env: map[string]string{"GITHUB_STEP_SUMMARY": "/"}}, 1},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			res := sealRunOf(t, tc.c)
			if res.Code != tc.code {
				t.Errorf("exit %d, want %d: %s", res.Code, tc.code, res.Stderr)
			}
			if res.Exists("sealed-plan") {
				t.Errorf("sealed-plan/ exists")
			}
		})
	}
}

// Scenario: The stage to apply is sealed (sealing comes before the results)
func TestASealThatFailsStopsBeforeTheResults(t *testing.T) {
	// tofu plan reports changes but leaves no saved plan: there is nothing to seal.
	res := sealRunOf(t, sealCase{changed: "2-project-factory", extra: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Exit: 2}, "tofu", "plan").In("tofu/2-project-factory")}})
	if res.Code != 1 || !strings.HasPrefix(res.Stderr, "::error::") {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	if res.Output != "" || res.Summary != "" || res.Exists("sealed-plan") {
		t.Errorf("output %q, summary %q, sealed-plan/ %v", res.Output, res.Summary, res.Exists("sealed-plan"))
	}
}

// Scenarios: The plan ID on the run page; The plan ID is shown once
func TestTheRunPageShowsThePlanIDOfWhatWasSealed(t *testing.T) {
	res := sealRunOf(t, sealCase{changed: "2-github"})
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	hash, err := planid.HashDir(res.Path("sealed-plan"))
	if err != nil {
		t.Fatal(err)
	}
	want := "## Stage to apply: 2-github\n\nModules that need write access at Apply: none\nNot planned: 3-weave. The next Plan run plans them, after 2-github is applied.\n\n" +
		"Plan ID:\n\n```\nmain:555:" + hash + "\n```\n\n" +
		"To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.\n" +
		"The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. After that, run Setup · Plan again.\n"
	if !strings.HasSuffix(res.Summary, want) {
		t.Errorf("run page:\n%s\nwant it to end with:\n%s", res.Summary, want)
	}
	if strings.Count(res.Summary, "Plan ID:") != 1 || strings.Contains(res.Output, hash) {
		t.Errorf("summary:\n%s\noutput:\n%s", res.Summary, res.Output)
	}
}

// Scenario: No plan ID when nothing changed
func TestNoPlanIDWithoutAStageToApply(t *testing.T) {
	res := sealRunOf(t, sealCase{})
	if res.Code != 0 || strings.Contains(res.Summary, "Plan ID") {
		t.Errorf("exit %d, summary:\n%s", res.Code, res.Summary)
	}
}
