// Package stage is the logic of the stage command (openspec/specs/stage-plan).
package stage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

var (
	seedForm   = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
	bucketForm = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{1,61}[a-z0-9]$`)
)

var stageForm = regexp.MustCompile(`^[0-9]+-[a-z][a-z0-9-]*$`)

var stateKeyForm = regexp.MustCompile(`^projects/[^/]+/locations/[^/]+/keyRings/[^/]+/cryptoKeys/[^/]+$`)

const usage = "usage: stage plan <stage>"

// noObject is how gcloud says the state object doesn't exist. Plan creates nothing, so a stage
// without state stops (it runs before tofu init, whose gcs backend would write an empty state).
const noObject = "matched no objects"

// Main runs the command with its arguments and environment and returns the exit code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "plan" || strings.HasPrefix(args[1], "-") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	stage := args[1]
	dir := filepath.Join("tofu", stage)
	saved := filepath.Join(dir, "plan.tfplan")
	// No saved plan from an earlier run survives a stop: it would pass for this run's.
	if known(stage) {
		_ = os.Remove(saved)
	}
	// discard stops after tofu plan may have saved a plan, removing it.
	discard := func(msg string) int {
		_ = os.Remove(saved)
		return stop(stderr, msg)
	}
	cfg, problems := settings(env)
	if len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	if !known(stage) {
		return stop(stderr, "unknown stage "+stage)
	}
	gcloud := func(args ...string) (run.Result, error) {
		return run.Command{Name: "gcloud", Args: args, Env: env}.Run()
	}
	_, name, _ := strings.Cut(stage, "-")
	account := "tackler-" + name + "-ro@" + cfg.seed + ".iam.gserviceaccount.com"
	cantUse := func(why string) int {
		return stop(stderr, fmt.Sprintf("the stage's read-only identity %s can't be used: %s", account, why))
	}
	active, err := gcloud("auth", "list", "--filter=status:ACTIVE", "--format=value(account)")
	if err != nil {
		return cantUse(err.Error())
	}
	if active.Code != 0 {
		return cantUse("gcloud auth list failed")
	}
	if got := strings.TrimSpace(active.Stdout); got != account {
		return stop(stderr, fmt.Sprintf("signed in as %q, not as %s, the stage's read-only identity", got, account))
	}
	state, err := gcloud("storage", "objects", "describe", "gs://"+cfg.bucket+"/"+stage+"/default.tfstate", "--format=value(generation)")
	if err == nil && state.Code != 0 && strings.Contains(state.Stderr, noObject) {
		return stop(stderr, "stage "+stage+" has no state yet; it needs an approved run that reads the live objects (not built yet)")
	}
	generation := strings.TrimSpace(state.Stdout)
	if err != nil || state.Code != 0 || !isNumber(generation) {
		return stop(stderr, "can't read the state of stage "+stage+": "+firstLine(state.Stderr, err))
	}
	tok, err := gcloud("auth", "print-access-token")
	if err != nil {
		return cantUse(err.Error())
	}
	token := strings.TrimSpace(tok.Stdout)
	if tok.Code != 0 || token == "" {
		return cantUse("no access token")
	}
	fmt.Fprintln(stdout, "::add-mask::"+token)
	tofuEnv := TofuEnvironment(env, token, cfg.key)
	tofu := func(args ...string) (run.Result, error) {
		return run.Command{Name: "tofu", Args: args, Dir: dir, Env: tofuEnv, Stdout: stdout, Stderr: stderr}.Run()
	}
	if res, err := tofu("init", "-input=false", "-no-color", "-lock=false",
		"-backend-config=bucket="+cfg.bucket, "-backend-config=prefix="+stage); err != nil || res.Code != 0 {
		return stop(stderr, "tofu init failed for stage "+stage)
	}
	plan, err := tofu("plan", "-input=false", "-no-color", "-lock=false", "-refresh=false", "-detailed-exitcode", "-out=plan.tfplan")
	if err != nil || (plan.Code != 0 && plan.Code != 2) {
		return discard("tofu plan failed for stage " + stage)
	}
	changes, modules := plan.Code == 2, ""
	if !changes {
		_ = os.Remove(saved) // a plan without changes leaves no saved plan behind
	} else {
		show := run.Command{Name: "tofu", Args: []string{"show", "-json", "plan.tfplan"}, Dir: dir, Env: tofuEnv}
		res, err := show.Run()
		if err == nil && res.Code == 0 {
			modules, err = Modules([]byte(res.Stdout))
		}
		if err != nil || res.Code != 0 {
			return discard("can't read the plan of stage " + stage)
		}
	}
	if err := appendTo(cfg.output, fmt.Sprintf("changes=%t\nmodules=%s\nstate-generation=%s\n", changes, modules, generation)); err != nil {
		return discard("can't write GITHUB_OUTPUT: " + err.Error())
	}
	if err := appendTo(cfg.summary, summary(stage, changes, modules, generation, plan.Stdout)); err != nil {
		return discard("can't write GITHUB_STEP_SUMMARY: " + err.Error())
	}
	return 0
}

// known reports whether stage names a stage directory under tofu/.
func known(stage string) bool {
	if !stageForm.MatchString(stage) {
		return false
	}
	st, err := os.Stat(filepath.Join("tofu", stage))
	return err == nil && st.IsDir()
}

// config holds the checked settings.
type config struct {
	seed, bucket, key, output, summary string
}

// settings reads the settings and lists every one that is missing.
func settings(env []string) (config, []string) {
	get := lookup(env)
	c := config{seed: get("SEED_PROJECT"), bucket: get("STATE_BUCKET"), key: get("STATE_KEY"),
		output: get("GITHUB_OUTPUT"), summary: get("GITHUB_STEP_SUMMARY")}
	var missing []string
	for _, s := range []struct{ name, value string }{
		{"SEED_PROJECT", c.seed}, {"STATE_BUCKET", c.bucket}, {"STATE_KEY", c.key},
		{"GITHUB_OUTPUT", c.output}, {"GITHUB_STEP_SUMMARY", c.summary},
	} {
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
	if c.key != "" && !stateKeyForm.MatchString(c.key) {
		problems = append(problems, "STATE_KEY must be projects/<project>/locations/<location>/keyRings/<ring>/cryptoKeys/<key>")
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

// firstLine is the first line of a command's stderr, or the error that kept it from running.
func firstLine(stderr string, err error) string {
	if err != nil {
		return err.Error()
	}
	line, _, _ := strings.Cut(strings.TrimSpace(stderr), "\n")
	return line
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

// stop reports why the command stopped and returns exit code 1.
func stop(stderr io.Writer, msg string) int {
	fmt.Fprintln(stderr, "::error::"+msg)
	return 1
}
