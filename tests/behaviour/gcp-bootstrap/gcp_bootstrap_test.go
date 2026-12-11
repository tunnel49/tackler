package behaviour_test

// Behaviour tests: the built program as it runs in Cloud Shell, with a fake gcloud on PATH
// (internal/testsupport/clitest). Names it creates end in a random suffix, so tests read them from
// the calls it made.

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

var env = map[string]string{"PROJECT": "t49-seed", "ORG": "42", "BILLING": "AAA-BBB"}

// gcloud's own refusal: `gcloud storage buckets get-iam-policy` takes no --filter.
var noFilter = clitest.Rule{Prefix: "gcloud storage buckets get-iam-policy", Contains: "--filter", Code: 2,
	Stderr: "ERROR: (gcloud.storage.buckets.get-iam-policy) unrecognized arguments: --filter"}

// A new bucket's policy: project viewers may read every object.
const newBucketPolicy = `{"bindings":[{"role":"roles/storage.legacyBucketReader","members":["projectViewer:t49-seed"]},{"role":"roles/storage.legacyObjectReader","members":["projectViewer:t49-seed"]},{"role":"roles/storage.legacyBucketOwner","members":["projectOwner:t49-seed"]}]}`

// A new bucket's settings: no versioning, no labels.
const newBucket = `{"uniform_bucket_level_access":true,"public_access_prevention":"enforced"}`

// The provider as it should be, as `describe --format=json` shows it.
const goodProvider = `{"state":"ACTIVE","displayName":"tackler","oidc":{"issuerUri":"https://token.actions.githubusercontent.com"},` +
	`"attributeMapping":{"google.subject":"assertion.sub","attribute.repository":"assertion.repository","attribute.environment":"assertion.environment","attribute.ref":"assertion.ref","attribute.repo_env":"assertion.repository + ':' + assertion.environment",` +
	`"attribute.approved":"assertion.event_name == 'workflow_dispatch' && assertion.actor_id == '97741965' && assertion.run_attempt == '1' && assertion.workflow_ref == assertion.repository + '/.github/workflows/' + assertion.environment + '.yaml@refs/heads/main' && assertion.job_workflow_ref == assertion.workflow_ref ? assertion.repository + ':' + assertion.environment : 'none'"},` +
	`"attributeCondition":"assertion.repository == 'tunnel49/tackler' && assertion.repository_owner_id == '4225280' && assertion.ref == 'refs/heads/main'"}`

// Commands that change something. A converged run makes none of them.
var changing = []string{"create", "create-oidc", "update", "update-oidc", "undelete", "enable", "add-iam-policy-binding", "remove-iam-policy-binding", "set-policy", "cp"}

func changes(f *clitest.Fake) []string {
	var out []string
	for _, l := range f.Lines() {
		words := strings.Fields(l)
		for _, w := range changing {
			if len(words) > 4 && slices.Contains(words[:5], w) {
				out = append(out, l)
				break
			}
		}
	}
	return out
}

// emptyOrg answers like gcloud on an organization with only the seed project and the
// foundation folder: describes fail, lists are empty, creates succeed.
func emptyOrg(more ...clitest.Rule) []clitest.Rule {
	return append(append([]clitest.Rule{noFilter}, more...),
		clitest.Rule{Prefix: "gcloud storage buckets get-iam-policy", Contains: "--format=json", Stdout: newBucketPolicy},
		clitest.Rule{Prefix: "gcloud storage buckets describe", Stdout: newBucket},
		clitest.Rule{Prefix: "gcloud organizations get-iam-policy 42", Contains: "--format=json", Stdout: `{"bindings":[]}`},
		clitest.Rule{Prefix: "gcloud projects describe t49-seed", Stdout: "123\n"},
		clitest.Rule{Prefix: "gcloud resource-manager folders list --organization=42 --filter=displayName=foundation", Stdout: "folders/700\n"},
		clitest.Rule{Prefix: "gcloud resource-manager folders create --display-name=units", Stdout: "folders/800\n"},
		clitest.Rule{Prefix: "gcloud config get-value account", Stdout: "admin@tunnel49.net\n"},
	)
}

