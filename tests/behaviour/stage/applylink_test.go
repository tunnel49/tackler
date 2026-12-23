// Behaviour tests for the scenarios that change plan-id-copy-and-apply-link adds to or modifies
// in the plan-run spec (openspec/changes/plan-id-copy-and-apply-link/specs/plan-run/spec.md):
// the repository's address, and the plan ID in its own code block with a link to Setup · Apply.
package behaviour_test

import "testing"

// --- Requirement: The run knows its repository's address ---

// Scenario: The repository's address is missing or malformed
func TestTheRepositorysAddressIsMissingOrMalformed(t *testing.T) {
	cases := map[string]planRun{
		"GITHUB_SERVER_URL unset, GITHUB_REPOSITORY=tackler":    {unset: []string{"GITHUB_SERVER_URL"}, env: map[string]string{"GITHUB_REPOSITORY": "tackler"}},
		"GITHUB_SERVER_URL=github.com, GITHUB_REPOSITORY unset": {unset: []string{"GITHUB_REPOSITORY"}, env: map[string]string{"GITHUB_SERVER_URL": "github.com"}},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			// No stage has changes: the settings are checked even then.
			res := startRun(t, r)
			msg := runStopped(t, res)
			mentions(t, msg, "GITHUB_SERVER_URL", "GITHUB_REPOSITORY")
			usesNoStage(t, res)
		})
	}
}

// --- Requirement: The run knows its branch ---

// Scenario: The run's branch is missing
func TestTheRunsBranchIsMissing(t *testing.T) {
	res := startRun(t, planRun{unset: []string{"GITHUB_REF"}})
	mentions(t, runStopped(t, res), "GITHUB_REF")
	usesNoStage(t, res)
}
