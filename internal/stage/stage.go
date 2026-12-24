// Package stage is the logic of the stage command (openspec/specs/stage-plan).
package stage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/tunnel49/tackler/internal/annotate"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/runpage"
)

var (
	seedForm   = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
	bucketForm = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{1,61}[a-z0-9]$`)
)

var (
	runIDForm = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)
	// serverForm is GITHUB_SERVER_URL: https:// and a host, nothing after it.
	serverForm = regexp.MustCompile(`^https://[A-Za-z0-9.-]+(:[0-9]+)?$`)
	// repositoryForm is GITHUB_REPOSITORY: an owner and a repository name.
	repositoryForm = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)
)

var stageForm = regexp.MustCompile(`^[0-9]+-[a-z][a-z0-9-]*$`)

const (
	usage      = "usage: stage plan <stage>"
	runUsage   = "usage: stage plan-run"
	applyUsage = "usage: stage apply <stage>"
)

// noObject tells whether gcloud's standard error says the object it described doesn't exist:
// "… not found: 404." for one object (as gcloud answers today), or "… matched no objects …".
// Plan creates nothing, so a stage without state stops (it runs before tofu init, whose gcs
// backend would write an empty state).
func noObject(stderr string) bool {
	return strings.Contains(stderr, " not found: 404") || strings.Contains(stderr, "matched no objects")
}

// handed is an object an earlier stage hands on: the stage's number, and the object's bucket,
// by its tackler-role label, and name.
type handed struct{ stage, bucket, name string }

func (h handed) object(names map[string]string) string {
	return "gs://" + names[h.bucket] + "/" + h.name
}

// handedOn names, for each stage that needs one, the object an earlier stage hands on that it
// reads before planning: stage 0's, which holds the units folder and the unit folders
// (tackler#230), in FAST's iac-outputs (tackler#262).
var handedOn = map[string]handed{"2-project-factory": {"0", outputsLabel, "tfvars/0-org-setup.auto.tfvars.json"}}

// outputsLabel is the tackler-role label of FAST's bucket for handed-on files, iac-outputs.
const outputsLabel = "iac-outputs"

// foundInputs are the inputs a stage gets from the buckets found by label, not from a setting:
// outputs_bucket, iac-outputs' name.
var foundInputs = []struct{ input, label string }{{"outputs_bucket", outputsLabel}}

// found is the labels of the buckets whose names the stage's declared inputs need.
func found(declared map[string]bool) []string {
	var labels []string
	for _, f := range foundInputs {
		if declared[f.input] {
			labels = append(labels, f.label)
		}
	}
	return labels
}

// withFound is tofuEnv with the found inputs the stage declares set to their buckets' names, and
// a caller's own value for any of them removed.
func withFound(tofuEnv []string, declared map[string]bool, names map[string]string) []string {
	out := slices.DeleteFunc(tofuEnv, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.ContainsFunc(foundInputs, func(f struct{ input, label string }) bool { return name == "TF_VAR_"+f.input })
	})
	for _, f := range foundInputs {
		if declared[f.input] {
			out = append(out, "TF_VAR_"+f.input+"="+names[f.label])
		}
	}
	return out
}