func find(t *testing.T, f *clitest.Fake, re string) []string {
	t.Helper()
	r := regexp.MustCompile(re)
	for _, l := range f.Lines() {
		if m := r.FindStringSubmatch(l); m != nil {
			return m
		}
	}
	t.Fatalf("no call matches %s:\n%s", re, strings.Join(f.Lines(), "\n"))
	return nil
}

func TestFromEmptyOrganization(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true, emptyOrg()...)
	res := f.Run(bin, t.TempDir(), env)
	if res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	if !f.Has("gcloud iam workload-identity-pools providers create-oidc tackler --location=global --workload-identity-pool=github --display-name=tackler --issuer-uri=https://token.actions.githubusercontent.com --attribute-mapping=google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.environment=assertion.environment,attribute.ref=assertion.ref,attribute.repo_env=assertion.repository + ':' + assertion.environment,attribute.approved=assertion.event_name == 'workflow_dispatch' && assertion.actor_id == '97741965' && assertion.run_attempt == '1' && assertion.workflow_ref == assertion.repository + '/.github/workflows/' + assertion.environment + '.yaml@refs/heads/main' && assertion.job_workflow_ref == assertion.workflow_ref ? assertion.repository + ':' + assertion.environment : 'none' --attribute-condition=assertion.repository == 'tunnel49/tackler' && assertion.repository_owner_id == '4225280' && assertion.ref == 'refs/heads/main'") {
		t.Error("identity pool provider not limited to tunnel49/tackler on main")
	}
	// Names that can't change are opaque; purpose is in labels. Buckets keep purpose + suffix.
	ring := find(t, f, `^gcloud kms keyrings create (t49-[a-z0-9]{6}) --location=europe-north1$`)[1]
	find(t, f, `^gcloud kms keys create t49-[a-z0-9]{6} --keyring=`+ring+` --location=europe-north1 --purpose=encryption --protection-level=software --labels=tackler-role=state-0-bootstrap$`)
	bucket := find(t, f, `^gcloud storage buckets create gs://(t49-tackler-state-[a-z0-9]{6}) --location=europe-north1 --uniform-bucket-level-access --public-access-prevention$`)[1]
	for _, want := range []string{
		"gcloud storage buckets update gs://" + bucket + " --versioning --update-labels=tackler-role=state",
		"gcloud storage buckets remove-iam-policy-binding gs://" + bucket + " --member=projectViewer:t49-seed --role=roles/storage.legacyObjectReader --condition=None",
		"gcloud storage buckets remove-iam-policy-binding gs://" + bucket + " --member=projectViewer:t49-seed --role=roles/storage.legacyBucketReader --condition=None",
		"gcloud organizations add-iam-policy-binding 42 --member=user:admin@tunnel49.net --role=roles/orgpolicy.policyAdmin --condition=None",
		"gcloud iam service-accounts add-iam-policy-binding tackler-bootstrap-ro@t49-seed.iam.gserviceaccount.com --member=principalSet://iam.googleapis.com/projects/123/locations/global/workloadIdentityPools/github/attribute.repo_env/tunnel49/tackler:plan --role=roles/iam.serviceAccountTokenCreator",
		"gcloud iam service-accounts add-iam-policy-binding tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --member=principalSet://iam.googleapis.com/projects/123/locations/global/workloadIdentityPools/github/attribute.approved/tunnel49/tackler:apply --role=roles/iam.serviceAccountTokenCreator",
		"gcloud organizations add-iam-policy-binding 42 --member=serviceAccount:tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --role=roles/resourcemanager.organizationAdmin --condition=None",
		"gcloud billing accounts add-iam-policy-binding AAA-BBB --member=serviceAccount:tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --role=roles/billing.admin",
		// The bucket's legacy reader grant is gone (above), so -ro needs this to read the bucket
		// that root 0 imports.
		"gcloud projects add-iam-policy-binding t49-seed --member=serviceAccount:tackler-bootstrap-ro@t49-seed.iam.gserviceaccount.com --role=roles/storage.bucketViewer --condition=None",
	} {
		if !f.Has(want) {
			t.Errorf("missing call:\n  %s", want)
		}
	}
	for _, c := range f.Calls() {
		if strings.HasPrefix(c.Line, "gcloud storage cp - gs://"+bucket+"/outputs/1-resman.json") && c.Stdin != `{"units":{}}` {
			t.Errorf("outputs/1-resman.json: %q", c.Stdin)
		}
	}

	// Org policies come last, after every grant, and keep resources in the EU. The operator
	// holds policyAdmin only for that step.
	calls := f.Calls()
	if l := calls[len(calls)-2].Line; !strings.HasPrefix(l, "gcloud org-policies set-policy") {
		t.Fatalf("second to last call: %s", l)
	}
	if l := calls[len(calls)-1].Line; l != "gcloud organizations remove-iam-policy-binding 42 --member=user:admin@tunnel49.net --role=roles/orgpolicy.policyAdmin --condition=None" {
		t.Fatalf("last call: %s", l)
	}
	eu := false
	for _, c := range calls {
		for _, content := range c.Files {
			eu = eu || (strings.Contains(content, "gcp.resourceLocations") && strings.Contains(content, "in:eu-locations"))
		}
	}
	if !eu {
		t.Error("no EU location policy set")
	}

	// It ends with the repository variables to set.
	for _, want := range []string{
		"GCP_WIF_PROVIDER", "projects/123/locations/global/workloadIdentityPools/github/providers/tackler",
		"GCP_KMS_KEYRING", "projects/t49-seed/locations/europe-north1/keyRings/" + ring,
		"GCP_STATE_BUCKET", bucket, "GCP_FOUNDATION_FOLDER", "700", "GCP_UNITS_FOLDER", "800",
	} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("output lacks %s", want)
		}
	}
}

