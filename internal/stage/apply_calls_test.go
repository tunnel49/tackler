package stage_test

// Unit tests of Apply's mechanics in design.md Decision 4: the exact external calls, their
// order, what each gets, what is passed through, and the new plan's file.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

const (
	resmanRW   = "tackler-resman-rw@example-seed.iam.gserviceaccount.com"
	rwTok      = "ya29.rw"
	plannedGen = "1700000000000002"
)

var (
	rwTokenCall    = []string{"auth", "print-access-token", "--impersonate-service-account=" + resmanRW}
	rwDescribeCall = []string{"storage", "objects", "describe", "gs://example-state/1-resman/default.tfstate",
		"--format=value(generation)", "--impersonate-service-account=" + resmanRW}
	showApprovedCall = []string{"show", "-json", "plan.tfplan"}
	freshPlanCall    = []string{"plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=fresh.tfplan"}
	showFreshCall    = []string{"show", "-json", "fresh.tfplan"}
	applyCall        = []string{"apply", "-input=false", "-no-color", "fresh.tfplan"}
)

func applySettings() map[string]string {
	return map[string]string{"SEED_PROJECT": seed, "STATE_BUCKET": bucket,
		"STATE_KEY_1_RESMAN": stateKey, "PLANNED_GENERATION": plannedGen}
}

func unitsPlan(to string) string {
	return tofuplan.Plan{Changes: []tofuplan.Change{{Address: "google_folder.units", Actions: []string{"update"},
		Before: map[string]any{"display_name": "Units"}, After: map[string]any{"display_name": to}}}}.JSON()
}

// applyFake answers a valid apply of stage 1-resman: the plans agree unless an extra rule
// answers otherwise.
func applyFake(t *testing.T, extra ...fakecli.Rule) *fakecli.Fake {
	f := fakecli.New(t)
	f.Answer(t, extra...)
	f.Answer(t,
		fakecli.Exact(fakecli.Answer{Stdout: rwTok + "\n"}, "gcloud", rwTokenCall...),
		fakecli.Exact(fakecli.Answer{Stdout: plannedGen + "\n"}, "gcloud", rwDescribeCall...),
		fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Business units")}, "tofu", showApprovedCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "new plan text\n", Stderr: "plan diagnostics\n", Exit: 2,
			Files: map[string]string{"fresh.tfplan": "new plan"}}, "tofu", freshPlanCall...),
		fakecli.Exact(fakecli.Answer{Stdout: unitsPlan("Business units")}, "tofu", showFreshCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "apply output\n", Stderr: "apply diagnostics\n"}, "tofu", applyCall...),
	)
	return f
}

func applyResman(t *testing.T, f *fakecli.Fake, opts ...func(*clitest.Options)) clitest.Result {
	o := clitest.Options{Command: "stage", Args: []string{"apply", "1-resman"}, Env: applySettings(),
		Files: map[string]string{"tofu/1-resman/main.tf": "", "tofu/1-resman/plan.tfplan": "approved plan"}}
	for _, opt := range opts {
		opt(&o)
	}
	return clitest.Run(t, f, o)
}

func wantProgramCalls(t *testing.T, res clitest.Result, want ...string) {
	t.Helper()
	if got := strings.Join(callLines(res), "\n"); got != strings.Join(want, "\n") {
		t.Fatalf("calls:\n%s\nwant:\n%s\nstderr: %s", got, strings.Join(want, "\n"), res.Stderr)
	}
}

func line(program string, args []string) string { return program + " " + strings.Join(args, " ") }

var validApplyCalls = []string{line("gcloud", rwTokenCall), line("gcloud", rwDescribeCall),
	line("tofu", showApprovedCall), line("tofu", freshPlanCall), line("tofu", showFreshCall), line("tofu", applyCall)}

func TestApplyMakesExactlyItsCallsInOrder(t *testing.T) {
	res := applyResman(t, applyFake(t))
	wantProgramCalls(t, res, validApplyCalls...)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	for _, c := range res.Calls {
		if c.Program == "tofu" && res.Rel(c.Dir) != "tofu/1-resman" {
			t.Errorf("%s runs in %s", c.Line(), res.Rel(c.Dir))
		}
	}
}
