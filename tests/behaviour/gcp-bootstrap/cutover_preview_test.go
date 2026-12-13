package gcpbootstrap_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// Requirement: The cut-over preview shows every change and makes none.

// bucketWrites are the calls of res that write, move or delete an object in a bucket: a gcloud
// storage call that isn't a read, or a tofu call that writes a state through the gcs backend
// (one made in a directory initialised with a bucket, or one that migrates a state).
func bucketWrites(res newRun) []fakecli.Call {
	gcs := map[string]bool{}
	var out []fakecli.Call
	for _, c := range res.Calls {
		switch c.Program {
		case "gcloud":
			if len(c.Args) < 2 || c.Args[0] != "storage" {
				continue
			}
			for _, a := range c.Args[1:] {
				switch a {
				case "cp", "mv", "rm", "rsync", "update", "compose", "restore":
					out = append(out, c)
				}
			}
		case "tofu":
			if c.Is("tofu", "init") && hasArg(c, "-backend-config=bucket") {
				gcs[c.Dir] = true
			}
			if hasArg(c, "-migrate-state") || hasArg(c, "-force-copy") {
				out = append(out, c)
				continue
			}
			for _, w := range [][]string{{"state", "push"}, {"state", "mv"}, {"state", "rm"}, {"import"}, {"apply"}} {
				if c.Is("tofu", w...) && gcs[c.Dir] {
					out = append(out, c)
				}
			}
		}
	}
	return out
}

// stateCopies are the files under dir that hold an OpenTofu state, plain or encrypted (a
// "lineage" or "encrypted_data" key), skipping the clone's code.
func stateCopies(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.HasSuffix(p, ".tf") || strings.HasSuffix(p, ".hcl") || strings.HasSuffix(p, ".yaml") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(data)
		if strings.HasSuffix(p, ".tfstate") || strings.HasSuffix(p, ".tfstate.backup") ||
			strings.Contains(s, `"lineage"`) || strings.Contains(s, `"encrypted_data"`) {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Scenario: The preview changes nothing
func TestCutoverPreviewChangesNothing(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	changesNothing(t, res.Result)
	for _, c := range res.Calls {
		if c.Program == "gcloud" && (c.Refused || isChanging(c)) {
			t.Errorf("the preview made a gcloud call that changes something: %s", c.Line())
		}
		// The rehearsal's refresh (design.md Decision 2) is the only apply: it changes no object.
		if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") {
			t.Errorf("the preview applied a change: %s", c.Line())
		}
	}
	for _, c := range bucketWrites(res) {
		t.Errorf("the preview wrote to the state bucket: %s", c.Line())
	}
	for _, dir := range []string{res.home, res.Dir} {
		if p := stateCopies(t, dir); len(p) > 0 {
			t.Errorf("the preview left a copy of a state behind: %v", p)
		}
	}
}

// Requirement: The cut-over takes main's states over.

// Scenario: Entries at the same address are kept
func TestCutoverEntriesAtTheSameAddressAreKept(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	for _, a := range []string{`google_folder.units`, `google_kms_crypto_key.state["resman"]`} {
		if strings.Contains(res.Stdout, a) {
			t.Errorf("the preview has a line for %s, which is kept at the same address\n%s", a, res.Stdout)
		}
	}
}

// stageSection is the part of out under the heading of stage: from the line that starts with
// "Stage <stage>" to the next line that starts with "Stage ".
func stageSection(out, stage string) string {
	var b strings.Builder
	in := false
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "Stage ") {
			in = strings.HasPrefix(line, "Stage "+stage)
			continue
		}
		if in {
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}

// hasLineWith reports whether a line of text holds every part.
func hasLineWith(text string, parts ...string) bool {
	for _, line := range strings.Split(text, "\n") {
		all := true
		for _, p := range parts {
			all = all && strings.Contains(line, p)
		}
		if all {
			return true
		}
	}
	return false
}

// Scenario: The preview lists the changes per stage
func TestCutoverPreviewListsMoves(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	for stage, moves := range map[string][][2]string{
		"0-bootstrap": {
			{`google_kms_crypto_key_iam_member.app_sign["labels apply"]`, `google_kms_crypto_key_iam_member.app_sign["labels"]`},
			{`google_secret_manager_secret_iam_member.gandi["gandi-write apply"]`, `google_secret_manager_secret_iam_member.gandi["gandi-write"]`},
			{`google_project_iam_member.seed["bootstrap-rw roles/iam.serviceAccountAdmin"]`, `google_project_iam_member.stage["bootstrap-rw roles/iam.serviceAccountAdmin"]`},
		},
		"1-resman": {
			{`google_folder_iam_member.workloads["weave rw roles/resourcemanager.projectCreator"]`, `google_folder_iam_member.unit["weave roles/resourcemanager.projectCreator"]`},
		},
	} {
		section := stageSection(res.Stdout, stage)
		for _, m := range moves {
			if !strings.Contains(section, m[0]+" → "+m[1]) {
				t.Errorf("under the heading of %s, no line %s → %s\nstdout:\n%s", stage, m[0], m[1], res.Stdout)
			}
		}
	}
}

// Scenario: The preview lists the changes per stage
func TestCutoverPreviewSaysADataSourceIsDroppedFromTheState(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	a := `data.google_project.seed`
	if !hasLineWith(section, a, "dropped from the state", "read again") {
		t.Errorf("under the heading of 0-bootstrap, no line saying %s is dropped from the state and read again by the stage's code\nstdout:\n%s", a, res.Stdout)
	}
	if hasLineWith(section, a, "stays live") {
		t.Errorf("says the data source %s stays live, where it is a read, not an object\nstdout:\n%s", a, res.Stdout)
	}
}

// Requirement: Main's organization baseline is kept.

// Scenario: The organization baseline is kept (preview side)
func TestCutoverPreviewHasNoLineForTheOrganizationBaseline(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true, states: baselineStates()})
	exitZero(t, res.Result)
	for _, a := range organizationBaseline {
		if strings.Contains(res.Stdout, a) {
			t.Errorf("the preview has a line for %s, which is kept at the same address\nstdout:\n%s", a, res.Stdout)
		}
	}
}

