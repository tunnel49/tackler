package main

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

// fakeGcloud answers like gcloud on an empty organization: every describe fails, lists are
// empty, creates succeed. exist lists command prefixes that succeed as already there.
type fakeGcloud struct {
	calls  []string
	stdin  map[string]string
	exist  []string
	values map[string]string // command prefix → output
	fail   string            // command prefix that fails
}

func (f *fakeGcloud) run(stdin string, args ...string) (string, error) {
	line := strings.Join(args, " ")
	f.calls = append(f.calls, line)
	if len(args) == 3 && args[0] == "org-policies" && args[1] == "set-policy" {
		b, _ := os.ReadFile(args[2])
		stdin = string(b)
	}
	if stdin != "" {
		if f.stdin == nil {
			f.stdin = map[string]string{}
		}
		f.stdin[line] = stdin
	}
	if f.fail != "" && strings.HasPrefix(line, f.fail) {
		return "", errors.New("denied")
	}
	for p, v := range f.values {
		if strings.HasPrefix(line, p) {
			return v, nil
		}
	}
	for _, p := range f.exist {
		if strings.HasPrefix(line, p) {
			return "", nil
		}
	}
	if strings.Contains(line, " describe ") || strings.HasSuffix(line, " describe") {
		return "", errors.New("NOT_FOUND")
	}
	return "", nil
}

func newFake() *fakeGcloud {
	return &fakeGcloud{values: map[string]string{
		"projects describe t49-seed": "123",
		"resource-manager folders list --organization=42 --filter=displayName=foundation": "folders/700",
		"resource-manager folders create --display-name=units":                            "folders/800",
		"config get-value account": "admin@tunnel49.net",
	}}
}

var testConfig = config{Project: "t49-seed", Org: "42", Billing: "AAA-BBB", Repo: "tunnel49/tackler", Bucket: "t49-seed-tackler-state"}

func has(t *testing.T, calls []string, want string) {
	t.Helper()
	for _, c := range calls {
		if c == want {
			return
		}
	}
	t.Errorf("missing call:\n  %s", want)
}

