// Behaviour tests for `gcp-bootstrap access` (the access sweep), one per scenario of the bootstrap-program spec
// (openspec/specs/bootstrap-program/spec.md, with the change bootstrap-cleans-all-read-only).
// They call bootstrap.Main in-process (inproc) with the in-process fake gcloud (fakecli). Settings, command
// forms and output lines are bootstrap-minimal-access's design.md Decisions 2 to 7; the four
// managed members and their wanted bindings, the new reads (the units folder, the key listing
// role, the two other read-only accounts) and the grown "set up from main" fixture are
// bootstrap-cleans-all-read-only's design.md Decisions 1, 2 and 6.
package gcpbootstrap_test

import (
	"encoding/json"
	"io"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// Test values (bootstrap-minimal-access design.md Decision 7; this change's Decision 6).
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
	unitsFolder   = "200000000001"
	keyLister     = "projects/" + seed + "/roles/tacklerKeyLister"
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

// stages are the three stages: the read-only identity's name, its bucket prefix and its state
// key (labelled tackler-role=state-<prefix>).
var stages = []struct{ name, prefix, key string }{
	{"bootstrap", "0-bootstrap", "t49-st0aaa"},
	{"resman", "1-resman", "t49-st1aaa"},
	{"workloads", "2-workloads", "t49-st2aaa"},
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
	ro          = sa("bootstrap-ro")
	roResman    = sa("resman-ro")
	roWorkloads = sa("workloads-ro")
	plan        = envMember("repo_env", repo, "plan")
	apply       = envMember("approved", repo, "apply")
	appImport   = envMember("approved", repo, "app-import")
	otherPlan   = envMember("repo_env", "example/other", "plan")
	orgAdmins   = "group:org-admins@example.com"
	billAdmins  = "group:billing-admins@example.com"
)

// managed are the four members the program manages (this change's design.md, Decision 1).
var managed = []string{ro, roResman, roWorkloads, plan}

// Objects, named as the program's output names them: "<kind> <id>".
var (
	objProject = "project " + seed
	objOrg     = "organization " + orgID
	objBilling = "billing account " + billing
	objFolder  = "folder " + unitsFolder
	objRing    = "key ring " + ring
	objBucket  = "bucket gs://" + bucket
	objGRead   = "secret gandi-read"
	objGWrite  = "secret gandi-write"
	objROSA    = objSA("bootstrap-ro")
)

func objKey(name string) string { return "key " + name }

// objSA is the account of tackler-<name> as an object.
func objSA(name string) string { return "service account " + saEmail(name) }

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

// withAll adds every grant of each map.
func (o org) withAll(ms ...map[string][]grant) org {
	c := o.clone()
	for _, m := range ms {
		for obj, gs := range m {
			c[obj] = append(c[obj], gs...)
		}
	}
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

// withoutAll removes every grant of each map.
func (o org) withoutAll(ms ...map[string][]grant) org {
	c := o.clone()
	for _, m := range ms {
		for obj, gs := range m {
			c = c.without(obj, gs...)
		}
	}
	return c
}

// withoutMember removes every grant naming one of members, on every object.
func (o org) withoutMember(members ...string) org {
	drop := map[string]bool{}
	for _, m := range members {
		drop[m] = true
	}
	c := org{}
	for k, v := range o {
		var kept []grant
		for _, g := range v {
			if !drop[g.member] {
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

// Bucket conditions as stage 0 writes them (tofu/0-bootstrap/access.tf): read-write identities
// get the bucket-level clause (listing object names), read-only identities don't.
const (
	bucketObject = "projects/_/buckets/" + bucket + "/objects/"
	bucketClause = `resource.type == "storage.googleapis.com/Bucket"`
)

func startsWith(prefix string) string {
	return `resource.name.startsWith("` + bucketObject + prefix + `")`
}

// rwGrant is a read-write identity's object user on its prefixes, with the bucket-level clause.
func rwGrant(member string, prefixes ...string) grant {
	parts := []string{bucketClause}
	for _, p := range prefixes {
		parts = append(parts, startsWith(p))
	}
	return grant{"roles/storage.objectUser", member, strings.TrimSuffix(prefixes[0], "/") + " only", strings.Join(parts, " || ")}
}

// wantROBucket is the read-only identity's read of its stage's prefix, as stage 0 gives it:
// prefix only, no bucket-level clause.
func wantROBucket(stage string) grant {
	p := prefixOf(stage)
	return grant{"roles/storage.objectViewer", sa(stage + "-ro"), p + " only", startsWith(p + "/")}
}

// mainROBucket is main's read of the same prefix: same title, with the bucket-level clause
// (it also lists the bucket).
func mainROBucket(stage string) grant {
	p := prefixOf(stage)
	return grant{"roles/storage.objectViewer", sa(stage + "-ro"), p + " only", bucketClause + " || " + startsWith(p+"/")}
}

func prefixOf(stage string) string {
	for _, s := range stages {
		if s.name == stage {
			return s.prefix
		}
	}
	panic("no stage " + stage)
}

func keyOf(stage string) string {
	for _, s := range stages {
		if s.name == stage {
			return s.key
		}
	}
	panic("no stage " + stage)
}

func objectGrant(role, member, title, object string) grant {
	return grant{role, member, title, `resource.name == "` + bucketObject + object + `"`}
}

func outputsGrant(member string) grant {
	return grant{"roles/storage.objectViewer", member, "outputs only", startsWith("outputs/")}
}

// The wanted bindings of the four managed members (this change's design.md, Decision 1).
var (
	wantOutputs  = outputsGrant(roWorkloads)
	wantHandedOn = objectGrant("roles/storage.objectViewer", roResman, "outputs/0-bootstrap.json only", "outputs/0-bootstrap.json")
	wantPlanSA   = grant{role: "roles/iam.serviceAccountTokenCreator", member: plan}
	wantPlanRing = grant{role: keyLister, member: plan}
)

func wantROKey(stage string) grant {
	return grant{role: "roles/cloudkms.cryptoKeyEncrypterDecrypter", member: sa(stage + "-ro")}
}

// wanted is every wanted binding, by object.
func wanted() map[string][]grant {
	w := map[string][]grant{}
	for _, s := range stages {
		w[objBucket] = append(w[objBucket], wantROBucket(s.name))
		w[objKey(s.key)] = append(w[objKey(s.key)], wantROKey(s.name))
		w[objSA(s.name+"-ro")] = append(w[objSA(s.name+"-ro")], wantPlanSA)
	}
	w[objBucket] = append(w[objBucket], wantOutputs, wantHandedOn)
	w[objRing] = append(w[objRing], wantPlanRing)
	return w
}

// wantedOf is member's wanted bindings, as "object: grant" lines, sorted.
func wantedOf(member string) []string {
	return org(wanted()).of(member)
}

// othersOrg holds every grant of a member the program doesn't manage, as main leaves them.
func othersOrg() org {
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

	// Folder units: stage 1's read-write identity, an admin group.
	add(objFolder,
		g("roles/resourcemanager.folderAdmin", sa("resman-rw")),
		g("roles/resourcemanager.folderViewer", orgAdmins),
	)

	// Key ring: approved apply and app-import runs list it; app-import's import jobs.
	add(objRing,
		g("roles/cloudkms.viewer", apply),
		g("roles/cloudkms.viewer", appImport),
		g("projects/"+seed+"/roles/tacklerImportJobs", appImport),
	)

	// Keys: each state key to its stage's read-write account; App keys to apply and app-import.
	for _, s := range stages {
		add(objKey(s.key), g("roles/cloudkms.cryptoKeyEncrypterDecrypter", sa(s.name+"-rw")))
	}
	for _, k := range keys[3:] {
		add(objKey(k.name),
			g("roles/cloudkms.signer", apply),
			g("projects/"+seed+"/roles/tacklerKeyImporter", appImport),
		)
	}

	// Bucket: each -rw's object user (resman-rw also on outputs/), the legacy owner.
	for _, s := range stages {
		if s.name == "resman" {
			add(objBucket, rwGrant(sa(s.name+"-rw"), s.prefix+"/", "outputs/"))
		} else {
			add(objBucket, rwGrant(sa(s.name+"-rw"), s.prefix+"/"))
		}
	}
	add(objBucket, g("roles/storage.legacyBucketOwner", "projectOwner:"+seed))

	// Gandi tokens: both to apply.
	add(objGRead, g("roles/secretmanager.secretAccessor", apply))
	add(objGWrite, g("roles/secretmanager.secretAccessor", apply))

	// The three read-only accounts' policies exist (empty for the program's members).
	for _, s := range stages {
		if _, ok := o[objSA(s.name+"-ro")]; !ok {
			o[objSA(s.name+"-ro")] = nil
		}
	}
	return o
}

// minimalOrg is an organization in which the three read-only identities and the plan
// environment already hold exactly their minimal access; every other member's grants are as
// main leaves them.
func minimalOrg() org { return othersOrg().withAll(wanted()) }

// roExtras are main's grants to the read-only identities beyond their stage access:
// tackler-bootstrap-ro's thirteen viewer roles (seed project six, organization six, billing
// one); each one's first-state and lock grants; tackler-resman-ro's outputs/ read and its roles
// on the units folder.
var roExtras = func() map[string][]grant {
	g := func(role string) grant { return grant{role: role, member: ro} }
	m := map[string][]grant{
		objProject: {g("roles/viewer"), g("roles/iam.securityReviewer"), g("roles/cloudkms.viewer"),
			g("roles/secretmanager.viewer"), g("roles/iam.workloadIdentityPoolViewer"),
			g("roles/serviceusage.serviceUsageViewer")},
		objOrg: {g("roles/browser"), g("roles/iam.securityReviewer"), g("roles/orgpolicy.policyViewer"),
			g("roles/logging.viewer"), g("roles/essentialcontacts.viewer"), g("roles/bigquery.metadataViewer")},
		objBilling: {g("roles/billing.viewer")},
		objFolder: {
			{role: "roles/browser", member: roResman},
			{role: "roles/iam.securityReviewer", member: roResman},
		},
	}
	for _, s := range stages {
		m[objBucket] = append(m[objBucket],
			objectGrant("roles/storage.objectCreator", sa(s.name+"-ro"), s.prefix+" first state", s.prefix+"/default.tfstate"),
			objectGrant("roles/storage.objectUser", sa(s.name+"-ro"), s.prefix+" lock", s.prefix+"/default.tflock"),
		)
	}
	m[objBucket] = append(m[objBucket], outputsGrant(roResman))
	return m
}()

// mainReads are main's reads of each stage's prefix that also list the bucket; a run replaces
// each with wantROBucket.
var mainReads = func() map[string][]grant {
	m := map[string][]grant{}
	for _, s := range stages {
		m[objBucket] = append(m[objBucket], mainROBucket(s.name))
	}
	return m
}()

// wantReads are the prefix-only reads a run adds in place of mainReads.
var wantReads = func() map[string][]grant {
	m := map[string][]grant{}
	for _, s := range stages {
		m[objBucket] = append(m[objBucket], wantROBucket(s.name))
	}
	return m
}()

// planExtras are main's grants to the plan environment: listing the key ring, signing with the
// read-only App's key, reading gandi-read.
var planExtras = map[string][]grant{
	objRing:             {{role: "roles/cloudkms.viewer", member: plan}},
	objKey(appReadonly): {{role: "roles/cloudkms.signer", member: plan}},
	objGRead:            {{role: "roles/secretmanager.secretAccessor", member: plan}},
}

// planMissing is what main doesn't give the plan environment: the key listing role on the ring.
var planMissing = map[string][]grant{objRing: {wantPlanRing}}

// roMissing is what main doesn't give the read-only identities: tackler-resman-ro's read of the
// object stage 0 hands on.
var roMissing = map[string][]grant{objBucket: {wantHandedOn}}

// mainOrg is "an organization set up from main" (this change's design.md, Decision 6): the
// read-only identities read their prefixes with the bucket-level clause and hold roExtras, the
// plan environment holds planExtras and not the key listing role, and tackler-resman-ro doesn't
// read outputs/0-bootstrap.json.
func mainOrg() org {
	return minimalOrg().withoutAll(wantReads, planMissing, roMissing).withAll(mainReads, roExtras, planExtras)
}

// mainChanges are the changes a run makes on mainOrg: every removal and every addition.
func mainChanges() []change {
	out := removalsOf(roExtras, mainReads, planExtras)
	for _, c := range removalsOf(wantReads, planMissing, roMissing) {
		c.add = true
		out = append(out, c)
	}
	return out
}

// readsOf is the argv prefix of each policy read, by object (bootstrap-minimal-access's design.md
// Decision 3, step 5; this change's Decision 2, step 4).
func readsOf() map[string][]string {
	r := map[string][]string{
		objProject: {"projects", "get-iam-policy", seed},
		objOrg:     {"organizations", "get-iam-policy", orgID},
		objBilling: {"billing", "accounts", "get-iam-policy", billing},
		objFolder:  {"resource-manager", "folders", "get-iam-policy", unitsFolder},
		objRing:    {"kms", "keyrings", "get-iam-policy", ring},
		objBucket:  {"storage", "buckets", "get-iam-policy", "gs://" + bucket},
		objGRead:   {"secrets", "get-iam-policy", "gandi-read"},
		objGWrite:  {"secrets", "get-iam-policy", "gandi-write"},
	}
	for _, s := range stages {
		r[objSA(s.name+"-ro")] = []string{"iam", "service-accounts", "get-iam-policy", saEmail(s.name + "-ro")}
	}
	for _, k := range keys {
		r[objKey(k.name)] = []string{"kms", "keys", "get-iam-policy", k.name}
	}
	return r
}

// roleJSON is `gcloud iam roles describe tacklerKeyLister --format=json` for a role with
// perms; deleted marks it deleted.
func roleJSON(deleted bool, perms ...string) string {
	role := map[string]any{
		"name":                keyLister,
		"title":               "tackler key lister",
		"description":         "List the keys of the key ring with their labels; no key versions, no key material, no use of a key",
		"includedPermissions": perms,
		"stage":               "GA",
		"etag":                "BwYAAAAAAAA=",
	}
	if deleted {
		role["deleted"] = true
	}
	data, err := json.MarshalIndent(role, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// Argv prefixes of the new reads (this change's design.md, Decision 2).
var (
	roleDescribe = []string{"iam", "roles", "describe"}
	foldersList  = []string{"resource-manager", "folders", "list"}
)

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
	{"projects"}, {"organizations"}, {"billing", "accounts"}, {"resource-manager", "folders"}, {"kms", "keyrings"},
	{"kms", "keys"}, {"storage", "buckets"}, {"secrets"}, {"iam", "service-accounts"},
}

// readRules answer every read from o, the role as stage 0 leaves it and one folder units.
func readRules(o org) []fakecli.Rule {
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	rules := []fakecli.Rule{
		fakecli.Prefix(ok(projectNumber+"\n"), "gcloud", "projects", "describe", seed),
		fakecli.Prefix(ok(roleJSON(false, "cloudkms.cryptoKeys.list")), "gcloud", roleDescribe...),
		fakecli.Prefix(ok(ring+"\n"), "gcloud", "kms", "keyrings", "list"),
		fakecli.Prefix(ok(keysJSON(keys)), "gcloud", "kms", "keys", "list"),
		fakecli.Prefix(ok(bucket+"\n"), "gcloud", "storage", "buckets", "list"),
		fakecli.Prefix(ok("folders/"+unitsFolder+"\n"), "gcloud", foldersList...),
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

// runOn runs the access sweep in this process (`gcp-bootstrap access`, change
// bootstrap-runs-stage-0's design.md Decision 1) against the organization o: reads answered
// from o, changing calls answered exit 0 except in a preview, which scripts none.
func runOn(t *testing.T, o org, r run) inproc.Result {
	t.Helper()
	fake := fakecli.InProcess(t)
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
	return inproc.Invoke(t, inproc.Invocation{
		Env:   env,
		Unset: append([]string{"GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"}, r.unset...),
		Fake:  fake,
	}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return bootstrap.Main(fake.Runner(), dir, []string{"access"}, env, stdout, stderr)
	})
}