// Requirement: Grants the rebuild drops stay in the state.

// Scenario: A dropped read-only grant stays for the first Apply
func TestCutoverPreviewListsDroppedGrantsAsDestroyed(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for _, a := range []string{
		`google_project_iam_member.seed["bootstrap-ro roles/viewer"]`,
		`google_kms_crypto_key_iam_member.app_sign["readonly plan"]`,
	} {
		if !hasLineWith(section, a, "destroy", "⚠") {
			t.Errorf("under the heading of 0-bootstrap, no flagged line saying the first Apply destroys %s\nstdout:\n%s", a, res.Stdout)
		}
		if hasLineWith(section, a, "→") || hasLineWith(section, a, "stays live") {
			t.Errorf("%s is moved or removed from the state, where it stays at its address\nstdout:\n%s", a, res.Stdout)
		}
	}
}

// Requirement: A replacement or destroy other than a grant stops it.

// Scenario: An address it can't place stops it
func TestCutoverAddressItCantPlaceStops(t *testing.T) {
	states := map[string][]string{
		"0-bootstrap": mainStates["0-bootstrap"],
		"1-resman":    append(append([]string(nil), mainStates["1-resman"]...), `google_folder.extra`),
	}
	for _, preview := range []bool{true, false} {
		t.Run(fmt.Sprintf("PLAN=1 %v", preview), func(t *testing.T) {
			res := runCutover(t, cutoverOrg{preview: preview, states: states})
			stoppedChangingNothing(t, res)
			mentions(t, res.Result, "1-resman", "google_folder.extra")
		})
	}
}

// Requirement: Live objects in no state are imported.

// programMadeImports is the organization of Scenario "A program-made object outside main's state
// is imported": the folder units and the grant of roles/billing.admin to tackler-bootstrap-rw
// are live, and main's stage 0 state holds neither. It returns the org and the imports
// expected, address → ID.
func programMadeImports() (cutoverOrg, map[string]string) {
	var held []string
	for _, a := range mainStates["0-bootstrap"] {
		if a != `google_folder.units` {
			held = append(held, a)
		}
	}
	rw := "serviceAccount:tackler-bootstrap-rw@" + seed + ".iam.gserviceaccount.com"
	grant := `google_billing_account_iam_member.stage["bootstrap-rw roles/billing.admin"]`
	// What OpenTofu plans for stage 0 once main's entries are moved and removed: both created.
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: `google_folder.units`, Actions: []string{"create"},
			After: map[string]any{"display_name": "units", "parent": "organizations/" + orgID}},
		{Address: grant, Actions: []string{"create"},
			After: map[string]any{"billing_account_id": billing, "role": "roles/billing.admin", "member": rw}},
	}}
	policy := `{"bindings": [{"role": "roles/billing.admin", "members": ["` + rw + `", "user:owner@example.com"]}]}` + "\n"
	return cutoverOrg{
		states: map[string][]string{"0-bootstrap": held, "1-resman": mainStates["1-resman"]},
		first: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json"),
			fakecli.Prefix(fakecli.Answer{Stdout: "folders/" + unitsFolder + "\n"}, "gcloud", "resource-manager", "folders", "list"),
			fakecli.Prefix(fakecli.Answer{Stdout: policy}, "gcloud", "billing", "accounts", "get-iam-policy", billing),
		},
	}, map[string]string{
		`google_folder.units`: "folders/" + unitsFolder,
		grant:                 billing + " roles/billing.admin " + rw,
	}
}

