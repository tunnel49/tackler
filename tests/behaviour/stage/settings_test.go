package behaviour_test

// Behaviour tests of the settings a stage gets as OpenTofu inputs
// (openspec/specs/stage-plan/spec.md,
// specs/plan-run/spec.md and, for Apply, specs/stage-apply/spec.md).

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// stage0Settings are "the stage 0 settings": a valid run's plus the six the bootstrap program
// prints, the operator sets or the runner sets.
func stage0Settings() map[string]string {
	return map[string]string{
		"SEED_PROJECT_NUMBER":        "123456789012",
		"ORG_ID":                     "111122223333",
		"BILLING_ACCOUNT":            "0A0A0A-1B1B1B-2C2C2C",
		"ALERT_EMAIL":                "alerts@example.com",
		"GITHUB_REPOSITORY_ID":       "987654321",
		"GITHUB_REPOSITORY_OWNER_ID": "12345678",
	}
}

// declaring is a variables.tf that declares the inputs names, as string variables.
func declaring(names ...string) string {
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "variable %q {\n  type = string\n}\n\n", n)
	}
	return b.String()
}

// tableInputs are the inputs of the table in "A stage gets the settings it declares" but `owner`:
// what stage 0 declares in "Stage 0 gets its settings".
var tableInputs = []string{"seed_project", "seed_project_number", "state_bucket", "kms_key_ring",
	"org_id", "billing_account", "alert_email", "repo_id", "owner_id"}

// stage0Values are the values the table's inputs get from the stage 0 settings.
var stage0Values = map[string]string{
	"seed_project":        seed,
	"seed_project_number": "123456789012",
	"state_bucket":        bucket,
	"kms_key_ring":        keyring,
	"org_id":              "111122223333",
	"billing_account":     "0A0A0A-1B1B1B-2C2C2C",
	"alert_email":         "alerts@example.com",
	"repo_id":             "987654321",
	"owner_id":            "12345678",
}

// --- Requirement: A stage gets the settings it declares ---

// Scenario: Stage 0 gets its settings
func TestStage0GetsItsSettings(t *testing.T) {
	r := bootstrapRun
	r.env = stage0Settings()
	r.files = map[string]string{"tofu/0-bootstrap/variables.tf": declaring(tableInputs...)}
	res := startRO(t, r)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		for name, value := range stage0Values {
			if v := c.Lookup("TF_VAR_" + name); len(v) != 1 || v[0] != value {
				t.Errorf("%s gets %s = %q, want only %q", c.Line(), name, v, value)
			}
		}
		keyInput(t, c, "state_keys", wantStateKeys)
		keyInput(t, c, "app_keys", wantAppKeys)
	}
}

// Scenario: Stage 2 gets the owner's login
func TestStage2GetsTheOwnersLogin(t *testing.T) {
	workloads := func(t *testing.T, env map[string]string, unset []string) inproc.Result {
		t.Helper()
		return startRO(t, run{
			args:  []string{"plan", "2-workloads"},
			dirs:  []string{"tofu/2-workloads"},
			env:   env,
			unset: unset,
			files: map[string]string{"tofu/2-workloads/variables.tf": declaring("owner")},
		})
	}
	t.Run("set", func(t *testing.T) {
		res := workloads(t, map[string]string{"GITHUB_REPOSITORY_OWNER": "tunnel49"}, nil)
		if res.Code != 0 {
			t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
		}
		for _, c := range tofuCalls(t, res) {
			if v := c.Lookup("TF_VAR_owner"); len(v) != 1 || v[0] != "tunnel49" {
				t.Errorf("%s gets owner = %q, want only %q", c.Line(), v, "tunnel49")
			}
		}
	})
	t.Run("unset", func(t *testing.T) {
		res := workloads(t, nil, []string{"GITHUB_REPOSITORY_OWNER"})
		msg := stopped(t, res, "tofu/2-workloads/plan.tfplan")
		mentions(t, msg, "GITHUB_REPOSITORY_OWNER")
		noExternalCalls(t, res)
	})
}