// Main runs the command in the working directory dir ("" is the current directory) with its
// arguments and environment, running every program (gcloud, tofu) through r, and returns the
// exit code. registry, when not "", is the address every image registry request goes to
// instead of https://<the image's registry> (tests).
func Main(r run.Runner, registry, dir string, args, env []string, stdout, stderr io.Writer) int {
	j := job{r: r, root: dir, registry: registry}
	if len(args) > 0 && args[0] == "plan-run" {
		if len(args) != 1 {
			fmt.Fprintln(stderr, runUsage)
			return 2
		}
		return j.planRun(env, stdout, stderr)
	}
	if len(args) > 0 && args[0] == "apply" {
		if len(args) != 2 || strings.HasPrefix(args[1], "-") {
			fmt.Fprintln(stderr, applyUsage)
			return 2
		}
		return j.apply(args[1], env, stdout, stderr)
	}
	if len(args) != 2 || args[0] != "plan" || strings.HasPrefix(args[1], "-") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	stage := args[1]
	saved := j.path(savedPlan(stage))
	// No saved plan from an earlier run survives a stop: it would pass for this run's.
	if j.known(stage) {
		_ = os.Remove(saved)
	}
	// discard stops after tofu plan may have saved a plan, removing it.
	discard := func(msg string) int {
		_ = os.Remove(saved)
		return stop(stderr, msg)
	}
	cfg, problems := settings(env, true)
	if len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	if !j.known(stage) {
		return stop(stderr, "unknown stage "+stage)
	}
	p, msg := j.planStage(stage, cfg, env, stdout, stderr)
	if msg != "" {
		return discard(msg)
	}
	if err := appendTo(j.path(cfg.output), fmt.Sprintf("changes=%t\nmodules=%s\nstate-generation=%s\n", p.changes, p.modules, p.generation)); err != nil {
		return discard("can't write GITHUB_OUTPUT: " + err.Error())
	}
	if err := runpage.Append(j.path(cfg.summary), stderr, p.section()); err != nil {
		return discard("can't write GITHUB_STEP_SUMMARY: " + err.Error())
	}
	return 0
}

// stages are the stages the Plan run plans, in order. Stage 1, 1-resman, folded into stage 0
// (tackler#175).
var stages = []string{"0-org-setup", "2-project-factory", "2-github", "3-weave"}

// keyStages are the stages whose state key names stage 0 is given (its input state_keys): the
// stages, and stage 1, whose key stage 0 makes until tackler#176 takes it away.
var keyStages = []string{"0-org-setup", "1-resman", "2-project-factory", "2-github", "3-weave"}

// manualStepsFile is where the run hands on stage 2's modules left out, for the steps issue.
const manualStepsFile = "manual-steps.json"

