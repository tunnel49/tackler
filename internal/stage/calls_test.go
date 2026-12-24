package stage_test

// Unit tests of the mechanics in design.md Decision 9: the exact external calls, their order,
// and what each gets. They run the command with the recording fakes.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

const (
	seed       = "example-seed"
	bucket     = "example-state"
	factoryRO  = "tackler-project-factory-ro@example-seed.iam.gserviceaccount.com"
	factoryTok = "ya29.factory"
	stateKey   = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/example-key"
)

func planSettings() map[string]string {
	return map[string]string{"SEED_PROJECT": seed, "STATE_BUCKET": bucket, "KEYRING": ring}
}

// listCall lists the key ring's keys with the job's own sign-in (design.md of
// plan-finds-keys-by-label, Decision 4).
var listCall = []string{"kms", "keys", "list", "--keyring=example-ring", "--location=europe-north1", "--project=example-seed",
	"--format=json(name,labels)"}

// bucketsListing is the seed project's buckets: t49-outabc is iac-outputs.
const bucketsListing = `[{"name": "example-state", "labels": {"tackler-role": "example-state"}}, {"name": "t49-outabc", "labels": {"tackler-role": "iac-outputs"}}]`

// ringListing is the key ring's listing: stateKey is labelled the state key of 2-project-factory.
const ringListing = `[{"name": "` + stateKey + `", "labels": {"managed-by": "tackler", "tackler-role": "state-2-project-factory"}},
  {"name": "` + ring + `/cryptoKeys/key-0", "labels": {"tackler-role": "state-0-org-setup"}},
  {"name": "` + ring + `/cryptoKeys/key-1", "labels": {"tackler-role": "state-1-resman"}},
  {"name": "` + ring + `/cryptoKeys/key-2", "labels": {"tackler-role": "state-2-github"}},
  {"name": "` + ring + `/cryptoKeys/key-3", "labels": {"tackler-role": "state-3-weave"}}]`

var (
	tokenCall    = []string{"auth", "print-access-token", "--impersonate-service-account=" + factoryRO}
	describeCall = []string{"storage", "objects", "describe", "gs://example-state/2-project-factory/default.tfstate",
		"--format=value(generation)", "--impersonate-service-account=" + factoryRO}
	// bucketsCall lists the seed project's buckets with the job's own sign-in, to find iac-outputs
	// (change project-factory-reads-iac-outputs).
	bucketsCall = []string{"storage", "buckets", "list", "--project=example-seed", "--format=json(name,labels)"}
	// handedOnCall reads the object stage 0 hands on (change project-factory-reads-stage-0, in
	// iac-outputs since project-factory-reads-iac-outputs): 2-project-factory only.
	handedOnCall = []string{"storage", "objects", "describe", "gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json",
		"--format=value(generation)", "--impersonate-service-account=" + factoryRO}
	initCall = []string{"init", "-input=false", "-no-color", "-lock=false", "-lockfile=readonly",
		"-backend-config=bucket=example-state", "-backend-config=prefix=2-project-factory"}
	planCall = []string{"plan", "-input=false", "-no-color", "-lock=false", "-refresh=false",
		"-detailed-exitcode", "-out=plan.tfplan"}
	showCall = []string{"show", "-json", "plan.tfplan"}
)

// factoryFake answers the calls of stage 2-project-factory; planExit is tofu plan's exit code.
func factoryFake(t *testing.T, planExit int, extra ...fakecli.Rule) *fakecli.Fake {
	f := fakecli.InProcess(t)
	f.Answer(t, extra...)
	f.Answer(t,
		fakecli.Exact(fakecli.Answer{Stdout: ringListing}, "gcloud", listCall...),
		fakecli.Exact(fakecli.Answer{Stdout: bucketsListing}, "gcloud", bucketsCall...),
		fakecli.Exact(fakecli.Answer{Stdout: factoryTok + "\n"}, "gcloud", tokenCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "42\n"}, "gcloud", describeCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "43\n"}, "gcloud", handedOnCall...),
		fakecli.Exact(fakecli.Answer{}, "tofu", initCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "Plan: 1 to add.\n", Exit: planExit}, "tofu", planCall...),
		fakecli.Exact(fakecli.Answer{Stdout: `{"resource_changes":[{"address":"module.org.x","change":{"actions":["create"]}}]}`}, "tofu", showCall...),
	)
	return f
}

