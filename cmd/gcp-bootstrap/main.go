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
// Declarative: the end state is written out below as data (the lists of roles, APIs, settings,
// bindings and org policies). Each run reads what exists, compares it with that, and changes
// only the differences, printing each one (+ create, ~ update, - remove). A run on a converged
// organization changes nothing and says so. PLAN=1 only reads and prints what a run would change.
// It manages only what it names: other bindings and resources are left alone. Tested in
// tests/behaviour/gcp-bootstrap against a fake gcloud.
//
// The end state:
//   - APIs enabled in the seed project
//   - Workload Identity pool `github` / provider `tackler`: GitHub OIDC tokens from
//     tunnel49/tackler on main only. Roles go to that repository's GitHub environments
//     (attribute.repo_env: plan), or to the approver's own manual run of apply.yaml
//     (attribute.approved: apply), never to a key. Root 0 then also pins the repository's ID. A deleted
//     pool or provider (within 30 days) is undeleted, and changed settings are set back.
//   - a KMS key ring (europe-north1) with root 0's state key. Both can never be deleted or
//     renamed, so their names are opaque (t49-<random>); the key's label tackler-role says
//     what it is for. A run again finds them: the one ring in the project, the key by label.
//   - the state bucket t49-tackler-state-<random> (versioned, uniform access, no public access,
//     label tackler-role=state; found again by that label) and its outputs/1-resman.json,
//     without the default bindings that let every project viewer read it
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
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"time"
)

const location = "europe-north1"

// The roles root 0's service accounts need, the same as config/gcp/org.yaml → roots. Root 0 grants
// every other root's roles itself.
var (
	seedRO    = []string{"roles/viewer", "roles/storage.bucketViewer", "roles/cloudkms.viewer", "roles/iam.workloadIdentityPoolViewer", "roles/secretmanager.viewer", "roles/iam.securityReviewer"}
	seedRW    = []string{"roles/cloudkms.admin", "roles/iam.workloadIdentityPoolAdmin", "roles/iam.serviceAccountAdmin", "roles/secretmanager.admin", "roles/iam.roleAdmin", "roles/storage.admin", "roles/serviceusage.serviceUsageAdmin"}
	orgRO     = []string{"roles/browser", "roles/iam.securityReviewer", "roles/orgpolicy.policyViewer", "roles/logging.viewer", "roles/essentialcontacts.viewer", "roles/bigquery.metadataViewer"}
	orgRW     = []string{"roles/resourcemanager.organizationAdmin", "roles/resourcemanager.folderAdmin", "roles/resourcemanager.projectCreator", "roles/orgpolicy.policyAdmin", "roles/logging.admin", "roles/essentialcontacts.admin", "roles/bigquery.admin", "roles/serviceusage.serviceUsageAdmin"}
	billingRO = []string{"roles/billing.viewer"}
	billingRW = []string{"roles/billing.admin"}
	apis      = []string{"cloudkms.googleapis.com", "iam.googleapis.com", "iamcredentials.googleapis.com", "sts.googleapis.com", "secretmanager.googleapis.com", "cloudresourcemanager.googleapis.com", "cloudbilling.googleapis.com", "orgpolicy.googleapis.com", "serviceusage.googleapis.com", "storage.googleapis.com", "logging.googleapis.com", "essentialcontacts.googleapis.com"}
)

// The identity provider's settings, the same as tofu/0-bootstrap/seed.tf (which adds the
// repository ID).
const issuer = "https://token.actions.githubusercontent.com"

var attributeMapping = [][2]string{
	{"google.subject", "assertion.sub"},
	{"attribute.repository", "assertion.repository"},
	{"attribute.environment", "assertion.environment"},
	{"attribute.ref", "assertion.ref"},
	{"attribute.repo_env", "assertion.repository + ':' + assertion.environment"},
	{"attribute.approved", "assertion.event_name == 'workflow_dispatch' && assertion.actor_id == '" + approverID + "'" +
		" && assertion.run_attempt == '1'" +
		" && assertion.workflow_ref == assertion.repository + '/.github/workflows/' + assertion.environment + '.yaml@refs/heads/main'" +
		" && assertion.job_workflow_ref == assertion.workflow_ref" +
		" ? assertion.repository + ':' + assertion.environment : 'none'"},
}

