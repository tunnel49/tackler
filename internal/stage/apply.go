package stage

import (
	"fmt"
	"github.com/tunnel49/tackler/internal/annotate"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/apptoken"
	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/runpage"
	"github.com/tunnel49/tackler/internal/signinimage"
)

// apply applies one stage from the sealed plan `plan-id open` placed in it
// (openspec/specs/stage-apply).
func (j job) apply(stage string, env []string, stdout, stderr io.Writer) int {
	// stop is replaced once the state has changed (after an untaint).
	stop := stop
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
	place, err := ReadPlace(j.path(dir), stage)
	if err != nil {
		return stop(stderr, err.Error())
	}
	// The sealed objects to import are found in the checkout's code and descriptions, checked
	// as Plan checks them, before any call (design.md Decision 4 of import-declared-state).
	toImport, msg := j.importsToApply(stage, cfg.imports)
	if msg != "" {
		return stop(stderr, msg)
	}
	seed := cfg.seed
	gcloudEnv := GcloudEnvironment(env)
	gcloud := func(args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "gcloud", Args: args, Env: gcloudEnv})
	}
	keys, _, err := listKeys(cfg.keyring, stage, gcloud)
	if err != nil {
		return stop(stderr, err.Error())
	}
	at, from, names, err := resolvePlaces(place, seed, gcloud, found(declared)...)
	if err != nil {
		return stop(stderr, err.Error())
	}
	// A sealed move is made from and to the places the stage names (spec state-move).
	moving := cfg.moveTo != ""
	if moving && (from == nil || from.object() != cfg.moveFrom || at.object() != cfg.moveTo) {
		return stop(stderr, "the sealed move of stage "+stage+" ("+cfg.moveFrom+" to "+cfg.moveTo+") is not the one tofu/"+stage+"/"+PlaceFile+" names; run Setup · Plan again")
	}
	token, as, msg := actAsWriter(at.account("rw", seed), gcloud, stdout)
	if msg != "" {
		return stop(stderr, msg)
	}
	checked, checkAs, checkToken := at, as, token // the place whose state must be the planned one
	if moving {
		checked = *from
		if checkToken, checkAs, msg = actAsWriter(from.account("rw", seed), gcloud, stdout); msg != "" {
			return stop(stderr, msg)
		}
	}
	state, err := gcloud("storage", "objects", "describe", checked.object(), "--format=value(generation)", checkAs)
	if err == nil && state.Code != 0 && noObject(state.Stderr) {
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
		return j.run(run.Command{Name: "tofu", Args: args, Dir: dir, Env: withFound(withSettings(TofuEnvironment(env, token, keys, creds), declared, get), declared, names), Stdout: out, Stderr: errw})
	}
	tofu := func(out, errw io.Writer, args ...string) (run.Result, error) {
		return tofuWith(nil, out, errw, args...)
	}
	// Apply runs only the providers it fetches here, which the checkout's dependency lock names
	// (init stops on any other), never files of the Plan run. The stage's state names providers
	// too, so it is read at the place it is at, before a move.
	if res, err := j.run(run.Command{Name: "tofu", Dir: dir, Env: withFound(withSettings(TofuEnvironment(env, checkToken, keys, nil), declared, get), declared, names),
		Args: []string{"init", "-input=false", "-no-color", "-lockfile=readonly", "-backend-config=bucket=" + checked.bucket, "-backend-config=prefix=" + checked.prefix}, Stdout: stdout, Stderr: stderr}); res.Failed(err) != nil {
		return stop(stderr, "nothing was applied to stage "+stage+": tofu init failed: "+res.Failed(err).Error())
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
	var left []LeftOut // the modules the approved plan left out, left out again
	if stage == githubStage {
		if left, err = readLeftOut(j.path(filepath.Join(dir, planid.LeftOutName))); err != nil {
			return stop(stderr, cantRead+": "+err.Error())
		}
		if write, err = WriteSet(approved); err != nil {
			return stop(stderr, cantRead+": "+err.Error())
		}
		creds = newCredentials(j, cfg, gcloudEnv, stdout, stderr)
		defer creds.revoke()
		if readCreds, err = creds.read(left); err != nil {
			return stop(stderr, err.Error())
		}
	}
	for _, k := range ownKeys {
		if !declared[k.input] {
			continue
		}
		key, err := ownKey(k, seed, gcloud, stdout)
		if err != nil {
			msg := "nothing was applied to stage " + stage + ": " + err.Error()
			if err := j.showStageKeys(stage, seed, cfg.summary, stderr); err != nil {
				msg += " (its steps can't be shown: " + oneLine(err) + ")"
			}
			return stop(stderr, msg)
		}
		if readCreds == nil {
			readCreds = map[string]string{}
		}
		readCreds["TF_VAR_"+k.input] = key
	}
	// The sealed move: the state is copied, unchanged, then the stage's backend is the new place
	// (design.md Decision 3 of stage-state-move).
	if moving {
		if msg := j.moveState(stage, *from, at, cfg.generation, checkAs, as, gcloudEnv, gcloud, tofu); msg != "" {
			return stop(stderr, msg)
		}
	}
	// The objects to untaint are checked again against the state, once everything else that can
	// fail first has been (design.md Decision 2 of sealed-untaint).
	if len(cfg.untaint) > 0 {
		_, objects, msg := j.pullState(stage, withSettings(TofuEnvironment(env, token, keys, nil), declared, get))
		if msg != "" {
			return stop(stderr, msg)
		}
		if msg := refusedUntaint(stage, cfg.untaint, objects); msg != "" {
			return stop(stderr, "nothing was applied to stage "+stage+": "+msg+"; run Setup · Plan again")
		}
	}
	for i, address := range cfg.untaint {
		if res, err := tofu(stdout, stderr, "untaint", "-no-color", address); res.Failed(err) != nil {
			msg := "tofu untaint failed for stage " + stage + " (" + address + "): " + res.Failed(err).Error()
			if i > 0 {
				msg += "; " + wereUntainted(cfg.untaint[:i]) + ": the state has changed, run Setup · Plan again"
			}
			return stop(stderr, msg)
		}
	}
	if len(cfg.untaint) > 0 {
		if err := runpage.Append(j.path(cfg.summary), stderr, untainted(stage, cfg.untaint)); err != nil {
			return stop(stderr, "nothing was applied to stage "+stage+": "+wereUntainted(cfg.untaint)+", but the run page can't be written: "+oneLine(err)+"; run Setup · Plan again")
		}
		// From here every stop says the state changed: the same plan ID can't be applied again.
		stopped := stop
		stop = func(stderr io.Writer, msg string) int {
			return stopped(stderr, msg+"; "+wereUntainted(cfg.untaint)+" before this stop, so the state has changed: run Setup · Plan again")
		}
	}
	plan, err := tofuWith(readCreds, nil, stderr, append([]string{"plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=fresh.tfplan"},
		excludeArgs(left)...)...)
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
	// Apply adopts only the sealed imports (spec stage-import): any other import stops here,
	// before the comparison and before any write access.
	sealed := map[string]string{}
	for _, d := range toImport {
		sealed[d.To] = d.ID
	}
	adopt, err := importedBy(approved)
	if err != nil {
		return stop(stderr, cantRead+": "+err.Error())
	}
	imported, err := ImportIDs(fresh)
	if err != nil {
		return stop(stderr, cantRead+": "+err.Error())
	}
	for a := range imported {
		if _, ok := sealed[a]; !ok {
			adopt = append(adopt, a)
		}
	}
	slices.Sort(adopt)
	adopt = slices.Compact(adopt)
	if len(adopt) > 0 {
		return stop(stderr, "nothing was applied to stage "+stage+": the plan would adopt "+strings.Join(adopt, ", ")+
			" (not sealed with the plan you approved); Apply imports only sealed objects: an import needs a description in tofu/"+stage+
			"/imports/ beside its import block, and a new Setup · Plan")
	}
	if msg := unmadeImports(toImport, imported); msg != "" {
		return stop(stderr, "nothing was applied to stage "+stage+": "+msg+"; run Setup · Plan again")
	}
	// Each object to import must be, live, exactly as described; else nothing is written, not
	// even the live objects' record (spec stage-import).
	live, err := LiveDifferences(fresh, toImport)
	if err != nil {
		return stop(stderr, cantRead+": "+err.Error())
	}
	if len(live) > 0 {
		msg := "nothing was applied to stage " + stage + ": " + liveMessage(live) +
			"; nothing was imported and the live objects were not recorded in the state: describe each object as it is in a new pull request, then run Setup · Plan again"
		if err := runpage.Append(j.path(cfg.summary), stderr, notImported(stage, live)); err != nil {
			msg += " (the run page can't be written: " + oneLine(err) + ")"
		}
		return stop(stderr, msg)
	}
	diffs, err := CompareImporting(approved, fresh, sealed)
	if err != nil {
		return stop(stderr, cantRead+": "+err.Error())
	}
	if len(diffs) > 0 {
		// The live objects the new plan read are recorded in the state, with the new plan's
		// access; no live object changes (design.md Decision 1 of apply-records-live-state).
		// Its standard output can hold the live values: it is not shown.
		refresh, err := tofuWith(readCreds, nil, nil, append([]string{"apply", "-refresh-only", "-auto-approve", "-input=false", "-no-color"},
			excludeArgs(left)...)...)
		failed := refresh.Failed(err)
		// The run page's section and its log copy, then the differences again, just before the
		// stop that refers to them.
		pageErr := runpage.Append(j.path(cfg.summary), stderr, notApplied(stage, diffs, cfg.untaint, failed == nil))
		fmt.Fprint(stderr, differencesLog(stage, diffs))
		msg := "nothing was applied to stage " + stage + ": the live objects need other changes than the plan you approved (listed above and on the run page); "
		if len(cfg.untaint) > 0 {
			// The untaint stays (design.md Decision 2 of sealed-untaint).
			msg += wereUntainted(cfg.untaint) + " before the plans were compared, "
		}
		if failed != nil {
			msg += "nothing live was changed, but recording the live objects in the state of stage " + stage + " failed, so the state may not have been updated: " +
				failed.Error() + "; run Setup · Plan again."
		} else {
			msg += "nothing live was changed, and the state of stage " + stage + " now records the live objects, so this plan ID can't be applied: " +
				"run Setup · Plan again, whose plan shows the change they need, and apply that with Setup · Apply."
		}
		if pageErr != nil {
			msg += " (the run page can't be written: " + oneLine(pageErr) + ")"
		}
		// The message says the untaint itself; the replaced stop would say it twice.
		annotate.Error(stderr, msg)
		return 1
	}
	// The image the agreed plan deploys is pushed before OpenTofu applies, with the stage's
	// read-write access (design.md Decision 6 of signin-deploy).
	if stage == githubStage {
		if err := pushImages(fresh, cfg.image, seed, j.registry, token); err != nil {
			return stop(stderr, "nothing was applied to stage "+stage+": "+err.Error())
		}
	}
	applyCreds := readCreds
	if creds != nil {
		if applyCreds, err = creds.write(write, readCreds); err != nil {
			return stop(stderr, err.Error())
		}
		if err := runpage.Append(j.path(cfg.summary), stderr, leftOutSection(left)+writeAccess(write, left)); err != nil {
			return stop(stderr, "nothing was applied to stage "+stage+": the run page can't be written: "+oneLine(err))
		}
	}
	if res, err := tofuWith(applyCreds, stdout, stderr, "apply", "-input=false", "-no-color", "fresh.tfplan"); res.Failed(err) != nil {
		return stop(stderr, "tofu apply failed for stage "+stage+": "+res.Failed(err).Error()+"; the state records what was done. Run Setup · Plan again to see what is left.")
	}
	if err := runpage.Append(j.path(cfg.summary), stderr, applied(stage, toImport)); err != nil {
		return stop(stderr, "stage "+stage+" was applied, but the run page can't be written: "+oneLine(err))
	}
	if stage == bootstrap {
		if msg := j.startStates(cfg, env, gcloud, stderr); msg != "" {
			return stop(stderr, "stage "+stage+" was applied, but "+msg)
		}
	}
	handKeys, err := readHandKeys(j.root, seed)
	if err == nil {
		err = j.showKeys(dueKeys(handKeys, time.Now(), gcloud, stderr), cfg.summary, stderr)
	}
	if err != nil {
		return stop(stderr, "stage "+stage+" was applied, but the keys to make by hand can't be shown: "+oneLine(err))
	}
	return 0
}