// planRun plans the stages in order and stops at the first with changes.
func (j job) planRun(env []string, stdout, stderr io.Writer) int {
	// No seal of an earlier run survives: it would pass for this run's.
	_ = os.RemoveAll(j.path(sealedDir))
	cfg, problems := settings(env, false)
	if len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	// No saved plan or handed-on steps from an earlier run survive, and a stop leaves none: they
	// would pass for this run's. Removing a file in a later stage's directory is not using that stage.
	removeSaved := func() {
		for _, stage := range stages {
			_ = os.Remove(j.path(savedPlan(stage)))
		}
		_ = os.RemoveAll(j.path(sealedDir))
		_ = os.Remove(j.path(manualStepsFile))
	}
	removeSaved()
	discard := func(msg string) int {
		removeSaved()
		return stop(stderr, msg)
	}
	// Every stage's descriptions are read as text before anything is called (spec
	// stage-import, design.md Decision 3 of import-declared-state).
	for _, stage := range stages {
		if !j.known(stage) {
			continue
		}
		if _, msg := j.descriptions(stage); msg != "" {
			return discard(msg)
		}
	}
	handKeys, err := readHandKeys(j.root, cfg.seed)
	if err != nil {
		return discard(err.Error())
	}
	tree, err := planid.Tree(j.r, j.root, env)
	if err != nil {
		return discard(err.Error())
	}
	var apply planned  // the stage with changes, if any
	var left []LeftOut // the modules stage 2 left out
	githubPlanned := false
	var page strings.Builder
	for _, stage := range stages {
		if !j.known(stage) {
			return stop(stderr, "unknown stage "+stage)
		}
		p, msg := j.planStage(stage, cfg, env, stdout, stderr)
		if msg != "" {
			return discard(msg)
		}
		page.WriteString(p.section())
		if stage == githubStage {
			left, githubPlanned = p.left, true
		}
		if p.changes && cfg.untaintStage != "" && stage != cfg.untaintStage {
			// An earlier stage is never sealed in place of the untaint (Decision 4).
			return discard("can't untaint in stage " + cfg.untaintStage + " before stage " + stage +
				" is applied: apply the plan of stage " + stage + " first (run Setup · Plan without the untaint inputs), then run Setup · Plan again with them")
		}
		if p.changes {
			apply = p
			break
		}
	}
	var id planid.ID
	if apply.changes {
		modules := []string{}
		if apply.modules != "" {
			modules = strings.Split(apply.modules, ",")
		}
		var extra []planid.File
		if len(apply.left) > 0 {
			data, err := json.MarshalIndent(apply.left, "", "  ")
			if err != nil {
				return discard("can't seal stage " + apply.stage + ": " + err.Error())
			}
			extra = append(extra, planid.File{Path: planid.LeftOutName, Content: append(data, '\n')})
		}
		imports, err := sealedImports(j, apply.imports)
		if err != nil {
			return discard("can't seal stage " + apply.stage + ": " + err.Error())
		}
		id, err = planid.Seal(j.path(sealedDir), j.path(filepath.Join("tofu", apply.stage)), cfg.branch(), planid.Record{RunID: cfg.runID, TreeSHA: tree,
			Stage: apply.stage, StateGeneration: apply.generation, Modules: modules, Untaint: cfg.untaint, Imports: imports, Move: apply.move}, extra...)
		if err != nil {
			return discard("can't seal stage " + apply.stage + ": " + err.Error())
		}
	}
	if err := appendTo(j.path(cfg.output), fmt.Sprintf("stage=%s\nchanges=%t\nmodules=%s\nstate-generation=%s\n",
		apply.stage, apply.changes, apply.modules, apply.generation)); err != nil {
		return discard("can't write GITHUB_OUTPUT: " + err.Error())
	}
	if githubPlanned {
		// The steps issue's input (spec manual-steps-issue).
		steps, err := json.Marshal(append([]LeftOut{}, left...))
		if err == nil {
			err = os.WriteFile(j.path(manualStepsFile), append(steps, '\n'), 0o644)
		}
		if err != nil {
			return discard("can't write " + manualStepsFile + ": " + err.Error())
		}
	}
	due := dueKeys(handKeys, time.Now(), func(args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "gcloud", Args: args, Env: GcloudEnvironment(env)})
	}, stderr)
	page.WriteString(handKeysSection(due))
	page.WriteString(toApply(apply, left, due, id.String(), tree, cfg))
	if err := runpage.Append(j.path(cfg.summary), stderr, page.String()); err != nil {
		return discard("can't write GITHUB_STEP_SUMMARY: " + err.Error())
	}
	return 0
}

// sealedImports are the record's objects to import (design.md Decision 4 of
// import-declared-state): each description's object, ID, path and the SHA-256 of its bytes as
// the checkout holds them, sorted by address.
func sealedImports(j job, descs []importdesc.Description) ([]planid.Import, error) {
	imports := []planid.Import{}
	for _, d := range descs {
		data, err := os.ReadFile(j.path(d.Path))
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		imports = append(imports, planid.Import{To: d.To, ID: d.ID, Description: d.Path, SHA256: hex.EncodeToString(sum[:])})
	}
	slices.SortFunc(imports, func(a, b planid.Import) int { return strings.Compare(a.To, b.To) })
	return imports, nil
}

// planned is the result of one stage's plan.
type planned struct {
	stage, modules, generation, text string
	changes                          bool
	left                             []LeftOut // stage 2's modules left out
	// untaint are the objects Apply untaints (the stage named to untaint in), and untaintOnly
	// says that the untaint is the plan's only change.
	untaint     []string
	untaintOnly bool
	// imports are the objects Apply imports (spec stage-import): the descriptions of objects
	// not in the state, and importOnly says that the import is the plan's only change.
	imports    []importdesc.Description
	importOnly bool
	// move is the state's move Apply makes (spec state-move), and moveOnly says that the move is
	// the plan's only change.
	move     *planid.Move
	moveOnly bool
}

