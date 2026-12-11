// gcp-bootstrap — the hand-run start of trust in Google Cloud (docs/bootstrap.md, step 5).
//
// Creates only what root 0 (tofu/0-bootstrap) needs to run at all; root 0's first apply makes
// the rest (other keys, secrets, the other roots' service accounts, t49-logs, org policies) and
// imports what this made (tofu/0-bootstrap/imports.tf). After that, changes go through Tackler;
// this stays as the way to rebuild trust from scratch (Break-glass).
//
// One file, standard library only, so Cloud Shell can run it as downloaded, with a pinned Go
// (Cloud Shell's own Go moves with its image). The repo is private, so it is fetched with the
// GitHub CLI (docs/bootstrap.md, step 5):
//
//	gh api -H 'Accept: application/vnd.github.raw' repos/tunnel49/tackler/contents/cmd/gcp-bootstrap/main.go > bootstrap.go
//	export PROJECT=<seed project id> ORG=<organization id> BILLING=<billing account id>
//	GOTOOLCHAIN=go1.26.12 go run bootstrap.go
//
// Safe to run again: what exists is kept, and the identity provider's settings are set back to
// these (the break-glass repair). Tested in tests/behaviour/gcp-bootstrap against a fake gcloud.
//
// Creates:
//   - APIs in the seed project
//   - Workload Identity pool `github` / provider `tackler`: GitHub OIDC tokens from
//     tunnel49/tackler on main only. Roles go to that repository's GitHub environments
//     (attribute.repo_env), never to a key. Root 0 then also pins the repository's ID.
//   - a KMS key ring (europe-north1) with root 0's state key. Both can never be deleted or
//     renamed, so their names are opaque (t49-<random>); the key's label tackler-role says
//     what it is for. A run again finds them: the one ring in the project, the key by label.
//   - the state bucket t49-tackler-state-<random> (versioned, no public access, label
//     tackler-role=state; found again by that label) and its outputs/1-resman.json, without the
//     default bindings that let every project viewer read it
//   - folder `units` (where every unit's folder goes; root 1 may act only inside it)
//   - root 0's service accounts tackler-bootstrap-ro / -rw: plan may act as -ro, apply as -rw;
//     their state key, their state prefix, and the roles root 0 needs (config/gcp/org.yaml, roots)
//   - org policies, last: no service-account keys; resources only in EU locations
//
// It prints the repository variables to set in GitHub.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const location = "europe-north1"

// The roles root 0's service accounts need, the same as config/gcp/org.yaml → roots. Root 0 grants
// every other root's roles itself.
var (
	seedRO    = []string{"roles/viewer", "roles/cloudkms.viewer", "roles/iam.workloadIdentityPoolViewer", "roles/secretmanager.viewer", "roles/iam.securityReviewer"}
	seedRW    = []string{"roles/cloudkms.admin", "roles/iam.workloadIdentityPoolAdmin", "roles/iam.serviceAccountAdmin", "roles/secretmanager.admin", "roles/iam.roleAdmin", "roles/storage.admin", "roles/serviceusage.serviceUsageAdmin"}
	orgRO     = []string{"roles/browser", "roles/iam.securityReviewer", "roles/orgpolicy.policyViewer", "roles/logging.viewer", "roles/essentialcontacts.viewer", "roles/bigquery.metadataViewer"}
	orgRW     = []string{"roles/resourcemanager.organizationAdmin", "roles/resourcemanager.folderAdmin", "roles/resourcemanager.projectCreator", "roles/orgpolicy.policyAdmin", "roles/logging.admin", "roles/essentialcontacts.admin", "roles/bigquery.admin", "roles/serviceusage.serviceUsageAdmin"}
	billingRO = []string{"roles/billing.viewer"}
	billingRW = []string{"roles/billing.admin"}
	apis      = []string{"cloudkms.googleapis.com", "iam.googleapis.com", "iamcredentials.googleapis.com", "sts.googleapis.com", "secretmanager.googleapis.com", "cloudresourcemanager.googleapis.com", "cloudbilling.googleapis.com", "orgpolicy.googleapis.com", "serviceusage.googleapis.com", "storage.googleapis.com", "logging.googleapis.com", "essentialcontacts.googleapis.com"}
)