// ownedKey is one of Tackler's own keys for another service: the input a stage declares to get it, the
// secret in the seed project that holds it, and the service's name (openspec/specs/stage-apply, "Apply
// gives Tackler's Temporal key to the stage that asks for it" and the same for Grafana and Claude).
type ownedKey struct{ input, secret, service string }

var (
	temporalKey = ownedKey{"token_temporal", "temporal-admin-key", "Temporal Cloud"}
	grafanaKey  = ownedKey{"token_grafana", "grafana-admin-key", "Grafana Cloud"}
	claudeKey   = ownedKey{"token_claude", "claude-thread-key", "Claude"}
	ownKeys     = []ownedKey{temporalKey, grafanaKey, claudeKey}
)

// ownKey reads Tackler's key for a service with the job's own sign-in, and masks it.
func ownKey(k ownedKey, seed string, gcloud func(...string) (run.Result, error), stdout io.Writer) (string, error) {
	res, err := gcloud("secrets", "versions", "access", "latest", "--secret="+k.secret, "--project="+seed)
	key := strings.TrimSpace(res.Stdout)
	if f := res.Failed(err); f != nil || key == "" {
		return "", fmt.Errorf("can't read Tackler's key for %s from the secret %s in project %s: %w", k.service, k.secret, seed, orEmpty(f, "its newest version is empty"))
	}
	fmt.Fprintln(stdout, "::add-mask::"+key)
	return key, nil
}