// Scenario: Stage 0 stops without the alert address
func TestStage0StopsWithoutTheAlertAddress(t *testing.T) {
	// Stage 0 declares alert_email as tofu/0-bootstrap/variables.tf does: with a null default,
	// so the first run (-target-file) needs no address. The stop must come from the command,
	// before any call, not from OpenTofu.
	var others []string
	for _, input := range tableInputs {
		if input != "alert_email" {
			others = append(others, input)
		}
	}
	r := bootstrapRun
	r.env = stage0Settings()
	r.unset = []string{"ALERT_EMAIL"}
	r.files = map[string]string{"tofu/0-bootstrap/variables.tf": declaring(others...) +
		"variable \"alert_email\" {\n  type      = string\n  sensitive = true\n  default   = null\n}\n"}
	res := startRO(t, r)
	msg := stopped(t, res, "tofu/0-bootstrap/plan.tfplan")
	mentions(t, msg, "ALERT_EMAIL")
	noExternalCalls(t, res)
}

// --- Requirement: A stage gets no setting it doesn't declare ---

// Scenario: A stage gets only the settings it declares
func TestAStageGetsOnlyTheSettingsItDeclares(t *testing.T) {
	for name, declared := range map[string][]string{
		"two declared":  {"billing_account", "state_bucket"},
		"none declared": nil,
	} {
		t.Run(name, func(t *testing.T) {
			// The runner always sets GITHUB_REPOSITORY_OWNER, so `owner` could reach OpenTofu
			// undeclared.
			env := stage0Settings()
			env["GITHUB_REPOSITORY_OWNER"] = "tunnel49"
			res := startRO(t, run{
				env:   env,
				files: map[string]string{stageDir + "/variables.tf": declaring(declared...)},
			})
			if res.Code != 0 {
				t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
			}
			want := map[string]bool{}
			for _, input := range declared {
				want[input] = true
			}
			for _, c := range tofuCalls(t, res) {
				for _, input := range append(tableInputs, "owner") {
					values := c.Lookup("TF_VAR_" + input)
					switch {
					case want[input] && (len(values) != 1 || values[0] != stage0Values[input]):
						t.Errorf("%s gets TF_VAR_%s = %q, want only %q", c.Line(), input, values, stage0Values[input])
					case !want[input] && len(values) != 0:
						t.Errorf("%s gets TF_VAR_%s = %q, which the stage doesn't declare", c.Line(), input, values)
					}
				}
			}
		})
	}
}

// --- Requirement: A missing setting the stage declares stops the plan ---

// Scenario: A declared setting is missing
func TestADeclaredSettingIsMissing(t *testing.T) {
	t.Run("two unset", func(t *testing.T) {
		r := bootstrapRun
		r.env = stage0Settings()
		r.unset = []string{"ORG_ID", "GITHUB_REPOSITORY_OWNER_ID"}
		r.files = map[string]string{"tofu/0-bootstrap/variables.tf": declaring(tableInputs...)}
		res := startRO(t, r)
		msg := stopped(t, res, "tofu/0-bootstrap/plan.tfplan")
		mentions(t, msg, "ORG_ID", "GITHUB_REPOSITORY_OWNER_ID")
		noExternalCalls(t, res)
	})
	t.Run("one empty", func(t *testing.T) {
		r := bootstrapRun
		r.env = stage0Settings()
		r.env["BILLING_ACCOUNT"] = ""
		r.files = map[string]string{"tofu/0-bootstrap/variables.tf": declaring(tableInputs...)}
		res := startRO(t, r)
		msg := stopped(t, res, "tofu/0-bootstrap/plan.tfplan")
		mentions(t, msg, "BILLING_ACCOUNT")
		noExternalCalls(t, res)
	})
}

