package stage_test

// Unit tests of Apply's mechanics in design.md Decision 4: the exact external calls, their
// order, what each gets, what is passed through, and the new plan's file.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

const (
	factoryRW  = "tackler-project-factory-rw@example-seed.iam.gserviceaccount.com"
	rwTok      = "ya29.rw"
	plannedGen = "1700000000000002"
)

var (
	rwTokenCall    = []string{"auth", "print-access-token", "--impersonate-service-account=" + factoryRW}
	rwDescribeCall = []string{"storage", "objects", "describe", "gs://example-state/2-project-factory/default.tfstate",
		"--format=value(generation)", "--impersonate-service-account=" + factoryRW}
	applyInitCall = []string{"init", "-input=false", "-no-color", "-lockfile=readonly",
		"-backend-config=bucket=example-state", "-backend-config=prefix=2-project-factory"}
	showApprovedCall = []string{"show", "-json", "plan.tfplan"}
	freshPlanCall    = []string{"plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=fresh.tfplan"}
	showFreshCall    = []string{"show", "-json", "fresh.tfplan"}
	applyCall        = []string{"apply", "-input=false", "-no-color", "fresh.tfplan"}
	// refreshCall records the live objects in the state when the plans disagree (design.md
	// Decision 1 of apply-records-live-state).
	refreshCall = []string{"apply", "-refresh-only", "-auto-approve", "-input=false", "-no-color"}
)

func applySettings() map[string]string {
	return map[string]string{"SEED_PROJECT": seed, "STATE_BUCKET": bucket,
		"KEYRING": ring, "PLANNED_GENERATION": plannedGen}
}

func unitsPlan(to string) string {
	return tofuplan.Plan{Changes: []tofuplan.Change{{Address: "google_folder.units", Actions: []string{"update"},
		Before: map[string]any{"display_name": "Units"}, After: map[string]any{"display_name": to}}}}.JSON()
}

// applyFake answers a valid apply of stage 2-project-factory: the plans agree unless an extra rule
// answers otherwise.
func applyFake(t *testing.T, extra ...fakecli.Rule) *fakecli.Fake {
	f := fakecli.InProcess(t)
	f.Answer(t, extra...)
	f.Answer(t,
		fakecli.Exact(fakecli.Answer{Stdout: ringListing}, "gcloud", listCall...),
		fakecli.Exact(fakecli.Answer{Stdout: rwTok + "\n"}, "gcloud", rwTokenCall...),
		fakecli.Exact(fakecli.Answer{Stdout: plannedGen + "\n"}, "gcloud", rwDescribeCall...),
		fakecli.Exact(fakecli.Answer{}, "tofu", applyInitCall...),
		fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Business units")}, "tofu", showApprovedCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "new plan text\n", Stderr: "plan diagnostics\n", Exit: 2,
			Files: map[string]string{"fresh.tfplan": "new plan"}}, "tofu", freshPlanCall...),
		fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Business units")}, "tofu", showFreshCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "apply output\n", Stderr: "apply diagnostics\n"}, "tofu", applyCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "refresh output: value-live\n", Stderr: "refresh diagnostics\n"}, "tofu", refreshCall...),
	)
	return f
}

func applyFactory(t *testing.T, f *fakecli.Fake, opts ...func(*options)) inproc.Result {
	o := options{Args: []string{"apply", "2-project-factory"}, Invocation: inproc.Invocation{Env: applySettings(),
		Files: map[string]string{"tofu/2-project-factory/main.tf": "", "tofu/2-project-factory/plan.tfplan": "approved plan"}}}
	for _, opt := range opts {
		opt(&o)
	}
	return runStage(t, f, o)
}

func wantProgramCalls(t *testing.T, res inproc.Result, want ...string) {
	t.Helper()
	if got := strings.Join(callLines(res), "\n"); got != strings.Join(want, "\n") {
		t.Fatalf("calls:\n%s\nwant:\n%s\nstderr: %s", got, strings.Join(want, "\n"), res.Stderr)
	}
}

