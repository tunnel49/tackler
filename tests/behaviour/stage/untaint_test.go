// Behaviour tests for `stage untaint <stage> <address>`, one per command scenario of the
// stage-untaint spec (openspec/specs/stage-untaint/spec.md, from openspec/changes/archive/2026-12-14-untaint-a-stage-object; the
// workflow's scenarios are in tests/behaviour/workflows/untaint_test.go). They call stage.Main
// in-process with the in-process fake gcloud and tofu, and check outcomes: whether the object
// was untainted, with whose access, and what is refused and why.
//
// How the fakes are used: the fake gcloud gives ya29.token-rw only when the command acts as the
// stage's read-write account and refuses any other account as access_test.go does; `tofu show
// -json` answers with "the state" of the spec's conventions. The object was untainted when
// OpenTofu was asked to untaint an address in the stage's directory.
package behaviour_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// stateResource is one managed object of a state as `tofu show -json` prints it.
type stateResource struct {
	address string
	tainted bool
	values  map[string]any
}

// taintState is `tofu show -json` of a state holding resources in the root module.
func taintState(resources ...stateResource) string {
	var rs []map[string]any
	for _, r := range resources {
		parts := strings.Split(r.address, ".")
		m := map[string]any{"address": r.address, "mode": "managed", "type": parts[len(parts)-2],
			"name": parts[len(parts)-1], "provider_name": "registry.opentofu.org/hashicorp/google",
			"schema_version": 0, "values": r.values, "sensitive_values": map[string]any{}}
		if r.tainted {
			m["tainted"] = true
		}
		rs = append(rs, m)
	}
	doc := map[string]any{"format_version": "1.0", "terraform_version": "1.13.11",
		"values": map[string]any{"root_module": map[string]any{"resources": rs}}}
	data, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return string(data)
}

// validState is the state of a valid untaint: google_folder.units tainted, google_folder.other
// not.
func validState() string {
	return taintState(
		stateResource{address: "google_folder.units", tainted: true, values: map[string]any{"display_name": "Units"}},
		stateResource{address: "google_folder.other", values: map[string]any{"display_name": "Other"}},
	)
}

// untaint describes one run: a valid untaint of `stage untaint 1-resman google_folder.units`
// unless changed.
type untaint struct {
	args    []string          // default: untaint 1-resman google_folder.units
	env     map[string]string // added to (or replacing) the valid settings
	unset   []string
	files   map[string]string // added to the stage's code
	state   string            // "" is validState()
	answers []fakecli.Rule    // tried before the defaults
}

const untaintedText = "Resource instance google_folder.units has been successfully untainted.\n"

func untaintEnv() map[string]string {
	return map[string]string{"SEED_PROJECT": seed, "STATE_BUCKET": bucket, "KEYRING": keyring}
}

func startUntaint(t *testing.T, u untaint) inproc.Result {
	t.Helper()
	if u.args == nil {
		u.args = []string{"untaint", stage, "google_folder.units"}
	}
	if u.state == "" {
		u.state = validState()
	}
	env := untaintEnv()
	for k, v := range u.env {
		env[k] = v
	}
	files := map[string]string{stageDir + "/main.tf": applyMainTF}
	for k, v := range u.files {
		files[k] = v
	}
	fake := fakecli.InProcess(t)
	fake.Answer(t, u.answers...)
	rules := []fakecli.Rule{listing(validRing())}
	for _, s := range roStages {
		rw := "tackler-" + s.short + "-rw@" + seed + ".iam.gserviceaccount.com"
		rules = append(rules,
			fakecli.Prefix(fakecli.Answer{Stdout: rwToken + "\n"}, "gcloud", impersonate(rw)...),
			fakecli.Exact(fakecli.Answer{Stdout: u.state}, "tofu", "show", "-json").In(s.dir()),
		)
	}
	rules = append(rules,
		fakecli.Prefix(fakecli.Answer{Stdout: generation + "\n"}, "gcloud", "storage", "objects", "describe"),
		fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init"),
		fakecli.Prefix(fakecli.Answer{Stdout: untaintedText}, "tofu", "untaint"),
	)
	fake.Answer(t, rules...)
	fake.Answer(t, accessRules()...)
	return runStage(t, fake, u.args, inproc.Invocation{Env: env, Unset: u.unset, Files: files})
}

