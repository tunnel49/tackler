package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// settingsConfiguration is the spec's "settings configuration": the label configuration's
// provider with only github_repository_settings.tackler.
var settingsConfiguration = settingsFor("tackler", true)

// settingsFor is a settings configuration for repository with delete_branch_on_merge on.
func settingsFor(repository string, on bool) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	v := "false"
	if on {
		v = "true"
	}
	return head + `resource "github_repository_settings" "tackler" {
  repository             = "` + repository + `"
  delete_branch_on_merge = ` + v + `
}
`
}

// settingsOn is a repository with delete_branch_on_merge on.
var settingsOn = githubapi.RepoSettings{DeleteBranchOnMerge: true}

// settingsAPI is newAPI's fake, where tunnel49/tackler has delete_branch_on_merge off.
func settingsAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := newAPI(t)
	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{})
	return api
}

// onlyTheSetting fails the test unless written is exactly one PATCH of repo holding only
// delete_branch_on_merge.
func onlyTheSetting(t *testing.T, written []githubapi.Request, repo string) {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var fields map[string]any
	_ = json.Unmarshal([]byte(written[0].Body), &fields)
	if written[0].Method == http.MethodPut || written[0].Path != "/repos/"+repo ||
		!reflect.DeepEqual(fields, map[string]any{"delete_branch_on_merge": true}) {
		t.Errorf("the write was %s %s %s, want one write to /repos/%s holding delete_branch_on_merge only", written[0].Method, written[0].Path, written[0].Body, repo)
	}
}

// Scenario: The setting is set on the existing repository
func TestTheSettingIsSetOnTheExistingRepository(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	if !api.RepoSettings("tunnel49/tackler").DeleteBranchOnMerge {
		t.Error("tunnel49/tackler has delete_branch_on_merge off, want on")
	}
	if out := w.must("state", "show", "github_repository_settings.tackler"); !strings.Contains(out, `id                     = "tackler"`) {
		t.Errorf("the state holds:\n%s\nwant github_repository_settings.tackler with the id tackler", out)
	}
	onlyTheSetting(t, writes(api.Requests()), "tunnel49/tackler")
}
