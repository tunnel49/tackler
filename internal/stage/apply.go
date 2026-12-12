package stage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/apptoken"
	"github.com/tunnel49/tackler/internal/run"
)

// apply applies one stage from the sealed plan `plan-id open` placed in it
// (openspec/specs/stage-apply).
func apply(stage string, env []string, stdout, stderr io.Writer) int {
	if !known(stage) {
		return stop(stderr, "unknown stage "+stage)
	}
	dir := filepath.Join("tofu", stage)
	// No new plan of an earlier run survives, and none of this run's outlives it.
	freshPlan := filepath.Join(dir, "fresh.tfplan")
	_ = os.Remove(freshPlan)
	defer os.Remove(freshPlan)
	get := lookup(env)
	cfg, problems := applySettings(stage, get)
	if len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	if _, err := os.Stat(filepath.Join(dir, "plan.tfplan")); err != nil {
		return stop(stderr, "no approved plan for stage "+stage+" in "+dir+"/; plan-id open places it")
	}
	seed, bucket, key := cfg.seed, cfg.bucket, cfg.key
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
	if err != nil || state.Code != 0 {
		return stop(stderr, "can't read the state of stage "+stage+": "+firstLine(state.Stderr, err))
	}
	if !isNumber(generation) {
		return stop(stderr, "can't read the state of stage "+stage+": its generation is not a number")
	}
	if generation != cfg.generation {
		return stop(stderr, fmt.Sprintf("the state of stage %s has changed since it was planned (generation %s, planned at %s): run Setup · Plan again", stage, generation, cfg.generation))
	}
	// tofuWith runs tofu with creds as the module credentials; tofu gets none for every module.
	tofuWith := func(creds map[string]string, out, errw io.Writer, args ...string) (run.Result, error) {
		return run.Command{Name: "tofu", Args: args, Dir: dir, Env: TofuEnvironment(env, token, Keys{State: key}, creds), Stdout: out, Stderr: errw}.Run()
	}
	tofu := func(out, errw io.Writer, args ...string) (run.Result, error) {
		return tofuWith(nil, out, errw, args...)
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
	// Stage 2's modules plan with read credentials; the ones the approved plan changes apply
	// with write credentials, got only once the plans agree. Every token is revoked at the end.
	var creds *credentials
	var write []string
	var readCreds map[string]string
	if stage == workloads {
		if write, err = WriteSet(approved); err != nil {
			return stop(stderr, cantRead)
		}
		creds = newCredentials(cfg, gcloudEnv, stdout, stderr)
		defer creds.revoke()
		if readCreds, err = creds.read(); err != nil {
			return stop(stderr, err.Error())
		}
	}
	plan, err := tofuWith(readCreds, nil, stderr, "plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=fresh.tfplan")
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
	// Apply adopts nothing (plan-refuses-adoption, Decision 7): a plan that imports stops here,
	// before the comparison and before any write access.
	adopt, err := importedBy(approved, fresh)
	if err != nil {
		return stop(stderr, cantRead)
	}
	if len(adopt) > 0 {
		return stop(stderr, "nothing was applied to stage "+stage+": the plan would adopt "+strings.Join(adopt, ", ")+
			"; Apply does not adopt objects: adopting needs an approved run that reads the live objects (not built yet)")
	}
	diffs, err := ComparePlans(approved, fresh)
	if err != nil {
		return stop(stderr, cantRead)
	}
	if len(diffs) > 0 {
		msg := "nothing was applied to stage " + stage + ": the live objects need other changes than the plan you approved (listed on the run page). " +
			"If a data source or the code it reads changed, run Setup · Plan again. " +
			"If the objects were changed outside Tackler, set them back to what the approved plan expects and start Setup · Apply again with the same plan ID."
		if err := appendTo(cfg.summary, notApplied(stage, diffs)); err != nil {
			msg += " (the run page can't be written: " + oneLine(err) + ")"
		}
		return stop(stderr, msg)
	}
	applyCreds := readCreds
	if creds != nil {
		if applyCreds, err = creds.write(write, readCreds); err != nil {
			return stop(stderr, err.Error())
		}
		if err := appendTo(cfg.summary, writeAccess(write)); err != nil {
			return stop(stderr, "nothing was applied to stage "+stage+": the run page can't be written: "+oneLine(err))
		}
	}
	if res, err := tofuWith(applyCreds, stdout, stderr, "apply", "-input=false", "-no-color", "fresh.tfplan"); err != nil || res.Code != 0 {
		return stop(stderr, "tofu apply failed for stage "+stage+"; the state records what was done (see this step's log). Run Setup · Plan again to see what is left.")
	}
	if err := appendTo(cfg.summary, applied(stage)); err != nil {
		return stop(stderr, "stage "+stage+" was applied, but the run page can't be written: "+oneLine(err))
	}
	return 0
}

const keyFormMessage = " must be projects/<project>/locations/<location>/keyRings/<ring>/cryptoKeys/<key>"

var stateKeyForm = regexp.MustCompile(`^projects/[^/]+/locations/[^/]+/keyRings/[^/]+/cryptoKeys/[^/]+$`)

// keySetting is the name of a stage's state key setting: STATE_KEY_<N>_<NAME>.
func keySetting(stage string) string {
	return "STATE_KEY_" + strings.ToUpper(strings.ReplaceAll(stage, "-", "_"))
}

// applyConfig holds Apply's checked settings.
type applyConfig struct {
	seed, bucket, key, generation, summary string
	// Stage 2's only.
	keyring, api, owner string
	apps                map[string]apptoken.App // by role
	permissions         map[string]map[string]string
}

// applySettings reads Apply's settings for stage and lists every one that is missing or
// malformed. Only the stage's own key setting is read.
func applySettings(stage string, get func(string) string) (applyConfig, []string) {
	keyName := keySetting(stage)
	c := applyConfig{seed: get("SEED_PROJECT"), bucket: get("STATE_BUCKET"), key: get(keyName),
		generation: get("PLANNED_GENERATION"), summary: get("GITHUB_STEP_SUMMARY")}
	var missing, problems []string
	required := []struct{ name, value string }{
		{"SEED_PROJECT", c.seed}, {"STATE_BUCKET", c.bucket}, {keyName, c.key},
		{"PLANNED_GENERATION", c.generation}, {"GITHUB_STEP_SUMMARY", c.summary},
	}
	if stage == workloads {
		c.keyring, c.api, c.owner = get("KEYRING"), get("GITHUB_API_URL"), get("GITHUB_REPOSITORY_OWNER")
		required = append(required, []struct{ name, value string }{
			{"KEYRING", c.keyring}, {"GITHUB_API_URL", c.api}, {"GITHUB_REPOSITORY_OWNER", c.owner}}...)
	}
	for _, s := range required {
		if s.value == "" {
			missing = append(missing, s.name)
		}
	}
	if len(missing) > 0 {
		problems = append(problems, "missing settings: "+strings.Join(missing, ", "))
	}
	if c.seed != "" && !seedForm.MatchString(c.seed) {
		problems = append(problems, fmt.Sprintf("SEED_PROJECT is not a project ID: %q", c.seed))
	}
	if c.bucket != "" && !bucketForm.MatchString(c.bucket) {
		problems = append(problems, fmt.Sprintf("STATE_BUCKET is not a bucket name (no gs://): %q", c.bucket))
	}
	if c.key != "" && !stateKeyForm.MatchString(c.key) {
		problems = append(problems, keyName+keyFormMessage)
	}
	if c.generation != "" && !isNumber(c.generation) {
		problems = append(problems, fmt.Sprintf("PLANNED_GENERATION is not a state generation (digits only): %q", c.generation))
	}
	if stage == workloads {
		problems = append(problems, c.checkStage2()...)
	}
	return c, problems
}

// oneLine is err's message on one line.
func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}