// untainted are the addresses OpenTofu was asked to untaint, with the directory of each call.
func untainted(res inproc.Result) []string {
	var out []string
	for _, c := range calls(res, "tofu", "untaint") {
		var addr []string
		for _, a := range c.Args[1:] {
			if !strings.HasPrefix(a, "-") {
				addr = append(addr, a)
			}
		}
		out = append(out, res.Rel(c.Dir)+": "+strings.Join(addr, " "))
	}
	return out
}

// nothingUntainted checks that OpenTofu was never asked to untaint.
func nothingUntainted(t *testing.T, res inproc.Result) {
	t.Helper()
	if got := untainted(res); len(got) > 0 {
		t.Errorf("untainted %q, want nothing", got)
	}
}

// Scenario: A tainted object is untainted
func TestATaintedObjectIsUntainted(t *testing.T) {
	res := startUntaint(t, untaint{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	if got := untainted(res); len(got) != 1 || got[0] != stageDir+": google_folder.units" {
		t.Errorf("untainted %q, want exactly google_folder.units in %s", got, stageDir)
	}
	for _, c := range calls(res, "tofu") {
		if c.Is("tofu", "plan") || c.Is("tofu", "apply") {
			t.Errorf("%s: untaint plans or applies", c.Line())
		}
	}
	said := false
	for _, l := range outputLines(res.Stdout) {
		said = said || (strings.Contains(l, "google_folder.units") && strings.Contains(l, "1-resman") && strings.Contains(l, "Setup · Plan"))
	}
	if !said {
		t.Errorf("stdout has no line naming google_folder.units, stage 1-resman and Setup · Plan:\n%s", res.Stdout)
	}
}

// Scenario: Wrong arguments to untaint
func TestWrongArgumentsToUntaint(t *testing.T) {
	for _, args := range [][]string{
		{"untaint"},
		{"untaint", stage},
		{"untaint", stage, "google_folder.units", "google_folder.other"},
		{"untaint", "-lock=false", "google_folder.units"},
		{"untaint", stage, "-allow-missing"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			res := startUntaint(t, untaint{args: args})
			if res.Code != 2 {
				t.Errorf("exit code = %d, want 2", res.Code)
			}
			if !strings.Contains(res.Stderr, "usage: stage untaint <stage> <address>") {
				t.Errorf("stderr has no usage line:\n%s", res.Stderr)
			}
			noExternalCalls(t, res)
		})
	}
}

// Scenario: A malformed address is refused
func TestAMalformedAddressIsRefused(t *testing.T) {
	for _, address := range []string{
		"google_folder.units google_folder.other",
		"google_folder",
		"data.google_folder.units",
		"module.unit",
	} {
		t.Run(address, func(t *testing.T) {
			res := startUntaint(t, untaint{args: []string{"untaint", stage, address}})
			msg := stopped(t, res, "")
			mentions(t, msg, "not a resource address", address)
			noExternalCalls(t, res)
		})
	}
}

// Scenario: Unknown stage to untaint
func TestUnknownStageToUntaint(t *testing.T) {
	for _, name := range []string{"3-nothing", "resman"} {
		t.Run(name, func(t *testing.T) {
			res := startUntaint(t, untaint{args: []string{"untaint", name, "google_folder.units"}})
			msg := stopped(t, res, "")
			mentions(t, msg, "unknown stage "+name)
			noExternalCalls(t, res)
		})
	}
}

// Scenario: Untaint settings are missing or malformed
func TestUntaintSettingsAreMissingOrMalformed(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		res := startUntaint(t, untaint{unset: []string{"KEYRING", "SEED_PROJECT"}})
		msg := stopped(t, res, "")
		mentions(t, msg, "KEYRING", "SEED_PROJECT")
		noExternalCalls(t, res)
	})
	t.Run("malformed", func(t *testing.T) {
		res := startUntaint(t, untaint{env: map[string]string{"STATE_BUCKET": "gs://example-state"}})
		msg := stopped(t, res, "")
		mentions(t, msg, "STATE_BUCKET")
		noExternalCalls(t, res)
	})
}

// Scenario: An address not in the state is refused
func TestAnAddressNotInTheStateIsRefused(t *testing.T) {
	res := startUntaint(t, untaint{args: []string{"untaint", stage, "google_folder.missing"}})
	msg := stopped(t, res, "")
	mentions(t, msg, "google_folder.missing", "is not in the state of stage 1-resman")
	nothingUntainted(t, res)
}