// gcloud runs one gcloud command. A non-zero exit is reported as an error.
type gcloud func(stdin string, args ...string) (string, error)

func realGcloud(stdin string, args ...string) (string, error) {
	cmd := exec.Command("gcloud", args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("gcloud %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

type config struct {
	Project, Org, Billing, Repo string
}

func configFromEnv(get func(string) string) (config, error) {
	c := config{Project: get("PROJECT"), Org: get("ORG"), Billing: get("BILLING"), Repo: get("REPO")}
	var missing []string
	if c.Project == "" {
		missing = append(missing, "PROJECT=<seed project id>")
	}
	if c.Org == "" {
		missing = append(missing, "ORG=<organization id> (IAM & Admin → Settings)")
	}
	if c.Billing == "" {
		missing = append(missing, "BILLING=<billing account id> (Billing → Account management)")
	}
	if len(missing) > 0 {
		return c, errors.New("set first: export " + strings.Join(missing, " "))
	}
	if c.Repo == "" {
		c.Repo = "tunnel49/tackler"
	}
	return c, nil
}

type bootstrap struct {
	c      config
	g      gcloud
	out    io.Writer
	random func() string // 6 lowercase letters and digits

	pool, ring, bucket string
}

func randomSuffix() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b)
}

// one returns the single line of out, "" for none, or an error for more than one.
func one(what, out string) (string, error) {
	lines := strings.Fields(out)
	switch len(lines) {
	case 0:
		return "", nil
	case 1:
		return lines[0], nil
	}
	return "", fmt.Errorf("more than one %s found (%s); remove the extra or ask for help", what, strings.Join(lines, ", "))
}

func (b *bootstrap) say(format string, a ...any) { fmt.Fprintf(b.out, format+"\n", a...) }

func (b *bootstrap) run(args ...string) (string, error) { return b.g("", args...) }

// ensure runs create unless describe succeeds.
func (b *bootstrap) ensure(describe, create []string) error {
	if _, err := b.run(describe...); err == nil {
		return nil
	}
	_, err := b.run(create...)
	return err
}

func (b *bootstrap) sa(mode string) string {
	return fmt.Sprintf("tackler-bootstrap-%s@%s.iam.gserviceaccount.com", mode, b.c.Project)
}

func (b *bootstrap) env(name string) string {
	return fmt.Sprintf("principalSet://iam.googleapis.com/%s/attribute.repo_env/%s:%s", b.pool, b.c.Repo, name)
}

// The identity provider's settings, the same as tofu/0-bootstrap/seed.tf (which adds the
// repository ID). Set on create and set back on every run.
const attributeMapping = "google.subject=assertion.sub,attribute.repository=assertion.repository," +
	"attribute.environment=assertion.environment,attribute.ref=assertion.ref," +
	"attribute.repo_env=assertion.repository + ':' + assertion.environment"

func (b *bootstrap) Run() (vars [][2]string, err error) {
	c := b.c
	step := func(e error) {
		if err == nil && e != nil {
			err = e
		}
	}
	if _, e := b.run("config", "set", "project", c.Project); e != nil {
		return nil, e
	}
	num, e := b.run("projects", "describe", c.Project, "--format=value(projectNumber)")
	if e != nil {
		return nil, e
	}
	b.pool = fmt.Sprintf("projects/%s/locations/global/workloadIdentityPools/github", num)

	b.say("== APIs")
	_, e = b.run(append([]string{"services", "enable"}, apis...)...)
	step(e)

	b.say("== Workload Identity: pool github, provider tackler (only %s, only main)", c.Repo)
	step(b.ensure(
		[]string{"iam", "workload-identity-pools", "describe", "github", "--location=global"},
		[]string{"iam", "workload-identity-pools", "create", "github", "--location=global", "--display-name=GitHub Actions"}))
	// A provider that exists is set back to these settings (and undeleted if it was deleted in
	// the last 30 days), so a run again repairs it.
	oidc := []string{"tackler", "--location=global", "--workload-identity-pool=github", "--display-name=tackler",
		"--issuer-uri=https://token.actions.githubusercontent.com",
		"--attribute-mapping=" + attributeMapping,
		fmt.Sprintf("--attribute-condition=assertion.repository == '%s' && assertion.ref == 'refs/heads/main'", c.Repo)}
	if state, e := b.run("iam", "workload-identity-pools", "providers", "describe", "tackler", "--location=global", "--workload-identity-pool=github", "--format=value(state)"); e != nil {
		_, e = b.run(append([]string{"iam", "workload-identity-pools", "providers", "create-oidc"}, oidc...)...)
		step(e)
	} else {
		if strings.TrimSpace(state) == "DELETED" {
			_, e = b.run("iam", "workload-identity-pools", "providers", "undelete", "tackler", "--location=global", "--workload-identity-pool=github")
			step(e)
		}
		_, e = b.run(append([]string{"iam", "workload-identity-pools", "providers", "update-oidc"}, oidc...)...)
		step(e)
	}

	b.say("== KMS key ring and root 0's state key (%s)", location)
	if err != nil {
		return nil, err
	}
	ring, e := b.run("kms", "keyrings", "list", "--location="+location, "--format=value(name.basename())")
	if e == nil {
		ring, e = one("key ring", ring)
	}
	if e != nil {
		return nil, e
	}
	if ring == "" {
		ring = "t49-" + b.random()
		_, e = b.run("kms", "keyrings", "create", ring, "--location="+location)
		if e != nil {
			return nil, e
		}
	}
	b.ring = ring
	key, e := b.run("kms", "keys", "list", "--keyring="+ring, "--location="+location, "--filter=labels.tackler-role=state-0-bootstrap", "--format=value(name.basename())")
	if e == nil {
		key, e = one("state key", key)
	}
	if e != nil {
		return nil, e
	}
	if key == "" {
		key = "t49-" + b.random()
		_, e = b.run("kms", "keys", "create", key, "--keyring="+ring, "--location="+location, "--purpose=encryption",
			"--protection-level=software", "--labels=tackler-role=state-0-bootstrap")
		if e != nil {
			return nil, e
		}
	}
	b.say("  key ring %s, key %s", ring, key)

	name, e := b.run("storage", "buckets", "list", "--project="+c.Project, "--filter=labels.tackler-role=state", "--format=value(name)")
	if e == nil {
		name, e = one("state bucket", name)
	}
	if e != nil {
		return nil, e
	}
	if name == "" {
		name = "t49-tackler-state-" + b.random()
		_, e = b.run("storage", "buckets", "create", "gs://"+name, "--location="+location, "--uniform-bucket-level-access", "--public-access-prevention")
		if e != nil {
			return nil, e
		}
	}
	b.bucket = name
	bucket := "gs://" + name
	b.say("== State bucket %s", bucket)
	_, e = b.run("storage", "buckets", "update", bucket, "--versioning", "--update-labels=tackler-role=state")
	step(e)
	// A new bucket lets the project's viewers read every object (projectViewer: legacy reader
	// roles), which would let any -ro account read every root's state. Only the per-prefix
	// grants below and root 0's may.
	// The policy is read as JSON and checked here: `gcloud storage buckets get-iam-policy` takes
	// no --filter.
	policy, e := b.run("storage", "buckets", "get-iam-policy", bucket, "--format=json")
	step(e)
	for _, role := range []string{"roles/storage.legacyObjectReader", "roles/storage.legacyBucketReader"} {
		has, e := hasBinding(policy, role, "projectViewer:"+c.Project)
		if e == nil && has {
			// --condition=None: the policy holds conditional grants (below) on any re-run, and gcloud
			// won't remove an unconditional binding from it without asking, which it can't here.
			_, e = b.run("storage", "buckets", "remove-iam-policy-binding", bucket, "--member=projectViewer:"+c.Project, "--role="+role, "--condition=None")
		}
		step(e)
	}
	// Root 2 reads unit folders from here; root 1 rewrites it on its first apply.
	if _, e := b.run("storage", "objects", "describe", bucket+"/outputs/1-resman.json"); e != nil {
		_, e = b.g(`{"units":{}}`, "storage", "cp", "-", bucket+"/outputs/1-resman.json", "--content-type=application/json")
		step(e)
	}
	if err != nil {
		return nil, err
	}

	b.say("== Folders")
	units, e := b.folder("units", true)
	if e != nil {
		return nil, e
	}
	foundation, e := b.folder("foundation", false)
	if e != nil {
		return nil, e
	}

	b.say("== Root 0's service accounts (no keys)")
	for _, mode := range []string{"ro", "rw"} {
		step(b.ensure(
			[]string{"iam", "service-accounts", "describe", b.sa(mode)},
			[]string{"iam", "service-accounts", "create", "tackler-bootstrap-" + mode, "--display-name=Tackler bootstrap (" + mode + ")"}))
	}
	for mode, env := range map[string]string{"ro": "plan", "rw": "apply"} {
		_, e = b.run("iam", "service-accounts", "add-iam-policy-binding", b.sa(mode), "--member="+b.env(env), "--role=roles/iam.serviceAccountTokenCreator")
		step(e)
	}
	b.say("  plan may act as tackler-bootstrap-ro, apply as tackler-bootstrap-rw")
	// The workflow finds keys by label, so plan and apply may list the ring (no key material).
	for _, env := range []string{"plan", "apply"} {
		_, e = b.run("kms", "keyrings", "add-iam-policy-binding", b.ring, "--location="+location, "--member="+b.env(env), "--role=roles/cloudkms.viewer")
		step(e)
	}
	for _, mode := range []string{"ro", "rw"} {
		_, e = b.run("kms", "keys", "add-iam-policy-binding", key, "--keyring="+b.ring, "--location="+location,
			"--member=serviceAccount:"+b.sa(mode), "--role=roles/cloudkms.cryptoKeyEncrypterDecrypter")
		step(e)
	}
	cond := fmt.Sprintf(`resource.type == "storage.googleapis.com/Bucket" || resource.name.startsWith("projects/_/buckets/%s/objects/0-bootstrap/")`, b.bucket)
	for mode, role := range map[string]string{"ro": "roles/storage.objectViewer", "rw": "roles/storage.objectUser"} {
		_, e = b.run("storage", "buckets", "add-iam-policy-binding", bucket, "--member=serviceAccount:"+b.sa(mode),
			"--role="+role, "--condition=title=0-bootstrap only,expression="+cond)
		step(e)
	}
	b.say("  their state: key %s, prefix 0-bootstrap/", key)

	grant := func(kind, target, mode string, roles []string) {
		for _, r := range roles {
			args := []string{kind, "add-iam-policy-binding", target, "--member=serviceAccount:" + b.sa(mode), "--role=" + r}
			switch kind {
			case "projects", "organizations":
				args = append(args, "--condition=None")
			case "billing":
				args = []string{"billing", "accounts", "add-iam-policy-binding", target, "--member=serviceAccount:" + b.sa(mode), "--role=" + r}
			}
			_, e := b.run(args...)
			step(e)
		}
	}
	grant("projects", c.Project, "ro", seedRO)
	grant("projects", c.Project, "rw", seedRW)
	grant("organizations", c.Org, "ro", orgRO)
	grant("organizations", c.Org, "rw", orgRW)
	grant("billing", c.Billing, "ro", billingRO)
	grant("billing", c.Billing, "rw", billingRW)
	b.say("  roles for root 0 on %s, the organization and the billing account", c.Project)
	if err != nil {
		return nil, err
	}

	b.say("== Org policies (last, so nothing above is blocked by them)")
	me, e := b.run("config", "get-value", "account")
	if e != nil {
		return nil, e
	}
	// Granted only for this step, and taken away again unless the operator had it already.
	orgPolicy, e := b.run("organizations", "get-iam-policy", c.Org, "--format=json")
	if e != nil {
		return nil, e
	}
	had, e := hasBinding(orgPolicy, "roles/orgpolicy.policyAdmin", "user:"+me)
	if e != nil {
		return nil, e
	}
	if !had {
		_, e = b.run("organizations", "add-iam-policy-binding", c.Org, "--member=user:"+me, "--role=roles/orgpolicy.policyAdmin", "--condition=None")
		step(e)
		defer func() {
			if _, e := b.run("organizations", "remove-iam-policy-binding", c.Org, "--member=user:"+me, "--role=roles/orgpolicy.policyAdmin", "--condition=None"); e != nil && err == nil {
				err = e
			}
		}()
	}
	for _, p := range []string{
		fmt.Sprintf("name: organizations/%s/policies/iam.disableServiceAccountKeyCreation\nspec:\n  rules:\n    - enforce: true\n", c.Org),
		fmt.Sprintf("name: organizations/%s/policies/gcp.resourceLocations\nspec:\n  rules:\n    - values:\n        allowedValues:\n          - in:eu-locations\n", c.Org),
	} {
		path, e := writeTemp(p)
		if e == nil {
			_, e = b.run("org-policies", "set-policy", path)
			_ = os.Remove(path)
		}
		step(e)
	}
	b.say("  no service-account keys; resources only in EU locations")
	if err != nil {
		return nil, err
	}

	return [][2]string{
		{"GCP_WIF_PROVIDER", b.pool + "/providers/tackler"},
		{"GCP_KMS_KEYRING", fmt.Sprintf("projects/%s/locations/%s/keyRings/%s", c.Project, location, b.ring)},
		{"GCP_SEED_PROJECT", c.Project},
		{"GCP_STATE_BUCKET", b.bucket},
		{"GCP_ORG_ID", c.Org},
		{"GCP_BILLING_ACCOUNT", c.Billing},
		{"GCP_FOUNDATION_FOLDER", foundation},
		{"GCP_UNITS_FOLDER", units},
	}, nil
}

// hasBinding reports whether an IAM policy (gcloud's --format=json) grants role to member without
// a condition.
func hasBinding(policyJSON, role, member string) (bool, error) {
	var p struct {
		Bindings []struct {
			Role      string          `json:"role"`
			Members   []string        `json:"members"`
			Condition json.RawMessage `json:"condition"`
		} `json:"bindings"`
	}
	if err := json.Unmarshal([]byte(policyJSON), &p); err != nil {
		return false, fmt.Errorf("reading an IAM policy: %w", err)
	}
	for _, bd := range p.Bindings {
		if bd.Role != role || len(bd.Condition) > 0 {
			continue
		}
		for _, m := range bd.Members {
			if m == member {
				return true, nil
			}
		}
	}
	return false, nil
}

func writeTemp(content string) (string, error) {
	f, err := os.CreateTemp("", "policy-*.yaml")
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return f.Name(), err
}

// folder returns the ID of a top-level folder, creating it if allowed.
func (b *bootstrap) folder(name string, create bool) (string, error) {
	id, err := b.run("resource-manager", "folders", "list", "--organization="+b.c.Org, "--filter=displayName="+name, "--format=value(name)")
	if err != nil {
		return "", err
	}
	if id, err = one("folder named "+name, id); err != nil {
		return "", err
	}
	if id == "" && create {
		id, err = b.run("resource-manager", "folders", "create", "--display-name="+name, "--organization="+b.c.Org, "--format=value(name)")
		if err != nil {
			return "", err
		}
	}
	if id == "" {
		return "", fmt.Errorf("no folder %s: make it first (docs/bootstrap.md, step 4)", name)
	}
	b.say("  %s: %s", name, id)
	return strings.TrimPrefix(id, "folders/"), nil
}

func main() {
	c, err := configFromEnv(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	b := &bootstrap{c: c, g: realGcloud, out: os.Stdout, random: randomSuffix}
	vars, err := b.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Stopped:", err)
		fmt.Fprintln(os.Stderr, "Fix the cause and run it again; what exists is kept.")
		os.Exit(1)
	}
	fmt.Println("\nDone. In GitHub: tunnel49/tackler → Settings → Secrets and variables → Actions →")
	fmt.Println("Variables → New repository variable, once for each line (none is secret):")
	fmt.Println()
	for _, v := range vars {
		fmt.Printf("  %-22s %s\n", v[0], v[1])
	}
	fmt.Println("\nThen run Setup · Plan and apply up to root 0-bootstrap (docs/bootstrap.md, step 7).")
}
