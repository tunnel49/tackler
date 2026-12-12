package bootstrap_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: A kept object that can't be found stops it (design.md Decision 3: gcloud's error
// names NOT_FOUND or "not found", in any case).
func TestIsNotFound(t *testing.T) {
	for msg, want := range map[string]bool{
		"ERROR: (gcloud.secrets.get-iam-policy) NOT_FOUND: Secret [projects/1/secrets/gandi-read] not found or has no versions.": true,
		"ERROR: (gcloud.iam.service-accounts.get-iam-policy) NOT_FOUND: Service account does not exist.":                         true,
		"ERROR: Not Found": true,
		"ERROR: (gcloud.secrets.get-iam-policy) PERMISSION_DENIED: refused": false,
		"": false,
	} {
		if got := bootstrap.IsNotFound(msg); got != want {
			t.Errorf("IsNotFound(%q) = %v, want %v", msg, got, want)
		}
	}
}
