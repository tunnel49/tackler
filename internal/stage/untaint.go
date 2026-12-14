package stage

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/tunnel49/tackler/internal/run"
)

// untaint clears OpenTofu's taint on the object at address in stage's state
// (openspec/specs/stage-untaint).
func (j job) untaint(stage, address string, env []string, stdout, stderr io.Writer) int {
	if !LiteralAddress(address) || strings.ContainsFunc(address, unicode.IsSpace) {
		return stop(stderr, "the address "+address+" is not a resource address (such as google_cloud_run_v2_service.tackler)")
	}
	cfg, problems := untaintSettings(lookup(env))
	if len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	if !j.known(stage) {
		return stop(stderr, "unknown stage "+stage)
	}
	dir := filepath.Join("tofu", stage)
	gcloudEnv := GcloudEnvironment(env)
	gcloud := func(args ...string) (run.Result, error) {
		return j.run(run.Command{Name: "gcloud", Args: args, Env: gcloudEnv})
	}
	keys, err := listKeys(cfg.keyring, stage, gcloud)
	if err != nil {
		return stop(stderr, err.Error())
	}
	_, name, _ := strings.Cut(stage, "-")
	account := "tackler-" + name + "-rw@" + cfg.seed + ".iam.gserviceaccount.com"
	as := "--impersonate-service-account=" + account
	tok, err := gcloud("auth", "print-access-token", as)
	token := strings.TrimSpace(tok.Stdout)
	if f := tok.Failed(err); f != nil || token == "" {
		return stop(stderr, "can't act as "+account+": only the approver's own first attempt of Setup · Untaint (or Setup · Apply) may act as it (a re-run, or a run someone else started, gets nothing): "+orEmpty(f, "gcloud printed no token").Error())
	}
	fmt.Fprintln(stdout, "::add-mask::"+token)
	// Every tofu call gets the stage's access and encryption, and none of the stage's inputs.
	tofuEnv := withSettings(TofuEnvironment(env, token, keys, nil), nil, lookup(env))
	// A missing state stops before tofu init, whose gcs backend would write an empty one.
	state, err := gcloud("storage", "objects", "describe", "gs://"+cfg.bucket+"/"+stage+"/default.tfstate", "--format=value(generation)", as)
	if err == nil && state.Code != 0 && strings.Contains(state.Stderr, noObject) {
		return stop(stderr, "stage "+stage+" has no state; nothing was untainted")
	}
	if f := state.Failed(err); f != nil {
		return stop(stderr, "can't read the state of stage "+stage+": "+f.Error())
	}
	if res, err := j.run(run.Command{Name: "tofu", Args: []string{"init", "-input=false", "-no-color", "-lock=false",
		"-backend-config=bucket=" + cfg.bucket, "-backend-config=prefix=" + stage}, Dir: dir, Env: tofuEnv, Stdout: stdout, Stderr: stderr}); res.Failed(err) != nil {
		return stop(stderr, "tofu init failed for stage "+stage+": "+res.Failed(err).Error())
	}
	// The state holds values: it is read, never printed.
	shown, err := j.run(run.Command{Name: "tofu", Args: []string{"show", "-json"}, Dir: dir, Env: tofuEnv})
	if f := shown.Failed(err); f != nil {
		return stop(stderr, "can't read the state of stage "+stage+": "+f.Error())
	}
	objects, err := StateObjects([]byte(shown.Stdout))
	if err != nil {
		return stop(stderr, "can't read the state of stage "+stage+": "+err.Error())
	}
	tainted, ok := objects[address]
	if !ok {
		return stop(stderr, address+" is not in the state of stage "+stage+"; nothing was untainted")
	}
	if !tainted {
		return stop(stderr, address+" in stage "+stage+" is not tainted; nothing was untainted")
	}
	res, err := j.run(run.Command{Name: "tofu", Args: []string{"untaint", "-no-color", address}, Dir: dir, Env: tofuEnv, Stderr: stderr})
	if f := res.Failed(err); f != nil {
		return stop(stderr, "tofu untaint failed for stage "+stage+": "+f.Error())
	}
	fmt.Fprintf(stdout, "%s in stage %s is no longer tainted; run Setup · Plan to see what is left.\n", address, stage)
	return 0
}

// untaintConfig holds untaint's checked settings.
type untaintConfig struct{ seed, bucket, keyring string }

// untaintSettings reads untaint's settings and lists every one that is missing or malformed.
func untaintSettings(get func(string) string) (untaintConfig, []string) {
	c := untaintConfig{seed: get("SEED_PROJECT"), bucket: get("STATE_BUCKET"), keyring: get("KEYRING")}
	var missing, problems []string
	for _, s := range []struct{ name, value string }{
		{"SEED_PROJECT", c.seed}, {"STATE_BUCKET", c.bucket}, {"KEYRING", c.keyring},
	} {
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
	return c, problems
}
