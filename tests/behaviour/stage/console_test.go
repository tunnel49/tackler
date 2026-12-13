package behaviour_test

// Behaviour tests of the console image at Plan and Apply (openspec/changes/console-sign-in:
// specs/stage-plan/spec.md, "Stage 0 gets the console image once its image repository exists",
// and specs/stage-apply/spec.md, "Apply pushes the console image before applying it").

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// consoleDigest is the built image's digest, CONSOLE_IMAGE, in "the same run".
const consoleDigest = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// consoleRepository is the image repository's address in stage 0's state.
const consoleRepository = "google_artifact_registry_repository.console"

// stage0WithImage is a variables.tf of stage 0 that declares its settings and console_image.
func stage0WithImage() string {
	return declaring(tableInputs...) +
		"variable \"console_image\" {\n  type    = string\n  default = \"\"\n}\n"
}

// consolePlanRun is "the same run": `stage plan 0-bootstrap` with the stage 0 settings and
// CONSOLE_IMAGE, the stage declaring console_image, and its state holding the given addresses.
func consolePlanRun(t *testing.T, env map[string]string, unset []string, state ...string) inproc.Result {
	t.Helper()
	r := bootstrapRun
	r.env = stage0Settings()
	r.env["CONSOLE_IMAGE"] = consoleDigest
	for k, v := range env {
		r.env[k] = v
	}
	r.unset = unset
	r.files = map[string]string{"tofu/0-bootstrap/variables.tf": stage0WithImage()}
	r.answers = append(r.answers, showState(stateJSON(state...)))
	return startRO(t, r)
}

// planGets checks that every `tofu plan` call gets console_image = want, once.
func planGets(t *testing.T, res inproc.Result, want string) {
	t.Helper()
	plans := calls(res, "tofu", "plan")
	if len(plans) == 0 {
		t.Fatalf("OpenTofu is not asked to plan; calls:\n%s", callList(res))
	}
	for _, c := range plans {
		if v := c.Lookup("TF_VAR_console_image"); len(v) != 1 || v[0] != want {
			t.Errorf("%s gets console_image = %q, want only %q", c.Line(), v, want)
		}
	}
}

// --- stage-plan, Requirement: Stage 0 gets the console image once its image repository exists ---

// Scenario: Stage 0 gets the image once the repository exists
func TestStage0GetsTheImageOnceTheRepositoryExists(t *testing.T) {
	res := consolePlanRun(t, nil, nil, consoleRepository)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	planGets(t, res, consoleDigest)
}

// Scenario: Before the repository exists, stage 0 gets no image
func TestBeforeTheRepositoryExistsStage0GetsNoImage(t *testing.T) {
	res := consolePlanRun(t, nil, nil, "google_service_account.console")
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	planGets(t, res, "")
}

// Scenario: The image digest is missing or malformed
func TestTheImageDigestIsMissingOrMalformed(t *testing.T) {
	for name, r := range map[string]struct {
		env   map[string]string
		unset []string
	}{
		"unset":     {unset: []string{"CONSOLE_IMAGE"}},
		"malformed": {env: map[string]string{"CONSOLE_IMAGE": "latest"}},
	} {
		t.Run(name, func(t *testing.T) {
			res := consolePlanRun(t, r.env, r.unset, consoleRepository)
			msg := stopped(t, res, "tofu/0-bootstrap/plan.tfplan")
			mentions(t, msg, "CONSOLE_IMAGE")
			noExternalCalls(t, res)
		})
	}
}

// Scenario: A caller's image doesn't reach OpenTofu
func TestACallersImageDoesntReachOpenTofu(t *testing.T) {
	caller := "sha256:" + strings.Repeat("f", 64)
	noCallerImage := func(t *testing.T, res inproc.Result) {
		t.Helper()
		for _, c := range tofuCalls(t, res) {
			for _, kv := range append(c.Env, c.Args...) {
				if strings.Contains(kv, caller) {
					t.Errorf("%s gets the caller's image (%s)", c.Line(), kv)
				}
			}
		}
	}
	t.Run("stage 0", func(t *testing.T) {
		res := consolePlanRun(t, map[string]string{"TF_VAR_console_image": caller}, nil, consoleRepository)
		if res.Code != 0 {
			t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
		}
		planGets(t, res, consoleDigest)
		noCallerImage(t, res)
	})
	t.Run("a stage that doesn't declare it", func(t *testing.T) {
		res := startRO(t, run{
			env:   map[string]string{"TF_VAR_console_image": caller},
			unset: []string{"CONSOLE_IMAGE"},
		})
		if res.Code != 0 {
			t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
		}
		noCallerImage(t, res)
	})
}
