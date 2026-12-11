// Package root plans or applies one OpenTofu root as that root's own Google identity.
//
// Per root it mints a one-hour access token for tackler-<name>-ro (plan) or -rw (apply) and hands
// it to OpenTofu as GOOGLE_OAUTH_ACCESS_TOKEN, which the gcs backend, the gcp_kms key provider
// and the google provider all use; and it sets TF_ENCRYPTION with the root's own KMS key. Key
// names are opaque, so the key is found by its label tackler-role=state-<root>.
// docs/design.md, Roots.
package root

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/tools/internal/run"
)

// Names maps each root to the name in its service accounts, in apply order.
var Names = map[string]string{
	"0-bootstrap": "bootstrap",
	"1-resman":    "resman",
	"2-workloads": "workloads",
}

// Config is one invocation. GitHub's file paths may be empty outside Actions.
type Config struct {
	Mode, Root                   string // plan|apply, e.g. 0-bootstrap
	Bucket, KeyRing, SeedProject string // STATE_BUCKET, KEYRING, SEED_PROJECT
	RepoDir                      string
	PlannedGeneration            string // apply only
	OutputFile, SummaryFile      string // GITHUB_OUTPUT, GITHUB_STEP_SUMMARY
	Mask                         func(string)
}

var keyRing = regexp.MustCompile(`^projects/([a-z0-9-]+)/locations/([a-z0-9-]+)/keyRings/([A-Za-z0-9_-]+)$`)

// Error carries a short title for the GitHub annotation.
type Error struct{ Title, Msg string }

func (e *Error) Error() string { return e.Title + ": " + e.Msg }

func fail(title, format string, a ...any) error { return &Error{title, fmt.Sprintf(format, a...)} }

// Validate checks the configuration before anything runs.
func (c Config) Validate() error {
	if c.Mode != "plan" && c.Mode != "apply" {
		return fail("root", "mode must be plan or apply, not %q", c.Mode)
	}
	if _, ok := Names[c.Root]; !ok {
		return fail("root", "unknown root %q", c.Root)
	}
	for name, v := range map[string]string{"STATE_BUCKET": c.Bucket, "KEYRING": c.KeyRing, "SEED_PROJECT": c.SeedProject} {
		if v == "" {
			return fail("root", "%s is not set (docs/bootstrap.md, step 6)", name)
		}
	}
	if !keyRing.MatchString(c.KeyRing) {
		return fail("root", "not a KMS key ring path: %q; set GCP_KMS_KEYRING", c.KeyRing)
	}
	if c.Mode == "apply" && c.PlannedGeneration == "" {
		return fail("root", "PLANNED_GENERATION is not set")
	}
	return nil
}

// ServiceAccount is the identity a mode of a root runs as.
func (c Config) ServiceAccount() string {
	m := "ro"
	if c.Mode == "apply" {
		m = "rw"
	}
	return fmt.Sprintf("tackler-%s-%s@%s.iam.gserviceaccount.com", Names[c.Root], m, c.SeedProject)
}

// StateKey finds the root's state key (full resource name) by its label, as the job's own
// identity (the environment may list the ring).
func StateKey(ctx context.Context, r run.Runner, ring, root string) (string, error) {
	m := keyRing.FindStringSubmatch(ring)
	if m == nil {
		return "", fail("root", "not a KMS key ring path: %q", ring)
	}
	out, err := run.Output(ctx, r, "gcloud", []string{"kms", "keys", "list", "--project=" + m[1], "--location=" + m[2], "--keyring=" + m[3],
		"--filter=labels.tackler-role=state-" + root, "--format=value(name)"}, run.Opts{})
	if err != nil {
		return "", fail(root, "could not list keys in %s: %v", ring, err)
	}
	names := strings.Fields(out)
	if len(names) != 1 {
		return "", fail(root, "expected one KMS key labelled tackler-role=state-%s in %s, found %d", root, ring, len(names))
	}
	return names[0], nil
}

