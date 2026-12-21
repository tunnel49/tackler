package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// weaveDescription is the project configuration's short description.
const weaveDescription = "Planning across loom and the product repos"

// projectConfiguration is the spec's "project configuration": the label configuration's
// provider with only github_project.weave.
var projectConfiguration = projectFor("2", "Weave")

// projectFor is a project configuration for project number with title.
func projectFor(number, title string) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	return head + `resource "github_project" "weave" {
  number            = ` + number + `
  title             = "` + title + `"
  short_description = "` + weaveDescription + `"
}
`
}

// projectAPI is newAPI's fake, where tunnel49 holds project 2, Loom (Old), and project 3,
// Direction.
func projectAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := newAPI(t)
	api.SetProject("tunnel49", githubapi.Project{Number: 2, Title: "Loom", ShortDescription: "Old"})
	api.SetProject("tunnel49", githubapi.Project{Number: 3, Title: "Direction", ShortDescription: "Goals and themes"})
	return api
}

// onlyProjectFields fails the test unless written is exactly one write, not a PUT, to the
// project with node ID id, holding exactly fields (by their GraphQL names) beside its ID.
func onlyProjectFields(t *testing.T, written []githubapi.Request, id string, fields map[string]any) {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var body struct {
		Variables struct {
			Input map[string]any `json:"input"`
		} `json:"variables"`
	}
	_ = json.Unmarshal([]byte(written[0].Body), &body)
	want := map[string]any{"projectId": id}
	for k, v := range fields {
		want[k] = v
	}
	if written[0].Method == http.MethodPut || written[0].Path != "/graphql" || !reflect.DeepEqual(body.Variables.Input, want) {
		t.Errorf("the write was %s %s %s, want one update of the project holding %v only", written[0].Method, written[0].Path, written[0].Body, fields)
	}
}

// Scenario: The title and description are set on the existing project
func TestTheTitleAndDescriptionAreSetOnTheExistingProject(t *testing.T) {
	api := projectAPI(t)
	w := applied(newWorkDir(t, projectConfiguration).at(api))

	got, _ := api.ProjectNumbered("tunnel49", 2)
	if got.Title != "Weave" || got.ShortDescription != weaveDescription {
		t.Errorf("project 2 is %+v, want the title Weave and the configured short description", got)
	}
	if id := w.stateValues("github_project.weave")["id"]; got.NodeID == "" || id != got.NodeID {
		t.Errorf("the state's id is %v, want project 2's node ID, %q", id, got.NodeID)
	}
	onlyProjectFields(t, writes(api.Requests()), got.NodeID, map[string]any{"title": "Weave", "shortDescription": weaveDescription})
	if _, ok := api.ProjectNumbered("tunnel49", 4); ok {
		t.Error("tunnel49 has a project 4: one was created")
	}
}
