package stage

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// apply applies one stage from the sealed plan `plan-id open` placed in it
// (openspec/specs/stage-apply).
func apply(stage string, env []string, stdout, stderr io.Writer) int {
	get := lookup(env)
	seed, bucket := get("SEED_PROJECT"), get("STATE_BUCKET")
	key := get(keySetting(stage))
	dir := filepath.Join("tofu", stage)
	_, name, _ := strings.Cut(stage, "-")
	account := "tackler-" + name + "-rw@" + seed + ".iam.gserviceaccount.com"
	as := "--impersonate-service-account=" + account
	gcloudEnv := GcloudEnvironment(env)
	gcloud := func(args ...string) (run.Result, error) {
		return run.Command{Name: "gcloud", Args: args, Env: gcloudEnv}.Run()
	}
	tok, _ := gcloud("auth", "print-access-token", as)
	token := strings.TrimSpace(tok.Stdout)
	fmt.Fprintln(stdout, "::add-mask::"+token)
	_, _ = gcloud("storage", "objects", "describe", "gs://"+bucket+"/"+stage+"/default.tfstate", "--format=value(generation)", as)
	tofuEnv := TofuEnvironment(env, token, key)
	tofu := func(out, errw io.Writer, args ...string) (run.Result, error) {
		return run.Command{Name: "tofu", Args: args, Dir: dir, Env: tofuEnv, Stdout: out, Stderr: errw}.Run()
	}
	_, _ = tofu(nil, nil, "show", "-json", "plan.tfplan")
	_, _ = tofu(nil, stderr, "plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=fresh.tfplan")
	_, _ = tofu(nil, nil, "show", "-json", "fresh.tfplan")
	_, _ = tofu(stdout, stderr, "apply", "-input=false", "-no-color", "fresh.tfplan")
	return 0
}

// keySetting is the name of a stage's state key setting: STATE_KEY_<N>_<NAME>.
func keySetting(stage string) string {
	return "STATE_KEY_" + strings.ToUpper(strings.ReplaceAll(stage, "-", "_"))
}
