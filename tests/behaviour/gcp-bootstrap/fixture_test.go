// Behaviour tests for `gcp-bootstrap`, one per scenario of the bootstrap-program spec
// (openspec/changes/bootstrap-minimal-access/specs/bootstrap-program/spec.md). They run only
// the built binary (clitest) against the fake gcloud (fakecli). Settings, reads, the two
// managed members and their wanted bindings, command forms and output lines are design.md's
// Decisions 2 to 6; the test values and the "set up from main" fixture are Decision 7.
package gcpbootstrap_test

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Test values (design.md, Decision 7).
const (
	seed          = "t49-seedaa"
	orgID         = "100000000001"
	billing       = "AAAAAA-BBBBBB-CCCCCC"
	repo          = "example/tackler"
	projectNumber = "123456789012"
	location      = "europe-north1"
	ring          = "t49-ringaa"
	bucket        = "t49-tackler-state-aaaaaa"
	st0Key        = "t49-st0aaa"
	appReadonly   = "t49-apprdo"
	pool          = "projects/" + projectNumber + "/locations/global/workloadIdentityPools/github"
)

// keys are the ring's keys in listed order, with their tackler-role label.
var keys = []struct{ name, role string }{
	{"t49-st0aaa", "state-0-bootstrap"},
	{"t49-st1aaa", "state-1-resman"},
	{"t49-st2aaa", "state-2-workloads"},
	{"t49-apprdo", "app-readonly"},
	{"t49-apprep", "app-repos"},
	{"t49-applab", "app-labels"},
	{"t49-applan", "app-planning"},
}

// Members.
func sa(name string) string {
	return "serviceAccount:" + saEmail(name)
}

func saEmail(name string) string { return "tackler-" + name + "@" + seed + ".iam.gserviceaccount.com" }

func envMember(attr, r, env string) string {
	return "principalSet://iam.googleapis.com/" + pool + "/attribute." + attr + "/" + r + ":" + env
}

var (
	ro         = sa("bootstrap-ro")
	plan       = envMember("repo_env", repo, "plan")
	apply      = envMember("approved", repo, "apply")
	appImport  = envMember("approved", repo, "app-import")
	otherPlan  = envMember("repo_env", "example/other", "plan")
	orgAdmins  = "group:org-admins@example.com"
	billAdmins = "group:billing-admins@example.com"
)

// Objects, named as the program's output names them (design.md, Decision 6): "<kind> <id>".
var (
	objProject = "project " + seed
	objOrg     = "organization " + orgID
	objBilling = "billing account " + billing
	objRing    = "key ring " + ring
	objBucket  = "bucket gs://" + bucket
	objGRead   = "secret gandi-read"
	objGWrite  = "secret gandi-write"
	objROSA    = "service account " + saEmail("bootstrap-ro")
)

func objKey(name string) string { return "key " + name }

// grant is one member's binding: role, member and condition (none when title and expr are "").
type grant struct {
	role, member, title, expr string
}

func (g grant) String() string {
	s := g.role + ": " + g.member
	if g.title != "" || g.expr != "" {
		s += " (" + g.title + ": " + g.expr + ")"
	}
	return s
}

// org is every policy the program reads: object -> grants.
type org map[string][]grant

func (o org) clone() org {
	c := org{}
	for k, v := range o {
		c[k] = append([]grant(nil), v...)
	}
	return c
}

// with adds grants on obj.
func (o org) with(obj string, gs ...grant) org {
	c := o.clone()
	c[obj] = append(c[obj], gs...)
	return c
}

// without removes the grants on obj that equal g.
func (o org) without(obj string, gs ...grant) org {
	c := o.clone()
	for _, g := range gs {
		var kept []grant
		for _, h := range c[obj] {
			if h != g {
				kept = append(kept, h)
			}
		}
		c[obj] = kept
	}
	return c
}

// withoutMember removes every grant naming member, on every object.
func (o org) withoutMember(member string) org {
	c := org{}
	for k, v := range o {
		var kept []grant
		for _, g := range v {
			if g.member != member {
				kept = append(kept, g)
			}
		}
		c[k] = kept
	}
	return c
}

// holds reports whether member holds g's role and condition on obj.
func (o org) holds(obj string, g grant) bool {
	for _, h := range o[obj] {
		if h == g {
			return true
		}
	}
	return false
}

// of is every grant naming member, as "object: grant" lines, sorted.
func (o org) of(member string) []string {
	var out []string
	for obj, gs := range o {
		for _, g := range gs {
			if g.member == member {
				out = append(out, obj+": "+g.String())
			}
		}
	}
	sort.Strings(out)
	return out
}