// showStageKeys puts the steps for the keys described for stage on the run page.
func (j job) showStageKeys(stage, seed, summary string, stderr io.Writer) error {
	keys, err := readHandKeys(j.root, seed)
	if err != nil {
		return err
	}
	var needed []dueKey
	for _, k := range keys {
		if k.stage == stage {
			needed = append(needed, dueKey{handKey: k, why: "Apply can't read it."})
		}
	}
	return j.showKeys(needed, summary, stderr)
}

// showKeys puts the steps for the keys in due on the run page, if there are any.
func (j job) showKeys(due []dueKey, summary string, stderr io.Writer) error {
	if len(due) == 0 {
		return nil
	}
	return runpage.Append(j.path(summary), stderr, handKeysSection(due))
}

// StartWait and startTries: a later stage's account and key may be minutes old when stage 0's
// Apply starts its state (Google's access changes take time to reach every service), so a
// failed attempt is tried again after StartWait. Tests set StartWait to 0.
var (
	StartWait  = 20 * time.Second
	startTries = 9
)

// startStates starts the empty state of each later stage that has none, after stage 0 is
// applied (openspec/specs/stage-apply, "Stage 0's Apply starts a later stage's missing state").
// Each later stage's state is looked for, and a missing one started, at the place the stage
// names, as its own read-write account, with its own key; a state still at the place the stage
// moves from counts as its state ("A later stage's state is looked for and started at its own
// place"). An attempt that fails, looking or starting, is tried again after StartWait.
func (j job) startStates(cfg applyConfig, env []string, gcloud func(...string) (run.Result, error), stderr io.Writer) string {
	for _, later := range stages[1:] {
		if !j.known(later) {
			continue
		}
		place, err := ReadPlace(j.path(filepath.Join("tofu", later)), later)
		if err != nil {
			return "the state of stage " + later + " can't be looked for: " + err.Error()
		}
		at, from, _, err := resolvePlaces(place, cfg.seed, gcloud)
		if err != nil {
			return "the state of stage " + later + " can't be looked for: " + err.Error()
		}
		var last error
		started := false
		for try := 0; try < startTries; try++ {
			if try > 0 {
				time.Sleep(StartWait)
			}
			var token string
			var has bool
			if token, has, last = hasState(at, from, cfg.seed, gcloud); last != nil || has {
				if last == nil {
					break
				}
				continue
			}
			if last = j.startState(later, at, token, cfg, env, gcloud); last == nil {
				started = true
				break
			}
		}
		if last != nil {
			return fmt.Sprintf("the empty state of stage %s could not be started (%d attempts): %v", later, startTries, last)
		}
		if !started {
			continue
		}
		if err := runpage.Append(j.path(cfg.summary), stderr, "## Stage "+later+": state started\n\nStage 0's Apply started the empty state of stage "+later+".\n"); err != nil {
			return "the empty state of stage " + later + " was started, but the run page can't be written: " + oneLine(err)
		}
	}
	return ""
}