// Scenario: An object that isn't tainted is refused
func TestAnObjectThatIsntTaintedIsRefused(t *testing.T) {
	res := startUntaint(t, untaint{args: []string{"untaint", stage, "google_folder.other"}})
	msg := stopped(t, res, "")
	mentions(t, msg, "google_folder.other", "is not tainted")
	nothingUntainted(t, res)
}

// Scenario: The stage has no state
func TestUntaintStopsWhenTheStageHasNoState(t *testing.T) {
	res := startUntaint(t, untaint{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: stateGone, Exit: 1}, "gcloud", "storage", "objects", "describe", stateObject),
	}})
	msg := stopped(t, res, "")
	mentions(t, msg, "stage 1-resman has no state")
	noTofu(t, res)
}

// Scenario: The object is untainted with the stage's read-write access
func TestTheObjectIsUntaintedWithTheStagesReadWriteAccess(t *testing.T) {
	ambient := map[string]string{
		"GOOGLE_OAUTH_ACCESS_TOKEN": "ya29.ambient",
		"GITHUB_TOKEN":              "ghs_ambient",
		"TF_VAR_token_repos":        "ghs_example",
		"TF_ENCRYPTION":             `method "unencrypted" "plain" {}`,
	}
	res := startUntaint(t, untaint{env: ambient})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	// Whose access: every account the command acts as is the stage's read-write account, and
	// the state is read as it.
	for _, c := range calls(res, "gcloud") {
		for _, a := range c.Args {
			if acct, ok := strings.CutPrefix(a, "--impersonate-service-account="); ok && acct != rwAccount {
				t.Errorf("%s acts as %s, want only %s", c.Line(), acct, rwAccount)
			}
		}
	}
	reads := calls(res, "gcloud", "storage", "objects", "describe")
	if len(reads) == 0 {
		t.Errorf("the state is never read")
	}
	for _, c := range reads {
		if !names(c, "--impersonate-service-account="+rwAccount) {
			t.Errorf("%s reads the state without acting as %s", c.Line(), rwAccount)
		}
	}
	for _, c := range tofuCalls(t, res) {
		if v, _ := c.Getenv("GOOGLE_OAUTH_ACCESS_TOKEN"); v != rwToken {
			t.Errorf("%s: GOOGLE_OAUTH_ACCESS_TOKEN = %q, want the read-write token", c.Line(), v)
		}
		if v := c.Lookup("TF_ENCRYPTION"); len(v) != 1 || strings.TrimSpace(v[0]) != encryptionWith("key-1") {
			t.Errorf("%s: TF_ENCRYPTION = %q, want only the stage's encryption with key-1", c.Line(), v)
		}
		for _, kv := range c.Env {
			for _, bad := range []string{"ya29.ambient", "ghs_ambient", "ghs_example", "unencrypted"} {
				if strings.Contains(kv, bad) {
					t.Errorf("%s gets %q", c.Line(), kv)
				}
			}
		}
	}
	// The token is masked before OpenTofu runs, and shown nowhere else.
	mask := "::add-mask::" + rwToken
	if !hasLine(res.Stdout, mask) {
		t.Fatalf("stdout has no line %q:\n%s", mask, res.Stdout)
	}
	if initAt := strings.Index(res.Stdout, initStdout); initAt >= 0 && strings.Index(res.Stdout, mask) > initAt {
		t.Errorf("the mask line comes after OpenTofu's output")
	}
	if n := strings.Count(res.Stdout, rwToken); n != 1 {
		t.Errorf("the token appears %d times in stdout, want once (in the mask line)", n)
	}
	if strings.Contains(res.Stderr, rwToken) {
		t.Errorf("the token appears in stderr")
	}
	for _, c := range res.Calls {
		if names(c, rwToken) {
			t.Errorf("the token appears in an argument of %s", c.Line())
		}
	}
}

// Scenario: Only an approved run can act as the stage
func TestOnlyAnApprovedRunCanActAsTheStage(t *testing.T) {
	res := startUntaint(t, untaint{answers: []fakecli.Rule{refuse(rwAccount, false)}})
	msg := stopped(t, res, "")
	mentions(t, msg, "can't act as "+rwAccount, "Setup · Untaint", "PERMISSION_DENIED")
	noTofu(t, res)
}