// The approver: the one GitHub user (by ID) whose own manual run of apply.yaml Google lets act
// as the -rw service accounts. GitHub's environment reviewers need GitHub Enterprise for a
// private repository, so the run itself is the approval, checked by Google on GitHub's signed
// token (attribute.approved above; the same as config/gcp/org.yaml, approver_github_id).
const approverID = "97741965"

// ownerID is the numeric ID of the organization tunnel49 (github.repository_owner_id), pinned
// in the provider's condition so the repository moved to another owner isn't trusted. Root 0
// pins the repository's own ID too.
const ownerID = "4225280"

// The state bucket's settings, as `gcloud storage buckets describe --format=json` shows them.
type bucketSettings struct {
	Versioning    bool              `json:"versioning_enabled"`
	Uniform       bool              `json:"uniform_bucket_level_access"`
	PublicPrevent string            `json:"public_access_prevention"`
	Labels        map[string]string `json:"labels"`
}

// gcloud runs one gcloud command. A non-zero exit is reported as an error.
type gcloud func(stdin string, args ...string) (string, error)

func realGcloud(project string) gcloud {
	return func(stdin string, args ...string) (string, error) {
		cmd := exec.Command("gcloud", args...)
		// The project for this program's commands only; the operator's own gcloud config is left alone.
		cmd.Env = append(os.Environ(), "CLOUDSDK_CORE_PROJECT="+project)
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
}

type config struct {
	Project, Org, Billing, Repo string
	Plan                        bool
}

func configFromEnv(get func(string) string) (config, error) {
	c := config{Project: get("PROJECT"), Org: get("ORG"), Billing: get("BILLING"), Repo: get("REPO"), Plan: get("PLAN") == "1"}
	var missing []string
	if c.Project == "" {
		missing = append(missing, "PROJECT (the seed project ID)")
	}
	if c.Org == "" {
		missing = append(missing, "ORG (the organization ID)")
	}
	if c.Billing == "" {
		missing = append(missing, "BILLING (the billing account ID)")
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("set first: %s; docs/bootstrap.md step 5 reads them with gcloud", strings.Join(missing, ", "))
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
	wait   time.Duration // between reads of something just made

	changes int
	isNew   map[string]bool // made in this run (or, in a plan, would be): nothing to read yet

	pool, ring, key, bucket, units, foundation string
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

// read runs a command that changes nothing.
func (b *bootstrap) read(args ...string) (string, error) { return b.g("", args...) }

// describe reads one resource as JSON. A resource that doesn't exist is ("", false, nil); any
// other failure (no permission, say) is an error, so nothing is created on a guess.
func (b *bootstrap) describe(args ...string) (string, bool, error) {
	out, err := b.read(append(args, "--format=json")...)
	switch {
	case err == nil && out == "":
		return "{}", true, nil
	case err == nil:
		return out, true, nil
	case notFound(err):
		return "", false, nil
	}
	return "", false, err
}

func notFound(err error) bool {
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "not_found") || strings.Contains(s, "not found")
}

// change makes one change and prints it; in a plan it only prints it.
func (b *bootstrap) change(sign, what, stdin string, args ...string) (string, error) {
	b.changes++
	b.say("  %s %s", sign, what)
	if b.c.Plan {
		return "", nil
	}
	return b.g(stdin, args...)
}

// create makes a resource named id and remembers it is new.
func (b *bootstrap) create(id, what string, args ...string) error {
	b.isNew[id] = true
	_, err := b.change("+", what, "", args...)
	return err
}

func (b *bootstrap) sa(mode string) string {
	return fmt.Sprintf("tackler-bootstrap-%s@%s.iam.gserviceaccount.com", mode, b.c.Project)
}

// env is every run of a GitHub environment on main; approved only the approver's own manual run
// of the workflow of that name (attribute.approved).
func (b *bootstrap) env(name string) string {
	return fmt.Sprintf("principalSet://iam.googleapis.com/%s/attribute.repo_env/%s:%s", b.pool, b.c.Repo, name)
}

func (b *bootstrap) approved(name string) string {
	return fmt.Sprintf("principalSet://iam.googleapis.com/%s/attribute.approved/%s:%s", b.pool, b.c.Repo, name)
}

func (b *bootstrap) Run() ([][2]string, error) {
	c := b.c
	b.isNew = map[string]bool{}
	num, err := b.read("projects", "describe", c.Project, "--format=value(projectNumber)")
	if err != nil {
		return nil, err
	}
	b.pool = fmt.Sprintf("projects/%s/locations/global/workloadIdentityPools/github", num)

	for _, step := range []struct {
		title string
		run   func() error
	}{
		{"APIs", b.apis},
		{"Workload Identity: pool github, provider tackler (only " + c.Repo + ", only main)", b.identity},
		{"KMS key ring and root 0's state key (" + location + ")", b.kms},
		{"State bucket", b.stateBucket},
		{"Folders", b.folders},
		{"Root 0's service accounts (no keys)", b.serviceAccounts},
		{"Roles", b.roles},
		{"Org policies (last, so nothing above is blocked by them)", b.orgPolicies},
	} {
		b.say("== %s", step.title)
		if err := step.run(); err != nil {
			return nil, err
		}
	}
	return [][2]string{
		{"GCP_WIF_PROVIDER", b.pool + "/providers/tackler"},
		{"GCP_KMS_KEYRING", fmt.Sprintf("projects/%s/locations/%s/keyRings/%s", c.Project, location, b.ring)},
		{"GCP_SEED_PROJECT", c.Project},
		{"GCP_STATE_BUCKET", b.bucket},
		{"GCP_ORG_ID", c.Org},
		{"GCP_BILLING_ACCOUNT", c.Billing},
		{"GCP_FOUNDATION_FOLDER", b.foundation},
		{"GCP_UNITS_FOLDER", b.units},
	}, nil
}

func (b *bootstrap) apis() error {
	out, err := b.read("services", "list", "--enabled", "--format=value(config.name)")
	if err != nil {
		return err
	}
	var missing []string
	for _, a := range apis {
		if !slices.Contains(strings.Fields(out), a) {
			missing = append(missing, a)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	_, err = b.change("+", "enable "+strings.Join(missing, ", "), "", append([]string{"services", "enable"}, missing...)...)
	return err
}

// identity converges the pool and the provider: created if missing, undeleted if deleted, and
// the provider's settings set back if they differ.
func (b *bootstrap) identity() error {
	pool := []string{"iam", "workload-identity-pools"}
	at := []string{"--location=global"}
	out, ok, err := b.describe(append(append(pool, "describe", "github"), at...)...)
	if err != nil {
		return err
	}
	var p struct{ State string }
	switch {
	case !ok:
		if err := b.create("pool", "pool github", append(append(pool, "create", "github"), append(at, "--display-name=GitHub Actions")...)...); err != nil {
			return err
		}
	case json.Unmarshal([]byte(out), &p) != nil:
		return fmt.Errorf("reading pool github: %s", out)
	case p.State == "DELETED":
		if _, err := b.change("~", "undelete pool github", "", append(append(pool, "undelete", "github"), at...)...); err != nil {
			return err
		}
	}

	prov := append(pool, "providers")
	at = []string{"--location=global", "--workload-identity-pool=github"}
	var pairs []string
	want := map[string]string{}
	for _, m := range attributeMapping {
		pairs = append(pairs, m[0]+"="+m[1])
		want[m[0]] = m[1]
	}
	cond := fmt.Sprintf("assertion.repository == '%s' && assertion.repository_owner_id == '%s' && assertion.ref == 'refs/heads/main'", b.c.Repo, ownerID)
	settings := []string{"--display-name=tackler", "--issuer-uri=" + issuer,
		"--attribute-mapping=" + strings.Join(pairs, ","), "--attribute-condition=" + cond}

	if !b.isNew["pool"] {
		out, ok, err = b.describe(append(append(prov, "describe", "tackler"), at...)...)
		if err != nil {
			return err
		}
	}
	if b.isNew["pool"] || !ok {
		return b.create("provider", "provider tackler", append(append(append(prov, "create-oidc", "tackler"), at...), settings...)...)
	}
	var cur struct {
		State              string
		DisplayName        string
		AttributeMapping   map[string]string
		AttributeCondition string
		OIDC               struct {
			IssuerURI string `json:"issuerUri"`
		} `json:"oidc"`
	}
	if err := json.Unmarshal([]byte(out), &cur); err != nil {
		return fmt.Errorf("reading provider tackler: %w", err)
	}
	if cur.State == "DELETED" {
		if _, err := b.change("~", "undelete provider tackler", "", append(append(prov, "undelete", "tackler"), at...)...); err != nil {
			return err
		}
	}
	var differ []string
	if cur.DisplayName != "tackler" {
		differ = append(differ, "display name")
	}
	if cur.OIDC.IssuerURI != issuer {
		differ = append(differ, "issuer")
	}
	if !reflect.DeepEqual(cur.AttributeMapping, want) {
		differ = append(differ, "attribute mapping")
	}
	if cur.AttributeCondition != cond {
		differ = append(differ, "attribute condition")
	}
	if len(differ) == 0 {
		return nil
	}
	_, err = b.change("~", "provider tackler: set back "+strings.Join(differ, ", "), "",
		append(append(append(prov, "update-oidc", "tackler"), at...), settings...)...)
	return err
}

func (b *bootstrap) kms() error {
	out, err := b.read("kms", "keyrings", "list", "--location="+location, "--format=value(name.basename())")
	if err != nil {
		return err
	}
	if b.ring, err = one("key ring", out); err != nil {
		return err
	}
	if b.ring == "" {
		b.ring = "t49-" + b.random()
		if err := b.create(b.ring, "key ring "+b.ring, "kms", "keyrings", "create", b.ring, "--location="+location); err != nil {
			return err
		}
	}
	if !b.isNew[b.ring] {
		out, err = b.read("kms", "keys", "list", "--keyring="+b.ring, "--location="+location, "--filter=labels.tackler-role=state-0-bootstrap", "--format=value(name.basename())")
		if err != nil {
			return err
		}
		if b.key, err = one("state key", out); err != nil {
			return err
		}
	}
	if b.key == "" {
		b.key = "t49-" + b.random()
		return b.create(b.key, "state key "+b.key+" (label tackler-role=state-0-bootstrap)", "kms", "keys", "create", b.key, "--keyring="+b.ring,
			"--location="+location, "--purpose=encryption", "--protection-level=software", "--labels=tackler-role=state-0-bootstrap")
	}
	return nil
}

func (b *bootstrap) stateBucket() error {
	out, err := b.read("storage", "buckets", "list", "--project="+b.c.Project, "--filter=labels.tackler-role=state", "--format=value(name)")
	if err != nil {
		return err
	}
	if b.bucket, err = one("state bucket", out); err != nil {
		return err
	}
	if b.bucket == "" {
		b.bucket = "t49-tackler-state-" + b.random()
		if err := b.create(b.bucket, "bucket gs://"+b.bucket, "storage", "buckets", "create", "gs://"+b.bucket,
			"--location="+location, "--uniform-bucket-level-access", "--public-access-prevention"); err != nil {
			return err
		}
	}
	url := "gs://" + b.bucket
	cur := bucketSettings{Uniform: true, PublicPrevent: "enforced"} // as a plan's new bucket would be made
	if !b.isNew[b.bucket] || !b.c.Plan {
		cur = bucketSettings{}
		out, ok, err := b.describe("storage", "buckets", "describe", url)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("bucket %s was listed but can't be read", url)
		}
		if err := json.Unmarshal([]byte(out), &cur); err != nil {
			return fmt.Errorf("reading bucket %s: %w", url, err)
		}
	}
	var flags, differ []string
	if !cur.Versioning {
		flags, differ = append(flags, "--versioning"), append(differ, "versioning")
	}
	if !cur.Uniform {
		flags, differ = append(flags, "--uniform-bucket-level-access"), append(differ, "uniform access")
	}
	if cur.PublicPrevent != "enforced" {
		flags, differ = append(flags, "--public-access-prevention"), append(differ, "no public access")
	}
	if cur.Labels["tackler-role"] != "state" {
		flags, differ = append(flags, "--update-labels=tackler-role=state"), append(differ, "label tackler-role=state")
	}
	if len(flags) > 0 {
		if _, err := b.change("~", "bucket "+url+": "+strings.Join(differ, ", "), "", append([]string{"storage", "buckets", "update", url}, flags...)...); err != nil {
			return err
		}
	}
	// Root 2 reads unit folders from here; root 1 rewrites it on its first apply, so only its
	// existence is managed here.
	obj := url + "/outputs/1-resman.json"
	if !b.isNew[b.bucket] {
		_, ok, err := b.describe("storage", "objects", "describe", obj)
		if err != nil || ok {
			return err
		}
	}
	_, err = b.change("+", obj, `{"units":{}}`, "storage", "cp", "-", obj, "--content-type=application/json")
	return err
}

// folders finds the two top-level folders: `units` is created if missing, `foundation` must exist.
func (b *bootstrap) folders() (err error) {
	if b.units, err = b.folder("units", true); err != nil {
		return err
	}
	b.foundation, err = b.folder("foundation", false)
	return err
}

// folder returns the ID of a top-level folder, creating it if allowed.
func (b *bootstrap) folder(name string, create bool) (string, error) {
	out, err := b.read("resource-manager", "folders", "list", "--organization="+b.c.Org, "--filter=displayName="+name, "--format=value(name)")
	if err != nil {
		return "", err
	}
	id, err := one("folder named "+name, out)
	if err != nil {
		return "", err
	}
	if id == "" && create {
		id, err = b.change("+", "folder "+name, "", "resource-manager", "folders", "create", "--display-name="+name, "--organization="+b.c.Org, "--format=value(name)")
		if err != nil {
			return "", err
		}
		if b.c.Plan {
			id = "(new)"
		}
	}
	if id == "" {
		return "", fmt.Errorf("no folder %s: make it first (docs/bootstrap.md, step 4)", name)
	}
	return strings.TrimPrefix(id, "folders/"), nil
}

func (b *bootstrap) serviceAccounts() error {
	for _, mode := range []string{"ro", "rw"} {
		_, ok, err := b.describe("iam", "service-accounts", "describe", b.sa(mode))
		if err != nil {
			return err
		}
		if !ok {
			if err := b.create(b.sa(mode), "service account tackler-bootstrap-"+mode,
				"iam", "service-accounts", "create", "tackler-bootstrap-"+mode, "--display-name=Tackler bootstrap ("+mode+")"); err != nil {
				return err
			}
		}
	}
	return nil
}

// A binding in an IAM policy. Condition nil means none.
type binding struct {
	Member, Role string
	Condition    *condition
}

type condition struct {
	Title      string `json:"title"`
	Expression string `json:"expression"`
}

// iamTarget is one resource's IAM policy: the bindings that must be in it and the ones that must
// not. Bindings it doesn't name are left alone.
type iamTarget struct {
	cmd     []string // gcloud's command group, e.g. kms keys
	id      string
	flags   []string // after the id, e.g. --keyring
	none    bool     // pass --condition=None for unconditional bindings (gcloud asks otherwise once the policy holds a condition)
	present []binding
	absent  []binding
}

func grants(member string, roles ...string) []binding {
	var bs []binding
	for _, r := range roles {
		bs = append(bs, binding{Member: member, Role: r})
	}
	return bs
}

// policies is root 0's access, as data.
func (b *bootstrap) policies() []iamTarget {
	c := b.c
	ro, rw := "serviceAccount:"+b.sa("ro"), "serviceAccount:"+b.sa("rw")
	state := &condition{"0-bootstrap only", fmt.Sprintf(`resource.type == "storage.googleapis.com/Bucket" || resource.name.startsWith("projects/_/buckets/%s/objects/0-bootstrap/")`, b.bucket)}
	// OpenTofu's gcs backend writes an empty state, under a lock, when a root has none yet, even
	// for a plan. So -ro may create the state object (not replace it: that needs delete too) and
	// use the lock object; nothing else under the prefix (tofu/0-bootstrap/access.tf, first_state).
	firstState := &condition{"0-bootstrap first state", fmt.Sprintf(`resource.name == "projects/_/buckets/%s/objects/0-bootstrap/default.tfstate"`, b.bucket)}
	lock := &condition{"0-bootstrap lock", fmt.Sprintf(`resource.name == "projects/_/buckets/%s/objects/0-bootstrap/default.tflock"`, b.bucket)}
	return []iamTarget{
		// Plan may act as -ro, apply as -rw.
		{cmd: []string{"iam", "service-accounts"}, id: b.sa("ro"), present: grants(b.env("plan"), "roles/iam.serviceAccountTokenCreator")},
		// The grant to every run of environment apply was the approval gate's while GitHub's
		// reviewers held it; it is taken away.
		{cmd: []string{"iam", "service-accounts"}, id: b.sa("rw"), present: grants(b.approved("apply"), "roles/iam.serviceAccountTokenCreator"),
			absent: grants(b.env("apply"), "roles/iam.serviceAccountTokenCreator")},
		// The workflow finds keys by label, so plan and apply may list the ring (no key material).
		{cmd: []string{"kms", "keyrings"}, id: b.ring, flags: []string{"--location=" + location},
			present: append(grants(b.env("plan"), "roles/cloudkms.viewer"), grants(b.approved("apply"), "roles/cloudkms.viewer")...),
			absent:  grants(b.env("apply"), "roles/cloudkms.viewer")},
		{cmd: []string{"kms", "keys"}, id: b.key, flags: []string{"--keyring=" + b.ring, "--location=" + location},
			present: append(grants(ro, "roles/cloudkms.cryptoKeyEncrypterDecrypter"), grants(rw, "roles/cloudkms.cryptoKeyEncrypterDecrypter")...)},
		// A new bucket lets the project's viewers read every object (legacy reader roles), which
		// would let any -ro account read every root's state. Only the per-prefix grants may.
		{cmd: []string{"storage", "buckets"}, id: "gs://" + b.bucket, none: true,
			present: []binding{{ro, "roles/storage.objectViewer", state}, {ro, "roles/storage.objectCreator", firstState}, {ro, "roles/storage.objectUser", lock}, {rw, "roles/storage.objectUser", state}},
			absent:  grants("projectViewer:"+c.Project, "roles/storage.legacyObjectReader", "roles/storage.legacyBucketReader")},
		{cmd: []string{"projects"}, id: c.Project, none: true, present: append(grants(ro, seedRO...), grants(rw, seedRW...)...)},
		{cmd: []string{"organizations"}, id: c.Org, none: true, present: append(grants(ro, orgRO...), grants(rw, orgRW...)...)},
		{cmd: []string{"billing", "accounts"}, id: c.Billing, present: append(grants(ro, billingRO...), grants(rw, billingRW...)...)},
	}
}

func (b *bootstrap) roles() error {
	for _, t := range b.policies() {
		if err := b.converge(t); err != nil {
			return err
		}
	}
	return nil
}

// converge reads one policy and adds and removes only the bindings that differ.
func (b *bootstrap) converge(t iamTarget) error {
	var p policy
	isNew := b.isNew[t.id] || b.isNew[strings.TrimPrefix(t.id, "gs://")]
	if !(b.c.Plan && isNew) {
		out, err := b.read(slices.Concat(t.cmd, []string{"get-iam-policy", t.id}, t.flags, []string{"--format=json"})...)
		// Something made a moment ago can take a few seconds to be found (service accounts do).
		for try := 1; err != nil && isNew && notFound(err) && try < 6; try++ {
			time.Sleep(b.wait)
			out, err = b.read(slices.Concat(t.cmd, []string{"get-iam-policy", t.id}, t.flags, []string{"--format=json"})...)
		}
		if err != nil {
			return err
		}
		if out == "" {
			out = "{}"
		}
		if err := json.Unmarshal([]byte(out), &p); err != nil {
			return fmt.Errorf("reading the IAM policy of %s: %w", t.id, err)
		}
	}
	edit := func(verb, sign string, bd binding) error {
		args := slices.Concat(t.cmd, []string{verb, t.id}, t.flags, []string{"--member=" + bd.Member, "--role=" + bd.Role})
		show := fmt.Sprintf("%s on %s: %s", bd.Role, t.id, bd.Member)
		switch {
		case bd.Condition != nil:
			args = append(args, "--condition=title="+bd.Condition.Title+",expression="+bd.Condition.Expression)
			show += " (" + bd.Condition.Title + ")"
		case t.none:
			args = append(args, "--condition=None")
		}
		_, err := b.change(sign, show, "", args...)
		return err
	}
	for _, bd := range t.present {
		if !p.has(bd) {
			if err := edit("add-iam-policy-binding", "+", bd); err != nil {
				return err
			}
		}
	}
	for _, bd := range t.absent {
		if p.has(bd) {
			if err := edit("remove-iam-policy-binding", "-", bd); err != nil {
				return err
			}
		}
	}
	return nil
}

// policy is an IAM policy as gcloud's --format=json shows it.
type policy struct {
	Bindings []struct {
		Role      string     `json:"role"`
		Members   []string   `json:"members"`
		Condition *condition `json:"condition"`
	} `json:"bindings"`
}

// has reports whether the policy grants bd, with the same condition (or none).
func (p policy) has(bd binding) bool {
	for _, x := range p.Bindings {
		same := (x.Condition == nil) == (bd.Condition == nil)
		if same && x.Condition != nil {
			same = *x.Condition == *bd.Condition
		}
		if x.Role == bd.Role && same && slices.Contains(x.Members, bd.Member) {
			return true
		}
	}
	return false
}

// orgPolicies sets the org policies whose rules differ. The operator holds Org Policy
// Administrator only while it does, unless they had it already.
func (b *bootstrap) orgPolicies() (err error) {
	want := []struct {
		constraint, rules string
	}{
		{"iam.disableServiceAccountKeyCreation", `[{"enforce":true}]`},
		{"gcp.resourceLocations", `[{"values":{"allowedValues":["in:eu-locations"]}}]`},
	}
	var differ []string
	var files []string
	for _, w := range want {
		out, ok, err := b.describe("org-policies", "describe", w.constraint, "--organization="+b.c.Org)
		if err != nil {
			return err
		}
		var cur struct {
			Spec struct{ Rules json.RawMessage } `json:"spec"`
		}
		if ok {
			if err := json.Unmarshal([]byte(out), &cur); err != nil {
				return fmt.Errorf("reading org policy %s: %w", w.constraint, err)
			}
		}
		if ok && sameJSON(cur.Spec.Rules, w.rules) {
			continue
		}
		differ = append(differ, w.constraint)
		files = append(files, fmt.Sprintf(`{"name":"organizations/%s/policies/%s","spec":{"rules":%s}}`, b.c.Org, w.constraint, w.rules))
	}
	if len(differ) == 0 {
		return nil
	}
	if !b.c.Plan {
		me, err := b.read("config", "get-value", "account")
		if err != nil {
			return err
		}
		out, err := b.read("organizations", "get-iam-policy", b.c.Org, "--format=json")
		if err != nil {
			return err
		}
		var p policy
		if err := json.Unmarshal([]byte(out), &p); err != nil {
			return fmt.Errorf("reading the organization's IAM policy: %w", err)
		}
		admin := binding{Member: "user:" + me, Role: "roles/orgpolicy.policyAdmin"}
		if !p.has(admin) {
			b.say("  (you hold Org Policy Administrator for this step only)")
			if _, err := b.g("", "organizations", "add-iam-policy-binding", b.c.Org, "--member="+admin.Member, "--role="+admin.Role, "--condition=None"); err != nil {
				return err
			}
			defer func() {
				if _, e := b.g("", "organizations", "remove-iam-policy-binding", b.c.Org, "--member="+admin.Member, "--role="+admin.Role, "--condition=None"); e != nil && err == nil {
					err = e
				}
			}()
		}
	}
	for i, f := range files {
		path, err := writeTemp(f)
		if err != nil {
			return err
		}
		_, err = b.change("~", "org policy "+differ[i], "", "org-policies", "set-policy", path)
		_ = os.Remove(path)
		if err != nil {
			return err
		}
	}
	return nil
}

func sameJSON(a json.RawMessage, b string) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal([]byte(b), &y) == nil && reflect.DeepEqual(x, y)
}

func writeTemp(content string) (string, error) {
	f, err := os.CreateTemp("", "policy-*.json")
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return f.Name(), err
}

func main() {
	c, err := configFromEnv(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	b := &bootstrap{c: c, g: realGcloud(c.Project), out: os.Stdout, random: randomSuffix, wait: 3 * time.Second}
	if c.Plan {
		b.random = func() string { return "<new>" }
		fmt.Println("PLAN=1: reading only; nothing will be changed.")
	}
	vars, err := b.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Stopped:", err)
		fmt.Fprintln(os.Stderr, "Fix the cause and run it again; it picks up from what exists.")
		os.Exit(1)
	}
	switch {
	case c.Plan && b.changes == 0:
		fmt.Println("\nNo changes: everything already matches.")
		return
	case c.Plan:
		fmt.Printf("\n%d changes to make. Run it again without PLAN=1 to make them.\n", b.changes)
		return
	case b.changes == 0:
		fmt.Println("\nNo changes: everything already matches.")
	default:
		fmt.Printf("\n%d changes made.\n", b.changes)
	}
	fmt.Println("\nIn GitHub: tunnel49/tackler → Settings → Secrets and variables → Actions →")
	fmt.Println("Variables → New repository variable, once for each line (none is secret):")
	fmt.Println()
	for _, v := range vars {
		fmt.Printf("  %-22s %s\n", v[0], v[1])
	}
	fmt.Println("\nThen run Setup · Plan up to root 0-bootstrap, and Setup · Apply with its plan ID (docs/bootstrap.md, step 7).")
}
