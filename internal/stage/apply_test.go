package stage_test

// Unit tests of Apply's settings order (design.md Decision 3), its messages (Decisions 2, 4, 7
// and 9) and its run page sections.

import (
	"strings"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// wantStop checks that the run stopped with exactly msg, before any call, and wrote nothing to
// the run page.
func wantStop(t *testing.T, res inproc.Result, msg string) {
	t.Helper()
	if res.Code != 1 || res.Stderr != "::error::"+msg+"\n" {
		t.Errorf("exit %d, stderr:\n%s\nwant:\n::error::%s", res.Code, res.Stderr, msg)
	}
	if res.Summary != "" {
		t.Errorf("run page written: %q", res.Summary)
	}
}

func noCalls(t *testing.T, res inproc.Result) {
	t.Helper()
	for _, c := range res.Calls {
		t.Errorf("called %s", c.Line())
	}
}

func TestApplysWrongArgumentsPrintItsUsage(t *testing.T) {
	for _, args := range [][]string{{"apply"}, {"apply", "2-project-factory", "2-github"}, {"apply", "-auto-approve"}, {"apply", "--stage=2-project-factory"}} {
		res := applyFactory(t, applyFake(t), func(o *options) { o.Args = args })
		if res.Code != 2 || res.Stderr != "usage: stage apply <stage>\n" {
			t.Errorf("%q: exit %d, stderr %q", args, res.Code, res.Stderr)
		}
		noCalls(t, res)
	}
}

func TestAnUnknownStageIsNamedBeforeTheSettings(t *testing.T) {
	for _, stage := range []string{"3-nothing", "factory", "1-RESMAN", "../2-project-factory"} {
		res := applyFactory(t, applyFake(t), func(o *options) {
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
		"all missing": {unset: []string{"SEED_PROJECT", "STATE_BUCKET", "KEYRING", "PLANNED_GENERATION", "GITHUB_STEP_SUMMARY"},
			want: "missing settings: SEED_PROJECT, STATE_BUCKET, KEYRING, PLANNED_GENERATION, GITHUB_STEP_SUMMARY"},
		"state key settings instead of the key ring": {unset: []string{"KEYRING"}, env: map[string]string{"STATE_KEY": stateKey, "STATE_KEY_1_RESMAN": stateKey},
			want: "missing settings: KEYRING"},
		"malformed": {env: map[string]string{"SEED_PROJECT": "Seed", "STATE_BUCKET": "gs://example-state", "KEYRING": "example-ring", "PLANNED_GENERATION": "latest"},
			want: `SEED_PROJECT is not a project ID: "Seed"; STATE_BUCKET is not a bucket name (no gs://): "gs://example-state"; ` +
				`KEYRING must be projects/<project>/locations/<location>/keyRings/<ring>; PLANNED_GENERATION is not a state generation (digits only): "latest"`},
		"missing and malformed": {unset: []string{"STATE_BUCKET"}, env: map[string]string{"PLANNED_GENERATION": "-1"},
			want: `missing settings: STATE_BUCKET; PLANNED_GENERATION is not a state generation (digits only): "-1"`},
	} {
		t.Run(name, func(t *testing.T) {
			res := applyFactory(t, applyFake(t), func(o *options) {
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

func workloads(o *options) {
	o.Args = []string{"apply", "2-github"}
	o.Files["tofu/2-github/main.tf"] = ""
	o.Files["tofu/2-github/plan.tfplan"] = "approved plan"
}

// Stage 0's Apply gets its key inputs in every tofu call (design.md of plan-finds-keys-by-label,
// Decision 5); only the plan reads them.
func TestStage0sApplyGetsItsKeyInputsInEveryTofuCall(t *testing.T) {
	rw := "tackler-org-setup-rw@example-seed.iam.gserviceaccount.com"
	f := applyFake(t,
		fakecli.Exact(fakecli.Answer{Stdout: fullListing()}, "gcloud", listCall...),
		fakecli.Exact(fakecli.Answer{Stdout: rwTok + "\n"}, "gcloud", "auth", "print-access-token", "--impersonate-service-account="+rw),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "init").In("tofu/0-org-setup"),
		fakecli.Exact(fakecli.Answer{Stdout: plannedGen + "\n"}, "gcloud", "storage", "objects", "describe",
			"gs://example-state/0-org-setup/default.tfstate", "--format=value(generation)", "--impersonate-service-account="+rw))
	res := applyFactory(t, f, func(o *options) {
		o.Args = []string{"apply", "0-org-setup"}
		o.Files = map[string]string{"tofu/0-org-setup/main.tf": "", "tofu/0-org-setup/plan.tfplan": "approved plan"}
	})
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	for _, c := range res.Calls {
		if c.Program != "tofu" {
			continue
		}
		if v := c.Lookup("TF_VAR_state_keys"); len(v) != 1 || v[0] != `{"0-org-setup"="key-0","1-resman"="key-1","2-github"="key-2","2-project-factory"="key-pf","3-weave"="key-3"}` {
			t.Errorf("%s gets state_keys %q", c.Line(), v)
		}
		if v := c.Lookup("TF_VAR_app_keys"); len(v) != 1 || v[0] != `{"labels"="app-labels","planning"="app-planning","readonly"="app-readonly","repos"="app-repos"}` {
			t.Errorf("%s gets app_keys %q", c.Line(), v)
		}
	}
}

func TestNoApprovedPlanStopsBeforeAnyCall(t *testing.T) {
	res := applyFactory(t, applyFake(t), func(o *options) { delete(o.Files, "tofu/2-project-factory/plan.tfplan") })
	wantStop(t, res, "no approved plan for stage 2-project-factory in tofu/2-project-factory/; plan-id open places it")
	noCalls(t, res)
	res = applyFactory(t, applyFake(t), workloads, stage2Config(t), func(o *options) { delete(o.Files, "tofu/2-github/plan.tfplan") })
	wantStop(t, res, "no approved plan for stage 2-github in tofu/2-github/; plan-id open places it")
	noCalls(t, res)
}

func TestApplysStopMessages(t *testing.T) {
	const differ = "nothing was applied to stage 2-project-factory: the live objects need other changes than the plan you approved (listed above and on the run page); " +
		"nothing live was changed, and the state of stage 2-project-factory now records the live objects, so this plan ID can't be applied: " +
		"run Setup · Plan again, whose plan shows the change they need, and apply that with Setup · Apply."
	for name, tc := range map[string]struct {
		rule fakecli.Rule
		want string
	}{
		"can't act": {fakecli.Exact(fakecli.Answer{Exit: 1}, "gcloud", rwTokenCall...),
			"can't act as " + factoryRW + ": only the approver's own first attempt of Setup · Apply may act as it (a re-run, or a run someone else started, gets nothing): exit status 1, nothing on standard error"},
		"no state": {fakecli.Exact(fakecli.Answer{Stderr: "ERROR: One or more URLs matched no objects.\n", Exit: 1}, "gcloud", rwDescribeCall...),
			"stage 2-project-factory has no state: Apply can't tell whether it is the planned one; run Setup · Plan again"},
		"state denied": {fakecli.Exact(fakecli.Answer{Stderr: "ERROR: HTTPError 403: denied\nmore\n", Exit: 1}, "gcloud", rwDescribeCall...),
			"can't read the state of stage 2-project-factory: exit status 1: ERROR: HTTPError 403: denied%0Amore"},
		"not a generation": {fakecli.Exact(fakecli.Answer{Stdout: "12.5\n"}, "gcloud", rwDescribeCall...),
			"can't read the state of stage 2-project-factory: its generation is not a number"},
		"state changed": {fakecli.Exact(fakecli.Answer{Stdout: "1700000000000009\n"}, "gcloud", rwDescribeCall...),
			"the state of stage 2-project-factory has changed since it was planned (generation 1700000000000009, planned at 1700000000000002): run Setup · Plan again"},
		"approved unreadable": {fakecli.Exact(fakecli.Answer{Stdout: "text"}, "tofu", showApprovedCall...), "can't read the plan of stage 2-project-factory: invalid character 'e' in literal true (expecting 'r')"},
		"plan fails":          {fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", freshPlanCall...), "tofu plan failed for stage 2-project-factory: exit status 1, nothing on standard error"},
		"new unreadable":      {fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", showFreshCall...), "can't read the plan of stage 2-project-factory: exit status 1, nothing on standard error"},
		"plans differ":        {fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Other units")}, "tofu", showFreshCall...), differ},
		"apply fails": {fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", applyCall...),
			"tofu apply failed for stage 2-project-factory: exit status 1, nothing on standard error; the state records what was done. Run Setup · Plan again to see what is left."},
	} {
		t.Run(name, func(t *testing.T) {
			res := applyFactory(t, applyFake(t, tc.rule))
			var errs []string
			for _, l := range strings.Split(res.Stderr, "\n") {
				if strings.HasPrefix(l, "::error::") {
					errs = append(errs, l)
				}
			}
			if res.Code != 1 || len(errs) != 1 || errs[0] != "::error::"+tc.want {
				t.Errorf("exit %d, errors %q\nwant ::error::%s", res.Code, errs, tc.want)
			}
		})
	}
}

const earlier = "## Earlier step\n\nKept.\n"

func withEarlierSummary(o *options) { o.Summary = earlier }

func TestTheRunPageListsTheDifferencesByName(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: "google_folder.units", Actions: []string{"update"}, Before: map[string]any{"display_name": "a"}, After: map[string]any{"display_name": "b"}},
	}}
	fresh := tofuplan.Plan{
		Changes: []tofuplan.Change{
			{Address: "google_folder.units", Actions: []string{"delete", "create"}, Before: map[string]any{"display_name": "a"}, After: map[string]any{"display_name": "b"}},
			{Address: "google_folder.weave", Actions: []string{"update"}, Before: map[string]any{}, After: map[string]any{"labels": map[string]any{"k": "v"}, "display_name": "w"}},
			{Address: "module.m[\"a|b`c\"].google_folder.x", Actions: []string{"create"}, After: map[string]any{"display_name": "x"}},
		},
		Outputs: map[string]tofuplan.Output{"folders": {Actions: []string{"update"}, Before: "x", After: "y"}},
	}
	res := applyFactory(t, applyFake(t,
		fakecli.Exact(fakecli.Answer{Stdout: approved.JSON()}, "tofu", showApprovedCall...),
		fakecli.Exact(fakecli.Answer{Stdout: fresh.JSON()}, "tofu", showFreshCall...)), withEarlierSummary)
	want := earlier + "## Stage 2-project-factory: not applied\n\n" +
		"Apply planned again against the live objects, and that plan proposes other changes than the plan you approved. Nothing was applied, and no live object was changed.\n\n" +
		"| Object | Approved plan | New plan | Attributes that differ |\n" +
		"|---|---|---|---|\n" +
		"| `google_folder.units` | update | replace | |\n" +
		"| `google_folder.weave` | none | update | `display_name`, `labels` |\n" +
		"| `` module.m[\"a\\|b`c\"].google_folder.x `` | none | create | `display_name` |\n" +
		"| output `folders` | none | update | |\n\n" +
		"The state now records the live objects as Apply read them, so this plan ID can't be applied. " +
		"Run Setup · Plan again: its plan shows the change they need, and its plan ID is the one to apply.\n\n"
	if res.Summary != want {
		t.Errorf("run page:\n%s\nwant:\n%s", res.Summary, want)
	}
}

func TestTheRunPageSaysWhenRecordingTheLiveObjectsFailed(t *testing.T) {
	res := applyFactory(t, applyFake(t,
		fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Other units")}, "tofu", showFreshCall...),
		fakecli.Exact(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", refreshCall...)))
	want := "Recording the live objects in the state failed (the log holds OpenTofu's error), so the state may not have been updated. Run Setup · Plan again.\n\n"
	if res.Code != 1 || !strings.HasSuffix(res.Summary, want) || strings.Contains(res.Summary, "now records") {
		t.Errorf("exit %d, run page:\n%s\nwant it to end with:\n%s", res.Code, res.Summary, want)
	}
}

func TestTheLogListsTheDifferencesByName(t *testing.T) {
	fresh := tofuplan.Plan{
		Changes: []tofuplan.Change{
			{Address: "google_folder.units", Actions: []string{"delete", "create"}, Before: map[string]any{"display_name": "Units"}, After: map[string]any{"display_name": "Business units"}},
			{Address: "google_folder.weave", Actions: []string{"update"}, Before: map[string]any{}, After: map[string]any{"labels": map[string]any{"k": "value-live"}}},
		},
		Outputs: map[string]tofuplan.Output{"folders": {Actions: []string{"update"}, Before: "x", After: "output-live"}},
	}
	res := applyFactory(t, applyFake(t, fakecli.Exact(fakecli.Answer{Stdout: fresh.JSON()}, "tofu", showFreshCall...)))
	want := "Stage 2-project-factory: the new plan differs from the approved plan in:\n" +
		"  google_folder.units: approved plan update, new plan replace\n" +
		"  google_folder.weave: approved plan none, new plan update; attributes that differ: labels\n" +
		"  output folders: approved plan none, new plan update\n" +
		"::error::"
	if !strings.Contains(res.Stderr, want) {
		t.Errorf("stderr:\n%s\nwant it to hold:\n%s", res.Stderr, want)
	}
}

func TestTheRunPageSaysTheStageWasApplied(t *testing.T) {
	res := applyFactory(t, applyFake(t), withEarlierSummary)
	want := earlier + "## Stage 2-project-factory: applied\n\n" +
		"Apply's own plan of the live objects proposed the same changes as the approved plan, and was applied.\n\n"
	if res.Code != 0 || res.Summary != want {
		t.Errorf("exit %d, run page:\n%s\nwant:\n%s", res.Code, res.Summary, want)
	}
}

func TestOtherStopsWriteNothingToTheRunPage(t *testing.T) {
	for name, rule := range map[string]fakecli.Rule{
		"state changed": fakecli.Exact(fakecli.Answer{Stdout: "1\n"}, "gcloud", rwDescribeCall...),
		"plan fails":    fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", freshPlanCall...),
		"apply fails":   fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", applyCall...),
	} {
		res := applyFactory(t, applyFake(t, rule), withEarlierSummary)
		if res.Code != 1 || res.Summary != earlier {
			t.Errorf("%s: exit %d, run page %q", name, res.Code, res.Summary)
		}
	}
}

func TestARunPageThatCantBeWrittenIsSaid(t *testing.T) {
	unwritable := func(o *options) { o.Env["GITHUB_STEP_SUMMARY"] = "/nonexistent/summary" }
	res := applyFactory(t, applyFake(t), unwritable)
	if res.Code != 1 || !strings.Contains(res.Stderr, "::error::stage 2-project-factory was applied, but the run page can't be written: ") {
		t.Errorf("applied: exit %d, stderr %q", res.Code, res.Stderr)
	}
	res = applyFactory(t, applyFake(t, fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Other units")}, "tofu", showFreshCall...)), unwritable)
	if res.Code != 1 || !strings.Contains(res.Stderr, "::error::nothing was applied to stage 2-project-factory: ") ||
		!strings.Contains(res.Stderr, " (the run page can't be written: ") {
		t.Errorf("differ: exit %d, stderr %q", res.Code, res.Stderr)
	}
}
