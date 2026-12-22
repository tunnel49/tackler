package bootstrap_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: Missing settings stop it before any call (design.md Decision 2: the new run's settings).
func TestNewOrgSettingsMissingNamesEach(t *testing.T) {
	_, err := bootstrap.NewOrgSettingsFrom([]string{"PROJECT=t49-abc123", "BILLING=b"})
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"ORG (", "REPO_ID (", "OWNER_ID (", "ALERT_EMAIL ("} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%v doesn't name %s", err, want)
		}
	}
	if strings.Contains(err.Error(), "PROJECT") || strings.Contains(err.Error(), "BILLING") {
		t.Errorf("%v names a setting that is set", err)
	}
}

// Scenario: A repository ID that is not digits stops it.
func TestNewOrgSettingsIDsAreDigits(t *testing.T) {
	base := []string{"PROJECT=t49-abc123", "ORG=1", "BILLING=b", "ALERT_EMAIL=a@example.com"}
	_, err := bootstrap.NewOrgSettingsFrom(append(base, "REPO_ID=tunnel49/tackler", "OWNER_ID=12a"))
	if err == nil || !strings.Contains(err.Error(), "REPO_ID") || !strings.Contains(err.Error(), "OWNER_ID") {
		t.Fatalf("err = %v, want both named", err)
	}
	s, err := bootstrap.NewOrgSettingsFrom(append(base, "REPO_ID=12", "OWNER_ID=34", "PLAN=1", "TACKLER_TOFU_RELEASES=http://x", "HOME=/h"))
	want := bootstrap.NewOrgSettings{Settings: bootstrap.Settings{Project: "t49-abc123", Org: "1", Billing: "b", Repo: "tunnel49/tackler", Plan: true},
		RepoID: "12", OwnerID: "34", AlertEmail: "a@example.com", Releases: "http://x", Home: "/h"}
	if err != nil || s != want {
		t.Fatalf("%+v %v", s, err)
	}
	s, _ = bootstrap.NewOrgSettingsFrom(append(base, "REPO_ID=12", "OWNER_ID=34", "HOME=/h"))
	if s.Releases != bootstrap.TofuReleases {
		t.Errorf("releases = %q, want the default %q", s.Releases, bootstrap.TofuReleases)
	}
}