// Scenario: A setting the stage doesn't declare may be missing
func TestASettingTheStageDoesntDeclareMayBeMissing(t *testing.T) {
	res := startRO(t, run{
		env:   map[string]string{"BILLING_ACCOUNT": stage0Settings()["BILLING_ACCOUNT"]},
		unset: []string{"SEED_PROJECT_NUMBER", "ORG_ID", "GITHUB_REPOSITORY_ID", "GITHUB_REPOSITORY_OWNER_ID"},
		files: map[string]string{stageDir + "/variables.tf": declaring("billing_account")},
	})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	if !res.Exists(savedPlan) {
		t.Errorf("%s does not exist afterwards: the stage was not planned\ncalls:\n%s", savedPlan, callList(res))
	}
}

// --- Requirement: A caller can't set the settings' inputs ---

// Scenario: A caller's values for the inputs are replaced
func TestACallersValuesForTheInputsAreReplaced(t *testing.T) {
	callers := map[string]string{
		"TF_VAR_seed_project":    "other-seed",
		"TF_VAR_org_id":          "999",
		"TF_VAR_billing_account": "FFFFFF-FFFFFF-FFFFFF",
	}
	withCallers := func() map[string]string {
		env := stage0Settings()
		for k, v := range callers {
			env[k] = v
		}
		return env
	}
	stage0 := bootstrapRun
	stage0.env = withCallers()
	stage0.files = map[string]string{"tofu/0-bootstrap/variables.tf": declaring(tableInputs...)}
	for name, r := range map[string]run{
		"stage 0": stage0,
		"a stage declaring none": {
			env:   withCallers(),
			files: map[string]string{stageDir + "/variables.tf": declaring()},
		},
	} {
		t.Run(name, func(t *testing.T) {
			res := startRO(t, r)
			if res.Code != 0 {
				t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
			}
			for _, c := range tofuCalls(t, res) {
				if name == "stage 0" {
					for _, input := range []string{"seed_project", "org_id", "billing_account"} {
						if v := c.Lookup("TF_VAR_" + input); len(v) != 1 || v[0] != stage0Values[input] {
							t.Errorf("%s gets %s = %q, want only %q", c.Line(), input, v, stage0Values[input])
						}
					}
				}
				for _, kv := range append(c.Env, c.Args...) {
					_, value, _ := strings.Cut(kv, "=")
					for _, caller := range callers {
						if value == caller {
							t.Errorf("%s gets the caller's %q (%s)", c.Line(), caller, kv)
						}
					}
				}
			}
		})
	}
}

// --- Requirement: Each stage reached gets the settings it declares
// (openspec/specs/plan-run/spec.md) ---

// Scenario: Each stage gets its own settings
func TestEachStageGetsItsOwnSettings(t *testing.T) {
	res := startRun(t, planRun{
		changes: resman.name,
		env:     map[string]string{"ORG_ID": "111122223333", "BILLING_ACCOUNT": "0A0A0A-1B1B1B-2C2C2C"},
		files: map[string]string{
			bootstrap.dir() + "/variables.tf": declaring("org_id"),
			resman.dir() + "/variables.tf":    declaring("billing_account"),
		},
	})
	succeeded(t, res)
	wantPlanned(t, res, bootstrap.name, resman.name)
	for _, c := range []struct {
		s           roStage
		input, want string
		not         string
	}{
		{bootstrap, "org_id", "111122223333", "billing_account"},
		{resman, "billing_account", "0A0A0A-1B1B1B-2C2C2C", "org_id"},
	} {
		tofus := tofuIn(res, c.s)
		if len(tofus) == 0 {
			t.Errorf("no tofu call in %s; calls:\n%s", c.s.dir(), callList(res))
		}
		for _, call := range tofus {
			if v := call.Lookup("TF_VAR_" + c.input); len(v) != 1 || v[0] != c.want {
				t.Errorf("%s in %s gets %s = %q, want only %q", call.Line(), c.s.dir(), c.input, v, c.want)
			}
			if v := call.Lookup("TF_VAR_" + c.not); len(v) != 0 {
				t.Errorf("%s in %s gets %s = %q, which the stage doesn't declare", call.Line(), c.s.dir(), c.not, v)
			}
		}
	}
}