// converged answers like gcloud once a run from an empty organization (first, as the calls it
// made) has made everything: lists find what it created, policies hold what it granted.
func converged(t *testing.T, first *clitest.Fake) []clitest.Rule {
	t.Helper()
	ring := find(t, first, `^gcloud kms keyrings create (\S+) `)[1]
	key := find(t, first, `^gcloud kms keys create (\S+) `)[1]
	bucket := find(t, first, `^gcloud storage buckets create gs://(\S+) `)[1]
	apis := strings.TrimPrefix(find(t, first, `^gcloud services enable .*`)[0], "gcloud services enable ")
	rules := []clitest.Rule{noFilter,
		{Prefix: "gcloud projects describe t49-seed", Stdout: "123\n"},
		{Prefix: "gcloud services list --enabled", Stdout: strings.ReplaceAll(apis, " ", "\n")},
		{Prefix: "gcloud iam workload-identity-pools providers describe tackler", Stdout: goodProvider},
		{Prefix: "gcloud iam workload-identity-pools describe github", Stdout: `{"state":"ACTIVE"}`},
		{Prefix: "gcloud kms keyrings list", Stdout: ring + "\n"},
		{Prefix: "gcloud kms keys list --keyring=" + ring, Stdout: key + "\n"},
		{Prefix: "gcloud storage buckets list", Stdout: bucket + "\n"},
		{Prefix: "gcloud storage buckets describe gs://" + bucket, Stdout: `{"versioning_enabled":true,"uniform_bucket_level_access":true,"public_access_prevention":"enforced","labels":{"tackler-role":"state"}}`},
		{Prefix: "gcloud resource-manager folders list --organization=42 --filter=displayName=units", Stdout: "folders/800\n"},
		{Prefix: "gcloud resource-manager folders list --organization=42 --filter=displayName=foundation", Stdout: "folders/700\n"},
		{Prefix: "gcloud config get-value account", Stdout: "admin@tunnel49.net\n"},
	}
	// The org policies as they were set.
	for _, c := range first.Calls() {
		if !strings.HasPrefix(c.Line, "gcloud org-policies set-policy") {
			continue
		}
		for _, content := range c.Files {
			var p struct{ Name string }
			if err := json.Unmarshal([]byte(content), &p); err != nil {
				t.Fatal(err)
			}
			constraint := p.Name[strings.LastIndex(p.Name, "/")+1:]
			rules = append(rules, clitest.Rule{Prefix: "gcloud org-policies describe " + constraint, Stdout: content})
		}
	}
	// Each policy holds the bindings the first run added (and not those it removed).
	type bd struct {
		Role      string            `json:"role"`
		Members   []string          `json:"members"`
		Condition map[string]string `json:"condition,omitempty"`
	}
	policies := map[string][]bd{}
	var order []string
	re := regexp.MustCompile(`^(gcloud .*) add-iam-policy-binding (.*?) --member=(\S+) --role=(\S+)(?: --condition=(.*))?$`)
	for _, l := range first.Lines() {
		m := re.FindStringSubmatch(l)
		if m == nil || strings.Contains(m[3], "user:") {
			continue
		}
		target := m[1] + " get-iam-policy " + m[2]
		b := bd{Role: m[4], Members: []string{m[3]}}
		if m[5] != "" && m[5] != "None" {
			title, expr, _ := strings.Cut(strings.TrimPrefix(m[5], "title="), ",expression=")
			b.Condition = map[string]string{"title": title, "expression": expr}
		}
		if _, ok := policies[target]; !ok {
			order = append(order, target)
		}
		policies[target] = append(policies[target], b)
	}
	if len(order) < 8 {
		t.Fatalf("expected bindings on 8 policies, got %v", order)
	}
	for _, target := range order {
		js, _ := json.Marshal(map[string]any{"bindings": policies[target]})
		rules = append(rules, clitest.Rule{Prefix: target + " --format=json", Stdout: string(js)})
	}
	return rules
}

