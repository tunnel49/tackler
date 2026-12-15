package bootstrap_test

import (
	"io"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Scenario: A run prints what the preview showed (design.md Decision 5: all additions first,
// then all removals, so access never falls below the minimal during a run). The project,
// read first, has a removal; stage 0's key, read later, an addition.
func TestAdditionsBeforeRemovals(t *testing.T) {
	const ro = "serviceAccount:tackler-bootstrap-ro@p.iam.gserviceaccount.com"
	plan := "principalSet://iam.googleapis.com/projects/1/locations/global/workloadIdentityPools/github/attribute.repo_env/o/r:plan"
	bucketCond := bootstrap.ReadOnlyBucketCondition("b", "0-bootstrap")
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	empty := ok("{}\n")
	fake := fakecli.InProcess(t)
	fake.Answer(t,
		fakecli.Prefix(ok("1\n"), "gcloud", "projects", "describe", "p"),
		fakecli.Prefix(ok("r\n"), "gcloud", "kms", "keyrings", "list"),
		fakecli.Prefix(ok(`[{"name":"projects/p/locations/europe-north1/keyRings/r/cryptoKeys/k0","labels":{"tackler-role":"state-0-bootstrap"}},`+
			`{"name":"k1","labels":{"tackler-role":"state-1-resman"}},{"name":"k2","labels":{"tackler-role":"state-2-workloads"}}]`), "gcloud", "kms", "keys", "list"),
		fakecli.Prefix(ok(`{"name":"projects/p/roles/tacklerKeyLister","includedPermissions":["cloudkms.cryptoKeys.list","cloudkms.cryptoKeyVersions.list"]}`), "gcloud", "iam", "roles", "describe"),
		fakecli.Prefix(ok("folders/f1\n"), "gcloud", "resource-manager", "folders", "list"),
		fakecli.Prefix(empty, "gcloud", "resource-manager", "folders", "get-iam-policy"),
		fakecli.Prefix(ok("b\n"), "gcloud", "storage", "buckets", "list"),
		fakecli.Prefix(ok(`{"bindings":[{"role":"roles/viewer","members":["`+ro+`"]}]}`), "gcloud", "projects", "get-iam-policy", "p"),
		fakecli.Prefix(empty, "gcloud", "organizations", "get-iam-policy"),
		fakecli.Prefix(empty, "gcloud", "billing", "accounts", "get-iam-policy"),
		fakecli.Prefix(empty, "gcloud", "kms", "keyrings", "get-iam-policy"),
		fakecli.Prefix(empty, "gcloud", "kms", "keys", "get-iam-policy"),
		fakecli.Prefix(ok(`{"bindings":[{"role":"roles/storage.objectViewer","members":["`+ro+`"],"condition":{"title":"`+
			bucketCond.Title+`","expression":`+quote(bucketCond.Expression)+`}}]}`), "gcloud", "storage", "buckets", "get-iam-policy"),
		fakecli.Prefix(empty, "gcloud", "secrets", "get-iam-policy"),
		fakecli.Prefix(ok(`{"bindings":[{"role":"roles/iam.serviceAccountTokenCreator","members":["`+plan+`"]}]}`), "gcloud", "iam", "service-accounts", "get-iam-policy"),
		fakecli.Prefix(ok(""), "gcloud", "projects", "remove-iam-policy-binding"),
		fakecli.Prefix(ok(""), "gcloud", "kms", "keys", "add-iam-policy-binding"),
		fakecli.Prefix(ok(""), "gcloud", "kms", "keyrings", "add-iam-policy-binding"),
		fakecli.Prefix(ok(""), "gcloud", "storage", "buckets", "add-iam-policy-binding"),
		fakecli.Prefix(ok(""), "gcloud", "storage", "buckets", "remove-iam-policy-binding"),
		fakecli.Prefix(ok(""), "gcloud", "iam", "service-accounts", "add-iam-policy-binding"),
	)
	var errb strings.Builder
	code := bootstrap.Main(fake.Runner(), t.TempDir(), []string{"access"}, []string{"PROJECT=p", "ORG=o1", "BILLING=b1", "REPO=o/r"}, io.Discard, &errb)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	var verbs []string
	for _, c := range fake.Calls(t) {
		if c.Unscripted {
			t.Errorf("unscripted: %s", c.Line())
		}
		// design.md Decision 2: the seed project for the program's calls only.
		if v, ok := c.Getenv("CLOUDSDK_CORE_PROJECT"); !ok || v != "p" {
			t.Errorf("CLOUDSDK_CORE_PROJECT = %q (%v): %s", v, ok, c.Line())
		}
		for i, a := range c.Args {
			if strings.HasSuffix(a, "-iam-policy-binding") {
				verbs = append(verbs, strings.Join(c.Args[:i+1], " "))
			}
		}
	}
	// The project's removal comes last, after every addition (on keys, the ring, the bucket
	// and the accounts, all read after the project).
	if len(verbs) < 2 || verbs[len(verbs)-1] != "projects remove-iam-policy-binding" {
		t.Fatalf("changes in order %q, want the project's removal last", verbs)
	}
	seenRemove := false
	for _, v := range verbs {
		isRemove := strings.Contains(v, "remove-")
		if seenRemove && !isRemove {
			t.Errorf("an addition after a removal: %q", verbs)
		}
		seenRemove = seenRemove || isRemove
	}
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"` }