// hasState tells whether a stage has a state at its place at, or at the place from it moves
// from (nil if none), each read as that place's read-write account; it gives the token of at's.
func hasState(at where, from *where, seed string, gcloud func(...string) (run.Result, error)) (string, bool, error) {
	token, as, err := mint(at.account("rw", seed), gcloud)
	if err != nil {
		return "", false, err
	}
	found, err := exists(at.object(), as, gcloud)
	if err != nil || found || from == nil {
		return token, found, err
	}
	_, fromAs, err := mint(from.account("rw", seed), gcloud)
	if err != nil {
		return "", false, err
	}
	found, err = exists(from.object(), fromAs, gcloud)
	return token, found, err
}

// mint gets a token acting as account, and the argument that makes gcloud act as it.
func mint(account string, gcloud func(...string) (run.Result, error)) (string, string, error) {
	as := "--impersonate-service-account=" + account
	tok, err := gcloud("auth", "print-access-token", as)
	token := strings.TrimSpace(tok.Stdout)
	if f := tok.Failed(err); f != nil || token == "" {
		return "", "", fmt.Errorf("can't act as %s: %w", account, orEmpty(f, "gcloud printed no token"))
	}
	return token, as, nil
}

// exists tells whether object exists, read with gcloud acting as as.
func exists(object, as string, gcloud func(...string) (run.Result, error)) (bool, error) {
	state, err := gcloud("storage", "objects", "describe", object, "--format=value(generation)", as)
	if err == nil && state.Code == 0 {
		return true, nil
	}
	if err == nil && noObject(state.Stderr) {
		return false, nil
	}
	return false, fmt.Errorf("the state %s can't be read: %w", object, state.Failed(err))
}

