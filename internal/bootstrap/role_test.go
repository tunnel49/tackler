package bootstrap_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

const missingRole = "custom role tacklerKeyLister not found in p: apply stage 0 first (it creates the role); see docs/bootstrap.md"

// Scenario: A missing key listing role stops it (design.md Decision 2, step 1: the message).
func TestMissingKeyListerMessage(t *testing.T) {
	if got := bootstrap.MissingKeyLister("p").Error(); got != missingRole {
		t.Errorf("got %q, want %q", got, missingRole)
	}
}

// Scenario: A missing key listing role stops it (a deleted role counts as missing).
func TestCheckKeyListerDeleted(t *testing.T) {
	err := bootstrap.CheckKeyLister("p", `{"name":"projects/p/roles/tacklerKeyLister","deleted":true,"includedPermissions":["cloudkms.cryptoKeys.list"]}`)
	if err == nil || err.Error() != missingRole {
		t.Errorf("got %v, want %q", err, missingRole)
	}
}

// Scenario: A key listing role that allows more stops it (exactly cloudkms.cryptoKeys.list and
// cloudkms.cryptoKeyVersions.list pass; any other permission is named, as is a missing one).
func TestCheckKeyListerPermissions(t *testing.T) {
	for _, c := range []struct {
		name, perms string
		ok          bool
		names       []string
	}{
		{"exact", `["cloudkms.cryptoKeys.list","cloudkms.cryptoKeyVersions.list"]`, true, nil},
		{"extra", `["cloudkms.cryptoKeys.list","cloudkms.cryptoKeyVersions.list","cloudkms.cryptoKeys.get","cloudkms.keyRings.get"]`, false, []string{"cloudkms.cryptoKeys.get", "cloudkms.keyRings.get"}},
		{"other only", `["cloudkms.cryptoKeys.get"]`, false, []string{"cloudkms.cryptoKeys.get", "cloudkms.cryptoKeys.list", "cloudkms.cryptoKeyVersions.list"}},
		{"keys only", `["cloudkms.cryptoKeys.list"]`, false, []string{"cloudkms.cryptoKeyVersions.list"}},
		{"none", `[]`, false, []string{"cloudkms.cryptoKeys.list", "cloudkms.cryptoKeyVersions.list"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := bootstrap.CheckKeyLister("p", `{"name":"projects/p/roles/tacklerKeyLister","includedPermissions":`+c.perms+`}`)
			if c.ok != (err == nil) {
				t.Fatalf("err = %v", err)
			}
			for _, n := range c.names {
				if !strings.Contains(err.Error(), n) {
					t.Errorf("%q doesn't name %s", err, n)
				}
			}
			if err != nil && !strings.Contains(err.Error(), "tacklerKeyLister") {
				t.Errorf("%q doesn't name the role", err)
			}
		})
	}
}

// Scenario: A missing key listing role stops it (output that isn't a role is an error).
func TestCheckKeyListerUnreadable(t *testing.T) {
	if err := bootstrap.CheckKeyLister("p", "not json"); err == nil {
		t.Error("no error for unreadable output")
	}
}