// Scenario: Untaint's key is missing or the ring can't be listed
func TestUntaintsKeyIsMissingOrTheRingCantBeListed(t *testing.T) {
	for name, c := range map[string]struct {
		rule fakecli.Rule
		want string
	}{
		"missing":    {listing(ringWithout("state-1-resman")), "tackler-role=state-1-resman"},
		"not listed": {listRefused, cantList},
	} {
		t.Run(name, func(t *testing.T) {
			res := startUntaint(t, untaint{answers: []fakecli.Rule{c.rule}})
			msg := stopped(t, res, "")
			mentions(t, msg, c.want)
			for _, call := range calls(res, "gcloud", impersonate(rwAccount)...) {
				t.Errorf("the read-write access is obtained: %s", call.Line())
			}
			noTofu(t, res)
		})
	}
}

// Scenario: OpenTofu's error reaches the log
func TestOpenTofusErrorReachesTheLog(t *testing.T) {
	failure := fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}
	for name, c := range map[string]struct {
		rule fakecli.Rule
		want []string
	}{
		"init":    {fakecli.Prefix(failure, "tofu", "init"), []string{"stage 1-resman"}},
		"show":    {fakecli.Prefix(failure, "tofu", "show"), []string{"stage 1-resman"}},
		"untaint": {fakecli.Prefix(failure, "tofu", "untaint"), []string{"tofu untaint failed for stage 1-resman"}},
	} {
		t.Run(name, func(t *testing.T) {
			res := startUntaint(t, untaint{answers: []fakecli.Rule{c.rule}})
			if len(calls(res, "tofu", name)) == 0 {
				t.Fatalf("OpenTofu's %s never ran; calls:\n%s", name, callList(res))
			}
			msg := stopped(t, res, "")
			mentions(t, msg, append(c.want, "Error: example failure")...)
			if name != "untaint" {
				nothingUntainted(t, res)
			}
		})
	}
}

// Scenario: The state is never shown
func TestTheStateIsNeverShownByUntaint(t *testing.T) {
	secret := "example-state-secret"
	state := taintState(
		stateResource{address: "google_folder.units", tainted: true, values: map[string]any{"display_name": secret}},
	)
	res := startUntaint(t, untaint{state: state})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for name, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr} {
		if strings.Contains(text, secret) {
			t.Errorf("%s shows the state's value %s", name, secret)
		}
	}
}

// Scenario: Stage 2's object is untainted without GitHub settings or an image
//
// tackler#132's production case: stage 2's first Apply created the Cloud Run service, failed
// to read it back (403) and left it tainted in the state.
func TestStage2sObjectIsUntaintedWithoutGitHubSettingsOrAnImage(t *testing.T) {
	const service = "google_cloud_run_v2_service.tackler"
	workloadsRW := "tackler-workloads-rw@" + seed + ".iam.gserviceaccount.com"
	res := startUntaint(t, untaint{
		args: []string{"untaint", "2-workloads", service},
		files: map[string]string{
			"tofu/2-workloads/main.tf":      "resource \"google_cloud_run_v2_service\" \"tackler\" {}\n",
			"tofu/2-workloads/variables.tf": "variable \"signin_image\" {\n  type = string\n}\nvariable \"owner\" {\n  type = string\n}\n",
		},
		state: taintState(stateResource{address: service, tainted: true, values: map[string]any{"name": "tackler", "deletion_protection": true}}),
		unset: []string{"GITHUB_API_URL", "GITHUB_REPOSITORY_OWNER", "SIGNIN_IMAGE", "SIGNIN_IMAGE_LAYOUT"},
	})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	if got := untainted(res); len(got) != 1 || got[0] != "tofu/2-workloads: "+service {
		t.Errorf("untainted %q, want exactly %s in tofu/2-workloads", got, service)
	}
	for _, c := range calls(res, "gcloud") {
		for _, a := range c.Args {
			if acct, ok := strings.CutPrefix(a, "--impersonate-service-account="); ok && acct != workloadsRW {
				t.Errorf("%s acts as %s, want only %s", c.Line(), acct, workloadsRW)
			}
		}
	}
	for _, c := range tofuCalls(t, res) {
		if v, _ := c.Getenv("GOOGLE_OAUTH_ACCESS_TOKEN"); v != rwToken {
			t.Errorf("%s: GOOGLE_OAUTH_ACCESS_TOKEN = %q, want the read-write token", c.Line(), v)
		}
		for _, module := range []string{"repos", "labels", "planning"} {
			if v := c.Lookup("TF_VAR_token_" + module); len(v) != 1 || v[0] != "none" {
				t.Errorf("%s: the token of %s is %q, want none", c.Line(), module, v)
			}
		}
	}
}
