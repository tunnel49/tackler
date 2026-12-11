// Package stage plans one OpenTofu stage as that stage's read-only Google identity, against its
// state only (openspec/specs/stage-plan).
package stage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Names maps each stage to the name in its service accounts, in apply order.
var Names = map[string]string{
	"0-bootstrap": "bootstrap",
	"1-resman":    "resman",
	"2-workloads": "workloads",
}

// Config is one invocation. The GitHub file paths may be empty outside Actions.
type Config struct {
	Stage                        string // e.g. 2-workloads
	Bucket, KeyRing, SeedProject string // STATE_BUCKET, KEYRING, SEED_PROJECT
	RepoDir                      string
	OutputFile, SummaryFile      string // GITHUB_OUTPUT, GITHUB_STEP_SUMMARY
	Mask                         func(string)
}

// Error carries a short title for the GitHub annotation.
type Error struct{ Title, Msg string }

func (e *Error) Error() string { return e.Title + ": " + e.Msg }

func fail(title, format string, a ...any) error { return &Error{title, fmt.Sprintf(format, a...)} }

var keyRing = regexp.MustCompile(`^projects/([a-z0-9-]+)/locations/([a-z0-9-]+)/keyRings/([A-Za-z0-9_-]+)$`)

// Validate checks the configuration before anything runs.
func (c Config) Validate() error {
	if _, ok := Names[c.Stage]; !ok {
		return fail("stage", "unknown stage %q: use 0-bootstrap, 1-resman or 2-workloads", c.Stage)
	}
	for _, s := range []struct{ name, value string }{
		{"STATE_BUCKET", c.Bucket}, {"KEYRING", c.KeyRing}, {"SEED_PROJECT", c.SeedProject},
	} {
		if s.value == "" {
			return fail("stage", "%s is not set", s.name)
		}
	}
	if !keyRing.MatchString(c.KeyRing) {
		return fail("stage", "KEYRING is not a key ring path (projects/<p>/locations/<l>/keyRings/<r>): %q", c.KeyRing)
	}
	return nil
}

// maxShown is how much plan text the run page takes.
const maxShown = 300_000

// Plan plans the stage against its state only, as its -ro service account, and reports the
// result (openspec/specs/stage-plan).
func Plan(ctx context.Context, r run.Runner, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	key, err := stateKey(ctx, r, c)
	if err != nil {
		return err
	}
	sa := fmt.Sprintf("tackler-%s-ro@%s.iam.gserviceaccount.com", Names[c.Stage], c.SeedProject)
	res, err := r.Run(ctx, "gcloud", []string{"auth", "print-access-token", "--impersonate-service-account=" + sa}, run.Opts{})
	token := strings.TrimSpace(res.Stdout)
	if err != nil || res.Code != 0 || token == "" {
		return fail(c.Stage, "can't act as %s: %s", sa, strings.TrimSpace(res.Stderr))
	}
	if c.Mask != nil {
		c.Mask(token)
	}
	gen, err := generation(ctx, r, c, token)
	if err != nil {
		return err
	}

	dir := filepath.Join(c.RepoDir, "tofu", c.Stage)
	// Only this stage's -ro token reaches OpenTofu: no inherited Google credential.
	opts := run.Opts{Dir: dir, Drop: []string{"GOOGLE_"}, Env: map[string]string{
		"GOOGLE_OAUTH_ACCESS_TOKEN": token,
		"TF_ENCRYPTION":             Encryption(key),
	}}
	tofu := func(stream bool, args ...string) (run.Result, error) {
		o := opts
		o.Stream = stream
		return r.Run(ctx, "tofu", args, o)
	}
	if res, err := tofu(true, "init", "-input=false", "-backend-config=bucket="+c.Bucket); err != nil || res.Code != 0 {
		return fail(c.Stage+": init failed", "see this step's log")
	}
	// No lock: a plan only reads. Refresh off: the code against the state, never the live objects.
	res, err = tofu(true, "plan", "-input=false", "-lock=false", "-refresh=false", "-detailed-exitcode", "-out=plan.tfplan")
	if err != nil || (res.Code != 0 && res.Code != 2) {
		return fail(c.Stage+": plan failed", "see this step's log")
	}
	changes, modules, text := res.Code == 2, []string{}, "No changes."
	if changes {
		res, err := tofu(false, "show", "-json", "plan.tfplan")
		if err != nil || res.Code != 0 {
			return fail(c.Stage+": plan failed", "can't read the saved plan")
		}
		var p PlanJSON
		if err := json.Unmarshal([]byte(res.Stdout), &p); err != nil {
			return fail(c.Stage+": plan failed", "can't read the saved plan: %v", err)
		}
		modules = ChangedModules(p)
		res, err = tofu(false, "show", "-no-color", "plan.tfplan")
		if err != nil || res.Code != 0 {
			return fail(c.Stage+": plan failed", "can't show the saved plan")
		}
		text = fence(res.Stdout)
	} else {
		_ = os.Remove(filepath.Join(dir, "plan.tfplan"))
	}
	mods, _ := json.Marshal(modules)
	if err := appendFile(c.OutputFile, fmt.Sprintf("changes=%t\ngeneration=%s\nmodules=%s\n", changes, gen, mods)); err != nil {
		return err
	}
	return appendFile(c.SummaryFile, fmt.Sprintf("## Stage %s\n\n%s\n\n", c.Stage, text))
}