// startState makes one attempt to start stage's empty state: a configuration with no resource,
// applied with the gcs backend at its place at, with token (its read-write account's) and its
// key.
func (j job) startState(stage string, at where, token string, cfg applyConfig, env []string, gcloud func(...string) (run.Result, error)) error {
	keys, _, err := listKeys(cfg.keyring, stage, gcloud)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "tackler-start-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("terraform {\n  backend \"gcs\" {}\n}\n"), 0o600); err != nil {
		return err
	}
	tofuEnv := TofuEnvironment(env, token, Keys{State: keys.State}, nil)
	for _, args := range [][]string{
		{"init", "-input=false", "-no-color", "-backend-config=bucket=" + at.bucket, "-backend-config=prefix=" + at.prefix},
		{"apply", "-input=false", "-no-color", "-auto-approve"},
	} {
		res, err := j.run(run.Command{Name: "tofu", Args: args, Dir: dir, Env: tofuEnv})
		if f := res.Failed(err); f != nil {
			return fmt.Errorf("tofu %s: %w", args[0], f)
		}
	}
	return nil
}

// applyConfig holds Apply's checked settings.
type applyConfig struct {
	seed, bucket, keyring, generation, summary string
	// Stage 2's only.
	api, owner  string
	image       signinimage.Layout      // the built sign-in image
	apps        map[string]apptoken.App // by role
	permissions map[string]map[string]string
	untaint     []string // the sealed objects to untaint, in order (spec stage-untaint)
	imports     []string // the sealed objects to import (spec stage-import)
	// moveFrom and moveTo are the sealed move's state objects (spec state-move), or "".
	moveFrom, moveTo string
}

// applySettings reads Apply's settings for stage and lists every one that is missing or
// malformed. No state key setting is read: the stage's key is found on KEYRING. The App files
// are read in the working directory root.
func applySettings(root, stage string, get func(string) string) (applyConfig, []string) {
	c := applyConfig{seed: get("SEED_PROJECT"), bucket: get("STATE_BUCKET"), keyring: get("KEYRING"),
		generation: get("PLANNED_GENERATION"), summary: get("GITHUB_STEP_SUMMARY"),
		moveFrom: get("MOVE_FROM"), moveTo: get("MOVE_TO")}
	var missing, problems []string
	required := []struct{ name, value string }{
		{"SEED_PROJECT", c.seed}, {"STATE_BUCKET", c.bucket}, {"KEYRING", c.keyring},
		{"PLANNED_GENERATION", c.generation}, {"GITHUB_STEP_SUMMARY", c.summary},
	}
	if stage == githubStage {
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
	if (c.moveFrom == "") != (c.moveTo == "") {
		problems = append(problems, "MOVE_FROM and MOVE_TO go together: a sealed move has both")
	}
	var bad []string
	c.untaint, bad = untaintAddresses(get)
	problems = append(problems, bad...)
	c.imports, bad = addressList(get, "IMPORTS")
	problems = append(problems, bad...)
	if stage == githubStage {
		problems = append(problems, c.checkStage2(root)...)
	}
	return c, problems
}

// oneLine is err's message on one line.
func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}