// Scenario: A program-made object outside main's state is imported
func TestCutoverPreviewListsImports(t *testing.T) {
	r, imports := programMadeImports()
	r.preview = true
	res := runCutover(t, r)
	exitZero(t, res.Result)
	changesNothing(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for address, id := range imports {
		if line := address + " = " + id; !strings.Contains(section, line) {
			t.Errorf("under the heading of 0-bootstrap, no import %s\nstdout:\n%s", line, res.Stdout)
		}
	}
}

// Scenario: A program-made object outside main's state is imported
func TestCutoverPreviewListsImportsOfEachProgramMadeType(t *testing.T) {
	sa := func(id string) string { return "tackler-" + id + "@" + seed + ".iam.gserviceaccount.com" }
	rw := "serviceAccount:" + sa("bootstrap-rw")
	ringPath := "projects/" + seed + "/locations/" + location + "/keyRings/" + ring
	stateKey := ringPath + "/cryptoKeys/" + cutoverKeys["state-0-bootstrap"]
	pool := "projects/" + projectNumber + "/locations/global/workloadIdentityPools/github"
	apply := "principalSet://iam.googleapis.com/" + pool + "/attribute.approved/" + repo + ":apply"
	condition := map[string]any{"title": "0-bootstrap only", "expression": `resource.type == "storage.googleapis.com/Bucket" || resource.name.startsWith("projects/_/buckets/` + bucket + `/objects/0-bootstrap/")`}
	policy := func(role, member string, cond map[string]any) string {
		b := map[string]any{"role": role, "members": []string{member, "user:owner@example.com"}}
		if cond != nil {
			b["condition"] = cond
		}
		data, err := json.Marshal(map[string]any{"bindings": []any{b}})
		if err != nil {
			t.Fatal(err)
		}
		return string(data) + "\n"
	}
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }

	// Each create of the rehearsal's plan (objects the program made, all missing from main's
	// state), as OpenTofu shows it: a value taken from an object that is created too is unknown,
	// so left out of after. Then the import line the preview prints, and the read that finds it.
	for _, tc := range []struct {
		address, typ string
		after        map[string]any
		want         string
		read         fakecli.Rule
	}{
		{`google_project_service.seed["sts.googleapis.com"]`, "google_project_service",
			map[string]any{"project": seed, "service": "sts.googleapis.com"},
			seed + "/sts.googleapis.com",
			fakecli.Prefix(ok("iam.googleapis.com\nsts.googleapis.com\n"), "gcloud", "services", "list")},
		{`google_iam_workload_identity_pool.github`, "google_iam_workload_identity_pool",
			map[string]any{"project": seed, "workload_identity_pool_id": "github"},
			"projects/" + seed + "/locations/global/workloadIdentityPools/github",
			fakecli.Prefix(ok(pool+"\n"), "gcloud", "iam", "workload-identity-pools", "describe", "github")},
		{`google_iam_workload_identity_pool_provider.tackler`, "google_iam_workload_identity_pool_provider",
			map[string]any{"project": seed, "workload_identity_pool_id": "github", "workload_identity_pool_provider_id": "tackler"},
			"projects/" + seed + "/locations/global/workloadIdentityPools/github/providers/tackler",
			fakecli.Prefix(ok(pool+"/providers/tackler\n"), "gcloud", "iam", "workload-identity-pools", "providers", "describe", "tackler")},
		{`google_kms_key_ring.tackler`, "google_kms_key_ring",
			map[string]any{"project": seed, "name": ring, "location": location},
			ringPath, fakecli.Rule{}},
		{`google_kms_crypto_key.state["bootstrap"]`, "google_kms_crypto_key",
			map[string]any{"name": cutoverKeys["state-0-bootstrap"], "key_ring": ringPath},
			stateKey, fakecli.Rule{}},
		{`google_storage_bucket.state`, "google_storage_bucket",
			map[string]any{"project": seed, "name": bucket},
			seed + "/" + bucket, fakecli.Rule{}},
		{`google_service_account.tackler["bootstrap-rw"]`, "google_service_account",
			map[string]any{"project": seed, "account_id": "tackler-bootstrap-rw"},
			"projects/" + seed + "/serviceAccounts/" + sa("bootstrap-rw"), fakecli.Rule{}},
		{`google_service_account_iam_member.impersonate["bootstrap-rw"]`, "google_service_account_iam_member",
			map[string]any{"role": "roles/iam.serviceAccountTokenCreator", "member": apply},
			"projects/" + seed + "/serviceAccounts/" + sa("bootstrap-rw") + " roles/iam.serviceAccountTokenCreator " + apply,
			fakecli.Prefix(ok(policy("roles/iam.serviceAccountTokenCreator", apply, nil)), "gcloud", "iam", "service-accounts", "get-iam-policy", sa("bootstrap-rw"))},
		{`google_project_iam_member.stage["bootstrap-rw roles/iam.serviceAccountAdmin"]`, "google_project_iam_member",
			map[string]any{"project": seed, "role": "roles/iam.serviceAccountAdmin"},
			seed + " roles/iam.serviceAccountAdmin " + rw,
			fakecli.Prefix(ok(policy("roles/iam.serviceAccountAdmin", rw, nil)), "gcloud", "projects", "get-iam-policy", seed)},
		{`google_organization_iam_member.stage["bootstrap-rw roles/resourcemanager.folderAdmin"]`, "google_organization_iam_member",
			map[string]any{"org_id": orgID, "role": "roles/resourcemanager.folderAdmin"},
			orgID + " roles/resourcemanager.folderAdmin " + rw,
			fakecli.Prefix(ok(policy("roles/resourcemanager.folderAdmin", rw, nil)), "gcloud", "organizations", "get-iam-policy", orgID)},
		{`google_kms_key_ring_iam_member.find_keys["apply"]`, "google_kms_key_ring_iam_member",
			map[string]any{"role": "roles/cloudkms.viewer", "member": apply},
			ringPath + " roles/cloudkms.viewer " + apply,
			fakecli.Prefix(ok(policy("roles/cloudkms.viewer", apply, nil)), "gcloud", "kms", "keyrings", "get-iam-policy", ring)},
		{`google_kms_crypto_key_iam_member.state["bootstrap-rw"]`, "google_kms_crypto_key_iam_member",
			map[string]any{"role": "roles/cloudkms.cryptoKeyEncrypterDecrypter"},
			stateKey + " roles/cloudkms.cryptoKeyEncrypterDecrypter " + rw,
			fakecli.Prefix(ok(policy("roles/cloudkms.cryptoKeyEncrypterDecrypter", rw, nil)), "gcloud", "kms", "keys", "get-iam-policy", cutoverKeys["state-0-bootstrap"])},
		{`google_storage_bucket_iam_member.state["bootstrap-rw"]`, "google_storage_bucket_iam_member",
			map[string]any{"bucket": bucket, "role": "roles/storage.objectUser", "condition": []any{condition}},
			bucket + " roles/storage.objectUser " + rw + " 0-bootstrap only",
			fakecli.Prefix(ok(policy("roles/storage.objectUser", rw, condition)), "gcloud", "storage", "buckets", "get-iam-policy", "gs://"+bucket)},
	} {
		t.Run(tc.address, func(t *testing.T) {
			plan := tofuplan.Plan{Changes: []tofuplan.Change{{Address: tc.address, Actions: []string{"create"}, After: tc.after}}}
			first := []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json")}
			if tc.read.Program != "" {
				first = append(first, tc.read)
			}
			res := runCutover(t, cutoverOrg{preview: true, first: first})
			exitZero(t, res.Result)
			changesNothing(t, res.Result)
			if line := tc.address + " = " + tc.want; !strings.Contains(stageSection(res.Stdout, "0-bootstrap"), line) {
				t.Errorf("under the heading of 0-bootstrap, no import %s\nstdout:\n%s\nstderr:\n%s", line, res.Stdout, res.Stderr)
			}
		})
	}
}