// Scenario: A later stage's missing setting stops the run only when it is reached
func TestALaterStagesMissingSettingStopsTheRunOnlyWhenItIsReached(t *testing.T) {
	run := func(t *testing.T, changes string) inproc.Result {
		t.Helper()
		return startRun(t, planRun{
			changes: changes,
			unset:   []string{"ORG_ID"},
			files: map[string]string{
				workloads.dir() + "/variables.tf": declaring("org_id"),
				sealed + "/plan-meta.json":        "{}",
			},
		})
	}
	t.Run("stops when reached", func(t *testing.T) {
		res := run(t, "")
		mentions(t, runStopped(t, res), "ORG_ID")
		wantPlanned(t, res, bootstrap.name, resman.name, factory.name)
		if res.Exists(sealed) {
			t.Errorf("%s/ exists after the stop", sealed)
		}
	})
	t.Run("not reached", func(t *testing.T) {
		res := run(t, resman.name)
		succeeded(t, res)
		if !hasLine(res.Output, "stage="+resman.name) {
			t.Errorf("GITHUB_OUTPUT has no line stage=%s:\n%s", resman.name, res.Output)
		}
	})
}

// --- Requirement: Apply gives the stage the settings Plan gives it ---

// Scenario: Stage 0's Apply gets its settings
func TestStage0sApplyGetsItsSettings(t *testing.T) {
	const caller = "999"
	env := stage0Settings()
	env["TF_VAR_org_id"] = caller
	res := startStage0Apply(t, env, map[string]string{stage0Dir + "/variables.tf": declaring(tableInputs...)})
	for _, c := range calls(res, "tofu", "plan") {
		for name, value := range stage0Values {
			if v := c.Lookup("TF_VAR_" + name); len(v) != 1 || v[0] != value {
				t.Errorf("%s gets %s = %q, want only %q", c.Line(), name, v, value)
			}
		}
	}
	for _, c := range tofuCalls(t, res) {
		for _, kv := range append(c.Env, c.Args...) {
			if _, value, _ := strings.Cut(kv, "="); value == caller {
				t.Errorf("%s gets the caller's %q (%s)", c.Line(), caller, kv)
			}
		}
	}
}

// Scenario: Apply's declared setting is missing
func TestApplysDeclaredSettingIsMissing(t *testing.T) {
	res := startApply(t, apply{
		unset: []string{"BILLING_ACCOUNT"},
		files: map[string]string{stageDir + "/variables.tf": declaring("billing_account")},
	})
	msg := applyStopped(t, res)
	mentions(t, msg, "BILLING_ACCOUNT")
	noExternalCalls(t, res)
}

// Scenario: Apply passes only the declared settings
func TestApplyPassesOnlyTheDeclaredSettings(t *testing.T) {
	res := startApply(t, apply{
		env:   map[string]string{"ORG_ID": "111122223333"},
		files: map[string]string{stageDir + "/variables.tf": declaring()},
	})
	wantApplied(t, res)
	for _, c := range tofuCalls(t, res) {
		for _, input := range tableInputs {
			if v := c.Lookup("TF_VAR_" + input); len(v) != 0 {
				t.Errorf("%s gets TF_VAR_%s = %q, which the stage doesn't declare", c.Line(), input, v)
			}
		}
	}
}

// --- Requirement: Stage 2 gets the sign-in image's digest as a setting
// (openspec/changes/signin-deploy/specs/stage-plan/spec.md) ---

// digestA and digestB are `sha256:` followed by 64 `a`, and by 64 `b`.
var (
	digestA = "sha256:" + strings.Repeat("a", 64)
	digestB = "sha256:" + strings.Repeat("b", 64)
)

// planSignin plans stage 2-workloads declaring signin_image (and owner) with env.
func planSignin(t *testing.T, env map[string]string, unset []string) inproc.Result {
	t.Helper()
	all := map[string]string{"GITHUB_REPOSITORY_OWNER": "tunnel49"}
	for k, v := range env {
		all[k] = v
	}
	return startRO(t, run{
		args:  []string{"plan", "2-workloads"},
		dirs:  []string{"tofu/2-workloads"},
		env:   all,
		unset: unset,
		files: map[string]string{"tofu/2-workloads/variables.tf": declaring("owner", "signin_image")},
	})
}

