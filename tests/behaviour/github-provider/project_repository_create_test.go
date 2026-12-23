package githubprovider_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

const (
	tacklerLink = "github_project_repository.tackler"
	loomLink    = "github_project_repository.loom"

	linkTackler = `resource "github_project_repository" "tackler" {
  project    = 2
  repository = "tackler"
}
`
	linkLoom = `resource "github_project_repository" "loom" {
  project    = 2
  repository = "loom"
}
`
)

// linkConfiguration is the spec's "link configuration".
var linkConfiguration = linksFor(linkTackler, linkLoom)

// linksFor is a link configuration with only the given resources.
func linksFor(resources ...string) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	return head + strings.Join(resources, "\n")
}

// linkAPI is projectAPI's fake with the repositories and the link of the spec's scenarios about
// links to project 2.
func linkAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := projectAPI(t)
	api.SetRepo("tunnel49/loom")
	api.LinkProjectRepository("tunnel49", 2, "tunnel49/temple")
	return api
}

// linkedAre fails the test unless project 2's linked repositories are exactly tunnel49's names,
// given sorted.
func linkedAre(t *testing.T, api *githubapi.Server, names ...string) {
	t.Helper()
	var want []string
	for _, name := range names {
		want = append(want, "tunnel49/"+name)
	}
	if got := api.ProjectRepositories("tunnel49", 2); !slices.Equal(got, want) {
		t.Errorf("project 2 is linked to %v, want %v", got, want)
	}
}

// Scenario: Missing links are made
func TestMissingLinksAreMade(t *testing.T) {
	api := linkAPI(t)
	w := applied(newWorkDir(t, linkConfiguration).at(api))

	linkedAre(t, api, "loom", "tackler", "temple")
	for address, repo := range map[string]string{tacklerLink: "tunnel49/tackler", loomLink: "tunnel49/loom"} {
		if id, want := w.stateValues(address)["id"], api.RepositoryNodeID(repo); id != want {
			t.Errorf("the state's id of %s is %v, want the repository's node ID, %q", address, id, want)
		}
	}
	if written := writes(api.Requests()); len(written) != 2 {
		t.Errorf("%d writes, want two, one for each link: %+v", len(written), written)
	}
}

// Scenario: A repository already linked is taken as it is
func TestARepositoryAlreadyLinkedIsTakenAsItIs(t *testing.T) {
	api := linkAPI(t)
	api.LinkProjectRepository("tunnel49", 2, "tunnel49/tackler")
	w := applied(newWorkDir(t, linksFor(linkTackler)).at(api))

	if written := writes(api.Requests()); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if id, want := w.stateValues(tacklerLink)["id"], api.RepositoryNodeID("tunnel49/tackler"); id != want {
		t.Errorf("the state's id of %s is %v, want %q", tacklerLink, id, want)
	}
}

// refusedLinks plans configuration, applies the plan, and fails the test unless the apply fails
// with a message holding each of wants, writes nothing and leaves no link in the state.
func refusedLinks(t *testing.T, configuration string, wants ...string) {
	t.Helper()
	api := linkAPI(t)
	w := newWorkDir(t, configuration).at(api)
	refusedStatusApply(t, w, api, func() {}, wants...)
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project_repository") {
		t.Errorf("the state holds a github_project_repository:\n%s", state)
	}
}

// Scenario: A missing project gets no link
func TestAMissingProjectGetsNoLink(t *testing.T) {
	refusedLinks(t, linksFor(strings.Replace(linkTackler, "= 2", "= 9", 1)),
		"project 9", "tunnel49", "Could not resolve to a ProjectV2 with the number 9.")
}

// Scenario: A missing repository is not linked
func TestAMissingRepositoryIsNotLinked(t *testing.T) {
	refusedLinks(t, linksFor(strings.Replace(linkTackler, `= "tackler"`, `= "nowhere"`, 1)),
		"tunnel49/nowhere", "can't be seen")
}
