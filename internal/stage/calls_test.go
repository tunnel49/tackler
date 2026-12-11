package stage_test

// Unit tests of the mechanics in design.md Decision 9: the exact external calls, their order,
// and what each gets. They run the command with the recording fakes.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const (
	seed      = "example-seed"
	bucket    = "example-state"
	resmanRO  = "tackler-resman-ro@example-seed.iam.gserviceaccount.com"
	resmanTok = "ya29.resman"
	stateKey  = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/example-key"
)

func planSettings() map[string]string {
	return map[string]string{"SEED_PROJECT": seed, "STATE_BUCKET": bucket, "STATE_KEY": stateKey}
}

var (
	tokenCall    = []string{"auth", "print-access-token", "--impersonate-service-account=" + resmanRO}
	describeCall = []string{"storage", "objects", "describe", "gs://example-state/1-resman/default.tfstate",
		"--format=value(generation)", "--impersonate-service-account=" + resmanRO}
	initCall = []string{"init", "-input=false", "-no-color", "-lock=false",
		"-backend-config=bucket=example-state", "-backend-config=prefix=1-resman"}
	planCall = []string{"plan", "-input=false", "-no-color", "-lock=false", "-refresh=false",
		"-detailed-exitcode", "-out=plan.tfplan"}
	showCall = []string{"show", "-json", "plan.tfplan"}
)

// resmanFake answers the calls of stage 1-resman; planExit is tofu plan's exit code.
func resmanFake(t *testing.T, planExit int, extra ...fakecli.Rule) *fakecli.Fake {
	f := fakecli.New(t)
	f.Answer(t, extra...)
	f.Answer(t,
		fakecli.Exact(fakecli.Answer{Stdout: resmanTok + "\n"}, "gcloud", tokenCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "42\n"}, "gcloud", describeCall...),
		fakecli.Exact(fakecli.Answer{}, "tofu", initCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "Plan: 1 to add.\n", Exit: planExit}, "tofu", planCall...),
		fakecli.Exact(fakecli.Answer{Stdout: `{"resource_changes":[{"address":"module.org.x","change":{"actions":["create"]}}]}`}, "tofu", showCall...),
	)
	return f
}

func planResman(t *testing.T, f *fakecli.Fake) clitest.Result {
	return clitest.Run(t, f, clitest.Options{Command: "stage", Args: []string{"plan", "1-resman"},
		Env: planSettings(), Dirs: []string{"tofu/1-resman"}})
}

func callLines(res clitest.Result) []string {
	var out []string
	for _, c := range res.Calls {
		out = append(out, c.Program+" "+strings.Join(c.Args, " "))
	}
	return out
}

func wantCalls(t *testing.T, res clitest.Result, want ...[]string) {
	t.Helper()
	got := callLines(res)
	var w []string
	for i, c := range want {
		prog := "gcloud"
		if i >= 2 {
			prog = "tofu"
		}
		w = append(w, prog+" "+strings.Join(c, " "))
	}
	if strings.Join(got, "\n") != strings.Join(w, "\n") {
		t.Fatalf("calls:\n%s\nwant:\n%s\nstderr: %s", strings.Join(got, "\n"), strings.Join(w, "\n"), res.Stderr)
	}
}

func TestCallsOfAStageWithChanges(t *testing.T) {
	res := planResman(t, resmanFake(t, 2))
	wantCalls(t, res, tokenCall, describeCall, initCall, planCall, showCall)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
}