func planFactory(t *testing.T, f *fakecli.Fake) inproc.Result {
	return runStage(t, f, options{Args: []string{"plan", "2-project-factory"}, Invocation: inproc.Invocation{
		Env: planSettings(), Dirs: []string{"tofu/2-project-factory"}}})
}

func callLines(res inproc.Result) []string {
	var out []string
	for _, c := range res.Calls {
		out = append(out, c.Program+" "+strings.Join(c.Args, " "))
	}
	return out
}

func wantCalls(t *testing.T, res inproc.Result, want ...[]string) {
	t.Helper()
	got := callLines(res)
	var w []string
	for _, c := range want {
		prog := "tofu"
		if c[0] == "auth" || c[0] == "storage" || c[0] == "kms" {
			prog = "gcloud"
		}
		w = append(w, prog+" "+strings.Join(c, " "))
	}
	if strings.Join(got, "\n") != strings.Join(w, "\n") {
		t.Fatalf("calls:\n%s\nwant:\n%s\nstderr: %s", strings.Join(got, "\n"), strings.Join(w, "\n"), res.Stderr)
	}
}

func TestCallsOfAStageWithChanges(t *testing.T) {
	res := planFactory(t, factoryFake(t, 2))
	wantCalls(t, res, listCall, bucketsCall, tokenCall, describeCall, handedOnCall, initCall, planCall, showCall)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
}

func TestCallsOfAStageWithoutChanges(t *testing.T) {
	res := planFactory(t, factoryFake(t, 0))
	wantCalls(t, res, listCall, bucketsCall, tokenCall, describeCall, handedOnCall, initCall, planCall)
}

func TestNoStateStopsAfterTheStateRead(t *testing.T) {
	f := factoryFake(t, 2, fakecli.Exact(fakecli.Answer{Stderr: "ERROR: One or more URLs matched no objects.\n", Exit: 1}, "gcloud", describeCall...))
	res := planFactory(t, f)
	wantCalls(t, res, listCall, bucketsCall, tokenCall, describeCall)
	if res.Code != 1 {
		t.Fatalf("exit %d", res.Code)
	}
}

func TestEveryGcloudCallButTheListingsImpersonatesOnce(t *testing.T) {
	res := planFactory(t, factoryFake(t, 2))
	for _, c := range res.Calls {
		if c.Program != "gcloud" {
			continue
		}
		// The key ring's listing and the buckets' listing are made with the job's own sign-in.
		if c.Is("gcloud", "kms") || c.Is("gcloud", "storage", "buckets", "list") {
			if strings.Contains(strings.Join(c.Args, " "), "impersonate") {
				t.Errorf("%s acts as another account", c.Line())
			}
			continue
		}
		n := 0
		for _, a := range c.Args {
			if strings.HasPrefix(a, "--impersonate-service-account=") {
				n++
				if a != "--impersonate-service-account="+factoryRO {
					t.Errorf("%s impersonates another account", c.Line())
				}
			}
		}
		if n != 1 {
			t.Errorf("%s: %d impersonations", c.Line(), n)
		}
	}
}

// Scenario "The key ring can't be listed" (stage-plan): the listing's failure stops before the
// read-only access, with the first line of gcloud's error.
func TestAListingThatFailsStopsWithItsCause(t *testing.T) {
	prefix := "::error::can't list the keys of " + ring + "; check that stage 0 lets this job's environment list them: "
	for name, c := range map[string]struct {
		answer fakecli.Answer
		want   string
	}{
		"refused":  {fakecli.Answer{Stderr: "ERROR: PERMISSION_DENIED\nmore\n", Exit: 1}, "exit status 1: ERROR: PERMISSION_DENIED%0Amore"},
		"not JSON": {fakecli.Answer{Stdout: "key-1\n"}, "the listing is not a JSON list of the ring's keys"},
	} {
		t.Run(name, func(t *testing.T) {
			res := planFactory(t, factoryFake(t, 2, fakecli.Exact(c.answer, "gcloud", listCall...)))
			wantCalls(t, res, listCall)
			if res.Code != 1 || strings.TrimSpace(res.Stderr) != prefix+c.want {
				t.Fatalf("exit %d, stderr %q", res.Code, res.Stderr)
			}
		})
	}
}

