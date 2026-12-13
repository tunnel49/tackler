package behaviour_test

// Behaviour tests of the console image at Plan and Apply (openspec/changes/archive/2026-12-13-console-sign-in:
// specs/stage-plan/spec.md, "Stage 0 gets the console image once its image repository exists",
// and specs/stage-apply/spec.md, "Apply pushes the console image before applying it").

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/registry"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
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

// layout writes a small OCI image layout, as build-console leaves one, and returns its
// directory and digest.
func layout(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	blobs := filepath.Join(dir, "blobs", "sha256")
	if err := os.MkdirAll(blobs, 0o755); err != nil {
		t.Fatal(err)
	}
	put := func(content []byte) string {
		sum := sha256.Sum256(content)
		h := hex.EncodeToString(sum[:])
		if err := os.WriteFile(filepath.Join(blobs, h), content, 0o644); err != nil {
			t.Fatal(err)
		}
		return "sha256:" + h
	}
	config := []byte(`{"architecture":"amd64","os":"linux"}`)
	layer := []byte("layer of the console")
	manifest := []byte(fmt.Sprintf(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json",`+
		`"config":{"mediaType":"application/vnd.oci.image.config.v1+json","digest":%q,"size":%d},`+
		`"layers":[{"mediaType":"application/vnd.oci.image.layer.v1.tar+gzip","digest":%q,"size":%d}]}`,
		put(config), len(config), put(layer), len(layer)))
	d := put(manifest)
	index := fmt.Sprintf(`{"schemaVersion":2,"manifests":[{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":%q,"size":%d}]}`, d, len(manifest))
	if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte(index), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, d
}

// consoleApply is a valid apply of stage 0 with the stage declaring console_image, the job's
// built image and a fake registry, unless changed.
type consoleApply struct {
	env   map[string]string // added to (or replacing) the settings
	state []string          // nil: the image repository
	// approved and fresh are the approved plan and the new plan; nil is validPlan().
	approved, fresh *tofuplan.Plan
	reg             *registry.Server // nil: a new fake that takes rwToken
}

// startConsoleApply runs consoleApply a, with the image's digest as CONSOLE_IMAGE unless a.env
// says otherwise.
func startConsoleApply(t *testing.T, a consoleApply) inproc.Result {
	t.Helper()
	const account = "tackler-bootstrap-rw@example-seed.iam.gserviceaccount.com"
	dir, d := layout(t)
	if a.reg == nil {
		a.reg = registry.New(t, rwToken)
	}
	env := stage0Settings()
	env["PLANNED_GENERATION"] = stage0Gen
	env["CONSOLE_IMAGE"] = d
	env["CONSOLE_IMAGE_DIR"] = dir
	env["CONSOLE_REGISTRY_URL"] = a.reg.URL()
	for k, v := range a.env {
		env[k] = v
	}
	if a.state == nil {
		a.state = []string{consoleRepository}
	}
	approved, fresh := validPlan(), validPlan()
	if a.approved != nil {
		approved = *a.approved
	}
	if a.fresh != nil {
		fresh = *a.fresh
	}
	files := sealedFiles("0-bootstrap")
	files[stage0Dir+"/variables.tf"] = stage0WithImage()
	return startApply(t, apply{
		args:  []string{"apply", "0-bootstrap"},
		env:   env,
		files: files,
		answers: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: rwToken + "\n"}, "gcloud", impersonate(account)...),
			fakecli.Prefix(fakecli.Answer{Stdout: stage0Gen + "\n"}, "gcloud", "storage", "objects", "describe"),
			showState(stateJSON(a.state...)).In(stage0Dir),
			fakecli.Exact(fakecli.Answer{Stdout: approved.JSON()}, "tofu", "show", "-json", "plan.tfplan").In(stage0Dir),
			fakecli.Exact(fakecli.Answer{Stdout: fresh.JSON()}, "tofu", "show", "-json", "fresh.tfplan").In(stage0Dir),
			fakecli.Prefix(fakecli.Answer{Stdout: newPlanText, Exit: 2, Files: map[string]string{"fresh.tfplan": "new plan of 0-bootstrap"}}, "tofu", "plan").In(stage0Dir),
			fakecli.Prefix(fakecli.Answer{Stdout: applyStdout}, "tofu", "apply").In(stage0Dir),
		},
	})
}

// --- stage-apply, Requirement: Apply pushes the console image before applying it ---

// Scenario: Stage 0's Apply gets the image as Plan did
func TestStage0sApplyGetsTheImageAsPlanDid(t *testing.T) {
	res := startConsoleApply(t, consoleApply{})
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	want := ""
	for _, c := range res.Calls {
		if c.Is("tofu", "plan") {
			for _, kv := range c.Env {
				if v, ok := strings.CutPrefix(kv, "CONSOLE_IMAGE="); ok {
					want = v
				}
			}
			if v := c.Lookup("TF_VAR_console_image"); len(v) != 1 || v[0] != want || want == "" {
				t.Errorf("%s gets console_image = %q, want only CONSOLE_IMAGE %q", c.Line(), v, want)
			}
		}
	}
	if len(calls(res, "tofu", "plan")) == 0 {
		t.Errorf("OpenTofu is not asked to plan; calls:\n%s", callList(res))
	}
}