// A run on what a first run made reads everything and changes nothing.
func TestConvergedRunChangesNothing(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	first := clitest.NewFake(t, true, emptyOrg()...)
	if res := first.Run(bin, t.TempDir(), env); res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	f := clitest.NewFake(t, false, converged(t, first)...)
	res := f.Run(bin, t.TempDir(), env)
	if res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	if c := changes(f); len(c) > 0 {
		t.Errorf("changed on a converged run:\n%s", strings.Join(c, "\n"))
	}
	if !strings.Contains(res.Output, "No changes") || !strings.Contains(res.Output, "GCP_STATE_BUCKET") {
		t.Errorf("output: %s", res.Output)
	}
}

// PLAN=1 reads and lists what a run would change, and changes nothing.
func TestPlanChangesNothing(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true, emptyOrg()...)
	plan := map[string]string{"PLAN": "1"}
	for k, v := range env {
		plan[k] = v
	}
	res := f.Run(bin, t.TempDir(), plan)
	if res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	if c := changes(f); len(c) > 0 {
		t.Errorf("changed in a plan:\n%s", strings.Join(c, "\n"))
	}
	for _, want := range []string{"+ pool github", "+ provider tackler", "+ key ring t49-<new>", "+ bucket gs://t49-tackler-state-<new>",
		"+ folder units", "+ service account tackler-bootstrap-rw", "+ roles/billing.admin on AAA-BBB", "~ org policy gcp.resourceLocations", "changes to make"} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("plan lacks %q:\n%s", want, res.Output)
		}
	}
}

