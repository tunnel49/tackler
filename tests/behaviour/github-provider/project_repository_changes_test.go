package githubprovider_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// appliedLinks is linkAPI's fake and a directory where configuration was applied against it.
func appliedLinks(t *testing.T, configuration string) (*githubapi.Server, *workDir) {
	t.Helper()
	api := linkAPI(t)
	return api, applied(newWorkDir(t, configuration).at(api))
}

// matchingLinks fails the test unless a live plan of configuration proposes nothing and only
// reads.
func matchingLinks(t *testing.T, api *githubapi.Server, w *workDir, configuration string) {
	t.Helper()
	before := len(api.Requests())
	if proposed := livePlan(w, configuration); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
	if got := api.Requests()[before:]; len(got) == 0 || len(writes(got)) != 0 {
		t.Errorf("the plan made the requests %+v, want reads only", got)
	}
}

// Scenario: Matching links are left as they are
func TestMatchingLinksAreLeftAsTheyAre(t *testing.T) {
	api, w := appliedLinks(t, linkConfiguration)
	matchingLinks(t, api, w, linkConfiguration)
}

// Scenario: A link beyond GitHub's first page is found
func TestALinkBeyondGitHubsFirstPageIsFound(t *testing.T) {
	api := linkAPI(t)
	for i := range 100 {
		api.LinkProjectRepository("tunnel49", 2, fmt.Sprintf("tunnel49/other-%d", i))
	}
	w := applied(newWorkDir(t, linksFor(linkTackler)).at(api))
	matchingLinks(t, api, w, linksFor(linkTackler))
}

// Scenario: A link removed outside Tackler is made again
func TestALinkRemovedOutsideTacklerIsMadeAgain(t *testing.T) {
	api, w := appliedLinks(t, linkConfiguration)
	api.UnlinkProjectRepository("tunnel49", 2, "tunnel49/tackler")
	proposes(t, livePlan(w, linkConfiguration), tacklerLink, "create")
}

// Scenario: Another repository replaces the link
func TestAnotherRepositoryReplacesTheLink(t *testing.T) {
	api, w := appliedLinks(t, linksFor(linkTackler))
	proposed := livePlan(w, linksFor(strings.Replace(linkTackler, `= "tackler"`, `= "loom"`, 1)))
	proposes(t, proposed, tacklerLink, "delete", "create")
	forcedBy(t, proposed[0], "repository")
	w.must("apply", "-input=false", "-var=token=write-token", "live")
	linkedAre(t, api, "loom", "temple")
}

// Scenario: Planning links from the state alone makes no request
func TestPlanningLinksFromTheStateAloneMakesNoRequest(t *testing.T) {
	api, w := appliedLinks(t, linkConfiguration)
	w.write(linksFor(linkTackler))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=fewer", "-var=token=none")
	proposes(t, w.proposed("fewer"), loomLink, "delete")
	if got := api.Requests()[before:]; len(got) != 0 {
		t.Errorf("the fake GitHub API got %d requests during the plan, want none: %+v", len(got), got)
	}
}

// Scenario: A link taken out of the configuration is removed
func TestALinkTakenOutOfTheConfigurationIsRemoved(t *testing.T) {
	api, w := appliedLinks(t, linkConfiguration)
	proposes(t, livePlan(w, linksFor(linkLoom)), tacklerLink, "delete")
	before := len(api.Requests())
	w.must("apply", "-input=false", "-var=token=write-token", "live")
	if written := writes(api.Requests()[before:]); len(written) != 1 {
		t.Errorf("%d writes, want exactly one: %+v", len(written), written)
	}
	linkedAre(t, api, "loom", "temple")
}

// Scenario: A link already gone is removed without error
func TestALinkAlreadyGoneIsRemovedWithoutError(t *testing.T) {
	api, w := appliedLinks(t, linkConfiguration)
	api.UnlinkProjectRepository("tunnel49", 2, "tunnel49/tackler")
	w.write(linksFor(linkLoom))
	before := len(api.Requests())
	w.must("apply", "-input=false", "-refresh=false", "-auto-approve", "-var=token=write-token")
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, tacklerLink) || !strings.Contains(state, loomLink) {
		t.Errorf("the state holds:\n%s\nwant only %s", state, loomLink)
	}
}

// keepsBothLinks fails the test unless a live plan fails with a message holding each of wants
// and the state still holds both links.
func keepsBothLinks(t *testing.T, w *workDir, wants ...string) {
	t.Helper()
	refusedViewPlan(t, w, wants...)
	if state, _ := w.tofu("state", "list"); !strings.Contains(state, tacklerLink) || !strings.Contains(state, loomLink) {
		t.Errorf("the state holds:\n%s\nwant both links", state)
	}
}

// Scenario: A project that can't be seen keeps its links in the state
func TestAProjectThatCantBeSeenKeepsItsLinksInTheState(t *testing.T) {
	api, w := appliedLinks(t, linkConfiguration)
	api.DeleteProject("tunnel49", 2)
	keepsBothLinks(t, w, "project 2", "tunnel49", "Could not resolve to a ProjectV2 with the number 2.")
}

// Scenario: A hidden repository keeps its link in the state
func TestAHiddenRepositoryKeepsItsLinkInTheState(t *testing.T) {
	api, w := appliedLinks(t, linkConfiguration)
	api.HideRepo("tunnel49/tackler")
	keepsBothLinks(t, w, "tunnel49/tackler", "can't be seen")
}

// Scenario: A refused token for a link
func TestARefusedTokenForALink(t *testing.T) {
	api, w := appliedLinks(t, linkConfiguration)
	api.Fail(http.StatusUnauthorized, `{"message":"Bad credentials","status":"401"}`)
	keepsBothLinks(t, w, "token was refused", "Bad credentials")
}

// Scenario: A missing permission for a link
func TestAMissingPermissionForALink(t *testing.T) {
	api := linkAPI(t)
	w := newWorkDir(t, linkConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration","status":"403"}`)
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	for _, want := range []string{"permission was refused", "tunnel49", "Resource not accessible by integration"} {
		if !strings.Contains(flat(out), want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
}
