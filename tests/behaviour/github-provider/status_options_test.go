package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

const (
	backlog    = `{ name = "Backlog", color = "gray", description = "Not planned for now" }`
	todo       = `{ name = "Todo", color = "blue" }`
	inProgress = `{ name = "In progress", color = "yellow" }`
	done       = `{ name = "Done", color = "green" }`
	weave      = "github_project_status_options.weave"
)

// statusConfiguration is the spec's "Status configuration".
var statusConfiguration = statusFor("2", backlog, todo, inProgress, done)

// configuredOptions are statusConfiguration's options as GitHub has them, without their IDs.
var configuredOptions = []githubapi.ProjectOption{
	{Name: "Backlog", Color: "GRAY", Description: "Not planned for now"},
	{Name: "Todo", Color: "BLUE"},
	{Name: "In progress", Color: "YELLOW"},
	{Name: "Done", Color: "GREEN"},
}

// statusFor is a Status configuration for project with options.
func statusFor(project string, options ...string) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	return head + `resource "github_project_status_options" "weave" {
  project = ` + project + `
  options = [
    ` + strings.Join(options, ",\n    ") + `,
  ]
}
`
}

// statusAPI is projectAPI's fake with the Status configuration's fields and items on project 2.
func statusAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := projectAPI(t)
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Status", Options: []githubapi.ProjectOption{
		{Name: "Todo", Color: "GREEN"}, {Name: "In Progress", Color: "YELLOW"}, {Name: "Done", Color: "PURPLE"},
	}})
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Priority", Options: []githubapi.ProjectOption{
		{Name: "High", Color: "RED"},
	}})
	api.SetProjectItem("tunnel49", 2, 1, "Status", "In Progress")
	api.SetProjectItem("tunnel49", 2, 2, "Status", "Done")
	return api
}

// statusNow is project 2's Status field now.
func statusNow(api *githubapi.Server) githubapi.ProjectField {
	f, _ := api.ProjectFieldNamed("tunnel49", 2, "Status")
	return f
}

// withoutIDs is options without the IDs GitHub gave them.
func withoutIDs(options []githubapi.ProjectOption) []githubapi.ProjectOption {
	out := slices.Clone(options)
	for i := range out {
		out[i].ID = ""
	}
	return out
}

// itemsHave fails the test unless items 1 and 2 have the Status first and second.
func itemsHave(t *testing.T, api *githubapi.Server, first, second string) {
	t.Helper()
	for item, want := range map[int]string{1: first, 2: second} {
		if got := api.ProjectItem("tunnel49", 2, item, "Status"); got != want {
			t.Errorf("item %d has the Status %q, want %q", item, got, want)
		}
	}
}

// oneStatusWrite fails the test unless written is exactly one write, not a PUT, to the field
// with node ID id, and returns the options it holds.
func oneStatusWrite(t *testing.T, written []githubapi.Request, id string) []map[string]any {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var body struct {
		Variables struct {
			Input struct {
				FieldID string           `json:"fieldId"`
				Options []map[string]any `json:"singleSelectOptions"`
			} `json:"input"`
		} `json:"variables"`
	}
	_ = json.Unmarshal([]byte(written[0].Body), &body)
	if written[0].Method == http.MethodPut || written[0].Path != "/graphql" || body.Variables.Input.FieldID != id {
		t.Errorf("the write was %s %s %s, want one update of the Status field", written[0].Method, written[0].Path, written[0].Body)
	}
	return body.Variables.Input.Options
}

// Scenario: Options are set on the existing Status field
func TestOptionsAreSetOnTheExistingStatusField(t *testing.T) {
	api := statusAPI(t)
	priority, _ := api.ProjectFieldNamed("tunnel49", 2, "Priority")
	w := applied(newWorkDir(t, statusConfiguration).at(api))

	got := statusNow(api)
	if !reflect.DeepEqual(withoutIDs(got.Options), configuredOptions) {
		t.Errorf("the Status field has %+v, want %+v", got.Options, configuredOptions)
	}
	if id := w.stateValues(weave)["id"]; got.NodeID == "" || id != got.NodeID {
		t.Errorf("the state's id is %v, want the Status field's node ID, %q", id, got.NodeID)
	}
	oneStatusWrite(t, writes(api.Requests()), got.NodeID)
	if now, _ := api.ProjectFieldNamed("tunnel49", 2, "Priority"); !reflect.DeepEqual(now, priority) {
		t.Errorf("Priority is %+v, want it unchanged, %+v", now, priority)
	}
	itemsHave(t, api, "In progress", "Done")
}