// policyJSON is obj's policy as `get-iam-policy --format=json` prints it: one binding per role
// and condition, holding its members.
func (o org) policyJSON(obj string) string {
	type cond struct {
		Title      string `json:"title"`
		Expression string `json:"expression"`
	}
	type binding struct {
		Role      string   `json:"role"`
		Members   []string `json:"members"`
		Condition *cond    `json:"condition,omitempty"`
	}
	var bindings []*binding
	index := map[[3]string]*binding{}
	for _, g := range o[obj] {
		k := [3]string{g.role, g.title, g.expr}
		b, ok := index[k]
		if !ok {
			b = &binding{Role: g.role}
			if g.title != "" || g.expr != "" {
				b.Condition = &cond{g.title, g.expr}
			}
			index[k] = b
			bindings = append(bindings, b)
		}
		b.Members = append(b.Members, g.member)
	}
	policy := map[string]any{"etag": "BwYAAAAAAAA=", "version": 1}
	for _, b := range bindings {
		if b.Condition != nil {
			policy["version"] = 3
		}
	}
	if len(bindings) > 0 {
		policy["bindings"] = bindings
	}
	data, err := json.MarshalIndent(policy, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// Bucket conditions as stage 0 writes them (tofu/0-bootstrap/access.tf).
const bucketObject = "projects/_/buckets/" + bucket + "/objects/"

func prefixCond(prefixes ...string) (title, expr string) {
	parts := []string{`resource.type == "storage.googleapis.com/Bucket"`}
	for _, p := range prefixes {
		parts = append(parts, `resource.name.startsWith("`+bucketObject+p+`")`)
	}
	return strings.TrimSuffix(prefixes[0], "/") + " only", strings.Join(parts, " || ")
}

func prefixGrant(role, member string, prefixes ...string) grant {
	title, expr := prefixCond(prefixes...)
	return grant{role, member, title, expr}
}

func objectGrant(role, member, title, object string) grant {
	return grant{role, member, title, `resource.name == "` + bucketObject + object + `"`}
}

// The wanted bindings of the two managed members (design.md, Decision 4).
var (
	wantROBucket = prefixGrant("roles/storage.objectViewer", ro, "0-bootstrap/")
	wantROKey    = grant{role: "roles/cloudkms.cryptoKeyEncrypterDecrypter", member: ro}
	wantPlanSA   = grant{role: "roles/iam.serviceAccountTokenCreator", member: plan}
)

// minimalOrg is an organization set up from main in which tackler-bootstrap-ro and the plan
// environment already hold exactly their minimal access; every other member's grants are as
// main leaves them.
func minimalOrg() org {
	o := org{}
	add := func(obj string, gs ...grant) { o[obj] = append(o[obj], gs...) }
	g := func(role, member string) grant { return grant{role: role, member: member} }

	// Seed project: -rw's roles from stages:, the admin group.
	for _, r := range []string{"roles/cloudkms.admin", "roles/iam.workloadIdentityPoolAdmin",
		"roles/iam.serviceAccountAdmin", "roles/secretmanager.admin", "roles/iam.roleAdmin",
		"roles/storage.admin", "roles/serviceusage.serviceUsageAdmin"} {
		add(objProject, g(r, sa("bootstrap-rw")))
	}
	add(objProject, g("roles/owner", orgAdmins))

	// Organization.
	for _, r := range []string{"roles/resourcemanager.organizationAdmin",
		"roles/resourcemanager.folderAdmin", "roles/resourcemanager.projectCreator",
		"roles/orgpolicy.policyAdmin", "roles/logging.admin", "roles/essentialcontacts.admin",
		"roles/bigquery.admin", "roles/serviceusage.serviceUsageAdmin"} {
		add(objOrg, g(r, sa("bootstrap-rw")))
	}
	add(objOrg,
		g("roles/resourcemanager.organizationAdmin", orgAdmins),
		g("roles/browser", orgAdmins),
		g("roles/billing.admin", billAdmins),
		g("roles/billing.creator", "domain:example.com"),
	)

	// Billing account.
	add(objBilling,
		g("roles/billing.admin", sa("bootstrap-rw")),
		g("roles/billing.user", sa("workloads-rw")),
		g("roles/billing.admin", billAdmins),
	)

	// Key ring: approved apply and app-import runs list it; app-import's import jobs.
	add(objRing,
		g("roles/cloudkms.viewer", apply),
		g("roles/cloudkms.viewer", appImport),
		g("projects/"+seed+"/roles/tacklerImportJobs", appImport),
	)

	// Keys: each state key to its stage's two accounts; App keys to apply and app-import.
	for i, stage := range []string{"bootstrap", "resman", "workloads"} {
		k := objKey(keys[i].name)
		add(k,
			g("roles/cloudkms.cryptoKeyEncrypterDecrypter", sa(stage+"-ro")),
			g("roles/cloudkms.cryptoKeyEncrypterDecrypter", sa(stage+"-rw")),
		)
	}
	for _, k := range keys[3:] {
		add(objKey(k.name),
			g("roles/cloudkms.signer", apply),
			g("projects/"+seed+"/roles/tacklerKeyImporter", appImport),
		)
	}

	// Bucket: each -ro's prefix read, each -rw's object user, first-state and lock grants of
	// the other two -ro, outputs/ reads, the legacy owner.
	for i, stage := range []string{"bootstrap", "resman", "workloads"} {
		prefix := []string{"0-bootstrap/", "1-resman/", "2-workloads/"}[i]
		add(objBucket, prefixGrant("roles/storage.objectViewer", sa(stage+"-ro"), prefix))
		if stage == "resman" {
			add(objBucket, prefixGrant("roles/storage.objectUser", sa(stage+"-rw"), prefix, "outputs/"))
		} else {
			add(objBucket, prefixGrant("roles/storage.objectUser", sa(stage+"-rw"), prefix))
		}
		if stage != "bootstrap" {
			name := strings.TrimSuffix(prefix, "/")
			add(objBucket,
				objectGrant("roles/storage.objectCreator", sa(stage+"-ro"), name+" first state", prefix+"default.tfstate"),
				objectGrant("roles/storage.objectUser", sa(stage+"-ro"), name+" lock", prefix+"default.tflock"),
			)
		}
	}
	outputs := `resource.name.startsWith("` + bucketObject + `outputs/")`
	add(objBucket,
		grant{"roles/storage.objectViewer", sa("resman-ro"), "outputs only", outputs},
		grant{"roles/storage.objectViewer", sa("workloads-ro"), "outputs only", outputs},
		g("roles/storage.legacyBucketOwner", "projectOwner:"+seed),
	)

	// Gandi tokens: both to apply.
	add(objGRead, g("roles/secretmanager.secretAccessor", apply))
	add(objGWrite, g("roles/secretmanager.secretAccessor", apply))

	// The plan environment acts as the first stage's read-only identity. (That identity's stage
	// access, wantROBucket and wantROKey, is among the bucket and key grants above.)
	add(objROSA, wantPlanSA)
	return o
}

// roExtras are main's grants to tackler-bootstrap-ro beyond its stage access: thirteen viewer
// roles (seed project six, organization six, billing one), its first-state and lock grants.
var roExtras = func() map[string][]grant {
	g := func(role string) grant { return grant{role: role, member: ro} }
	return map[string][]grant{
		objProject: {g("roles/viewer"), g("roles/iam.securityReviewer"), g("roles/cloudkms.viewer"),
			g("roles/secretmanager.viewer"), g("roles/iam.workloadIdentityPoolViewer"),
			g("roles/serviceusage.serviceUsageViewer")},
		objOrg: {g("roles/browser"), g("roles/iam.securityReviewer"), g("roles/orgpolicy.policyViewer"),
			g("roles/logging.viewer"), g("roles/essentialcontacts.viewer"), g("roles/bigquery.metadataViewer")},
		objBilling: {g("roles/billing.viewer")},
		objBucket: {
			objectGrant("roles/storage.objectCreator", ro, "0-bootstrap first state", "0-bootstrap/default.tfstate"),
			objectGrant("roles/storage.objectUser", ro, "0-bootstrap lock", "0-bootstrap/default.tflock"),
		},
	}
}()

// planExtras are main's grants to the plan environment: listing the key ring, signing with the
// read-only App's key, reading gandi-read.
var planExtras = map[string][]grant{
	objRing:             {{role: "roles/cloudkms.viewer", member: plan}},
	objKey(appReadonly): {{role: "roles/cloudkms.signer", member: plan}},
	objGRead:            {{role: "roles/secretmanager.secretAccessor", member: plan}},
}

// mainOrg is "an organization set up from main" (design.md, Decision 7).
func mainOrg() org {
	o := minimalOrg()
	for _, extras := range []map[string][]grant{roExtras, planExtras} {
		for obj, gs := range extras {
			o = o.with(obj, gs...)
		}
	}
	return o
}

// extraCount is how many grants a run removes from mainOrg.
func extraCount() int {
	n := 0
	for _, extras := range []map[string][]grant{roExtras, planExtras} {
		for _, gs := range extras {
			n += len(gs)
		}
	}
	return n
}

// readsOf is the argv prefix of each policy read, by object (design.md, Decision 3, step 5).
func readsOf() map[string][]string {
	r := map[string][]string{
		objProject: {"projects", "get-iam-policy", seed},
		objOrg:     {"organizations", "get-iam-policy", orgID},
		objBilling: {"billing", "accounts", "get-iam-policy", billing},
		objRing:    {"kms", "keyrings", "get-iam-policy", ring},
		objBucket:  {"storage", "buckets", "get-iam-policy", "gs://" + bucket},
		objGRead:   {"secrets", "get-iam-policy", "gandi-read"},
		objGWrite:  {"secrets", "get-iam-policy", "gandi-write"},
		objROSA:    {"iam", "service-accounts", "get-iam-policy", saEmail("bootstrap-ro")},
	}
	for _, k := range keys {
		r[objKey(k.name)] = []string{"kms", "keys", "get-iam-policy", k.name}
	}
	return r
}

// keysJSON is `gcloud kms keys list --format=json` for the given keys.
func keysJSON(ks []struct{ name, role string }) string {
	type key struct {
		Name   string            `json:"name"`
		Labels map[string]string `json:"labels"`
	}
	var out []key
	for _, k := range ks {
		out = append(out, key{
			Name:   "projects/" + seed + "/locations/" + location + "/keyRings/" + ring + "/cryptoKeys/" + k.name,
			Labels: map[string]string{"tackler-role": k.role},
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// changeGroups are the gcloud groups whose policies the program may change.
var changeGroups = [][]string{
	{"projects"}, {"organizations"}, {"billing", "accounts"}, {"kms", "keyrings"},
	{"kms", "keys"}, {"storage", "buckets"}, {"secrets"}, {"iam", "service-accounts"},
}

// readRules answer every read of design.md Decision 3 from o.
func readRules(o org) []fakecli.Rule {
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	rules := []fakecli.Rule{
		fakecli.Prefix(ok(projectNumber+"\n"), "gcloud", "projects", "describe", seed),
		fakecli.Prefix(ok(ring+"\n"), "gcloud", "kms", "keyrings", "list"),
		fakecli.Prefix(ok(keysJSON(keys)), "gcloud", "kms", "keys", "list"),
		fakecli.Prefix(ok(bucket+"\n"), "gcloud", "storage", "buckets", "list"),
	}
	for obj, argv := range readsOf() {
		rules = append(rules, fakecli.Prefix(ok(o.policyJSON(obj)), "gcloud", argv...))
	}
	return rules
}

// changeRules answer every add- and remove-iam-policy-binding with exit 0.
func changeRules() []fakecli.Rule {
	var rules []fakecli.Rule
	for _, g := range changeGroups {
		for _, verb := range []string{"add-iam-policy-binding", "remove-iam-policy-binding"} {
			argv := append(append([]string{}, g...), verb)
			rules = append(rules, fakecli.Prefix(fakecli.Answer{Stdout: "Updated IAM policy.\n"}, "gcloud", argv...))
		}
	}
	return rules
}

// run describes one run of the program.
type run struct {
	preview bool
	// first are rules tried before the fixture's (a failing read, another bucket list).
	first []fakecli.Rule
	env   map[string]string
	unset []string
}

// runOn runs the built program against the organization o: reads answered from o, changing
// calls answered exit 0 except in a preview, which scripts none.
func runOn(t *testing.T, o org, r run) clitest.Result {
	t.Helper()
	fake := fakecli.New(t)
	fake.Answer(t, r.first...)
	fake.Answer(t, readRules(o)...)
	if !r.preview {
		fake.Answer(t, changeRules()...)
	}
	env := map[string]string{
		"PROJECT": seed,
		"ORG":     orgID,
		"BILLING": billing,
		"REPO":    repo,
	}
	if r.preview {
		env["PLAN"] = "1"
	}
	for k, v := range r.env {
		env[k] = v
	}
	return clitest.Run(t, fake, clitest.Options{
		Command: "gcp-bootstrap",
		Env:     env,
		Unset:   append([]string{"GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"}, r.unset...),
	})
}