func TestFromEmptyOrganization(t *testing.T) {
	f := newFake()
	vars, err := (&bootstrap{c: testConfig, g: f.run, out: io.Discard}).Run()
	if err != nil {
		t.Fatal(err)
	}
	has(t, f.calls, "iam workload-identity-pools providers create-oidc tackler --location=global --workload-identity-pool=github --display-name=tackler --issuer-uri=https://token.actions.githubusercontent.com --attribute-mapping=google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.environment=assertion.environment,attribute.ref=assertion.ref --attribute-condition=assertion.repository == 'tunnel49/tackler' && assertion.ref == 'refs/heads/main'")
	has(t, f.calls, "kms keys create state-0-bootstrap --keyring=tackler --location=europe-north1 --purpose=encryption --protection-level=software")
	has(t, f.calls, "storage buckets create gs://t49-seed-tackler-state --location=europe-north1 --uniform-bucket-level-access --public-access-prevention")
	has(t, f.calls, "storage buckets update gs://t49-seed-tackler-state --versioning")
	has(t, f.calls, "iam service-accounts add-iam-policy-binding tackler-bootstrap-ro@t49-seed.iam.gserviceaccount.com --member=principalSet://iam.googleapis.com/projects/123/locations/global/workloadIdentityPools/github/attribute.environment/plan --role=roles/iam.serviceAccountTokenCreator")
	has(t, f.calls, "iam service-accounts add-iam-policy-binding tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --member=principalSet://iam.googleapis.com/projects/123/locations/global/workloadIdentityPools/github/attribute.environment/apply --role=roles/iam.serviceAccountTokenCreator")
	has(t, f.calls, `storage buckets add-iam-policy-binding gs://t49-seed-tackler-state --member=serviceAccount:tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --role=roles/storage.objectUser --condition=title=0-bootstrap only,expression=resource.type == "storage.googleapis.com/Bucket" || resource.name.startsWith("projects/_/buckets/t49-seed-tackler-state/objects/0-bootstrap/")`)
	has(t, f.calls, "organizations add-iam-policy-binding 42 --member=serviceAccount:tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --role=roles/resourcemanager.organizationAdmin --condition=None")
	has(t, f.calls, "billing accounts add-iam-policy-binding AAA-BBB --member=serviceAccount:tackler-bootstrap-rw@t49-seed.iam.gserviceaccount.com --role=roles/billing.admin")
	has(t, f.calls, "storage cp - gs://t49-seed-tackler-state/outputs/1-resman.json --content-type=application/json")
	if got := f.stdin["storage cp - gs://t49-seed-tackler-state/outputs/1-resman.json --content-type=application/json"]; got != `{"units":{}}` {
		t.Errorf("outputs/1-resman.json: %q", got)
	}

	// Org policies come last, after every grant.
	last := f.calls[len(f.calls)-1]
	if !strings.HasPrefix(last, "org-policies set-policy") {
		t.Errorf("last call: %s", last)
	}
	if !strings.Contains(f.stdin[last], "gcp.resourceLocations") || !strings.Contains(f.stdin[last], "in:eu-locations") {
		t.Errorf("EU policy: %q", f.stdin[last])
	}

	want := map[string]string{
		"GCP_WIF_PROVIDER":      "projects/123/locations/global/workloadIdentityPools/github/providers/tackler",
		"GCP_KMS_KEYRING":       "projects/t49-seed/locations/europe-north1/keyRings/tackler",
		"GCP_STATE_BUCKET":      "t49-seed-tackler-state",
		"GCP_FOUNDATION_FOLDER": "700",
		"GCP_UNITS_FOLDER":      "800",
	}
	got := map[string]string{}
	for _, v := range vars {
		got[v[0]] = v[1]
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if len(vars) != 8 {
		t.Errorf("%d variables, want 8", len(vars))
	}
}

func TestRunAgainCreatesNothing(t *testing.T) {
	f := newFake()
	f.exist = []string{"iam workload-identity-pools", "kms keyrings describe", "kms keys describe", "storage buckets describe", "storage objects describe", "iam service-accounts describe"}
	f.values["resource-manager folders list --organization=42 --filter=displayName=units"] = "folders/800"
	if _, err := (&bootstrap{c: testConfig, g: f.run, out: io.Discard}).Run(); err != nil {
		t.Fatal(err)
	}
	for _, c := range f.calls {
		if strings.Contains(c, " create") || strings.HasPrefix(c, "storage cp") {
			t.Errorf("created on a second run: %s", c)
		}
	}
}

func TestStopsWithoutFoundation(t *testing.T) {
	f := newFake()
	delete(f.values, "resource-manager folders list --organization=42 --filter=displayName=foundation")
	_, err := (&bootstrap{c: testConfig, g: f.run, out: io.Discard}).Run()
	if err == nil || !strings.Contains(err.Error(), "no folder foundation") {
		t.Fatalf("got %v", err)
	}
	for _, c := range f.calls {
		if strings.Contains(c, "service-accounts") || strings.HasPrefix(c, "org-policies") {
			t.Errorf("went on after a missing folder: %s", c)
		}
	}
}

func TestStopsBeforePoliciesOnAFailedGrant(t *testing.T) {
	f := newFake()
	f.fail = "organizations add-iam-policy-binding 42 --member=serviceAccount:"
	if _, err := (&bootstrap{c: testConfig, g: f.run, out: io.Discard}).Run(); err == nil {
		t.Fatal("want an error")
	}
	for _, c := range f.calls {
		if strings.HasPrefix(c, "org-policies") {
			t.Errorf("set org policies after a failed grant: %s", c)
		}
	}
}

func TestConfigFromEnv(t *testing.T) {
	env := map[string]string{"PROJECT": "p", "ORG": "1", "BILLING": "b"}
	c, err := configFromEnv(func(k string) string { return env[k] })
	if err != nil || c.Repo != "tunnel49/tackler" || c.Bucket != "p-tackler-state" {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err := configFromEnv(func(string) string { return "" }); err == nil || !strings.Contains(err.Error(), "PROJECT=") {
		t.Fatalf("got %v", err)
	}
}