// section is the run page section of the plan, and of the modules it left out.
func (p planned) section() string {
	return summary(p) + leftOutSection(p.left)
}

// sealedDir is where the run seals the stage to apply for Apply.
const sealedDir = "sealed-plan"

func savedPlan(stage string) string { return filepath.Join("tofu", stage, "plan.tfplan") }

// inputs are the OpenTofu inputs a stage gets, each from the setting beside it.
var inputs = []struct{ input, setting string }{
	{"seed_project", "SEED_PROJECT"}, {"seed_project_number", "SEED_PROJECT_NUMBER"},
	{"state_bucket", "STATE_BUCKET"}, {"kms_key_ring", "KEYRING"}, {"org_id", "ORG_ID"},
	{"billing_account", "BILLING_ACCOUNT"}, {"alert_email", "ALERT_EMAIL"},
	{"repo_id", "GITHUB_REPOSITORY_ID"},
	{"owner_id", "GITHUB_REPOSITORY_OWNER_ID"}, {"owner", "GITHUB_REPOSITORY_OWNER"},
	{"signin_image", "SIGNIN_IMAGE"},
}

// withSettings is tofuEnv with the inputs of the table set from their settings: those declared
// get their setting's value, and a caller's own value for any of them is removed.
func withSettings(tofuEnv []string, declared map[string]bool, get func(string) string) []string {
	out := slices.DeleteFunc(tofuEnv, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.ContainsFunc(inputs, func(in struct{ input, setting string }) bool {
			return name == "TF_VAR_"+in.input
		})
	})
	for _, in := range inputs {
		if declared[in.input] {
			out = append(out, "TF_VAR_"+in.input+"="+get(in.setting))
		}
	}
	return out
}

