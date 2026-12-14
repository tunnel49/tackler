package stage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/apptoken"
	"github.com/tunnel49/tackler/internal/operations"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/signinimage"
)

// apply applies one stage from the sealed plan `plan-id open` placed in it
// (openspec/specs/stage-apply).
func (j job) apply(stage string, env []string, stdout, stderr io.Writer) int {
	if !j.known(stage) {
		return stop(stderr, "unknown stage "+stage)
	}
	dir := filepath.Join("tofu", stage)
	// No new plan of an earlier run survives, and none of this run's outlives it.
	freshPlan := j.path(filepath.Join(dir, "fresh.tfplan"))
	_ = os.Remove(freshPlan)
	defer os.Remove(freshPlan)
	get := lookup(env)
	cfg, problems := applySettings(j.root, stage, get)
	if len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	if _, err := os.Stat(j.path(filepath.Join(dir, "plan.tfplan"))); err != nil {
		return stop(stderr, "no approved plan for stage "+stage+" in "+dir+"/; plan-id open places it")
	}
	declared, err := FindVariables(j.path(dir))
	if err != nil {
		return stop(stderr, "can't read the code of stage "+stage+": "+err.Error())
	}
	if msg := missingDeclared(stage, declared, get); msg != "" {
		return stop(stderr, msg)
	}
	seed, bucket := cfg.seed, cfg.bucket
	gcloudEnv := GcloudEnvironment(env)
	gcloud := func(args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "gcloud", Args: args, Env: gcloudEnv})
	}
	keys, err := listKeys(cfg.keyring, stage, gcloud)
	if err != nil {
		return stop(stderr, err.Error())
	}
	_, name, _ := strings.Cut(stage, "-")
	account := "tackler-" + name + "-rw@" + seed + ".iam.gserviceaccount.com"
	as := "--impersonate-service-account=" + account
	tok, err := gcloud("auth", "print-access-token", as)
	token := strings.TrimSpace(tok.Stdout)
	if f := tok.Failed(err); f != nil || token == "" {
		return stop(stderr, "can't act as "+account+": only the approver's own first attempt of Setup · Apply may act as it (a re-run, or a run someone else started, gets nothing): "+orEmpty(f, "gcloud printed no token").Error())
	}
	fmt.Fprintln(stdout, "::add-mask::"+token)
	state, err := gcloud("storage", "objects", "describe", "gs://"+bucket+"/"+stage+"/default.tfstate", "--format=value(generation)", as)
	if err == nil && state.Code != 0 && strings.Contains(state.Stderr, noObject) {
		return stop(stderr, "stage "+stage+" has no state: Apply can't tell whether it is the planned one; run Setup · Plan again")
	}
	generation := strings.TrimSpace(state.Stdout)
	if err != nil || state.Code != 0 {
		return stop(stderr, "can't read the state of stage "+stage+": "+state.Failed(err).Error())
	}
	if !isNumber(generation) {
		return stop(stderr, "can't read the state of stage "+stage+": its generation is not a number")
	}
	if generation != cfg.generation {
		return stop(stderr, fmt.Sprintf("the state of stage %s has changed since it was planned (generation %s, planned at %s): run Setup · Plan again", stage, generation, cfg.generation))
	}
	// tofuWith runs tofu with creds as the module credentials; tofu gets none for every module.
	tofuWith := func(creds map[string]string, out, errw io.Writer, args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "tofu", Args: args, Dir: dir, Env: withSettings(TofuEnvironment(env, token, keys, creds), declared, get), Stdout: out, Stderr: errw})
	}
	tofu := func(out, errw io.Writer, args ...string) (run.Result, error) {
		return tofuWith(nil, out, errw, args...)
	}
	// The operations are checked again against the live state before anything is written.
	if len(cfg.ops) > 0 {
		// The state holds values: it is read, never printed.
		shown, err := tofu(nil, nil, "show", "-json")
		if f := shown.Failed(err); f != nil {
			return stop(stderr, "can't read the state of stage "+stage+": "+f.Error())
		}
		objects, err := StateObjects([]byte(shown.Stdout))
		if err != nil {
			return stop(stderr, "can't read the state of stage "+stage+": "+err.Error())
		}
		if msg := (facts{objects: objects}).check(stage, cfg.ops); msg != "" {
			return stop(stderr, "nothing was applied to stage "+stage+": "+msg+"; run Setup · Plan again")
		}
	}
	cantRead := "can't read the plan of stage " + stage
	shown, err := tofu(nil, nil, "show", "-json", "plan.tfplan")
	if f := shown.Failed(err); f != nil {
		return stop(stderr, cantRead+": "+f.Error())
	}
	approved := []byte(shown.Stdout)
	if _, err := readPlan(approved); err != nil {
		return stop(stderr, cantRead+": "+err.Error())
	}
	// Stage 2's modules plan with read credentials; the ones the approved plan changes apply
	// with write credentials, got only once the plans agree. Every token is revoked at the end.
	var creds *credentials
	var write []string
	var readCreds map[string]string
	if stage == workloads {
		if write, err = WriteSet(approved); err != nil {
			return stop(stderr, cantRead+": "+err.Error())
		}
		creds = newCredentials(j, cfg, gcloudEnv, stdout, stderr)
		defer creds.revoke()
		if readCreds, err = creds.read(); err != nil {
			return stop(stderr, err.Error())
		}
	}
	// The untaint is the one write before the plans are compared, made once everything that can
	// fail before it has been checked (design.md Decision 6 of sealed-maintenance-operations).
	for _, op := range cfg.ops {
		if op.Verb != "untaint" {
			continue
		}
		if res, err := tofu(stdout, stderr, "untaint", "-no-color", op.Address); res.Failed(err) != nil {
			return stop(stderr, "tofu untaint failed for stage "+stage+": "+res.Failed(err).Error())
		}
	}
	if code := operations.Code(cfg.ops); code != "" {
		blocks := j.path(filepath.Join(dir, operationsFile))
		defer os.Remove(blocks)
		if err := os.WriteFile(blocks, []byte(code), 0o644); err != nil {
			return stop(stderr, "can't write the operations of stage "+stage+": "+err.Error())
		}
	}
	plan, err := tofuWith(readCreds, nil, stderr, "plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=fresh.tfplan")
	if err != nil || (plan.Code != 0 && plan.Code != 2) {
		return stop(stderr, "tofu plan failed for stage "+stage+": "+plan.Failed(err).Error())
	}
	fresh := []byte("{}")
	if plan.Code == 2 {
		shown, err := tofu(nil, nil, "show", "-json", "fresh.tfplan")
		if f := shown.Failed(err); f != nil {
			return stop(stderr, cantRead+": "+f.Error())
		}
		fresh = []byte(shown.Stdout)
	}
	// Apply adopts nothing but the sealed import operations (plan-refuses-adoption, Decision 7):
	// a plan that imports anything else stops here, before the comparison and any write access.
	adopt, err := importedBy(approved, fresh)
	if err != nil {
		return stop(stderr, cantRead+": "+err.Error())
	}
	adopt = notImported(adopt, cfg.ops)
	if len(adopt) > 0 {
		return stop(stderr, "nothing was applied to stage "+stage+": the plan would adopt "+strings.Join(adopt, ", ")+
			"; Apply adopts only the sealed import operations: adopting needs an approved run that reads the live objects, an import operation of Setup · Plan")
	}
	diffs, err := ComparePlans(approved, fresh)
	if err != nil {
		return stop(stderr, cantRead+": "+err.Error())
	}
	if len(diffs) > 0 {
		msg := "nothing was applied to stage " + stage + ": the live objects need other changes than the plan you approved (listed on the run page). " +
			"If a data source or the code it reads changed, run Setup · Plan again. " +
			"If the objects were changed outside Tackler, set them back to what the approved plan expects and start Setup · Apply again with the same plan ID."
		for _, op := range cfg.ops {
			if op.Verb == "untaint" {
				msg += " Mind that the untaint of " + op.Address + " was done and stays: run Setup · Plan again to see the stage as it is now."
			}
		}
		if err := appendTo(j.path(cfg.summary), notApplied(stage, diffs)); err != nil {
			msg += " (the run page can't be written: " + oneLine(err) + ")"
		}
		return stop(stderr, msg)
	}
	// The image the agreed plan deploys is pushed before OpenTofu applies, with the stage's
	// read-write access (design.md Decision 6 of signin-deploy).
	if stage == workloads {
		if err := pushImages(fresh, cfg.image, seed, j.registry, token); err != nil {
			return stop(stderr, "nothing was applied to stage "+stage+": "+err.Error())
		}
	}
	applyCreds := readCreds
	if creds != nil {
		if applyCreds, err = creds.write(write, readCreds); err != nil {
			return stop(stderr, err.Error())
		}
		if err := appendTo(j.path(cfg.summary), writeAccess(write)); err != nil {
			return stop(stderr, "nothing was applied to stage "+stage+": the run page can't be written: "+oneLine(err))
		}
	}
	if res, err := tofuWith(applyCreds, stdout, stderr, "apply", "-input=false", "-no-color", "fresh.tfplan"); res.Failed(err) != nil {
		return stop(stderr, "tofu apply failed for stage "+stage+": "+res.Failed(err).Error()+"; the state records what was done. Run Setup · Plan again to see what is left.")
	}
	if err := appendTo(j.path(cfg.summary), applied(stage)); err != nil {
		return stop(stderr, "stage "+stage+" was applied, but the run page can't be written: "+oneLine(err))
	}
	return 0
}

