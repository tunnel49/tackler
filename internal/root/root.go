// Package root plans, checks for drift or applies one OpenTofu root as that root's own Google
// identity.
//
// Three stages (docs/design.md, Plan, drift and apply):
//   - plan: before approval, against the state only (-refresh=false), so the read-only
//     identities need not read the objects under management to make it;
//   - drift: after approval, a -refresh-only plan that compares the state with the live objects;
//     any difference stops the run before anything is applied. It writes nothing, but in Apply
//     it runs as -rw (Writer), in the same short window the approval opened; the daily check
//     runs as -ro;
//   - apply: the saved plan, as the -rw identity.
//
// Per root it mints a one-hour access token for tackler-<name>-ro (plan, daily drift) or -rw (apply,
// drift in Apply) and hands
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
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Names maps each root to the name in its service accounts, in apply order.
var Names = map[string]string{
	"0-bootstrap": "bootstrap",
	"1-resman":    "resman",
	"2-workloads": "workloads",
}

// Config is one invocation. GitHub's file paths may be empty outside Actions.
type Config struct {
	Mode, Root                   string // plan|drift|apply, e.g. 0-bootstrap
	Refresh                      string // plan only: state (default), full or only
	Writer                       bool   // drift only: run as -rw (the check in Apply)
	Bucket, KeyRing, SeedProject string // STATE_BUCKET, KEYRING, SEED_PROJECT
	RepoDir                      string
	PlannedGeneration            string // apply only
	OutputFile, SummaryFile      string // GITHUB_OUTPUT, GITHUB_STEP_SUMMARY
	Mask                         func(string)
}

// refreshArgs is how each kind of plan treats the live objects. "" is state.
var refreshArgs = map[string][]string{
	"":      {"-refresh=false"}, // state only: what the code changes against what was applied
	"state": {"-refresh=false"},
	"full":  nil,               // reads the live objects: the plan sets drifted ones back to code
	"only":  {"-refresh-only"}, // records the live objects in the state, changes nothing else
}

var keyRing = regexp.MustCompile(`^projects/([a-z0-9-]+)/locations/([a-z0-9-]+)/keyRings/([A-Za-z0-9_-]+)$`)

// Error carries a short title for the GitHub annotation.
type Error struct{ Title, Msg string }

func (e *Error) Error() string { return e.Title + ": " + e.Msg }

func fail(title, format string, a ...any) error { return &Error{title, fmt.Sprintf(format, a...)} }