func line(program string, args []string) string { return program + " " + strings.Join(args, " ") }

var validApplyCalls = []string{line("gcloud", listCall), line("gcloud", bucketsCall), line("gcloud", rwTokenCall), line("gcloud", rwDescribeCall),
	line("tofu", applyInitCall), line("tofu", showApprovedCall), line("tofu", freshPlanCall), line("tofu", showFreshCall), line("tofu", applyCall)}

func TestApplyMakesExactlyItsCallsInOrder(t *testing.T) {
	res := applyFactory(t, applyFake(t))
	wantProgramCalls(t, res, validApplyCalls...)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	for _, c := range res.Calls {
		if c.Program == "tofu" && res.Rel(c.Dir) != "tofu/2-project-factory" {
			t.Errorf("%s runs in %s", c.Line(), res.Rel(c.Dir))
		}
	}
}

func TestTheNewPlansTextIsNotShownButItsDiagnosticsAre(t *testing.T) {
	res := applyFactory(t, applyFake(t))
	if strings.Contains(res.Stdout+res.Stderr, "new plan text") {
		t.Errorf("the new plan's text is shown:\nstdout %q\nstderr %q", res.Stdout, res.Stderr)
	}
	for _, s := range []string{"plan diagnostics", "apply diagnostics"} {
		if !strings.Contains(res.Stderr, s) {
			t.Errorf("stderr lacks %q: %q", s, res.Stderr)
		}
	}
	if !strings.Contains(res.Stdout, "apply output") {
		t.Errorf("stdout lacks apply's output: %q", res.Stdout)
	}
	if strings.Contains(res.Stdout+res.Stderr, `"resource_changes"`) {
		t.Errorf("a plan's JSON is shown")
	}
}