// missingDeclared says which settings of the inputs stage declares are unset or empty, or is ""
// when none is.
func missingDeclared(stage string, declared map[string]bool, get func(string) string) string {
	var missing []string
	for _, in := range inputs {
		if declared[in.input] && get(in.setting) == "" {
			missing = append(missing, in.setting)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	return "stage " + stage + " is missing settings it declares: " + strings.Join(missing, ", ")
}

// planStage plans one known stage with its key, found on the key ring, acting as the stage's
// read-only account, and returns the result, or why it stopped. It leaves a saved plan only when
// the stage has changes.
func (j job) planStage(stage string, cfg config, env []string, stdout, stderr io.Writer) (planned, string) {
	dir := filepath.Join("tofu", stage)
	place, err := ReadPlace(j.path(dir), stage)
	if err != nil {
		return planned{}, err.Error()
	}
	// Adoption is told from the code before anything else (plan-refuses-adoption, Decision 1).
	imports, err := FindImports(j.path(dir))
	if err != nil {
		return planned{}, "can't read the code of stage " + stage + ": " + err.Error()
	}
	// Blocks and descriptions are paired as text; a block without a description is an
	// adoption only when its object is not in the state, which is read later.
	pairs, undescribed, msg := j.pairedImports(stage, imports)
	if msg != "" {
		return planned{}, msg
	}
	declared, err := FindVariables(j.path(dir))
	if err != nil {
		return planned{}, "can't read the code of stage " + stage + ": " + err.Error()
	}
	get := lookup(env)
	if msg := missingDeclared(stage, declared, get); msg != "" {
		return planned{}, msg
	}
	gcloudEnv := GcloudEnvironment(env)
	gcloud := func(args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "gcloud", Args: args, Env: gcloudEnv})
	}
	keys, byRole, err := listKeys(cfg.keyring, stage, gcloud)
	if err != nil {
		return planned{}, err.Error()
	}
	// Stage 2's Apps are checked with the job's own sign-in too, before the read-only access
	// (design.md of missing-app-blocks-only-its-modules, Decision 2).
	var left []LeftOut
	if stage == githubStage {
		why, err := appReadiness(j.root, cfg.keyring, byRole, gcloud)
		if err != nil {
			return planned{}, err.Error()
		}
		left = leftOut(why)
	}
	labels := found(declared)
	if h, ok := handedOn[stage]; ok {
		labels = append(labels, h.bucket)
	}
	at, from, names, err := resolvePlaces(place, cfg.seed, gcloud, labels...)
	if err != nil {
		return planned{}, err.Error()
	}
	token, as, msg := actAsReader(at.account("ro", cfg.seed), gcloud, stdout)
	if msg != "" {
		return planned{}, msg
	}
	state, err := gcloud("storage", "objects", "describe", at.object(), "--format=value(generation)", as)
	var move *planid.Move
	if err == nil && state.Code != 0 && noObject(state.Stderr) && from != nil {
		// The state is still at the place it moves from: Plan plans from there, as that place's
		// read-only account, and seals the move (spec state-move).
		move = &planid.Move{From: from.object(), To: at.object()}
		at = *from
		if token, as, msg = actAsReader(at.account("ro", cfg.seed), gcloud, stdout); msg != "" {
			return planned{}, msg
		}
		state, err = gcloud("storage", "objects", "describe", at.object(), "--format=value(generation)", as)
	}
	if err == nil && state.Code != 0 && noObject(state.Stderr) {
		return planned{}, "stage " + stage + " has no state yet; it needs an approved run that reads the live objects (not built yet)"
	}
	generation := strings.TrimSpace(state.Stdout)
	if err != nil || state.Code != 0 || !isNumber(generation) {
		return planned{}, "can't read the state of stage " + stage + ": " + orEmpty(state.Failed(err), "its generation is "+strconv.Quote(generation)).Error()
	}
	// A stage needs what the stage before it hands on; it is read with the stage's read-only
	// access.
	if h, ok := handedOn[stage]; ok {
		object := h.object(names)
		res, err := gcloud("storage", "objects", "describe", object, "--format=value(generation)", as)
		if err == nil && res.Code != 0 && noObject(res.Stderr) {
			return planned{}, "stage " + h.stage + " has handed nothing on yet (" + object + "); apply stage " + h.stage + " first"
		}
		if err != nil || res.Code != 0 {
			return planned{}, "can't read " + object + ": " + res.Failed(err).Error()
		}
	}
	tofuEnv := withFound(withSettings(TofuEnvironment(env, token, keys, nil), declared, get), declared, names)
	tofu := func(args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "tofu", Args: args, Dir: dir, Env: tofuEnv, Stdout: stdout, Stderr: stderr})
	}
	if res, err := tofu("init", "-input=false", "-no-color", "-lock=false", "-lockfile=readonly",
		"-backend-config=bucket="+at.bucket, "-backend-config=prefix="+at.prefix); res.Failed(err) != nil {
		return planned{}, "tofu init failed for stage " + stage + ": " + res.Failed(err).Error()
	}
	// The state is read once, never printed (design.md Decision 2 of import-declared-state):
	// for the objects to untaint and for those the code would adopt.
	var pulled []byte
	var needed []importdesc.Description // the descriptions of objects not in the state
	if stage == cfg.untaintStage || len(imports) > 0 {
		var objects map[string]bool
		var msg string
		if pulled, objects, msg = j.pullState(stage, tofuEnv); msg != "" {
			return planned{}, msg
		}
		if stage == cfg.untaintStage {
			if msg := refusedUntaint(stage, cfg.untaint, objects); msg != "" {
				return planned{}, msg
			}
		}
		var adopt []string
		for _, to := range undescribed {
			if _, ok := objects[to]; !ok {
				adopt = append(adopt, to)
			}
		}
		if len(adopt) > 0 {
			return planned{}, undescribedMessage(stage, adopt)
		}
		// The descriptions of objects not in the state are checked against the providers'
		// schema, read offline (design.md Decision 3 of import-declared-state).
		for _, p := range pairs {
			if _, ok := objects[p.Description.To]; !ok {
				needed = append(needed, p.Description)
			}
		}
		if msg := j.checkSchemas(stage, needed, tofuEnv); msg != "" {
			return planned{}, msg
		}
	}
	planArgs := append([]string{"plan", "-input=false", "-no-color", "-lock=false", "-refresh=false", "-detailed-exitcode", "-out=plan.tfplan"},
		excludeArgs(left)...)
	var plan run.Result
	if stage == cfg.untaintStage || len(needed) > 0 {
		// One copy of the state, with the objects to untaint untainted and the described objects
		// added (design.md Decision 2 of import-declared-state).
		var untaint []string
		if stage == cfg.untaintStage {
			untaint = cfg.untaint
		}
		var msg string
		if plan, msg = j.planCopy(stage, pulled, untaint, needed, planArgs, tofuEnv, stdout, stderr); msg != "" {
			return planned{}, msg
		}
	} else {
		plan, err = tofu(planArgs...)
		if err != nil || (plan.Code != 0 && plan.Code != 2) {
			return planned{}, "tofu plan failed for stage " + stage + ": " + plan.Failed(err).Error()
		}
	}
	// The untaint and the imports are changes of their own: the stage is sealed even when its
	// plan has no other (spec stage-import).
	p := planned{stage: stage, changes: plan.Code == 2 || stage == cfg.untaintStage || len(needed) > 0 || move != nil, generation: generation, text: plan.Stdout, left: left}
	if move != nil {
		p.move, p.moveOnly = move, plan.Code == 0
	}
	if stage == cfg.untaintStage {
		p.untaint, p.untaintOnly = cfg.untaint, plan.Code == 0
	}
	if len(needed) > 0 {
		p.imports, p.importOnly = needed, plan.Code == 0
	}
	if !p.changes {
		_ = os.Remove(j.path(savedPlan(stage))) // a plan without changes leaves no saved plan behind
		return p, ""
	}
	res, err := j.run(run.Command{Name: "tofu", Args: []string{"show", "-json", "plan.tfplan"}, Dir: dir, Env: tofuEnv})
	if f := res.Failed(err); f != nil {
		return planned{}, "can't read the plan of stage " + stage + ": " + f.Error()
	}
	if p.modules, err = Modules([]byte(res.Stdout)); err != nil {
		return planned{}, "can't read the plan of stage " + stage + ": " + err.Error()
	}
	// A plan that imports is never kept, even if the code check missed it (Decision 5); the
	// caller's stop removes the saved plan.
	adopt, err := Importing([]byte(res.Stdout))
	if err != nil {
		return planned{}, "can't read the plan of stage " + stage + ": " + err.Error()
	}
	if len(adopt) > 0 {
		return planned{}, adoptMessage(stage, adopt)
	}
	return p, ""
}

