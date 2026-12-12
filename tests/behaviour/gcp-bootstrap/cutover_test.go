package gcpbootstrap_test

// Behaviour tests of the cut-over, one per scenario of the change cutover-takes-over-main
// (openspec/specs/cutover/spec.md). The fixture is in cutover_fixture_test.go.

import (
	"testing"
)

// Requirement: The cut-over needs its settings and the pinned OpenTofu.

// Scenario: Missing settings stop it before any call
func TestCutoverMissingSettingsStopBeforeAnyCall(t *testing.T) {
	res := runCutover(t, cutoverOrg{unset: []string{"ORG", "OWNER_ID"}})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "ORG", "OWNER_ID")
	noCalls(t, res)
	noDownload(t, res)
}

// Scenario: A release that doesn't match its pin stops it
func TestCutoverReleaseNotMatchingItsPinStops(t *testing.T) {
	res := runCutover(t, cutoverOrg{pin: sha([]byte("another release"))})
	exitNonZero(t, res.Result)
	mentionsFold(t, res.Result, "doesn't match its pinned SHA-256")
	if len(res.downloads) == 0 {
		t.Errorf("downloaded nothing; want the pinned release downloaded and checked")
	}
	noTofu(t, res)
}