func TestApplyStopsAfterTheCallThatFails(t *testing.T) {
	short := func(n int) []string { return append([]string{}, validApplyCalls[:n]...) }
	for name, tc := range map[string]struct {
		rule fakecli.Rule
		want []string
	}{
		"can't list":          {fakecli.Exact(fakecli.Answer{Stderr: "PERMISSION_DENIED\n", Exit: 1}, "gcloud", listCall...), short(1)},
		"no key":              {fakecli.Exact(fakecli.Answer{Stdout: "[]"}, "gcloud", listCall...), short(1)},
		"can't list buckets":  {fakecli.Exact(fakecli.Answer{Stderr: "PERMISSION_DENIED\n", Exit: 1}, "gcloud", bucketsCall...), short(2)},
		"can't act":           {fakecli.Exact(fakecli.Answer{Stderr: "PERMISSION_DENIED\n", Exit: 1}, "gcloud", rwTokenCall...), short(3)},
		"no token":            {fakecli.Exact(fakecli.Answer{Stdout: "\n"}, "gcloud", rwTokenCall...), short(3)},
		"no state":            {fakecli.Exact(fakecli.Answer{Stderr: "ERROR: matched no objects\n", Exit: 1}, "gcloud", rwDescribeCall...), short(4)},
		"state unreadable":    {fakecli.Exact(fakecli.Answer{Stderr: "denied\n", Exit: 1}, "gcloud", rwDescribeCall...), short(4)},
		"not a generation":    {fakecli.Exact(fakecli.Answer{Stdout: "latest\n"}, "gcloud", rwDescribeCall...), short(4)},
		"state changed":       {fakecli.Exact(fakecli.Answer{Stdout: "1700000000000009\n"}, "gcloud", rwDescribeCall...), short(4)},
		"init fails":          {fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", applyInitCall...), short(5)},
		"approved unreadable": {fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", showApprovedCall...), short(6)},
		"approved not JSON":   {fakecli.Exact(fakecli.Answer{Stdout: "text"}, "tofu", showApprovedCall...), short(6)},
		"plan fails":          {fakecli.Exact(fakecli.Answer{Exit: 1, Files: map[string]string{"fresh.tfplan": "x"}}, "tofu", freshPlanCall...), short(7)},
		"no changes":          {fakecli.Exact(fakecli.Answer{Files: map[string]string{"fresh.tfplan": "x"}}, "tofu", freshPlanCall...), append(short(7), line("tofu", refreshCall))},
		"new unreadable":      {fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", showFreshCall...), short(8)},
		"plans differ":        {fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Other units")}, "tofu", showFreshCall...), append(short(8), line("tofu", refreshCall))},
		"apply fails":         {fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", applyCall...), short(9)},
	} {
		t.Run(name, func(t *testing.T) {
			res := applyFactory(t, applyFake(t, tc.rule))
			wantProgramCalls(t, res, tc.want...)
			if res.Code != 1 || !strings.HasPrefix(res.Stderr, "::error::") && !strings.Contains(res.Stderr, "\n::error::") {
				t.Errorf("exit %d, stderr %q", res.Code, res.Stderr)
			}
		})
	}
}

// The refresh's output can hold the live objects' values: none of it is shown.
func TestTheRefreshsOutputIsNotShown(t *testing.T) {
	res := applyFactory(t, applyFake(t, fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Other units")}, "tofu", showFreshCall...)))
	if res.Code != 1 || len(refreshCalls(res)) != 1 {
		t.Fatalf("exit %d, calls:\n%s", res.Code, strings.Join(callLines(res), "\n"))
	}
	for _, s := range []string{"value-live", "refresh diagnostics"} {
		if strings.Contains(res.Stdout+res.Stderr, s) {
			t.Errorf("the refresh's output %q is shown:\nstdout %q\nstderr %q", s, res.Stdout, res.Stderr)
		}
	}
}

func refreshCalls(res inproc.Result) []string {
	var out []string
	for _, l := range callLines(res) {
		if l == line("tofu", refreshCall) {
			out = append(out, l)
		}
	}
	return out
}

func withStaleFreshPlan(o *options) {
	o.Files["tofu/2-project-factory/fresh.tfplan"] = "stale new plan"
}

func TestTheNewPlansFileIsRemovedOnEveryOutcome(t *testing.T) {
	for name, rule := range map[string]fakecli.Rule{
		"applied":       {},
		"can't act":     fakecli.Exact(fakecli.Answer{Exit: 1}, "gcloud", rwTokenCall...),
		"state changed": fakecli.Exact(fakecli.Answer{Stdout: "1\n"}, "gcloud", rwDescribeCall...),
		"plan fails":    fakecli.Exact(fakecli.Answer{Exit: 1, Files: map[string]string{"fresh.tfplan": "x"}}, "tofu", freshPlanCall...),
		"no changes":    fakecli.Exact(fakecli.Answer{Files: map[string]string{"fresh.tfplan": "x"}}, "tofu", freshPlanCall...),
		"plans differ":  fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Other units")}, "tofu", showFreshCall...),
		"apply fails":   fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", applyCall...),
	} {
		t.Run(name, func(t *testing.T) {
			var rules []fakecli.Rule
			if name != "applied" {
				rules = append(rules, rule)
			}
			res := applyFactory(t, applyFake(t, rules...), withStaleFreshPlan)
			if res.Exists("tofu/2-project-factory/fresh.tfplan") {
				t.Errorf("fresh.tfplan left behind (exit %d)", res.Code)
			}
		})
	}
}

func TestAStaleNewPlanIsRemovedBeforeAnythingIsCalled(t *testing.T) {
	// A stop on a malformed setting, before any call.
	res := applyFactory(t, applyFake(t, fakecli.Exact(fakecli.Answer{Exit: 1}, "gcloud", rwTokenCall...)),
		withStaleFreshPlan, func(o *options) { o.Env["PLANNED_GENERATION"] = "x" })
	if res.Exists("tofu/2-project-factory/fresh.tfplan") {
		t.Errorf("a stale fresh.tfplan survives a stop on the settings")
	}
}
