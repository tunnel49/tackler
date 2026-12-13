package bootstrap_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: Entries the rebuild keys differently are moved
func TestPlaceMovesMainsGrantsToTheRebuildsAddresses(t *testing.T) {
	for _, c := range []struct{ stage, from, to string }{
		{"0-bootstrap", `google_kms_crypto_key_iam_member.app_sign["readonly apply"]`, `google_kms_crypto_key_iam_member.app_sign["readonly"]`},
		{"0-bootstrap", `google_secret_manager_secret_iam_member.gandi["gandi-read apply"]`, `google_secret_manager_secret_iam_member.gandi["gandi-read"]`},
		{"0-bootstrap", `google_project_iam_member.seed["bootstrap-rw roles/storage.admin"]`, `google_project_iam_member.stage["bootstrap-rw roles/storage.admin"]`},
		{"0-bootstrap", `google_organization_iam_member.roots["bootstrap-rw roles/logging.admin"]`, `google_organization_iam_member.stage["bootstrap-rw roles/logging.admin"]`},
		{"0-bootstrap", `google_folder_iam_member.units["resman-rw roles/resourcemanager.folderAdmin"]`, `google_folder_iam_member.stage["resman-rw roles/resourcemanager.folderAdmin"]`},
		{"0-bootstrap", `google_billing_account_iam_member.roots["workloads-rw roles/billing.user"]`, `google_billing_account_iam_member.stage["workloads-rw roles/billing.user"]`},
		{"1-resman", `google_folder_iam_member.workloads["weave rw roles/resourcemanager.folderViewer"]`, `google_folder_iam_member.unit["weave roles/resourcemanager.folderViewer"]`},
	} {
		p, ok := bootstrap.Place(c.stage, c.from)
		if !ok || p.Placing != bootstrap.Moved || p.To != c.to {
			t.Errorf("Place(%s, %s) = %+v, want moved to %s", c.stage, c.from, p, c.to)
		}
	}
}

// Scenario: Main-only objects stay in the state to be deleted
// Scenario: The organization baseline is kept
// Scenario: Data sources leave the state
func TestPlaceKeepsTheOrganizationBaselineAndLeavesMainsKeyNamesToBeDeleted(t *testing.T) {
	for _, c := range []struct {
		stage, address string
		want           bootstrap.Placing
	}{
		{"0-bootstrap", `random_string.key["state-1-resman"]`, bootstrap.Deleted},
		{"0-bootstrap", `random_string.key["app-planning"]`, bootstrap.Deleted},
		{"0-bootstrap", `google_project_service.seed["essentialcontacts.googleapis.com"]`, bootstrap.Kept},
		{"0-bootstrap", `google_project_service.seed["orgpolicy.googleapis.com"]`, bootstrap.Kept},
		{"0-bootstrap", `google_project_service.seed["logging.googleapis.com"]`, bootstrap.Kept},
		{"0-bootstrap", `google_project_service.seed["cloudkms.googleapis.com"]`, bootstrap.Kept},
		{"0-bootstrap", `random_string.logs`, bootstrap.Kept},
		{"0-bootstrap", `google_essential_contacts_contact.org["alerts"]`, bootstrap.Kept},
		{"0-bootstrap", `google_logging_organization_sink.audit`, bootstrap.Kept},
		{"0-bootstrap", `google_logging_project_bucket_config.audit`, bootstrap.Kept},
		{"0-bootstrap", `google_project_iam_member.audit_sink`, bootstrap.Kept},
		{"0-bootstrap", `google_bigquery_dataset.billing`, bootstrap.Kept},
		{"0-bootstrap", `google_project.logs`, bootstrap.Kept},
		{"0-bootstrap", `google_project_service.logs["bigquery.googleapis.com"]`, bootstrap.Kept},
		{"0-bootstrap", `google_folder.foundation`, bootstrap.Kept},
		{"0-bootstrap", `google_org_policy_policy.boolean["iam.disableServiceAccountKeyCreation"]`, bootstrap.Kept},
		{"0-bootstrap", `google_org_policy_policy.list["gcp.resourceLocations"]`, bootstrap.Kept},
		{"0-bootstrap", `google_organization_iam_member.groups["gcp-organization-admins roles/resourcemanager.organizationAdmin"]`, bootstrap.Kept},
		{"0-bootstrap", `google_billing_account_iam_member.groups["gcp-billing-admins roles/billing.admin"]`, bootstrap.Kept},
		{"0-bootstrap", `data.google_project.seed`, bootstrap.Removed},
		{"2-workloads", `data.google_storage_bucket_object_content.resman`, bootstrap.Removed},
	} {
		if p, ok := bootstrap.Place(c.stage, c.address); !ok || p.Placing != c.want {
			t.Errorf("Place(%s, %s) = %+v, want %v", c.stage, c.address, p, c.want)
		}
	}
}