// adoptMessage is Plan's stop for a stage that would adopt the objects at addresses.
func adoptMessage(stage string, addresses []string) string {
	return "stage " + stage + " would adopt " + strings.Join(addresses, ", ") +
		" (not in its state yet); Plan does not adopt objects: the stage needs an approved run that reads the live objects (not built yet)"
}

// descriptions reads stage's descriptions of objects to import (tofu/<stage>/imports/, spec
// stage-import) as text, or says why it can't: every file not in a description's place and
// form is named.
func (j job) descriptions(stage string) ([]importdesc.Description, string) {
	descs, problems, err := importdesc.Read(j.root, "tofu/"+stage)
	if err != nil {
		return nil, "can't read the descriptions of stage " + stage + ": " + err.Error()
	}
	if len(problems) == 0 {
		return descs, ""
	}
	msgs := make([]string, len(problems))
	for i, p := range problems {
		msgs[i] = p.Error()
		if !strings.HasPrefix(msgs[i], "can't read the description ") {
			msgs[i] = "can't read the description " + msgs[i]
		}
	}
	return nil, "stage " + stage + ": " + strings.Join(msgs, "; ")
}

// pairedImports checks stage's import blocks and its descriptions as text and pairs them
// (pairImports), or says why it stops.
func (j job) pairedImports(stage string, imports []ImportBlock) ([]importdesc.Paired, []string, string) {
	for _, b := range imports {
		if _, literalID := importdesc.Literal(b.ID); b.ForEach || !LiteralAddress(b.To) || !literalID {
			return nil, nil, fmt.Sprintf("stage %s has an import block Plan can't check (%s line %d); "+
				"write each object to adopt in its own import block, with to set to one literal address and id to one literal string", stage, b.File, b.Line)
		}
	}
	descs, msg := j.descriptions(stage)
	if msg != "" {
		return nil, nil, msg
	}
	return pairImports(stage, imports, descs)
}

