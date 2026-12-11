package behaviour_test

// Behaviour tests: the built program as it runs in Cloud Shell, with a fake gcloud on PATH
// (internal/testsupport/clitest). Names it creates end in a random suffix, so tests read them from
// the calls it made.

import (
	"regexp"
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

// emptyOrg answers like gcloud on an organization with only the seed project and the
// foundation folder: describes fail, lists are empty, creates succeed.
func emptyOrg(more ...clitest.Rule) []clitest.Rule {
	return append(append([]clitest.Rule{noFilter}, more...),
		clitest.Rule{Prefix: "gcloud storage buckets get-iam-policy", Contains: "--format=json", Stdout: newBucketPolicy},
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
	if !f.Has("gcloud iam workload-identity-pools providers create-oidc tackler --location=global --workload-identity-pool=github --display-name=tackler --issuer-uri=https://token.actions.githubusercontent.com --attribute-mapping=google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.environment=assertion.environment,attribute.ref=assertion.ref,attribute.repo_env=assertion.repository + ':' + assertion.environment --attribute-condition=assertion.repository == 'tunnel49/tackler' && assertion.ref == 'refs/heads/main'") {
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
		"gcloud iam service-accounts add-iam-policy-binding tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --member=principalSet://iam.googleapis.com/projects/123/locations/global/workloadIdentityPools/github/attribute.repo_env/tunnel49/tackler:apply --role=roles/iam.serviceAccountTokenCreator",
		"gcloud organizations add-iam-policy-binding 42 --member=serviceAccount:tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --role=roles/resourcemanager.organizationAdmin --condition=None",
		"gcloud billing accounts add-iam-policy-binding AAA-BBB --member=serviceAccount:tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --role=roles/billing.admin",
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

func TestRunAgainCreatesNothing(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, false, emptyOrg(
		clitest.Rule{Prefix: "gcloud kms keyrings list", Stdout: "t49-abc123\n"},
		clitest.Rule{Prefix: "gcloud kms keys list --keyring=t49-abc123", Stdout: "t49-def456\n"},
		clitest.Rule{Prefix: "gcloud storage buckets list", Stdout: "t49-tackler-state-ghi789\n"},
		clitest.Rule{Prefix: "gcloud resource-manager folders list --organization=42 --filter=displayName=units", Stdout: "folders/800\n"},
	)...)
	if res := f.Run(bin, t.TempDir(), env); res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	for _, l := range f.Lines() {
		if strings.Contains(l, " create") || strings.HasPrefix(l, "gcloud storage cp") {
			t.Errorf("created on a second run: %s", l)
		}
	}
}

// A run again repairs the identity provider (break-glass), strips the bucket's default reader
// bindings if they are back, and leaves an operator's own policyAdmin alone.
func TestRunAgainRepairs(t *testing.T) {
	bin := clitest.Build(t, "./cmd/gcp-bootstrap")
	f := clitest.NewFake(t, false, emptyOrg(
		clitest.Rule{Prefix: "gcloud iam workload-identity-pools providers describe tackler", Stdout: "DELETED\n"},
		clitest.Rule{Prefix: "gcloud kms keyrings list", Stdout: "t49-abc123\n"},
		clitest.Rule{Prefix: "gcloud kms keys list --keyring=t49-abc123", Stdout: "t49-def456\n"},
		clitest.Rule{Prefix: "gcloud storage buckets list", Stdout: "t49-s\n"},
		// Only the object reader binding came back; it sits next to the conditional grants.
		clitest.Rule{Prefix: "gcloud storage buckets get-iam-policy gs://t49-s", Contains: "--format=json", Stdout: `{"bindings":[{"role":"roles/storage.legacyObjectReader","members":["projectViewer:t49-seed"]},{"role":"roles/storage.objectViewer","members":["serviceAccount:tackler-bootstrap-ro@t49-seed.iam.gserviceaccount.com"],"condition":{"title":"0-bootstrap only"}}]}`},
		// The policy already holds conditional grants: gcloud refuses, without a terminal, to
		// remove a binding unless the condition is given.
		clitest.Rule{Prefix: "gcloud storage buckets remove-iam-policy-binding gs://t49-s --member=projectViewer:t49-seed --role=roles/storage.legacyObjectReader --condition=None"},
		clitest.Rule{Prefix: "gcloud storage buckets remove-iam-policy-binding", Code: 1, Stderr: "ERROR: Removing a binding without specifying a condition from a policy containing conditions is prohibited in non-interactive mode."},
		clitest.Rule{Prefix: "gcloud organizations get-iam-policy 42", Contains: "--format=json", Stdout: `{"bindings":[{"role":"roles/orgpolicy.policyAdmin","members":["user:admin@tunnel49.net"]}]}`},
		clitest.Rule{Prefix: "gcloud resource-manager folders list --organization=42 --filter=displayName=units", Stdout: "folders/800\n"},
	)...)
	if res := f.Run(bin, t.TempDir(), env); res.Code != 0 {
		t.Fatalf("%+v", res)
	}
	for _, want := range []string{
		"gcloud iam workload-identity-pools providers undelete tackler --location=global --workload-identity-pool=github",
		"gcloud iam workload-identity-pools providers update-oidc tackler --location=global --workload-identity-pool=github --display-name=tackler --issuer-uri=https://token.actions.githubusercontent.com --attribute-mapping=google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.environment=assertion.environment,attribute.ref=assertion.ref,attribute.repo_env=assertion.repository + ':' + assertion.environment --attribute-condition=assertion.repository == 'tunnel49/tackler' && assertion.ref == 'refs/heads/main'",
		"gcloud storage buckets remove-iam-policy-binding gs://t49-s --member=projectViewer:t49-seed --role=roles/storage.legacyObjectReader --condition=None",
	} {
		if !f.Has(want) {
			t.Errorf("missing call:\n  %s", want)
		}
	}
	for _, l := range f.Lines() {
		if strings.Contains(l, "legacyBucketReader") && strings.Contains(l, "remove-iam-policy-binding") {
			t.Errorf("removed a binding that wasn't there: %s", l)
		}
		if strings.Contains(l, "--member=user:") && strings.Contains(l, "-iam-policy-binding") {
			t.Errorf("touched the operator's own policyAdmin: %s", l)
		}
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
	f := clitest.NewFake(t, true,
		clitest.Rule{Prefix: "gcloud projects describe t49-seed", Stdout: "123\n"},
		clitest.Rule{Prefix: "gcloud resource-manager folders create --display-name=units", Stdout: "folders/800\n"},
		clitest.Rule{Prefix: "gcloud storage buckets get-iam-policy", Stdout: newBucketPolicy},
	)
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
	if res.Code != 2 || !strings.Contains(res.Output, "PROJECT=") || len(f.Calls()) != 0 {
		t.Fatalf("%+v, calls %v", res, f.Lines())
	}
}