// Scenario "The stage's key is missing or doubled" (stage-plan): found by its label, or stopped
// before the read-only access.
func TestAMissingKeyStopsAfterTheListing(t *testing.T) {
	res := planFactory(t, factoryFake(t, 2, fakecli.Exact(fakecli.Answer{Stdout: "[]"}, "gcloud", listCall...)))
	wantCalls(t, res, listCall)
	if want := "::error::no key labelled tackler-role=state-2-project-factory on key ring " + ring; res.Code != 1 || strings.TrimSpace(res.Stderr) != want {
		t.Fatalf("exit %d, stderr %q", res.Code, res.Stderr)
	}
}

func TestImpersonationFailureStopsWithItsCause(t *testing.T) {
	prefix := "::error::can't act as " + factoryRO + "; check that the job is signed in and that stage 0-org-setup lets it impersonate " + factoryRO + ": "
	for name, tc := range map[string]struct {
		answer fakecli.Answer
		why    string
	}{
		"refused":  {fakecli.Answer{Stderr: "PERMISSION_DENIED\n", Exit: 1}, "exit status 1: PERMISSION_DENIED"},
		"no token": {fakecli.Answer{Stdout: "\n"}, "gcloud printed no token"},
	} {
		answer, want := tc.answer, prefix+tc.why
		t.Run(name, func(t *testing.T) {
			res := planFactory(t, factoryFake(t, 2, fakecli.Exact(answer, "gcloud", tokenCall...)))
			wantCalls(t, res, listCall, bucketsCall, tokenCall)
			if res.Code != 1 || strings.TrimSpace(res.Stderr) != want {
				t.Fatalf("exit %d, stderr %q", res.Code, res.Stderr)
			}
		})
	}
}

func TestTokenIsMaskedFirstAndShownNowhere(t *testing.T) {
	res := planFactory(t, factoryFake(t, 2))
	first, _, _ := strings.Cut(res.Stdout, "\n")
	if first != "::add-mask::"+factoryTok {
		t.Fatalf("first stdout line %q", first)
	}
	if strings.Count(res.Stdout, factoryTok) != 1 || strings.Contains(res.Stderr, factoryTok) ||
		strings.Contains(res.Output, factoryTok) || strings.Contains(res.Summary, factoryTok) {
		t.Errorf("token shown: stdout %q stderr %q", res.Stdout, res.Stderr)
	}
	for _, c := range res.Calls {
		if strings.Contains(strings.Join(c.Args, " "), factoryTok) {
			t.Errorf("token in arguments: %s", c.Line())
		}
	}
}

func TestGcloudKeepsTheJobSignInAndSeesNoStateKey(t *testing.T) {
	env := planSettings()
	env["CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE"] = "/creds.json"
	env["STATE_KEY_2_GITHUB"] = "projects/p/locations/l/keyRings/r/cryptoKeys/k2"
	env["STATE_KEY"] = "projects/p/locations/l/keyRings/r/cryptoKeys/k"
	res := runStage(t, factoryFake(t, 2), options{Args: []string{"plan", "2-project-factory"}, Invocation: inproc.Invocation{
		Env: env, Dirs: []string{"tofu/2-project-factory"}}})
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
	f := fakecli.InProcess(t)
	f.Answer(t, runRules(changed)...)
	return f
}

// fullListing is the key ring's listing with every key stage 0 names (design.md of
// plan-finds-keys-by-label, Decision 1).
func fullListing() string {
	var entries []string
	for name, role := range map[string]string{"key-0": "state-0-org-setup", "key-1": "state-1-resman", "key-2": "state-2-github", "key-3": "state-3-weave", "key-pf": "state-2-project-factory",
		"app-readonly": "app-readonly", "app-repos": "app-repos", "app-labels": "app-labels", "app-planning": "app-planning"} {
		entries = append(entries, `{"name": "`+ring+`/cryptoKeys/`+name+`", "labels": {"tackler-role": "`+role+`"}}`)
	}
	return "[" + strings.Join(entries, ",") + "]"
}