// A run again repairs only what differs: the identity provider (break-glass), the bucket's
// default reader binding that came back. It leaves an operator's own policyAdmin alone.
func TestRunAgainRepairs(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	bad := strings.Replace(strings.Replace(goodProvider, `"ACTIVE"`, `"DELETED"`, 1), "assertion.ref == 'refs/heads/main'", "assertion.ref == 'refs/heads/other'", 1)
	cond := `{"title":"0-bootstrap only","expression":"resource.type == \"storage.googleapis.com/Bucket\" || resource.name.startsWith(\"projects/_/buckets/t49-s/objects/0-bootstrap/\")"}`
	f := clitest.NewFake(t, false, emptyOrg(
		clitest.Rule{Prefix: "gcloud iam workload-identity-pools providers describe tackler", Stdout: bad},
		clitest.Rule{Prefix: "gcloud kms keyrings list", Stdout: "t49-abc123\n"},
		clitest.Rule{Prefix: "gcloud kms keys list --keyring=t49-abc123", Stdout: "t49-def456\n"},
		clitest.Rule{Prefix: "gcloud storage buckets list", Stdout: "t49-s\n"},
		// Only the object reader binding came back; it sits next to the conditional grants.
		clitest.Rule{Prefix: "gcloud storage buckets get-iam-policy gs://t49-s", Contains: "--format=json", Stdout: `{"bindings":[{"role":"roles/storage.legacyObjectReader","members":["projectViewer:t49-seed"]},` +
			`{"role":"roles/storage.objectViewer","members":["serviceAccount:tackler-bootstrap-ro@t49-seed.iam.gserviceaccount.com"],"condition":` + cond + `}]}`},
		// The policy already holds conditional grants: gcloud refuses, without a terminal, to
		// remove a binding unless the condition is given.
		clitest.Rule{Prefix: "gcloud storage buckets remove-iam-policy-binding gs://t49-s --member=projectViewer:t49-seed --role=roles/storage.legacyObjectReader --condition=None"},
		clitest.Rule{Prefix: "gcloud storage buckets remove-iam-policy-binding", Code: 1, Stderr: "ERROR: Removing a binding without specifying a condition from a policy containing conditions is prohibited in non-interactive mode."},
		clitest.Rule{Prefix: "gcloud organizations get-iam-policy 42", Contains: "--format=json", Stdout: `{"bindings":[{"role":"roles/orgpolicy.policyAdmin","members":["user:admin@tunnel49.net"]}]}`},
		clitest.Rule{Prefix: "gcloud resource-manager folders list --organization=42 --filter=displayName=units", Stdout: "folders/800\n"},
	)...)
	res := f.Run(bin, t.TempDir(), env)
	if res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	for _, want := range []string{
		"gcloud iam workload-identity-pools providers undelete tackler --location=global --workload-identity-pool=github",
		"gcloud iam workload-identity-pools providers update-oidc tackler --location=global --workload-identity-pool=github --display-name=tackler --issuer-uri=https://token.actions.githubusercontent.com --attribute-mapping=google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.environment=assertion.environment,attribute.ref=assertion.ref,attribute.repo_env=assertion.repository + ':' + assertion.environment,attribute.approved=assertion.event_name == 'workflow_dispatch' && assertion.actor_id == '97741965' && assertion.run_attempt == '1' && assertion.workflow_ref == assertion.repository + '/.github/workflows/' + assertion.environment + '.yaml@refs/heads/main' && assertion.job_workflow_ref == assertion.workflow_ref ? assertion.repository + ':' + assertion.environment : 'none' --attribute-condition=assertion.repository == 'tunnel49/tackler' && assertion.repository_owner_id == '4225280' && assertion.ref == 'refs/heads/main'",
		"gcloud storage buckets remove-iam-policy-binding gs://t49-s --member=projectViewer:t49-seed --role=roles/storage.legacyObjectReader --condition=None",
		// OpenTofu writes a root's first, empty state under a lock even in a plan, so -ro may
		// create the state object and use the lock object, and nothing else.
		`gcloud storage buckets add-iam-policy-binding gs://t49-s --member=serviceAccount:tackler-bootstrap-ro@t49-seed.iam.gserviceaccount.com --role=roles/storage.objectCreator --condition=title=0-bootstrap first state,expression=resource.name == "projects/_/buckets/t49-s/objects/0-bootstrap/default.tfstate"`,
		`gcloud storage buckets add-iam-policy-binding gs://t49-s --member=serviceAccount:tackler-bootstrap-ro@t49-seed.iam.gserviceaccount.com --role=roles/storage.objectUser --condition=title=0-bootstrap lock,expression=resource.name == "projects/_/buckets/t49-s/objects/0-bootstrap/default.tflock"`,
	} {
		if !f.Has(want) {
			t.Errorf("missing call:\n  %s", want)
		}
	}
	if !strings.Contains(res.Output, "~ provider tackler: set back attribute condition") {
		t.Errorf("output doesn't say what differed: %s", res.Output)
	}
	for _, l := range f.Lines() {
		if strings.Contains(l, "legacyBucketReader") && strings.Contains(l, "remove-iam-policy-binding") {
			t.Errorf("removed a binding that wasn't there: %s", l)
		}
		if strings.Contains(l, "add-iam-policy-binding gs://t49-s --member=serviceAccount:tackler-bootstrap-ro") && strings.Contains(l, "objectViewer") {
			t.Errorf("added a binding that was there: %s", l)
		}
		if strings.Contains(l, "--member=user:") && strings.Contains(l, "-iam-policy-binding") {
			t.Errorf("touched the operator's own policyAdmin: %s", l)
		}
	}
}