// stateKey finds the stage's state key (full resource name) by its label, as the job's own
// identity.
func stateKey(ctx context.Context, r run.Runner, c Config) (string, error) {
	m := keyRing.FindStringSubmatch(c.KeyRing)
	res, err := r.Run(ctx, "gcloud", []string{"kms", "keys", "list", "--project=" + m[1], "--location=" + m[2], "--keyring=" + m[3],
		"--filter=labels.tackler-role=state-" + c.Stage, "--format=value(name)"}, run.Opts{})
	if err != nil || res.Code != 0 {
		return "", fail(c.Stage, "can't list the keys in %s: %s", c.KeyRing, strings.TrimSpace(res.Stderr))
	}
	names := strings.Fields(res.Stdout)
	if len(names) != 1 {
		return "", fail(c.Stage, "expected one key labelled tackler-role=state-%s in %s, found %d", c.Stage, c.KeyRing, len(names))
	}
	return names[0], nil
}

// generation is the state object's generation, "none" only when it doesn't exist yet. Any other
// failure stops the plan.
func generation(ctx context.Context, r run.Runner, c Config, token string) (string, error) {
	obj := fmt.Sprintf("gs://%s/%s/default.tfstate", c.Bucket, c.Stage)
	res, err := r.Run(ctx, "gcloud", []string{"storage", "objects", "describe", obj, "--format=value(generation)"},
		run.Opts{Env: map[string]string{"CLOUDSDK_AUTH_ACCESS_TOKEN": token}})
	if err == nil && res.Code == 0 {
		g := strings.TrimSpace(res.Stdout)
		if _, err := strconv.ParseUint(g, 10, 64); err == nil {
			return g, nil
		}
		return "", fail(c.Stage+": can't read the state", "%s has no generation: %q", obj, g)
	}
	if e := strings.ToLower(res.Stderr); err == nil && (strings.Contains(e, "not found") || strings.Contains(e, "404")) {
		return "none", nil
	}
	return "", fail(c.Stage+": can't read the state", "%s: %s", obj, strings.TrimSpace(res.Stderr))
}

// Encryption is the TF_ENCRYPTION value for a state key (full resource name): AES-GCM with the
// key from Cloud KMS, for the state and the plan.
func Encryption(key string) string {
	return fmt.Sprintf(`key_provider "gcp_kms" "main" {
  kms_encryption_key = "%s"
  key_length         = 32
}
method "aes_gcm" "main" {
  keys = key_provider.gcp_kms.main
}
state {
  method = method.aes_gcm.main
}
plan {
  method = method.aes_gcm.main
}
`, key)
}

// PlanJSON is the part of `tofu show -json` that ChangedModules reads.
type PlanJSON struct {
	ResourceChanges []struct {
		ModuleAddress string `json:"module_address"`
		Change        struct {
			Actions []string `json:"actions"`
		} `json:"change"`
	} `json:"resource_changes"`
}

// ChangedModules lists the top-level modules a plan changes, sorted, each once.
func ChangedModules(p PlanJSON) []string {
	out := []string{}
	for _, rc := range p.ResourceChanges {
		a := strings.Join(rc.Change.Actions, ",")
		if a == "no-op" || a == "read" || !strings.HasPrefix(rc.ModuleAddress, "module.") {
			continue
		}
		name := strings.TrimPrefix(rc.ModuleAddress, "module.")
		name, _, _ = strings.Cut(name, ".")
		name, _, _ = strings.Cut(name, "[")
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// fence puts plan text in a code block for the run page, cut to fit.
func fence(text string) string {
	note := ""
	if len(text) > maxShown {
		text = text[:maxShown]
		note = "\n_The plan text was cut at 300,000 characters; the full plan is in this step's log._"
	}
	return "```\n" + strings.TrimRight(text, "\n") + "\n```" + note
}

func appendFile(path, text string) error {
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(text)
	return err
}
