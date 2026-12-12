package stage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// apply applies one stage from the sealed plan `plan-id open` placed in it
// (openspec/specs/stage-apply).
func apply(stage string, env []string, stdout, stderr io.Writer) int {
	if !known(stage) {
		return stop(stderr, "unknown stage "+stage)
	}
	get := lookup(env)
	seed, bucket := get("SEED_PROJECT"), get("STATE_BUCKET")
	key := get(keySetting(stage))
	dir := filepath.Join("tofu", stage)
	// No new plan of an earlier run survives, and none of this run's outlives it.
	freshPlan := filepath.Join(dir, "fresh.tfplan")
	_ = os.Remove(freshPlan)
	defer os.Remove(freshPlan)
	_, name, _ := strings.Cut(stage, "-")
	account := "tackler-" + name + "-rw@" + seed + ".iam.gserviceaccount.com"
	as := "--impersonate-service-account=" + account
	gcloudEnv := GcloudEnvironment(env)
	gcloud := func(args ...string) (run.Result, error) {
		return run.Command{Name: "gcloud", Args: args, Env: gcloudEnv}.Run()
	}
	tok, err := gcloud("auth", "print-access-token", as)
	token := strings.TrimSpace(tok.Stdout)
	if err != nil || tok.Code != 0 || token == "" {
		return stop(stderr, "can't act as "+account+": only the approver's own first attempt of Setup · Apply may act as it (a re-run, or a run someone else started, gets nothing)")
	}
	fmt.Fprintln(stdout, "::add-mask::"+token)
	state, err := gcloud("storage", "objects", "describe", "gs://"+bucket+"/"+stage+"/default.tfstate", "--format=value(generation)", as)
	if err == nil && state.Code != 0 && strings.Contains(state.Stderr, noObject) {
		return stop(stderr, "stage "+stage+" has no state: Apply can't tell whether it is the planned one; run Setup · Plan again")
	}
	generation := strings.TrimSpace(state.Stdout)
	if err != nil || state.Code != 0 || !isNumber(generation) {
		return stop(stderr, "can't read the state of stage "+stage)
	}
	if planned := get("PLANNED_GENERATION"); generation != planned {
		return stop(stderr, fmt.Sprintf("the state of stage %s has changed since it was planned (generation %s, planned at %s): run Setup · Plan again", stage, generation, planned))
	}
	tofuEnv := TofuEnvironment(env, token, key)
	tofu := func(out, errw io.Writer, args ...string) (run.Result, error) {
		return run.Command{Name: "tofu", Args: args, Dir: dir, Env: tofuEnv, Stdout: out, Stderr: errw}.Run()
	}
	cantRead := "can't read the plan of stage " + stage
	shown, err := tofu(nil, nil, "show", "-json", "plan.tfplan")
	if err != nil || shown.Code != 0 {
		return stop(stderr, cantRead)
	}
	approved := []byte(shown.Stdout)
	if _, err := readPlan(approved); err != nil {
		return stop(stderr, cantRead)
	}
	plan, err := tofu(nil, stderr, "plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=fresh.tfplan")
	if err != nil || (plan.Code != 0 && plan.Code != 2) {
		return stop(stderr, "tofu plan failed for stage "+stage)
	}
	fresh := []byte("{}")
	if plan.Code == 2 {
		shown, err := tofu(nil, nil, "show", "-json", "fresh.tfplan")
		if err != nil || shown.Code != 0 {
			return stop(stderr, cantRead)
		}
		fresh = []byte(shown.Stdout)
	}
	diffs, err := ComparePlans(approved, fresh)
	if err != nil {
		return stop(stderr, cantRead)
	}
	if len(diffs) > 0 {
		return stop(stderr, "nothing was applied to stage "+stage+": the live objects need other changes than the plan you approved (listed on the run page). "+
			"If a data source or the code it reads changed, run Setup · Plan again. "+
			"If the objects were changed outside Tackler, set them back to what the approved plan expects and start Setup · Apply again with the same plan ID.")
	}
	if res, err := tofu(stdout, stderr, "apply", "-input=false", "-no-color", "fresh.tfplan"); err != nil || res.Code != 0 {
		return stop(stderr, "tofu apply failed for stage "+stage+"; the state records what was done (see this step's log). Run Setup · Plan again to see what is left.")
	}
	return 0
}

// keySetting is the name of a stage's state key setting: STATE_KEY_<N>_<NAME>.
func keySetting(stage string) string {
	return "STATE_KEY_" + strings.ToUpper(strings.ReplaceAll(stage, "-", "_"))
}
