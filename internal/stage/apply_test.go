package stage_test

// Unit tests of Apply's settings order (design.md Decision 3), its messages (Decisions 2, 4, 7
// and 9) and its run page sections.

import (
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

// wantStop checks that the run stopped with exactly msg, before any call, and wrote nothing to
// the run page.
func wantStop(t *testing.T, res clitest.Result, msg string) {
	t.Helper()
	if res.Code != 1 || res.Stderr != "::error::"+msg+"\n" {
		t.Errorf("exit %d, stderr:\n%s\nwant:\n::error::%s", res.Code, res.Stderr, msg)
	}
	if res.Summary != "" {
		t.Errorf("run page written: %q", res.Summary)
	}
}

func noCalls(t *testing.T, res clitest.Result) {
	t.Helper()
	for _, c := range res.Calls {
		t.Errorf("called %s", c.Line())
	}
}

func TestApplysWrongArgumentsPrintItsUsage(t *testing.T) {
	for _, args := range [][]string{{"apply"}, {"apply", "1-resman", "2-workloads"}, {"apply", "-auto-approve"}, {"apply", "--stage=1-resman"}} {
		res := applyResman(t, applyFake(t), func(o *clitest.Options) { o.Args = args })
		if res.Code != 2 || res.Stderr != "usage: stage apply <stage>\n" {
			t.Errorf("%q: exit %d, stderr %q", args, res.Code, res.Stderr)
		}
		noCalls(t, res)
	}
}

func TestAnUnknownStageIsNamedBeforeTheSettings(t *testing.T) {
	for _, stage := range []string{"3-nothing", "resman", "1-RESMAN", "../1-resman"} {
		res := applyResman(t, applyFake(t), func(o *clitest.Options) {
			o.Args = []string{"apply", stage}
			o.Env = map[string]string{}
			o.Files["tofu/3-nothing.txt"] = ""
			o.Files["fresh.tfplan"] = "not a stage's"
			o.Files["tofu/fresh.tfplan"] = "not a stage's"
		})
		wantStop(t, res, "unknown stage "+stage)
		noCalls(t, res)
		if !res.Exists("fresh.tfplan") || !res.Exists("tofu/fresh.tfplan") {
			t.Errorf("%s: a file outside the stages was removed", stage)
		}
	}
}

func TestApplysSettingsAreCheckedTogetherBeforeAnyCall(t *testing.T) {
	for name, tc := range map[string]struct {
		env   map[string]string
		unset []string
		want  string
	}{
		"all missing": {unset: []string{"SEED_PROJECT", "STATE_BUCKET", "STATE_KEY_1_RESMAN", "PLANNED_GENERATION", "GITHUB_STEP_SUMMARY"},
			want: "missing settings: SEED_PROJECT, STATE_BUCKET, STATE_KEY_1_RESMAN, PLANNED_GENERATION, GITHUB_STEP_SUMMARY"},
		"another stage's key only": {unset: []string{"STATE_KEY_1_RESMAN"}, env: map[string]string{"STATE_KEY": stateKey, "STATE_KEY_0_BOOTSTRAP": stateKey},
			want: "missing settings: STATE_KEY_1_RESMAN"},
		"malformed": {env: map[string]string{"SEED_PROJECT": "Seed", "STATE_BUCKET": "gs://example-state", "STATE_KEY_1_RESMAN": "key-1", "PLANNED_GENERATION": "latest"},
			want: `SEED_PROJECT is not a project ID: "Seed"; STATE_BUCKET is not a bucket name (no gs://): "gs://example-state"; ` +
				`STATE_KEY_1_RESMAN must be projects/<project>/locations/<location>/keyRings/<ring>/cryptoKeys/<key>; PLANNED_GENERATION is not a state generation (digits only): "latest"`},
		"missing and malformed": {unset: []string{"STATE_BUCKET"}, env: map[string]string{"PLANNED_GENERATION": "-1"},
			want: `missing settings: STATE_BUCKET; PLANNED_GENERATION is not a state generation (digits only): "-1"`},
	} {
		t.Run(name, func(t *testing.T) {
			res := applyResman(t, applyFake(t), func(o *clitest.Options) {
				for k, v := range tc.env {
					o.Env[k] = v
				}
				o.Unset = tc.unset
			})
			wantStop(t, res, tc.want)
			noCalls(t, res)
		})
	}
}

func workloads(o *clitest.Options) {
	o.Args = []string{"apply", "2-workloads"}
	o.Files["tofu/2-workloads/main.tf"] = ""
	o.Files["tofu/2-workloads/plan.tfplan"] = "approved plan"
	o.Env["STATE_KEY_2_WORKLOADS"] = stateKey
}

func TestStage2IsRefusedAfterTheSettingsAndBeforeAnyCall(t *testing.T) {
	res := applyResman(t, applyFake(t), workloads)
	wantStop(t, res, "stage 2-workloads can't be applied yet: Apply doesn't get the GitHub and Gandi access that stage needs (a later change)")
	noCalls(t, res)
	res = applyResman(t, applyFake(t), workloads, func(o *clitest.Options) { o.Unset = []string{"STATE_KEY_2_WORKLOADS"} })
	wantStop(t, res, "missing settings: STATE_KEY_2_WORKLOADS")
}

func TestNoApprovedPlanStopsAfterTheStage2Refusal(t *testing.T) {
	res := applyResman(t, applyFake(t), func(o *clitest.Options) { delete(o.Files, "tofu/1-resman/plan.tfplan") })
	wantStop(t, res, "no approved plan for stage 1-resman in tofu/1-resman/; plan-id open places it")
	noCalls(t, res)
	res = applyResman(t, applyFake(t), workloads, func(o *clitest.Options) { delete(o.Files, "tofu/2-workloads/plan.tfplan") })
	wantStop(t, res, "stage 2-workloads can't be applied yet: Apply doesn't get the GitHub and Gandi access that stage needs (a later change)")
}
