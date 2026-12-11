package stage_test

// Unit tests of the mechanics in design.md Decision 9: the exact external calls, their order,
// and what each gets. They run the command with the recording fakes.

import (
	"fmt"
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

func TestCallsOfAStageWithoutChanges(t *testing.T) {
	res := planResman(t, resmanFake(t, 0))
	wantCalls(t, res, tokenCall, describeCall, initCall, planCall)
}

func TestNoStateStopsAfterTheStateRead(t *testing.T) {
	f := resmanFake(t, 2, fakecli.Exact(fakecli.Answer{Stderr: "ERROR: One or more URLs matched no objects.\n", Exit: 1}, "gcloud", describeCall...))
	res := planResman(t, f)
	wantCalls(t, res, tokenCall, describeCall)
	if res.Code != 1 {
		t.Fatalf("exit %d", res.Code)
	}
}

func TestEveryGcloudCallImpersonatesOnce(t *testing.T) {
	res := planResman(t, resmanFake(t, 2))
	for _, c := range res.Calls {
		if c.Program != "gcloud" {
			continue
		}
		n := 0
		for _, a := range c.Args {
			if strings.HasPrefix(a, "--impersonate-service-account=") {
				n++
				if a != "--impersonate-service-account="+resmanRO {
					t.Errorf("%s impersonates another account", c.Line())
				}
			}
		}
		if n != 1 {
			t.Errorf("%s: %d impersonations", c.Line(), n)
		}
	}
}

func TestImpersonationFailureStopsWithItsCause(t *testing.T) {
	want := "::error::can't act as " + resmanRO + "; check that the job is signed in and that stage 0-bootstrap lets it impersonate " + resmanRO
	for name, answer := range map[string]fakecli.Answer{
		"refused":  {Stderr: "PERMISSION_DENIED\n", Exit: 1},
		"no token": {Stdout: "\n"},
	} {
		t.Run(name, func(t *testing.T) {
			res := planResman(t, resmanFake(t, 2, fakecli.Exact(answer, "gcloud", tokenCall...)))
			wantCalls(t, res, tokenCall)
			if res.Code != 1 || strings.TrimSpace(res.Stderr) != want {
				t.Fatalf("exit %d, stderr %q", res.Code, res.Stderr)
			}
		})
	}
}

func TestTokenIsMaskedFirstAndShownNowhere(t *testing.T) {
	res := planResman(t, resmanFake(t, 2))
	first, _, _ := strings.Cut(res.Stdout, "\n")
	if first != "::add-mask::"+resmanTok {
		t.Fatalf("first stdout line %q", first)
	}
	if strings.Count(res.Stdout, resmanTok) != 1 || strings.Contains(res.Stderr, resmanTok) ||
		strings.Contains(res.Output, resmanTok) || strings.Contains(res.Summary, resmanTok) {
		t.Errorf("token shown: stdout %q stderr %q", res.Stdout, res.Stderr)
	}
	for _, c := range res.Calls {
		if strings.Contains(strings.Join(c.Args, " "), resmanTok) {
			t.Errorf("token in arguments: %s", c.Line())
		}
	}
}

func TestGcloudKeepsTheJobSignInAndSeesNoStateKey(t *testing.T) {
	env := planSettings()
	env["CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE"] = "/creds.json"
	env["STATE_KEY_2_WORKLOADS"] = "projects/p/locations/l/keyRings/r/cryptoKeys/k2"
	res := clitest.Run(t, resmanFake(t, 2), clitest.Options{Command: "stage", Args: []string{"plan", "1-resman"},
		Env: env, Dirs: []string{"tofu/1-resman"}})
	for _, c := range res.Calls {
		if c.Program != "gcloud" {
			continue
		}
		if v, _ := c.Getenv("CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE"); v != "/creds.json" {
			t.Errorf("%s lost the job's sign-in", c.Line())
		}
		for _, kv := range c.Env {
			if strings.HasPrefix(kv, "STATE_KEY") {
				t.Errorf("%s sees %s", c.Line(), kv)
			}
		}
	}
}

// runFake answers every stage's calls; changed is the stage whose plan has changes ("" for none).
func runFake(t *testing.T, changed string) *fakecli.Fake {
	f := fakecli.New(t)
	f.Answer(t, runRules(changed)...)
	return f
}

// runRules are runFake's answers.
func runRules(changed string) []fakecli.Rule {
	var rules []fakecli.Rule
	for n, name := range []string{"bootstrap", "resman", "workloads"} {
		stage := fmt.Sprintf("%d-%s", n, name)
		ro := "tackler-" + name + "-ro@example-seed.iam.gserviceaccount.com"
		exit := 0
		if stage == changed {
			exit = 2
		}
		rules = append(rules,
			fakecli.Exact(fakecli.Answer{Stdout: "ya29." + name + "\n"}, "gcloud", "auth", "print-access-token", "--impersonate-service-account="+ro),
			fakecli.Exact(fakecli.Answer{Stdout: "7\n"}, "gcloud", "storage", "objects", "describe", "gs://example-state/"+stage+"/default.tfstate",
				"--format=value(generation)", "--impersonate-service-account="+ro),
			fakecli.Prefix(fakecli.Answer{}, "tofu", "init").In("tofu/"+stage),
			fakecli.Prefix(fakecli.Answer{Exit: exit, Files: map[string]string{"plan.tfplan": "plan of " + stage}}, "tofu", "plan").In("tofu/"+stage),
			fakecli.Prefix(fakecli.Answer{Stdout: `{"resource_changes":[]}`}, "tofu", "show").In("tofu/"+stage),
		)
	}
	return rules
}

func TestARunsCallsGoStageByStageAndStopAfterTheFirstChange(t *testing.T) {
	env := map[string]string{"SEED_PROJECT": seed, "STATE_BUCKET": bucket}
	for n, name := range []string{"0_BOOTSTRAP", "1_RESMAN", "2_WORKLOADS"} {
		env["STATE_KEY_"+name] = fmt.Sprintf("projects/p/locations/l/keyRings/r/cryptoKeys/key-%d", n)
	}
	res := clitest.Run(t, runFake(t, "1-resman"), clitest.Options{Command: "stage", Args: []string{"plan-run"},
		Env: env, Dirs: []string{"tofu/0-bootstrap", "tofu/1-resman", "tofu/2-workloads"}})
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	// Each call belongs to one stage; the stages' calls come in order, none of stage 2.
	marks := []struct{ stage, account, key string }{
		{"0-bootstrap", "tackler-bootstrap-ro", "key-0"},
		{"1-resman", "tackler-resman-ro", "key-1"},
		{"2-workloads", "tackler-workloads-ro", "key-2"},
	}
	seen := -1
	for _, c := range res.Calls {
		text := strings.Join(append(append([]string{c.Dir}, c.Args...), c.Env...), " ")
		owner := -1
		for i, m := range marks {
			if strings.Contains(text, m.stage) || strings.Contains(text, m.account) || strings.Contains(text, m.key) {
				if owner != -1 {
					t.Errorf("%s names stages %d and %d", c.Line(), owner, i)
				}
				owner = i
			}
		}
		if owner < seen {
			t.Errorf("%s goes back to stage %d after stage %d", c.Line(), owner, seen)
		}
		if owner == 2 {
			t.Errorf("stage 2 used: %s", c.Line())
		}
		seen = max(seen, owner)
	}
	if len(res.Calls) != 9 { // 4 calls for stage 0, 5 for stage 1
		t.Errorf("%d calls:\n%s", len(res.Calls), strings.Join(callLines(res), "\n"))
	}
}