// Scenario: Stage 2 gets the sign-in image's digest
func TestStage2GetsTheSignInImagesDigest(t *testing.T) {
	res := planSignin(t, map[string]string{"SIGNIN_IMAGE": digestA}, nil)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		if v := c.Lookup("TF_VAR_signin_image"); len(v) != 1 || v[0] != digestA {
			t.Errorf("%s gets signin_image = %q, want only %q", c.Line(), v, digestA)
		}
	}
}

// Scenario: Stage 2 stops without the image's digest
func TestStage2StopsWithoutTheImagesDigest(t *testing.T) {
	for name, tc := range map[string]struct {
		env   map[string]string
		unset []string
	}{
		"unset": {unset: []string{"SIGNIN_IMAGE"}},
		"empty": {env: map[string]string{"SIGNIN_IMAGE": ""}},
	} {
		t.Run(name, func(t *testing.T) {
			res := planSignin(t, tc.env, tc.unset)
			msg := stopped(t, res, "tofu/2-workloads/plan.tfplan")
			mentions(t, msg, "SIGNIN_IMAGE")
			noExternalCalls(t, res)
		})
	}
}

// Scenario: Only a stage that declares it gets the digest
func TestOnlyAStageThatDeclaresItGetsTheDigest(t *testing.T) {
	res := startRO(t, run{
		env:   map[string]string{"TF_VAR_signin_image": digestB},
		unset: []string{"SIGNIN_IMAGE"},
		files: map[string]string{stageDir + "/variables.tf": declaring()},
	})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	for _, c := range tofuCalls(t, res) {
		if v := c.Lookup("TF_VAR_signin_image"); len(v) != 0 {
			t.Errorf("%s gets TF_VAR_signin_image = %q, which the stage doesn't declare", c.Line(), v)
		}
		for _, kv := range append(c.Env, c.Args...) {
			if strings.Contains(kv, strings.Repeat("b", 64)) {
				t.Errorf("%s gets the caller's value (%s)", c.Line(), kv)
			}
		}
	}
}

// --- Requirement: Apply gives stage 2 the sign-in image's digest as Plan does
// (openspec/changes/signin-deploy/specs/stage-apply/spec.md) ---

// Scenario: Stage 2's Apply gets the image's digest
func TestStage2sApplyGetsTheImagesDigest(t *testing.T) {
	res := startStage2(t, stage2{
		env:   map[string]string{"SIGNIN_IMAGE": digestA, "TF_VAR_signin_image": digestB},
		files: map[string]string{wlDir + "/variables.tf": declaring("signin_image")},
	})
	wantStage2Applied(t, res)
	for _, c := range calls(res.Result, "tofu", "plan") {
		if v := c.Lookup("TF_VAR_signin_image"); len(v) != 1 || v[0] != digestA {
			t.Errorf("%s gets signin_image = %q, want only %q", c.Line(), v, digestA)
		}
	}
	for _, c := range tofuCalls(t, res.Result) {
		for _, kv := range append(c.Env, c.Args...) {
			if strings.Contains(kv, strings.Repeat("b", 64)) {
				t.Errorf("%s gets the caller's value (%s)", c.Line(), kv)
			}
		}
	}
}

// Scenario: Stage 2's Apply stops without the image's digest
func TestStage2sApplyStopsWithoutTheImagesDigest(t *testing.T) {
	res := startStage2(t, stage2{
		unset: []string{"SIGNIN_IMAGE"},
		files: map[string]string{wlDir + "/variables.tf": declaring("signin_image")},
	})
	msg := stopped(t, res.Result, wlFresh)
	nothingApplied(t, res.Result)
	mentions(t, msg, "SIGNIN_IMAGE")
	noExternalCalls(t, res.Result)
}
