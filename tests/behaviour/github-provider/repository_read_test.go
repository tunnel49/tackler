package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// appliedRepository applies configuration to repositoryAPI's fake and returns both.
func appliedRepository(t *testing.T, configuration string) (*githubapi.Server, *workDir) {
	t.Helper()
	api := repositoryAPI(t)
	w := newWorkDir(t, configuration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	return api, w
}

// Scenario: A matching repository is left as it is
func TestAMatchingRepositoryIsLeftAsItIs(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token")
	if code != 0 {
		t.Errorf("the plan reading the live objects exited %d, want 0 (no change):\n%s", code, out)
	}
	during := api.Requests()[before:]
	if !slices.ContainsFunc(during, func(r githubapi.Request) bool {
		return r.Method == http.MethodGet && r.Path == "/repos/tunnel49/weft"
	}) {
		t.Errorf("the plan didn't read tunnel49/weft; requests: %+v", during)
	}
	if got := writes(during); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

// onlyFields fails the test unless written is exactly one PATCH of /repos/<repo> whose body is
// exactly want.
func onlyFields(t *testing.T, written []githubapi.Request, repo string, want map[string]any) {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var fields map[string]any
	_ = json.Unmarshal([]byte(written[0].Body), &fields)
	if written[0].Method != http.MethodPatch || written[0].Path != "/repos/"+repo || !reflect.DeepEqual(fields, want) {
		t.Errorf("the write was %s %s %s, want one PATCH of /repos/%s holding %v only", written[0].Method, written[0].Path, written[0].Body, repo, want)
	}
}

// Scenario: A visibility changed outside Tackler is set back
func TestAVisibilityChangedOutsideTacklerIsSetBack(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
	api.SetRepository("tunnel49/weft", githubapi.Repository{Visibility: "private", Readme: true})
	before := len(api.Requests())
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	changes := w.proposed("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_repository.weft" ||
		!slices.Equal(changes[0].Change.Actions, []string{"update"}) || !slices.Equal(changes[0].changed(), []string{"visibility"}) {
		t.Fatalf("the plan proposes %+v, want an update in place of github_repository.weft changing visibility only", changes)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	onlyFields(t, writes(api.Requests()[before:]), "tunnel49/weft", map[string]any{"visibility": "public"})
	if got, _ := api.Repository("tunnel49/weft"); got.Visibility != "public" {
		t.Errorf("tunnel49/weft is %+v, want it public again", got)
	}
}

// Scenario: A new template writes nothing
func TestANewTemplateWritesNothing(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
	w.write(repositoryFor("weft", "public", "loom-template"))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	changes := w.proposed("tfplan")
	if len(changes) != 1 || !slices.Equal(changes[0].Change.Actions, []string{"update"}) || !slices.Equal(changes[0].changed(), []string{"template"}) {
		t.Fatalf("the plan proposes %+v, want an update in place of github_repository.weft changing template only", changes)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	if got := writes(api.Requests()[before:]); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
	if got := w.stateValues("github_repository.weft")["template"]; got != "loom-template" {
		t.Errorf("the state records template as %v, want loom-template", got)
	}
}