// runRules are runFake's answers.
func runRules(changed string) []fakecli.Rule {
	rules := []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stdout: runTree + "\n"}, "git", "rev-parse", "--verify", "HEAD^{tree}"),
		fakecli.Exact(fakecli.Answer{Stdout: fullListing()}, "gcloud", listCall...),
		fakecli.Exact(fakecli.Answer{Stdout: bucketsListing}, "gcloud", bucketsCall...),
		fakecli.Prefix(fakecli.Answer{Stdout: "ENABLED\n"}, "gcloud", "kms", "keys", "versions", "list")}
	for _, stage := range []string{"0-org-setup", "2-project-factory", "2-project-factory", "2-github", "3-weave"} {
		_, name, _ := strings.Cut(stage, "-")
		ro := "tackler-" + name + "-ro@example-seed.iam.gserviceaccount.com"
		exit := 0
		if stage == changed {
			exit = 2
		}
		rules = append(rules,
			fakecli.Exact(fakecli.Answer{Stdout: "ya29." + name + "\n"}, "gcloud", "auth", "print-access-token", "--impersonate-service-account="+ro),
			fakecli.Exact(fakecli.Answer{Stdout: "7\n"}, "gcloud", "storage", "objects", "describe", "gs://example-state/"+stage+"/default.tfstate",
				"--format=value(generation)", "--impersonate-service-account="+ro),
			fakecli.Exact(fakecli.Answer{Stdout: "8\n"}, "gcloud", "storage", "objects", "describe", "gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json",
				"--format=value(generation)", "--impersonate-service-account="+ro),
			fakecli.Prefix(fakecli.Answer{}, "tofu", "init").In("tofu/"+stage),
			fakecli.Prefix(fakecli.Answer{Exit: exit, Files: map[string]string{"plan.tfplan": "plan of " + stage}}, "tofu", "plan").In("tofu/"+stage),
			fakecli.Prefix(fakecli.Answer{Stdout: `{"resource_changes":[]}`}, "tofu", "show").In("tofu/"+stage),
		)
	}
	return rules
}

func TestARunsCallsGoStageByStageAndStopAfterTheFirstChange(t *testing.T) {
	res := runStage(t, runFake(t, "2-project-factory"), options{Args: []string{"plan-run"}, Invocation: inproc.Invocation{
		Env: runSettings(), Dirs: []string{"tofu/0-org-setup", "tofu/2-project-factory", "tofu/2-github"}, Files: appFiles(t)}})
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	// Each call belongs to one stage; the stages' calls come in order, none of stage 2.
	marks := []struct{ stage, account, key string }{
		{"0-org-setup", "tackler-org-setup-ro", "key-0"},
		{"2-project-factory", "tackler-project-factory-ro", "key-1"},
		{"2-github", "tackler-github-ro", "key-2"},
	}
	seen := -1
	for _, c := range res.Calls {
		// Stage 0's key inputs name every stage's key by design; they say nothing of use.
		var env []string
		for _, kv := range c.Env {
			if !strings.HasPrefix(kv, "TF_VAR_state_keys=") && !strings.HasPrefix(kv, "TF_VAR_app_keys=") {
				env = append(env, kv)
			}
		}
		text := strings.Join(append(append([]string{c.Dir}, c.Args...), env...), " ")
		// The project factory reads the object stage 0 hands on, which is named after stage 0.
		text = strings.ReplaceAll(text, "tfvars/0-org-setup.auto.tfvars.json", "")
		owner := -1
		for i, m := range marks {
			if strings.Contains(text, m.stage) || strings.Contains(text, m.account) || strings.Contains(text, m.key) {
				if owner != -1 {
					t.Errorf("%s names stages %d and %d", c.Line(), owner, i)
				}
				owner = i
			}
		}
		if owner == -1 && (c.Is("gcloud", "kms", "keys", "list") || c.Is("gcloud", "storage", "buckets", "list") || c.Is("git", "rev-parse")) {
			continue // the checkout's tree and the listings that start each stage name no stage
		}
		if owner < seen {
			t.Errorf("%s goes back to stage %d after stage %d", c.Line(), owner, seen)
		}
		if owner == 2 {
			t.Errorf("stage 2 used: %s", c.Line())
		}
		seen = max(seen, owner)
	}
	if len(res.Calls) != 15 { // git's, two listings and 4 calls for stage 0, two listings and 6 for 2-project-factory
		t.Errorf("%d calls:\n%s", len(res.Calls), strings.Join(callLines(res), "\n"))
	}
}
