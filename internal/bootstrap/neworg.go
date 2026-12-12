package bootstrap

import (
	"fmt"
	"io"
	"strings"
)

// TofuReleases is where OpenTofu's releases are downloaded from, unless TACKLER_TOFU_RELEASES
// names another base (tests only; design.md Decision 3).
const TofuReleases = "https://github.com/opentofu/opentofu/releases/download"

// NewOrgSettings are the new-organization run's settings (change bootstrap-runs-stage-0,
// design.md Decision 2): the sweep's, plus the repository's and owner's GitHub IDs.
type NewOrgSettings struct {
	Settings
	RepoID, OwnerID string
	// Releases is the base URL of OpenTofu's releases; Home is the operator's home directory.
	Releases, Home string
}

// NewOrgSettingsFrom reads the new run's settings from environ. A missing or malformed setting
// is an error naming each one.
func NewOrgSettingsFrom(environ []string) (NewOrgSettings, error) {
	get := func(name string) string { return getenv(environ, name) }
	s := NewOrgSettings{
		Settings: Settings{Project: get("PROJECT"), Org: get("ORG"), Billing: get("BILLING"), Repo: get("REPO"), Plan: get("PLAN") == "1"},
		RepoID:   get("REPO_ID"), OwnerID: get("OWNER_ID"), Releases: get("TACKLER_TOFU_RELEASES"), Home: get("HOME"),
	}
	var bad []string
	for _, c := range []struct{ value, name string }{
		{s.Project, "PROJECT (the seed project ID)"},
		{s.Org, "ORG (the organization ID)"},
		{s.Billing, "BILLING (the billing account ID)"},
	} {
		if c.value == "" {
			bad = append(bad, c.name)
		}
	}
	for _, c := range []struct{ value, name string }{
		{s.RepoID, "REPO_ID (the repository's GitHub ID, digits)"},
		{s.OwnerID, "OWNER_ID (the repository owner's GitHub ID, digits)"},
	} {
		if !digits(c.value) {
			bad = append(bad, c.name)
		}
	}
	if len(bad) > 0 {
		return s, fmt.Errorf("set first: %s; docs/bootstrap.md reads them with gcloud and gh", strings.Join(bad, ", "))
	}
	if s.Repo == "" {
		s.Repo = "tunnel49/tackler"
	}
	if s.Releases == "" {
		s.Releases = TofuReleases
	}
	return s, nil
}

func digits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func getenv(environ []string, name string) string {
	value := ""
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok && k == name {
			value = v
		}
	}
	return value
}

// newOrgMain is the new-organization run (gcp-bootstrap with no argument).
func newOrgMain(environ []string, stdout, stderr io.Writer) int {
	s, err := NewOrgSettingsFrom(environ)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	_ = s
	fmt.Fprintln(stderr, "not yet")
	return 1
}