// Encryption is the TF_ENCRYPTION value for a state key (full resource name).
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
	seen := map[string]bool{}
	for _, rc := range p.ResourceChanges {
		a := strings.Join(rc.Change.Actions, ",")
		if a == "no-op" || a == "read" || !strings.HasPrefix(rc.ModuleAddress, "module.") {
			continue
		}
		name := strings.TrimPrefix(rc.ModuleAddress, "module.")
		name = strings.SplitN(name, ".", 2)[0]
		name = strings.SplitN(name, "[", 2)[0]
		seen[name] = true
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// Run plans or applies the root.
func Run(ctx context.Context, r run.Runner, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	dir := filepath.Join(c.RepoDir, "tofu", c.Root)
	key, err := StateKey(ctx, r, c.KeyRing, c.Root)
	if err != nil {
		return err
	}
	sa := c.ServiceAccount()
	token, err := run.Output(ctx, r, "gcloud", []string{"auth", "print-access-token", "--impersonate-service-account=" + sa}, run.Opts{})
	if err != nil || token == "" {
		return fail(c.Root, "could not act as %s; check the bindings made by root 0", sa)
	}
	if c.Mask != nil {
		c.Mask(token)
	}
	env := map[string]string{"GOOGLE_OAUTH_ACCESS_TOKEN": token, "TF_ENCRYPTION": Encryption(key)}
	if c.Root == "0-bootstrap" {
		// Root 0 manages its own state key, which the bootstrap program named.
		env["TF_VAR_bootstrap_state_key"] = key[strings.LastIndex(key, "/")+1:]
	}
	tofu := func(args ...string) (int, error) {
		res, err := r.Run(ctx, "tofu", args, run.Opts{Dir: dir, Env: env, Stream: true})
		return res.Code, err
	}
	// The state object's generation, "none" before the first apply, read as the root's own
	// service account.
	generation := func() string {
		res, err := r.Run(ctx, "gcloud", []string{"storage", "objects", "describe",
			fmt.Sprintf("gs://%s/%s/default.tfstate", c.Bucket, c.Root), "--format=value(generation)"},
			run.Opts{Env: map[string]string{"CLOUDSDK_AUTH_ACCESS_TOKEN": token}})
		if g := strings.TrimSpace(res.Stdout); err == nil && res.Code == 0 && g != "" {
			return g
		}
		return "none"
	}

	if c.Mode == "apply" {
		if now := generation(); now != c.PlannedGeneration {
			return fail(c.Root+": state changed", "the state is at generation %s, the plan was made at %s; run the workflow again", now, c.PlannedGeneration)
		}
		// Artifacts lose the executable bit.
		_ = filepath.WalkDir(filepath.Join(dir, ".terraform", "providers"), func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				_ = os.Chmod(p, 0o755)
			}
			return nil
		})
		// Takes the lock in the bucket and writes the state there, after a failed apply too.
		if code, err := tofu("apply", "-input=false", "plan.tfplan"); err != nil || code != 0 {
			return fail(c.Root+": apply failed", "see this step's log; the state records what was done")
		}
		return nil
	}

	if code, err := tofu("init", "-input=false", "-backend-config=bucket="+c.Bucket); err != nil || code != 0 {
		return fail(c.Root+": init failed", "see this step's log")
	}
	gen := generation()
	// No lock: plan may only read. The workflow's concurrency group keeps runs apart; apply locks.
	code, err := tofu("plan", "-input=false", "-lock=false", "-detailed-exitcode", "-out=plan.tfplan")
	if err != nil || (code != 0 && code != 2) {
		return fail(c.Root+": plan failed", "see this step's log")
	}
	changes := code == 2
	modules := []string{}
	text := "No changes."
	if changes {
		js, err := run.Output(ctx, r, "tofu", []string{"show", "-json", "plan.tfplan"}, run.Opts{Dir: dir, Env: env})
		if err != nil {
			return err
		}
		var p PlanJSON
		if err := json.Unmarshal([]byte(js), &p); err != nil {
			return fmt.Errorf("reading the plan: %w", err)
		}
		modules = ChangedModules(p)
		shown, err := run.Output(ctx, r, "tofu", []string{"show", "-no-color", "plan.tfplan"}, run.Opts{Dir: dir, Env: env})
		if err != nil {
			return err
		}
		if len(shown) > 300_000 {
			shown = shown[:300_000] + "\n… (cut)"
		}
		text = "```\n" + shown + "\n```"
	} else {
		_ = os.Remove(filepath.Join(dir, "plan.tfplan"))
	}
	mods, _ := json.Marshal(modules)
	if err := appendFile(c.OutputFile, fmt.Sprintf("changes=%t\ngeneration=%s\nmodules=%s\n", changes, gen, mods)); err != nil {
		return err
	}
	return appendFile(c.SummaryFile, fmt.Sprintf("## Root %s\n\n%s\n\n", c.Root, text))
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