// A setup made before the approver binding: every run of environment apply could act as -rw.
// A run again moves that to the approver's own manual run of apply.yaml.
func TestMovesApplyToTheApprover(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	pool := "principalSet://iam.googleapis.com/projects/123/locations/global/workloadIdentityPools/github"
	f := clitest.NewFake(t, true, emptyOrg(
		clitest.Rule{Prefix: "gcloud kms keyrings list", Stdout: "t49-abc123\n"},
		clitest.Rule{Prefix: "gcloud iam service-accounts describe"},
		clitest.Rule{Prefix: "gcloud iam service-accounts get-iam-policy tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com",
			Stdout: `{"bindings":[{"role":"roles/iam.serviceAccountTokenCreator","members":["` + pool + `/attribute.repo_env/tunnel49/tackler:apply"]}]}`},
	)...)
	if res := f.Run(bin, t.TempDir(), env); res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	for _, want := range []string{
		"gcloud iam service-accounts remove-iam-policy-binding tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --member=" + pool + "/attribute.repo_env/tunnel49/tackler:apply --role=roles/iam.serviceAccountTokenCreator",
		"gcloud iam service-accounts add-iam-policy-binding tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --member=" + pool + "/attribute.approved/tunnel49/tackler:apply --role=roles/iam.serviceAccountTokenCreator",
		"gcloud kms keyrings add-iam-policy-binding t49-abc123 --location=europe-north1 --member=" + pool + "/attribute.approved/tunnel49/tackler:apply --role=roles/cloudkms.viewer",
	} {
		if !f.Has(want) {
			t.Errorf("missing call:\n  %s", want)
		}
	}
}

