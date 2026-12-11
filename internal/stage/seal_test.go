package stage_test

// Unit tests of the run's part in sealing (design.md Decisions 1 and 2; tasks.md 2.6): when
// sealed-plan/ is removed and when it is written, relative to planning and the results.

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const runCommit = "aaaabbbbccccddddeeeeffff0000111122223333"

func runSettings() map[string]string {
	env := map[string]string{"SEED_PROJECT": seed, "STATE_BUCKET": bucket, "GITHUB_RUN_ID": "555", "GITHUB_SHA": runCommit}
	for n, name := range []string{"0_BOOTSTRAP", "1_RESMAN", "2_WORKLOADS"} {
		env["STATE_KEY_"+name] = fmt.Sprintf("projects/p/locations/l/keyRings/r/cryptoKeys/key-%d", n)
	}
	return env
}

// sealFake is runFake with extra answers tried first.
func sealFake(t *testing.T, changed string, extra ...fakecli.Rule) *fakecli.Fake {
	f := fakecli.New(t)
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

func sealRunOf(t *testing.T, c sealCase) clitest.Result {
	env := runSettings()
	for k, v := range c.env {
		env[k] = v
	}
	return clitest.Run(t, sealFake(t, c.changed, c.extra...), clitest.Options{Command: "stage", Args: []string{"plan-run"},
		Env: env, Unset: c.unset, Dirs: []string{"tofu/0-bootstrap", "tofu/1-resman", "tofu/2-workloads"},
		Files: map[string]string{"sealed-plan/plan-meta.json": "stale", "sealed-plan/1-resman/plan.tfplan": "stale"}})
}

// Scenario: The stage to apply is sealed
func TestARunWithChangesSealsAfterPlanning(t *testing.T) {
	res := sealRunOf(t, sealCase{changed: "1-resman"})
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	data, err := os.ReadFile(res.Path("sealed-plan/1-resman/plan.tfplan"))
	if err != nil || string(data) != "plan of 1-resman" {
		t.Errorf("sealed plan %q %v", data, err)
	}
	record, err := os.ReadFile(res.Path("sealed-plan/plan-meta.json"))
	if err != nil || !strings.Contains(string(record), `"run_id": "555"`) || !strings.Contains(string(record), `"stage": "1-resman"`) {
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
		"plan fails":        {sealCase{changed: "1-resman", extra: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Exit: 1}, "tofu", "plan").In("tofu/1-resman")}}, 1},
		"key setting stop":  {sealCase{changed: "1-resman", unset: []string{"STATE_KEY_1_RESMAN"}}, 1},
		"output unwritable": {sealCase{changed: "1-resman", env: map[string]string{"GITHUB_OUTPUT": "/"}}, 1},
		"page unwritable":   {sealCase{changed: "1-resman", env: map[string]string{"GITHUB_STEP_SUMMARY": "/"}}, 1},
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
	res := sealRunOf(t, sealCase{changed: "1-resman", extra: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Exit: 2}, "tofu", "plan").In("tofu/1-resman")}})
	if res.Code != 1 || !strings.HasPrefix(res.Stderr, "::error::") {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	if res.Output != "" || res.Summary != "" || res.Exists("sealed-plan") {
		t.Errorf("output %q, summary %q, sealed-plan/ %v", res.Output, res.Summary, res.Exists("sealed-plan"))
	}
}

// Scenarios: The plan ID on the run page; The plan ID is shown once
func TestTheRunPageShowsThePlanIDOfWhatWasSealed(t *testing.T) {
	res := sealRunOf(t, sealCase{changed: "2-workloads"})
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	hash, err := planid.HashDir(res.Path("sealed-plan"))
	if err != nil {
		t.Fatal(err)
	}
	want := "## Stage to apply: 2-workloads\n\nModules that need write access at Apply: none\n\n" +
		"Plan ID: `555-" + hash + "`\n\n" +
		"To apply it, start Setup · Apply with this plan ID. Starting that run is the approval.\n" +
		"The plan ID holds only while main is at aaaabbbbcccc, and for one day. After that, run Setup · Plan again.\n"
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