// applyConfig holds Apply's checked settings.
type applyConfig struct {
	seed, bucket, keyring, generation, summary string
	// Stage 2's only.
	api, owner  string
	image       signinimage.Layout      // the built sign-in image
	apps        map[string]apptoken.App // by role
	permissions map[string]map[string]string
	ops         []operations.Op // the sealed maintenance operations
}

// applySettings reads Apply's settings for stage and lists every one that is missing or
// malformed. No state key setting is read: the stage's key is found on KEYRING. The App files
// are read in the working directory root.
func applySettings(root, stage string, get func(string) string) (applyConfig, []string) {
	c := applyConfig{seed: get("SEED_PROJECT"), bucket: get("STATE_BUCKET"), keyring: get("KEYRING"),
		generation: get("PLANNED_GENERATION"), summary: get("GITHUB_STEP_SUMMARY")}
	var missing, problems []string
	required := []struct{ name, value string }{
		{"SEED_PROJECT", c.seed}, {"STATE_BUCKET", c.bucket}, {"KEYRING", c.keyring},
		{"PLANNED_GENERATION", c.generation}, {"GITHUB_STEP_SUMMARY", c.summary},
	}
	if stage == workloads {
		c.api, c.owner = get("GITHUB_API_URL"), get("GITHUB_REPOSITORY_OWNER")
		c.image.Dir, c.image.Digest = get("SIGNIN_IMAGE_LAYOUT"), get("SIGNIN_IMAGE")
		required = append(required, []struct{ name, value string }{
			{"GITHUB_API_URL", c.api}, {"GITHUB_REPOSITORY_OWNER", c.owner}, {"SIGNIN_IMAGE_LAYOUT", c.image.Dir}}...)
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
	if c.keyring != "" && !keyringForm.MatchString(c.keyring) {
		problems = append(problems, keyringMessage)
	}
	if c.generation != "" && !isNumber(c.generation) {
		problems = append(problems, fmt.Sprintf("PLANNED_GENERATION is not a state generation (digits only): %q", c.generation))
	}
	ops, err := operations.Parse(get("OPERATIONS"))
	if err != nil {
		problems = append(problems, "OPERATIONS: "+err.Error())
	}
	c.ops = ops
	if stage == workloads {
		problems = append(problems, c.checkStage2(root)...)
	}
	return c, problems
}

// oneLine is err's message on one line.
func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}