// pairImports pairs stage's import blocks with its descriptions (design.md Decision 1 of
// import-declared-state). It returns the pairs, the addresses, sorted, of the blocks without a
// description, and why it stops for any other problem.
func pairImports(stage string, imports []ImportBlock, descs []importdesc.Description) ([]importdesc.Paired, []string, string) {
	blocks := make([]importdesc.Block, len(imports))
	for i, b := range imports {
		blocks[i] = importdesc.Block{File: "tofu/" + stage + "/" + b.File, Line: b.Line, To: b.To, ID: b.ID}
	}
	pairs, problems := importdesc.Pair(blocks, descs)
	var undescribed, msgs []string
	for _, err := range problems {
		var p *importdesc.Problem
		if errors.As(err, &p) && p.Kind == importdesc.NoDescription {
			undescribed = append(undescribed, p.To)
			continue
		}
		msgs = append(msgs, err.Error())
	}
	if len(msgs) > 0 {
		return nil, nil, "stage " + stage + ": " + strings.Join(msgs, "; ")
	}
	return pairs, undescribed, ""
}

// checkSchemas checks descs against the schema of stage's providers, initialised in its
// directory, and says why it stops, or "" when every description is complete. With no
// description it reads nothing.
func (j job) checkSchemas(stage string, descs []importdesc.Description, tofuEnv []string) string {
	if len(descs) == 0 {
		return ""
	}
	res, err := j.run(run.Command{Name: "tofu", Args: []string{"providers", "schema", "-json"}, Dir: filepath.Join("tofu", stage), Env: tofuEnv})
	if f := res.Failed(err); f != nil {
		return "can't read the providers' schema of stage " + stage + ": " + f.Error()
	}
	schemas, err := ParseSchemas([]byte(res.Stdout))
	if err != nil {
		return "can't read the providers' schema of stage " + stage + ": " + err.Error()
	}
	var msgs []string
	for _, d := range descs {
		if err := schemas.Check(d); err != nil {
			msgs = append(msgs, err.Error())
		}
	}
	if len(msgs) == 0 {
		return ""
	}
	return "stage " + stage + ": " + strings.Join(msgs, "; ")
}

// undescribedMessage is Plan's stop for a stage whose code would adopt the objects at
// addresses, which no description describes (spec stage-import).
func undescribedMessage(stage string, addresses []string) string {
	return "stage " + stage + " would adopt " + strings.Join(addresses, ", ") +
		" (not in its state yet) with no description: describe each object to import in its own file of tofu/" + stage +
		"/imports/ (<YYYY-MM-DD>-<name>.json), beside its import block"
}

// known reports whether stage names a stage directory under tofu/.
func (j job) known(stage string) bool {
	if !stageForm.MatchString(stage) {
		return false
	}
	st, err := os.Stat(j.path(filepath.Join("tofu", stage)))
	return err == nil && st.IsDir()
}