// importsToApply are the descriptions of the sealed objects to import at addresses, read from
// stage's code and descriptions with the text checks Plan makes, or why Apply stops.
func (j job) importsToApply(stage string, addresses []string) ([]importdesc.Description, string) {
	blocks, err := FindImports(j.path(filepath.Join("tofu", stage)))
	if err != nil {
		return nil, "can't read the code of stage " + stage + ": " + err.Error()
	}
	pairs, undescribed, msg := j.pairedImports(stage, blocks)
	if msg != "" {
		return nil, msg
	}
	var descs []importdesc.Description
	var problems []string
	for _, a := range addresses {
		i := slices.IndexFunc(pairs, func(p importdesc.Paired) bool { return p.Description.To == a })
		switch {
		case i >= 0:
			descs = append(descs, pairs[i].Description)
		case slices.Contains(undescribed, a):
			problems = append(problems, a+" has no description in tofu/"+stage+"/imports/")
		default:
			problems = append(problems, a+" has no import block in tofu/"+stage+"/ and no description in tofu/"+stage+"/imports/")
		}
	}
	if len(problems) > 0 {
		return nil, "nothing was applied to stage " + stage + ": the sealed objects to import (IMPORTS) can't be found in the checkout: " +
			strings.Join(problems, "; ") + "; run Setup · Plan again"
	}
	return descs, ""
}

// unmadeImports says which sealed imports the new plan, importing the objects in imported
// (address to ID), doesn't make, or makes with another ID; "" when it makes each.
func unmadeImports(sealed []importdesc.Description, imported map[string]string) string {
	var problems []string
	for _, d := range sealed {
		id, ok := imported[d.To]
		switch {
		case !ok:
			problems = append(problems, "the new plan doesn't import "+d.To+", which was sealed to import")
		case id != d.ID:
			problems = append(problems, "the new plan imports "+d.To+" with another ID than the sealed "+d.ID)
		}
	}
	return strings.Join(problems, "; ")
}

// liveMessage names each object that differs from its description, with the attribute names.
func liveMessage(live []LiveDifference) string {
	parts := make([]string, len(live))
	for i, d := range live {
		parts[i] = d.Object + " differs from its description (" + d.Description + ") in " + strings.Join(d.Attributes, ", ")
	}
	return strings.Join(parts, "; ")
}

// actAsWriter mints a token acting as account, masked in the log, and returns it with the
// argument that makes gcloud act as account, or why it can't.
func actAsWriter(account string, gcloud func(...string) (run.Result, error), stdout io.Writer) (string, string, string) {
	as := "--impersonate-service-account=" + account
	tok, err := gcloud("auth", "print-access-token", as)
	token := strings.TrimSpace(tok.Stdout)
	if f := tok.Failed(err); f != nil || token == "" {
		return "", "", "can't act as " + account + ": only the approver's own first attempt of Setup · Apply may act as it (a re-run, or a run someone else started, gets nothing): " + orEmpty(f, "gcloud printed no token").Error()
	}
	fmt.Fprintln(stdout, "::add-mask::"+token)
	return token, as, ""
}

// moveState copies stage's state, at the planned generation, from the place it moves from to
// its new place, read as the old place's read-write account (fromAs) and written as the new
// one's (toAs) only where no object is, through the job's memory, never shown; then points the
// stage's backend at the new place. The old state is left as it was.
func (j job) moveState(stage string, from, to where, generation, fromAs, toAs string, gcloudEnv []string, gcloud func(...string) (run.Result, error),
	tofu func(out, errw io.Writer, args ...string) (run.Result, error)) string {
	nothing := "nothing was applied to stage " + stage + " and its state at " + from.object() + " is as it was: "
	read, err := gcloud("storage", "cat", from.object()+"#"+generation, fromAs)
	if f := read.Failed(err); f != nil {
		return nothing + "its state can't be read for the move: " + f.Error()
	}
	wrote, err := j.run(run.Command{Name: "gcloud", Args: []string{"storage", "cp", "-", to.object(), "--if-generation-match=0", toAs},
		Env: gcloudEnv, Stdin: strings.NewReader(read.Stdout)})
	if f := wrote.Failed(err); f != nil {
		return nothing + "its state can't be copied to " + to.object() + ": " + f.Error()
	}
	if res, err := tofu(nil, nil, "init", "-reconfigure", "-input=false", "-no-color", "-lockfile=readonly", "-backend-config=bucket="+to.bucket, "-backend-config=prefix="+to.prefix); res.Failed(err) != nil {
		return "the state of stage " + stage + " was copied to " + to.object() + ", but tofu init failed there, so nothing was applied: " + res.Failed(err).Error() + "; run Setup · Plan again"
	}
	return ""
}
