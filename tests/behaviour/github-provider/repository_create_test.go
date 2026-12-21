package githubprovider_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// repositoryConfiguration is the spec's "repository configuration": the label configuration's
// provider with only github_repository.weft, public.
var repositoryConfiguration = repositoryFor("weft", "public", "")

// repositoryFor is a repository configuration with the given name, visibility and template
// (none when empty).
func repositoryFor(name, visibility, template string) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	extra := ""
	if template != "" {
		extra = "  template   = \"" + template + "\"\n"
	}
	return head + `resource "github_repository" "weft" {
  name       = "` + name + `"
  visibility = "` + visibility + `"
` + extra + `}
`
}

// repositoryAPI is newAPI's fake, which also holds tunnel49/loom-template as a template
// repository and doesn't hold tunnel49/weft.
func repositoryAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := newAPI(t)
	api.SetRepository("tunnel49/loom-template", githubapi.Repository{Visibility: "public", IsTemplate: true})
	return api
}

// Scenario: A missing repository is created with a README
func TestAMissingRepositoryIsCreatedWithAReadme(t *testing.T) {
	api := repositoryAPI(t)
	w := newWorkDir(t, repositoryConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	got, ok := api.Repository("tunnel49/weft")
	if !ok || got.Visibility != "public" || !got.Readme || got.GeneratedFrom != "" {
		t.Errorf("tunnel49/weft is %+v (exists: %v), want a public repository with a README, not generated", got, ok)
	}
	if id := w.stateValues("github_repository.weft")["id"]; id != "weft" {
		t.Errorf("the state records github_repository.weft's id as %v, want weft", id)
	}
	written := writes(api.Requests())
	if len(written) != 1 || written[0].Method != http.MethodPost || written[0].Path != "/orgs/tunnel49/repos" {
		t.Errorf("the fake GitHub API got the writes %+v, want exactly one, creating tunnel49/weft", written)
	}
}

// Scenario: A repository is generated from its template
func TestARepositoryIsGeneratedFromItsTemplate(t *testing.T) {
	api := repositoryAPI(t)
	w := newWorkDir(t, repositoryFor("weft", "public", "loom-template")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	got, ok := api.Repository("tunnel49/weft")
	if !ok || got.Visibility != "public" || got.GeneratedFrom != "tunnel49/loom-template" {
		t.Errorf("tunnel49/weft is %+v (exists: %v), want a public repository generated from tunnel49/loom-template", got, ok)
	}
	written := writes(api.Requests())
	if len(written) != 1 || written[0].Method != http.MethodPost || written[0].Path != "/repos/tunnel49/loom-template/generate" {
		t.Errorf("the fake GitHub API got the writes %+v, want exactly one, generating tunnel49/weft", written)
	}
}
