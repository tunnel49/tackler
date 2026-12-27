package githubprovider_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

const (
	signalOption = `{ name = "Signal", color = "orange", description = "Something seen" }`
	ideaOption   = `{ name = "Idea", color = "blue" }`
	choreOption  = `{ name = "Chore", color = "gray" }`
	captureKind  = "github_issue_field.capture_kind"
	fieldsPath   = "/orgs/tunnel49/issue-fields"
)

// issueFieldConfiguration is the spec's "an issue field configuration".
var issueFieldConfiguration = issueFieldFor("Capture kind", signalOption, ideaOption, choreOption)

// captureOptions are issueFieldConfiguration's options as GitHub has them, without their IDs.
var captureOptions = []githubapi.IssueFieldOption{
	{Name: "Signal", Color: "orange", Description: "Something seen"},
	{Name: "Idea", Color: "blue"},
	{Name: "Chore", Color: "gray"},
}

// issueFieldFor is an issue field configuration for name and options.
func issueFieldFor(name string, options ...string) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	return head + `resource "github_issue_field" "capture_kind" {
  name        = "` + name + `"
  description = "What was captured"
  options = [
    ` + strings.Join(options, ",\n    ") + `,
  ]
}
`
}

// issueFieldAPI is newAPI's fake where tunnel49 holds the single-select issue field Priority, with
// the options High and Low, and the issue field Target date of the data type date; issue 1 has
// the value High in Priority.
func issueFieldAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := newAPI(t)
	api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Priority", Options: []githubapi.IssueFieldOption{
		{Name: "High", Color: "red"}, {Name: "Low", Color: "gray"},
	}})
	api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Target date", DataType: "date"})
	api.SetIssueFieldValue("tunnel49/tackler", 1, "Priority", "High")
	return api
}

// capturedAs puts the field Capture kind, as configured, in the fake and gives issue 1 the value
// Signal; visibility is "" for all.
func capturedAs(api *githubapi.Server, visibility string) {
	api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Capture kind", Description: "What was captured", Visibility: visibility, Options: captureOptions})
	api.SetIssueFieldValue("tunnel49/tackler", 1, "Capture kind", "Signal")
}

// bare is options without their IDs.
func bare(options []githubapi.IssueFieldOption) []githubapi.IssueFieldOption {
	out := make([]githubapi.IssueFieldOption, len(options))
	for i, o := range options {
		o.ID = 0
		out[i] = o
	}
	return out
}

// captureNow is tunnel49's issue field called name now.
func captureNow(api *githubapi.Server, name string) githubapi.IssueField {
	f, _ := api.IssueFieldNamed("tunnel49", name)
	return f
}

// fieldIs fails the test unless tunnel49's issue field Capture kind (or name) has the options
// and visibility all.
func fieldIs(t *testing.T, api *githubapi.Server, name string, options []githubapi.IssueFieldOption) {
	t.Helper()
	f, ok := api.IssueFieldNamed("tunnel49", name)
	if !ok || f.DataType != "single_select" || f.Visibility != "all" || !reflect.DeepEqual(bare(f.Options), options) {
		t.Errorf("tunnel49 holds %+v (found %v), want the single-select field %s, visible to all, with the options %+v", f, ok, name, options)
	}
}

// oneIssueFieldWrite fails the test unless written is exactly one write of method to path, and
// returns its body's fields.
func oneIssueFieldWrite(t *testing.T, written []githubapi.Request, method, path string) map[string]any {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	if written[0].Method != method || written[0].Path != path {
		t.Errorf("the write was %s %s, want %s %s", written[0].Method, written[0].Path, method, path)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(written[0].Body), &body); err != nil {
		t.Fatalf("the write's body %q is not JSON: %v", written[0].Body, err)
	}
	return body
}

// pathOf is the path of the issue field f.
func pathOf(f githubapi.IssueField) string { return fieldsPath + "/" + strconv.FormatInt(f.ID, 10) }

// keysOf are the names of body's fields, sorted.
func keysOf(body map[string]any) []string { return slices.Sorted(maps.Keys(body)) }

// failedIssueFieldApply plans configuration on a fresh directory, runs between, applies the
// plan and fails the test unless the apply fails with a message holding each of wants, with no
// write and no github_issue_field in the state.
func failedIssueFieldApply(t *testing.T, api *githubapi.Server, configuration string, wants ...string) {
	t.Helper()
	w := newWorkDir(t, configuration).at(api)
	refusedStatusApply(t, w, api, func() {}, wants...)
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_issue_field") {
		t.Errorf("the state holds a github_issue_field:\n%s", state)
	}
}

// Scenario: A missing issue field is made
func TestAMissingIssueFieldIsMade(t *testing.T) {
	api := issueFieldAPI(t)
	w := applied(newWorkDir(t, issueFieldConfiguration).at(api))

	fieldIs(t, api, "Capture kind", captureOptions)
	got := captureNow(api, "Capture kind")
	if got.Description != "What was captured" {
		t.Errorf("the description is %q, want What was captured", got.Description)
	}
	if id := w.stateValues(captureKind)["id"]; got.ID == 0 || id != strconv.FormatInt(got.ID, 10) {
		t.Errorf("the state's id is %v, want the field's number %d", id, got.ID)
	}
	body := oneIssueFieldWrite(t, writes(api.Requests()), http.MethodPost, fieldsPath)
	if body["data_type"] != "single_select" || body["visibility"] != "all" {
		t.Errorf("the write's body is %v, want a single-select field visible to all", body)
	}
}

// Scenario: An issue field that is already there is taken over
func TestAnIssueFieldThatIsAlreadyThereIsTakenOver(t *testing.T) {
	api := issueFieldAPI(t)
	api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Capture kind", Visibility: githubapi.MembersOnly, Options: []githubapi.IssueFieldOption{
		{Name: "Signal", Color: "red"}, {Name: "Idea", Color: "blue"},
	}})
	api.SetIssueFieldValue("tunnel49/tackler", 1, "Capture kind", "Signal")
	had := captureNow(api, "Capture kind")
	w := applied(newWorkDir(t, issueFieldConfiguration).at(api))

	fieldIs(t, api, "Capture kind", captureOptions)
	if got := captureNow(api, "Capture kind"); got.Description != "What was captured" || got.ID != had.ID {
		t.Errorf("the field is %+v, want the description set and the number %d it had", got, had.ID)
	}
	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Capture kind"); v != "Signal" {
		t.Errorf("issue 1 has the value %q, want Signal", v)
	}
	oneIssueFieldWrite(t, writes(api.Requests()), http.MethodPatch, pathOf(had))
	if id := w.stateValues(captureKind)["id"]; id != strconv.FormatInt(had.ID, 10) {
		t.Errorf("the state's id is %v, want %d", id, had.ID)
	}
}

// Scenario: An issue field already as configured is taken over without a write
func TestAnIssueFieldAlreadyAsConfiguredIsTakenOverWithoutAWrite(t *testing.T) {
	api := issueFieldAPI(t)
	capturedAs(api, "")
	w := applied(newWorkDir(t, issueFieldConfiguration).at(api))

	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
	if w.stateValues(captureKind) == nil {
		t.Errorf("the state doesn't hold %s", captureKind)
	}
}

// Scenario: An issue field of another data type is not taken over
func TestAnIssueFieldOfAnotherDataTypeIsNotTakenOver(t *testing.T) {
	failedIssueFieldApply(t, issueFieldAPI(t), issueFieldFor("Target date", signalOption), "Target date", "isn't a single-select field")
}
