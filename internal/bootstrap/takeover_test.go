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
		p := bootstrap.Place(c.stage, c.from)
		if p.Placing != bootstrap.Moved || p.To != c.to {
			t.Errorf("Place(%s, %s) = %+v, want moved to %s", c.stage, c.from, p, c.to)
		}
	}
}