// Scenario: A dropped read-only grant stays for the first Apply
func TestPlaceLeavesDroppedGrantsAtTheirAddresses(t *testing.T) {
	for _, c := range []struct {
		stage, address string
		want           bootstrap.Placing
	}{
		{"0-bootstrap", `google_storage_bucket_iam_member.first_state["resman-ro lock"]`, bootstrap.Dropped},
		{"0-bootstrap", `google_kms_key_ring_iam_member.find_keys["plan"]`, bootstrap.Dropped},
		{"0-bootstrap", `google_kms_key_ring_iam_member.find_keys["apply"]`, bootstrap.Kept},
		{"0-bootstrap", `google_storage_bucket_iam_member.outputs["resman-ro"]`, bootstrap.Dropped},
		{"0-bootstrap", `google_storage_bucket_iam_member.outputs["workloads-ro"]`, bootstrap.Kept},
		{"0-bootstrap", `google_secret_manager_secret_iam_member.gandi["gandi-read plan"]`, bootstrap.Dropped},
		{"0-bootstrap", `google_organization_iam_member.roots["bootstrap-ro roles/browser"]`, bootstrap.Dropped},
		{"0-bootstrap", `google_folder_iam_member.units["resman-ro roles/browser"]`, bootstrap.Dropped},
		{"0-bootstrap", `google_billing_account_iam_member.roots["bootstrap-ro roles/billing.viewer"]`, bootstrap.Dropped},
		{"0-bootstrap", `google_service_account_iam_member.impersonate["bootstrap-ro"]`, bootstrap.Kept},
		{"1-resman", `google_folder_iam_member.workloads["weave ro roles/browser"]`, bootstrap.Dropped},
	} {
		if p, ok := bootstrap.Place(c.stage, c.address); !ok || p.Placing != c.want {
			t.Errorf("Place(%s, %s) = %+v, want %v", c.stage, c.address, p, c.want)
		}
	}
}

// Scenario: An address it can't place stops it
func TestPlaceKnowsOnlyMainsAddresses(t *testing.T) {
	for _, c := range []struct {
		stage, address string
		known          bool
	}{
		{"1-resman", `google_folder.extra`, false},
		{"1-resman", `google_folder.unit["weave"]`, true},
		{"0-bootstrap", `google_kms_crypto_key.state["other"]`, false},
		{"0-bootstrap", `google_project_service.seed["compute.googleapis.com"]`, false},
		{"0-bootstrap", `google_storage_bucket.state`, true},
		{"0-bootstrap", `google_folder.unit["weave"]`, false},
		{"2-workloads", `module.labels.github_label.this["tackler/tackler:smoke"]`, true},
		{"2-workloads", `module.repos.github_repo.this["tackler"]`, false},
	} {
		if _, ok := bootstrap.Place(c.stage, c.address); ok != c.known {
			t.Errorf("Place(%s, %s) known = %v, want %v", c.stage, c.address, ok, c.known)
		}
	}
}