// config holds the checked settings.
type config struct {
	seed, bucket, keyring, output, summary string
	runID                                  string // the Plan run's only
	server, repository                     string // the Plan run's only: the repository's address
	ref                                    string // the Plan run's only: the ref it runs on
	// untaintStage is the Plan run's stage to untaint in ("" for none; spec stage-untaint).
	untaintStage string
	untaint      []string // the Plan run's addresses to untaint, in the order given
}

// branch is the name of the ref the Plan run is of, as GitHub's record of the run gives it.
func (c config) branch() string {
	return strings.TrimPrefix(strings.TrimPrefix(c.ref, "refs/heads/"), "refs/tags/")
}

// settings reads the settings and lists every one that is missing or malformed. The run's
// number is a setting of the Plan run only (not of stage plan, single).
func settings(env []string, single bool) (config, []string) {
	get := lookup(env)
	c := config{seed: get("SEED_PROJECT"), bucket: get("STATE_BUCKET"), keyring: get("KEYRING"),
		output: get("GITHUB_OUTPUT"), summary: get("GITHUB_STEP_SUMMARY"),
		runID:  get("GITHUB_RUN_ID"),
		server: get("GITHUB_SERVER_URL"), repository: get("GITHUB_REPOSITORY"), ref: get("GITHUB_REF")}
	var missing []string
	for _, s := range []struct{ name, value string }{
		{"SEED_PROJECT", c.seed}, {"STATE_BUCKET", c.bucket}, {"KEYRING", c.keyring},
		{"GITHUB_OUTPUT", c.output}, {"GITHUB_STEP_SUMMARY", c.summary},
		{"GITHUB_RUN_ID", c.runID},
		{"GITHUB_SERVER_URL", c.server}, {"GITHUB_REPOSITORY", c.repository},
		{"GITHUB_REF", c.ref},
	} {
		if single && (s.name == "GITHUB_RUN_ID" || s.name == "GITHUB_SERVER_URL" || s.name == "GITHUB_REPOSITORY" || s.name == "GITHUB_REF") {
			continue
		}
		if s.value == "" {
			missing = append(missing, s.name)
		}
	}
	var problems []string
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
	if !single && c.runID != "" && !runIDForm.MatchString(c.runID) {
		problems = append(problems, fmt.Sprintf("GITHUB_RUN_ID is not a run number: %q", c.runID))
	}
	if !single && c.server != "" && !serverForm.MatchString(c.server) {
		problems = append(problems, fmt.Sprintf("GITHUB_SERVER_URL is not https:// and a host: %q", c.server))
	}
	if !single && c.repository != "" && !repositoryForm.MatchString(c.repository) {
		problems = append(problems, fmt.Sprintf("GITHUB_REPOSITORY is not <owner>/<name>: %q", c.repository))
	}
	if !single {
		var untaint []string
		c.untaintStage, c.untaint, untaint = untaintSettings(get)
		problems = append(problems, untaint...)
	}
	return c, problems
}

// lookup returns the value of a variable in env, the last one winning as in exec.
func lookup(env []string) func(string) string {
	m := map[string]string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// orEmpty is f, or an error saying why when f is nil but the answer is still unusable.
func orEmpty(f error, why string) error {
	if f != nil {
		return f
	}
	return errors.New(why)
}

// appendTo appends text to a file.
func appendTo(path, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// job is one run of the command: the runner every program goes through and the working
// directory (root) every relative path is in.
type job struct {
	r    run.Runner
	root string
	// registry, when not "", is the address every image registry request goes to.
	registry string
}

// path is p as seen from the working directory.
func (j job) path(p string) string { return planid.In(j.root, p) }

// run runs c in the working directory (c.Dir, when set, is inside it).
func (j job) run(c run.Command) (run.Result, error) {
	c.Dir = j.path(c.Dir)
	return j.r.Run(c)
}

// stop reports why the command stopped and returns exit code 1.
func stop(stderr io.Writer, msg string) int {
	annotate.Error(stderr, msg)
	return 1
}