// consoleRepoName is the image repository's name in the registry, as stage 0 names it.
const consoleRepoName = "example-seed/tackler/console"

// serviceChange is a change of the Cloud Run service console with actions, running image.
func serviceChange(actions []string, image string) tofuplan.Change {
	return tofuplan.Change{
		Address: "google_cloud_run_v2_service.console[0]",
		Actions: actions,
		After: map[string]any{
			"name":     "console",
			"location": "europe-north1",
			"template": []any{map[string]any{"containers": []any{map[string]any{"image": image}}}},
		},
	}
}

// servicePlan is a plan that makes the service with image, beside the valid plan's change.
func servicePlan(actions []string, image string) *tofuplan.Plan {
	p := validPlan()
	p.Changes = append(p.Changes, serviceChange(actions, image))
	return &p
}

// imageRef is the image reference stage 0 plans for digest d.
func imageRef(d string) string {
	return "europe-north1-docker.pkg.dev/" + consoleRepoName + "@" + d
}

// nothingPushed checks that nothing was sent to the registry.
func nothingPushed(t *testing.T, reg *registry.Server) {
	t.Helper()
	for _, r := range reg.Requests() {
		t.Errorf("sent to the registry: %s %s", r.Method, r.Path)
	}
}

// Scenario: The planned image is pushed before the apply
// (Before the apply: "A push the registry refuses stops Apply" applies nothing; after the new
// plan: "Plans that differ push nothing".)
func TestThePlannedImageIsPushedBeforeTheApply(t *testing.T) {
	for name, actions := range map[string][]string{"create": createAction, "update": updateAction, "replace": replaceAction} {
		t.Run(name, func(t *testing.T) {
			_, d := layout(t)
			reg := registry.New(t, rwToken)
			plan := servicePlan(actions, imageRef(d))
			res := startConsoleApply(t, consoleApply{approved: plan, fresh: plan, reg: reg})
			wantApplied0(t, res)
			if m := reg.Manifests(consoleRepoName); len(m) != 1 || m[d] == nil {
				t.Errorf("the registry holds manifests %d, want only %s; requests:\n%v", len(m), d, reg.Requests())
			}
			for _, r := range reg.Requests() {
				if r.Authorization != "Basic "+base64.StdEncoding.EncodeToString([]byte("oauth2accesstoken:"+rwToken)) {
					t.Errorf("%s %s is sent with %q, want the stage's read-write token", r.Method, r.Path, r.Authorization)
				}
			}
		})
	}
}

// wantApplied0 checks that the command exited 0 and stage 0 was applied exactly once.
func wantApplied0(t *testing.T, res inproc.Result) {
	t.Helper()
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res))
	}
	if as := applies(res); len(as) != 1 || res.Rel(as[0].Dir) != stage0Dir {
		t.Errorf("OpenTofu applied %d times, want once in %s; calls:\n%s", len(as), stage0Dir, callList(res))
	}
}

// Scenario: A plan that doesn't touch the service pushes nothing
func TestAPlanThatDoesntTouchTheServicePushesNothing(t *testing.T) {
	_, d := layout(t)
	for name, plan := range map[string]*tofuplan.Plan{
		"no change of it": nil,
		"no-op":           servicePlan(noOpAction, imageRef(d)),
	} {
		t.Run(name, func(t *testing.T) {
			reg := registry.New(t, rwToken)
			res := startConsoleApply(t, consoleApply{approved: plan, fresh: plan, reg: reg})
			wantApplied0(t, res)
			nothingPushed(t, reg)
		})
	}
}

// Scenario: Plans that differ push nothing
func TestPlansThatDifferPushNothing(t *testing.T) {
	_, d := layout(t)
	reg := registry.New(t, rwToken)
	res := startConsoleApply(t, consoleApply{approved: servicePlan(createAction, imageRef(d)), reg: reg})
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (refused)\nstderr:\n%s", res.Code, res.Stderr)
	}
	nothingApplied(t, res)
	nothingPushed(t, reg)
}

// Scenario: Another image than the planned one stops Apply
func TestAnotherImageThanThePlannedOneStopsApply(t *testing.T) {
	other := "sha256:" + strings.Repeat("e", 64)
	_, d := layout(t)
	reg := registry.New(t, rwToken)
	plan := servicePlan(createAction, imageRef(other))
	res := startConsoleApply(t, consoleApply{approved: plan, fresh: plan, reg: reg})
	msg := stopped(t, res, "tofu/0-bootstrap/fresh.tfplan")
	mentions(t, msg, other, d)
	nothingApplied(t, res)
	nothingPushed(t, reg)
}

// Scenario: A push the registry refuses stops Apply
func TestAPushTheRegistryRefusesStopsApply(t *testing.T) {
	const refusal = "Permission \"artifactregistry.repositories.uploadArtifacts\" denied on resource"
	_, d := layout(t)
	reg := registry.New(t, rwToken)
	reg.Refuse(403, `{"errors":[{"code":"DENIED","message":"`+refusal+`"}]}`)
	plan := servicePlan(createAction, imageRef(d))
	res := startConsoleApply(t, consoleApply{approved: plan, fresh: plan, reg: reg})
	msg := stopped(t, res, "tofu/0-bootstrap/fresh.tfplan")
	mentions(t, msg, "403", refusal)
	nothingApplied(t, res)
}