// Scenario: A baseline object outside main's state is imported
func TestCutoverPreviewListsImportsOfEachBaselineType(t *testing.T) {
	const logs = "t49-ab12cd"
	const sinkWriter = "serviceAccount:o100000000001-123456@gcp-sa-logging.iam.gserviceaccount.com"
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	// The logs project, found by its label: what is in it is created too, so its ID is unknown
	// in the plan.
	project := fakecli.Prefix(ok(logs+"\n"), "gcloud", "projects", "list", "--filter=labels.tackler-role=audit-logs")
	// The policies set on the organization (none of a constraint means Google's default).
	orgPolicies := fakecli.Prefix(ok("organizations/"+orgID+"/policies/gcp.resourceLocations\norganizations/"+orgID+"/policies/iam.disableServiceAccountKeyUpload\n"),
		"gcloud", "org-policies", "list", "--organization="+orgID)

	// Each create of the rehearsal's plan (the baseline's objects, all missing from main's
	// state), as OpenTofu shows it; then the import line the preview prints, and the reads that
	// find the object.
	for _, tc := range []struct {
		address string
		after   map[string]any
		want    string
		reads   []fakecli.Rule
	}{
		{`google_project_service.logs["logging.googleapis.com"]`,
			map[string]any{"service": "logging.googleapis.com", "disable_on_destroy": false},
			logs + "/logging.googleapis.com",
			[]fakecli.Rule{fakecli.Prefix(ok("bigquery.googleapis.com\nlogging.googleapis.com\n"), "gcloud", "services", "list", "--enabled", "--project="+logs)}},
		{`google_logging_project_bucket_config.audit`,
			map[string]any{"location": location, "bucket_id": "audit-logs", "retention_days": 365},
			"projects/" + logs + "/locations/" + location + "/buckets/audit-logs",
			[]fakecli.Rule{fakecli.Prefix(ok("projects/"+logs+"/locations/"+location+"/buckets/audit-logs\n"),
				"gcloud", "logging", "buckets", "describe", "audit-logs", "--location="+location, "--project="+logs)}},
		{`google_logging_organization_sink.audit`,
			map[string]any{"name": "audit-logs", "org_id": orgID, "include_children": true},
			"organizations/" + orgID + "/sinks/audit-logs",
			[]fakecli.Rule{fakecli.Prefix(ok("audit-logs\n"), "gcloud", "logging", "sinks", "describe", "audit-logs", "--organization="+orgID)}},
		{`google_project_iam_member.audit_sink`,
			map[string]any{"role": "roles/logging.bucketWriter"},
			logs + " roles/logging.bucketWriter " + sinkWriter,
			[]fakecli.Rule{
				fakecli.Prefix(ok(sinkWriter+"\n"), "gcloud", "logging", "sinks", "describe", "audit-logs", "--organization="+orgID),
				fakecli.Prefix(ok(`{"bindings": [{"role": "roles/logging.bucketWriter", "members": ["`+sinkWriter+`"]}]}`+"\n"),
					"gcloud", "projects", "get-iam-policy", logs),
			}},
		{`google_bigquery_dataset.billing`,
			map[string]any{"dataset_id": "billing_export", "location": "EU", "friendly_name": "Billing export"},
			"projects/" + logs + "/datasets/billing_export",
			[]fakecli.Rule{fakecli.Prefix(ok(`{"kind": "bigquery#dataset", "id": "`+logs+`:billing_export", "datasetReference": {"datasetId": "billing_export", "projectId": "`+logs+`"}}`+"\n"),
				"bq", "show", "--format=prettyjson", logs+":billing_export")}},
		{`google_org_policy_policy.boolean["iam.disableServiceAccountKeyUpload"]`,
			map[string]any{"name": "organizations/" + orgID + "/policies/iam.disableServiceAccountKeyUpload", "parent": "organizations/" + orgID},
			"organizations/" + orgID + "/policies/iam.disableServiceAccountKeyUpload",
			[]fakecli.Rule{orgPolicies}},
		{`google_org_policy_policy.list["gcp.resourceLocations"]`,
			map[string]any{"name": "organizations/" + orgID + "/policies/gcp.resourceLocations", "parent": "organizations/" + orgID},
			"organizations/" + orgID + "/policies/gcp.resourceLocations",
			[]fakecli.Rule{orgPolicies}},
		{`google_folder.foundation`,
			map[string]any{"display_name": "foundation", "parent": "organizations/" + orgID},
			"folders/300000000001",
			[]fakecli.Rule{fakecli.Prefix(ok("folders/300000000001\n"), "gcloud", "resource-manager", "folders", "list",
				"--organization="+orgID, "--filter=displayName=foundation")}},
		{`google_organization_iam_member.groups["gcp-organization-admins@tunnel49.net roles/orgpolicy.policyAdmin"]`,
			map[string]any{"org_id": orgID, "role": "roles/orgpolicy.policyAdmin", "member": "group:gcp-organization-admins@tunnel49.net"},
			orgID + " roles/orgpolicy.policyAdmin group:gcp-organization-admins@tunnel49.net",
			[]fakecli.Rule{fakecli.Prefix(ok(`{"bindings": [{"role": "roles/orgpolicy.policyAdmin", "members": ["group:gcp-organization-admins@tunnel49.net"]}]}`+"\n"),
				"gcloud", "organizations", "get-iam-policy", orgID)}},
		{`google_billing_account_iam_member.groups["gcp-billing-admins@tunnel49.net roles/billing.admin"]`,
			map[string]any{"billing_account_id": billing, "role": "roles/billing.admin", "member": "group:gcp-billing-admins@tunnel49.net"},
			billing + " roles/billing.admin group:gcp-billing-admins@tunnel49.net",
			[]fakecli.Rule{fakecli.Prefix(ok(`{"bindings": [{"role": "roles/billing.admin", "members": ["group:gcp-billing-admins@tunnel49.net"]}]}`+"\n"),
				"gcloud", "billing", "accounts", "get-iam-policy", billing)}},
		{`google_project_service.seed["essentialcontacts.googleapis.com"]`,
			map[string]any{"project": seed, "service": "essentialcontacts.googleapis.com"},
			seed + "/essentialcontacts.googleapis.com",
			[]fakecli.Rule{fakecli.Prefix(ok("essentialcontacts.googleapis.com\norgpolicy.googleapis.com\n"), "gcloud", "services", "list", "--enabled", "--project="+seed)}},
		{`google_essential_contacts_contact.org["alerts"]`,
			map[string]any{"parent": "organizations/" + orgID, "language_tag": "en", "notification_category_subscriptions": []any{"SECURITY", "BILLING"}},
			"organizations/" + orgID + "/contacts/400000000002",
			[]fakecli.Rule{fakecli.Prefix(ok(`[{"name": "organizations/`+orgID+`/contacts/400000000001", "email": "someone-else@example.com"},
  {"name": "organizations/`+orgID+`/contacts/400000000002", "email": "`+alertEmail+`", "languageTag": "en"}]`+"\n"),
				"gcloud", "essential-contacts", "list", "--organization="+orgID)}},
	} {
		t.Run(tc.address, func(t *testing.T) {
			plan := tofuplan.Plan{Changes: []tofuplan.Change{{Address: tc.address, Actions: []string{"create"}, After: tc.after}}}
			first := append([]fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json"), project}, tc.reads...)
			res := runCutover(t, cutoverOrg{preview: true, first: first})
			exitZero(t, res.Result)
			changesNothing(t, res.Result)
			if line := tc.address + " = " + tc.want; !strings.Contains(stageSection(res.Stdout, "0-bootstrap"), line) {
				t.Errorf("under the heading of 0-bootstrap, no import %s\nstdout:\n%s\nstderr:\n%s", line, res.Stdout, res.Stderr)
			}
			// Scenario "The alert address reaches stage 0 and is never printed".
			if strings.Contains(res.Stdout+res.Stderr, alertEmail) {
				t.Errorf("printed the alert address")
			}
		})
	}
}

// Scenario: The placeholder handed-on object is not imported
func TestCutoverPlaceholderHandedOnObjectIsNotImported(t *testing.T) {
	const addr = "google_storage_bucket_object.outputs"
	object := "gs://" + bucket + "/outputs/1-resman.json"
	placeholder := fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "outputs/1-resman.json", "generation": "1700000000000009"}` + "\n"},
		"gcloud", "storage", "objects", "describe", object)
	res := runCutover(t, cutoverOrg{preview: true, first: []fakecli.Rule{placeholder}})
	exitZero(t, res.Result)
	section := stageSection(res.Stdout, "1-resman")
	if !hasLineWith(section, addr, "creates", "writes over", "outputs/1-resman.json") {
		t.Errorf("under the heading of 1-resman, no line saying the first Apply creates %s, writing over outputs/1-resman.json\nstdout:\n%s\nstderr:\n%s", addr, res.Stdout, res.Stderr)
	}
	if strings.Contains(res.Stdout, addr+" =") {
		t.Errorf("listed %s as imported\nstdout:\n%s", addr, res.Stdout)
	}
	for _, c := range callsOf(res, "tofu") {
		if c.Is("tofu", "import") && slices.Contains(c.Args, addr) {
			t.Errorf("imported the placeholder: %s", c.Line())
		}
	}
}

// Scenario: A program-made object outside main's state is imported
func TestCutoverPreviewListsImportsOfTypesMainsApplyMayHaveLeftOut(t *testing.T) {
	ringPath := "projects/" + seed + "/locations/" + location + "/keyRings/" + ring
	appKey := ringPath + "/cryptoKeys/" + cutoverKeys["app-labels"]
	plan := "principalSet://iam.googleapis.com/" + pool + "/attribute.repo_env/" + repo + ":plan"
	apply := "principalSet://iam.googleapis.com/" + pool + "/attribute.approved/" + repo + ":apply"
	importEnv := "principalSet://iam.googleapis.com/" + pool + "/attribute.approved/" + repo + ":app-import"
	rw := "serviceAccount:tackler-resman-rw@" + seed + ".iam.gserviceaccount.com"
	policy := func(role, member string) string {
		return `{"bindings": [{"role": "` + role + `", "members": ["` + member + `", "user:owner@example.com"]}]}` + "\n"
	}
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }

	// Each create of the rehearsal's plan; a value taken from an object created too (a secret,
	// a custom role, the units folder) is unknown, so left out of after.
	for _, tc := range []struct {
		address, typ string
		after        map[string]any
		want         string
		reads        []fakecli.Rule
	}{
		{`google_secret_manager_secret.gandi["gandi-read"]`, "google_secret_manager_secret",
			map[string]any{"project": seed, "secret_id": "gandi-read"},
			"projects/" + seed + "/secrets/gandi-read",
			[]fakecli.Rule{fakecli.Prefix(ok("projects/"+projectNumber+"/secrets/gandi-read\n"), "gcloud", "secrets", "describe", "gandi-read")}},
		{`google_secret_manager_secret_iam_member.gandi["gandi-write"]`, "google_secret_manager_secret_iam_member",
			map[string]any{"role": "roles/secretmanager.secretAccessor", "member": apply},
			"projects/" + seed + "/secrets/gandi-write roles/secretmanager.secretAccessor " + apply,
			[]fakecli.Rule{fakecli.Prefix(ok(policy("roles/secretmanager.secretAccessor", apply)), "gcloud", "secrets", "get-iam-policy", "gandi-write")}},
		{`google_kms_key_ring_iam_member.list_keys`, "google_kms_key_ring_iam_member",
			map[string]any{"member": plan},
			ringPath + " projects/" + seed + "/roles/tacklerKeyLister " + plan,
			[]fakecli.Rule{fakecli.Prefix(ok(policy("projects/"+seed+"/roles/tacklerKeyLister", plan)), "gcloud", "kms", "keyrings", "get-iam-policy", ring)}},
		{`google_kms_key_ring_iam_member.app_import`, "google_kms_key_ring_iam_member",
			map[string]any{"member": importEnv},
			ringPath + " projects/" + seed + "/roles/tacklerImportJobs " + importEnv,
			[]fakecli.Rule{fakecli.Prefix(ok(policy("projects/"+seed+"/roles/tacklerImportJobs", importEnv)), "gcloud", "kms", "keyrings", "get-iam-policy", ring)}},
		{`google_kms_crypto_key_iam_member.app_import["labels"]`, "google_kms_crypto_key_iam_member",
			map[string]any{"member": importEnv},
			appKey + " projects/" + seed + "/roles/tacklerKeyImporter " + importEnv,
			[]fakecli.Rule{fakecli.Prefix(ok(policy("projects/"+seed+"/roles/tacklerKeyImporter", importEnv)), "gcloud", "kms", "keys", "get-iam-policy", cutoverKeys["app-labels"])}},
		{`google_folder_iam_member.stage["resman-rw roles/resourcemanager.folderAdmin"]`, "google_folder_iam_member",
			map[string]any{"role": "roles/resourcemanager.folderAdmin", "member": rw},
			"folders/" + unitsFolder + " roles/resourcemanager.folderAdmin " + rw,
			[]fakecli.Rule{
				fakecli.Prefix(ok("folders/"+unitsFolder+"\n"), "gcloud", "resource-manager", "folders", "list"),
				fakecli.Prefix(ok(policy("roles/resourcemanager.folderAdmin", rw)), "gcloud", "resource-manager", "folders", "get-iam-policy", unitsFolder),
			}},
	} {
		t.Run(tc.address, func(t *testing.T) {
			plan := tofuplan.Plan{Changes: []tofuplan.Change{{Address: tc.address, Actions: []string{"create"}, After: tc.after}}}
			first := append([]fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json")}, tc.reads...)
			res := runCutover(t, cutoverOrg{preview: true, first: first})
			exitZero(t, res.Result)
			changesNothing(t, res.Result)
			if line := tc.address + " = " + tc.want; !strings.Contains(stageSection(res.Stdout, "0-bootstrap"), line) {
				t.Errorf("under the heading of 0-bootstrap, no import %s\nstdout:\n%s\nstderr:\n%s", line, res.Stdout, res.Stderr)
			}
		})
	}
}

// Scenario: The preview lists the changes per stage
func TestCutoverPreviewListsInPlaceChangesAndDestinations(t *testing.T) {
	// What OpenTofu plans for stage 0 once main's entries are moved and removed: the bucket
	// changed in place (a value the refresh wrote in a form other than the rebuild's).
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: `google_storage_bucket.state`, Actions: []string{"update"},
			Before: map[string]any{"name": bucket, "labels": map[string]any{}},
			After:  map[string]any{"name": bucket, "labels": map[string]any{"managed-by": "tackler"}}},
	}}
	res := runCutover(t, cutoverOrg{
		preview: true,
		first:   []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json")},
	})
	exitZero(t, res.Result)
	changesNothing(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	if !hasLineWith(section, `google_storage_bucket.state`, "in-place") {
		t.Errorf("under the heading of 0-bootstrap, no line saying the first Plan changes google_storage_bucket.state in place\nstdout:\n%s", res.Stdout)
	}
	if hasLineWith(section, `google_storage_bucket.state`, "⚠") || hasLineWith(section, `google_storage_bucket.state`, " = ") {
		t.Errorf("google_storage_bucket.state is flagged or imported, where the first Plan only changes it in place\nstdout:\n%s", res.Stdout)
	}
	for _, stage := range []string{"0-bootstrap", "1-resman", "2-workloads"} {
		section := stageSection(res.Stdout, stage)
		if !strings.Contains(section, stateObject(stage)) {
			t.Errorf("under the heading of %s, no line naming where its state is written, %s\nstdout:\n%s", stage, stateObject(stage), res.Stdout)
		}
		if !strings.Contains(section, "tackler-role=state-"+stage) {
			t.Errorf("under the heading of %s, no line naming the key labelled tackler-role=state-%s\nstdout:\n%s", stage, stage, res.Stdout)
		}
	}
	// The fixture's states of 0-bootstrap and 1-resman are at generation 1700000000000001;
	// 2-workloads has none of main's.
	for _, stage := range []string{"0-bootstrap", "1-resman"} {
		if !hasLineWith(stageSection(res.Stdout, stage), "1700000000000001") {
			t.Errorf("under the heading of %s, no line naming the version of main's state that is kept (generation 1700000000000001)\nstdout:\n%s", stage, res.Stdout)
		}
	}
}

// Scenario: The intended replacements are flagged
func TestCutoverPreviewFlagsIntendedReplacements(t *testing.T) {
	replaced := []string{
		`google_storage_bucket_iam_member.state["bootstrap-ro"]`,
		`google_storage_bucket_iam_member.state["resman-ro"]`,
		`google_storage_bucket_iam_member.state["workloads-ro"]`,
		`google_storage_bucket_iam_member.state["resman-rw"]`,
	}
	// Stage 0's rehearsal plan: the four grants whose conditions the rebuild changes.
	var plan tofuplan.Plan
	for _, a := range replaced {
		plan.Changes = append(plan.Changes, tofuplan.Change{Address: a, Actions: []string{"delete", "create"},
			Before: map[string]any{"bucket": bucket}, After: map[string]any{"bucket": bucket}})
	}
	res := runCutover(t, cutoverOrg{
		preview: true,
		first:   []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json")},
	})
	exitZero(t, res.Result)
	changesNothing(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for _, a := range replaced {
		if !hasLineWith(section, a, "⚠", "replace") {
			t.Errorf("under the heading of 0-bootstrap, no flagged line saying the first Apply replaces %s\nstdout:\n%s", a, res.Stdout)
		}
	}
}

// Scenario: A planned destroy no table lists is flagged
func TestCutoverPreviewFlagsAPlannedDestroyNoTableLists(t *testing.T) {
	// A kept group grant whose role the rebuild's org.yaml no longer names: no table lists it,
	// and stage 0's first Plan destroys it.
	unlisted := `google_organization_iam_member.groups["gcp-organization-admins roles/iam.organizationRoleViewer"]`
	// A grant the rebuild drops, which the tables list: the plan destroys it too.
	dropped := `google_project_iam_member.seed["bootstrap-ro roles/viewer"]`
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: unlisted, Actions: []string{"delete"}, Before: map[string]any{"org_id": orgID}},
		{Address: dropped, Actions: []string{"delete"}, Before: map[string]any{"project": seed}},
	}}
	held := append(slices.Clone(mainStates["0-bootstrap"]), unlisted)
	res := runCutover(t, cutoverOrg{
		preview: true,
		states:  map[string][]string{"0-bootstrap": held, "1-resman": mainStates["1-resman"]},
		first:   []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json")},
	})
	exitZero(t, res.Result)
	changesNothing(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for _, a := range []string{unlisted, dropped} {
		n := 0
		for _, l := range strings.Split(section, "\n") {
			if strings.Contains(l, a) {
				n++
				if !strings.Contains(l, "⚠ destroy") {
					t.Errorf("the line for %s isn't a flagged destroy: %q", a, l)
				}
			}
		}
		if n != 1 {
			t.Errorf("under the heading of 0-bootstrap, %d lines name %s, not one flagged destroy\nstdout:\n%s", n, a, res.Stdout)
		}
	}
}