// The bootstrap program and root 0 must give the identity provider the same approver mapping,
// with config/gcp/org.yaml's approver: otherwise a break-glass run of step 5 and root 0's next
// apply would keep resetting it to each other's.
func TestApproverMatchesRoot0(t *testing.T) {
	read := func(rel string) string {
		b, err := os.ReadFile("../../../" + rel)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	m := regexp.MustCompile(`(?m)^approver_github_id: "(\d+)"`).FindStringSubmatch(read("config/gcp/org.yaml"))
	if m == nil {
		t.Fatal("no approver_github_id in config/gcp/org.yaml")
	}
	locals := read("tofu/0-bootstrap/locals.tf")
	i := strings.Index(locals, "approved_mapping = join(\" \", [")
	j := strings.Index(locals[i:], "])")
	if i < 0 || j < 0 {
		t.Fatal("no approved_mapping in tofu/0-bootstrap/locals.tf")
	}
	var parts []string
	for _, q := range regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`).FindAllStringSubmatch(locals[i:i+j], -1)[1:] {
		parts = append(parts, strings.ReplaceAll(q[1], "${local.org.approver_github_id}", m[1]))
	}
	root0 := strings.Join(parts, " ")

	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true, emptyOrg()...)
	if res := f.Run(bin, t.TempDir(), env); res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	sent := find(t, f, `--attribute-mapping=.*attribute\.approved=(.*) --attribute-condition=`)[1]
	if sent != root0 {
		t.Errorf("approver mapping differs:\n bootstrap: %s\n root 0:    %s", sent, root0)
	}
}

// A read that fails for any reason but "not found" stops the run: nothing is created on a guess.
func TestStopsWhenItCantRead(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true, emptyOrg(clitest.Rule{Prefix: "gcloud iam service-accounts describe", Code: 1, Stderr: "ERROR: PERMISSION_DENIED"})...)
	if res := f.Run(bin, t.TempDir(), env); res.Code != 1 || !strings.Contains(res.Output, "PERMISSION_DENIED") {
		t.Fatalf("%+v", res)
	}
	if f.HasPrefix("gcloud iam service-accounts create") {
		t.Error("created a service account it couldn't read")
	}
}

func TestTwoFoldersWithOneNameStop(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true, emptyOrg(
		clitest.Rule{Prefix: "gcloud resource-manager folders list --organization=42 --filter=displayName=units", Stdout: "folders/800\nfolders/801\n"},
	)...)
	if res := f.Run(bin, t.TempDir(), env); res.Code == 0 || !strings.Contains(res.Output, "more than one folder named units") {
		t.Fatalf("%+v", res)
	}
}

func TestStopsWithoutFoundation(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true, emptyOrg(
		clitest.Rule{Prefix: "gcloud resource-manager folders list --organization=42 --filter=displayName=foundation"},
	)...)
	res := f.Run(bin, t.TempDir(), env)
	if res.Code != 1 || !strings.Contains(res.Output, "no folder foundation") {
		t.Fatalf("%+v", res)
	}
	if f.HasPrefix("gcloud iam service-accounts") || f.HasPrefix("gcloud org-policies") {
		t.Errorf("went on after a missing folder: %v", f.Lines())
	}
}

func TestStopsBeforePoliciesOnAFailedGrant(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true, emptyOrg(clitest.Rule{Prefix: "gcloud organizations add-iam-policy-binding 42 --member=serviceAccount:", Code: 1, Stderr: "PERMISSION_DENIED"})...)
	if res := f.Run(bin, t.TempDir(), env); res.Code != 1 {
		t.Fatalf("%+v", res)
	}
	if f.HasPrefix("gcloud org-policies") {
		t.Error("set org policies after a failed grant")
	}
}

func TestTwoRingsStop(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true, emptyOrg(clitest.Rule{Prefix: "gcloud kms keyrings list", Stdout: "t49-a\nt49-b\n"})...)
	if res := f.Run(bin, t.TempDir(), env); res.Code != 1 || !strings.Contains(res.Output, "more than one key ring") {
		t.Fatalf("%+v", res)
	}
}

func TestMissingSettingsAreNamed(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, true)
	res := f.Run(bin, t.TempDir(), nil)
	if res.Code != 2 || !strings.Contains(res.Output, "PROJECT (") || !strings.Contains(res.Output, "BILLING (") || len(f.Calls()) != 0 {
		t.Fatalf("%+v, calls %v", res, f.Lines())
	}
}