// Validate checks the configuration before anything runs.
func (c Config) Validate() error {
	if c.Mode != "plan" && c.Mode != "drift" && c.Mode != "apply" {
		return fail("root", "mode must be plan, drift or apply, not %q", c.Mode)
	}
	if _, ok := refreshArgs[c.Refresh]; !ok {
		return fail("root", "refresh must be state, full or only, not %q", c.Refresh)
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
	if c.Mode == "apply" || (c.Mode == "drift" && c.Writer) {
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

// DriftJSON is the part of `tofu show -json` of a refresh-only plan that Drifted reads.
type DriftJSON struct {
	ResourceDrift []struct {
		Address string `json:"address"`
		Type    string `json:"type"`
		Change  struct {
			Actions []string `json:"actions"`
			Before  any      `json:"before"`
			After   any      `json:"after"`
		} `json:"change"`
	} `json:"resource_drift"`
}

// noise is the attribute a live object changes without anyone changing that object. An
// *_iam_member's etag is the whole policy's, so it moves whenever any other binding on that
// resource changes (Tackler's own apply adds many to the same policy); a bucket's updated time
// moves with any update.
func noise(typ string) string {
	switch {
	case strings.HasSuffix(typ, "_iam_member"):
		return "etag"
	case typ == "google_storage_bucket":
		return "updated"
	}
	return ""
}

// Drifted lists the resources whose live object differs from the state. Output values that
// differ (code changed an output since the last apply) are not drift, and neither is an
// update that changes only noise or turns an absent map or list into an empty one.
func (p DriftJSON) Drifted() []string {
	var drifted []string
	for _, d := range p.ResourceDrift {
		switch strings.Join(d.Change.Actions, ",") {
		case "no-op", "read":
			continue
		case "update":
			if sameObject(noise(d.Type), d.Change.Before, d.Change.After) {
				continue
			}
		}
		drifted = append(drifted, d.Address)
	}
	return drifted
}

func sameObject(noise string, before, after any) bool {
	b, okB := before.(map[string]any)
	a, okA := after.(map[string]any)
	if !okB || !okA {
		return reflect.DeepEqual(normal(before), normal(after))
	}
	delete(b, noise)
	delete(a, noise)
	return reflect.DeepEqual(normal(b), normal(a))
}

// normal drops empty maps and lists (and the keys that hold them), so absent and empty compare
// equal. terraform-plugin-sdk, which the google provider is built on, stores an optional map or
// list that the config leaves unset or sets to {} as null on apply, but a read returns the API's
// empty value, so every such field differs in a refresh until a refresh is saved, which Tackler
// never does (plans are made from the state only).
func normal(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range t {
			if n := normal(e); n != nil {
				out[k] = n
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	case []any:
		if len(t) == 0 {
			return nil
		}
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = normal(e)
		}
		return out
	}
	return v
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
	// generation is the state object's generation, "none" only when it doesn't exist yet (a root's
	// first apply). Any other failure stops the run: "none" would let apply run over a state it
	// couldn't see.
	generation := func() (string, error) {
		res, err := r.Run(ctx, "gcloud", []string{"storage", "objects", "describe",
			fmt.Sprintf("gs://%s/%s/default.tfstate", c.Bucket, c.Root), "--format=value(generation)"},
			run.Opts{Env: map[string]string{"CLOUDSDK_AUTH_ACCESS_TOKEN": token}})
		if err != nil {
			return "", err
		}
		if g := strings.TrimSpace(res.Stdout); res.Code == 0 && g != "" {
			return g, nil
		}
		if e := strings.ToLower(res.Stderr); res.Code != 0 && (strings.Contains(e, "not found") || strings.Contains(e, "404")) {
			return "none", nil
		}
		return "", fail(c.Root+": can't read the state", "gcloud storage objects describe failed: %s", strings.TrimSpace(res.Stderr))
	}

	if c.Mode == "apply" {
		now, err := generation()
		if err != nil {
			return err
		}
		if now != c.PlannedGeneration {
			return fail(c.Root+": state changed", "the state is at generation %s, the plan was made at %s; run the workflow again", now, c.PlannedGeneration)
		}
		executable(dir)
		// Takes the lock in the bucket and writes the state there, after a failed apply too.
		if code, err := tofu("apply", "-input=false", "plan.tfplan"); err != nil || code != 0 {
			return fail(c.Root+": apply failed", "see this step's log; the state records what was done")
		}
		return nil
	}

	init := func() error {
		if code, err := tofu("init", "-input=false", "-backend-config=bucket="+c.Bucket); err != nil || code != 0 {
			return fail(c.Root+": init failed", "see this step's log")
		}
		return nil
	}

	if c.Mode == "drift" {
		// In Apply the root comes initialised in the artifact, with the binaries that made the
		// plan; the scheduled check starts from a checkout.
		if _, err := os.Stat(filepath.Join(dir, ".terraform")); err == nil {
			executable(dir)
		} else if err := init(); err != nil {
			return err
		}
		// No lock and no state written: a refresh-only plan is only looked at, never applied.
		code, err := tofu("plan", "-refresh-only", "-input=false", "-lock=false", "-detailed-exitcode", "-out=drift.tfplan")
		defer os.Remove(filepath.Join(dir, "drift.tfplan"))
		if err != nil || (code != 0 && code != 2) {
			return fail(c.Root+": drift check failed", "see this step's log")
		}
		// Exit 2 also comes from output values alone (a PR that changes an output), so only
		// objects in resource_drift count as drift.
		if code == 2 {
			js, err := run.Output(ctx, r, "tofu", []string{"show", "-json", "drift.tfplan"}, run.Opts{Dir: dir, Env: env})
			if err != nil {
				return err
			}
			var p DriftJSON
			if err := json.Unmarshal([]byte(js), &p); err != nil {
				return fmt.Errorf("reading the drift check: %w", err)
			}
			if len(p.Drifted()) == 0 {
				code = 0
			}
		}
		if code == 0 {
			_ = os.Remove(filepath.Join(dir, "drift.md"))
			if err := appendFile(c.OutputFile, "drift=false\n"); err != nil {
				return err
			}
			return appendFile(c.SummaryFile, fmt.Sprintf("## Root %s: no drift\n\nThe live objects match the state.\n\n", c.Root))
		}
		shown, err := show(ctx, r, dir, env, "drift.tfplan")
		if err != nil {
			return err
		}
		report := fmt.Sprintf("## Root %s: drift\n\nThese objects were changed outside Tackler since they were last applied:\n\n%s\n\n", c.Root, shown)
		if err := os.WriteFile(filepath.Join(dir, "drift.md"), []byte(report), 0o644); err != nil {
			return err
		}
		if err := appendFile(c.OutputFile, "drift=true\n"); err != nil {
			return err
		}
		if err := appendFile(c.SummaryFile, report); err != nil {
			return err
		}
		return fail(c.Root+": drift", "live objects differ from the state, so nothing in this root was applied. "+
			"Run Setup · Plan with \"Changes made outside Tackler\" set to \"undo them\" to set them back to the code, or \"keep them\" to record them in the state (docs/design.md, Plan, drift and apply)")
	}

	if err := init(); err != nil {
		return err
	}
	gen, err := generation()
	if err != nil {
		return err
	}
	// No lock: plan may only read. The workflow's concurrency group keeps runs apart; apply locks.
	args := append([]string{"plan", "-input=false", "-lock=false", "-detailed-exitcode", "-out=plan.tfplan"}, refreshArgs[c.Refresh]...)
	code, err := tofu(args...)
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
		if text, err = show(ctx, r, dir, env, "plan.tfplan"); err != nil {
			return err
		}
	} else {
		_ = os.Remove(filepath.Join(dir, "plan.tfplan"))
	}
	mods, _ := json.Marshal(modules)
	refresh := c.Refresh
	if refresh == "" {
		refresh = "state"
	}
	if err := appendFile(c.OutputFile, fmt.Sprintf("changes=%t\ngeneration=%s\nmodules=%s\nrefresh=%s\n", changes, gen, mods, refresh)); err != nil {
		return err
	}
	return appendFile(c.SummaryFile, fmt.Sprintf("## Root %s\n\n_%s_\n\n%s\n\n", c.Root, planKind[refresh], text))
}

var planKind = map[string]string{
	"state": "Planned against the state only; live objects are compared after approval.",
	"full":  "Planned against the live objects (changes made outside Tackler: undo them): drifted objects are set back to the code.",
	"only":  "Refresh-only plan (changes made outside Tackler: keep them): records the live objects in the state and changes nothing else.",
}

// show renders a saved plan for the run page, cut to fit.
func show(ctx context.Context, r run.Runner, dir string, env map[string]string, file string) (string, error) {
	shown, err := run.Output(ctx, r, "tofu", []string{"show", "-no-color", file}, run.Opts{Dir: dir, Env: env})
	if err != nil {
		return "", err
	}
	if len(shown) > 300_000 {
		shown = shown[:300_000] + "\n… (cut)"
	}
	return "```\n" + shown + "\n```", nil
}

// executable restores the providers' executable bit, which artifacts lose.
func executable(dir string) {
	_ = filepath.WalkDir(filepath.Join(dir, ".terraform", "providers"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			_ = os.Chmod(p, 0o755)
		}
		return nil
	})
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
