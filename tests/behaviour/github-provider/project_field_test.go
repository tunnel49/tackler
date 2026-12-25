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
	kindDesign = `{ name = "Design", color = "purple", description = "What should be built" }`
	kindCode   = `{ name = "Code", color = "blue" }`
	kindOther  = `{ name = "Other", color = "gray" }`
	kind       = "github_project_field.kind"
)

// fieldConfiguration is the spec's "a field configuration".
var fieldConfiguration = fieldFor("2", "Kind", kindDesign, kindCode, kindOther)

// kindOptions are fieldConfiguration's options as GitHub has them, without their IDs.
var kindOptions = []githubapi.ProjectOption{
	{Name: "Design", Color: "PURPLE", Description: "What should be built"},
	{Name: "Code", Color: "BLUE"},
	{Name: "Other", Color: "GRAY"},
}

// fieldFor is a field configuration for project, name and options.
func fieldFor(project, name string, options ...string) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	return head + `resource "github_project_field" "kind" {
  project = ` + project + `
  name    = "` + name + `"
  options = [
    ` + strings.Join(options, ",\n    ") + `,
  ]
}
`
}

// fieldAPI is projectAPI's fake with the Status field, the text field Notes and two items on
// project 2.
func fieldAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := projectAPI(t)
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Status", Options: []githubapi.ProjectOption{{Name: "Todo", Color: "GREEN"}}})
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Notes", DataType: "text"})
	return api
}

// fieldNow is project 2's field name now.
func fieldNow(api *githubapi.Server, name string) githubapi.ProjectField {
	f, _ := api.ProjectFieldNamed("tunnel49", 2, name)
	return f
}

// oneFieldWrite fails the test unless written is exactly one GraphQL write whose query holds
// mutation, and returns its input.
func oneFieldWrite(t *testing.T, written []githubapi.Request, mutation string) map[string]any {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var body struct {
		Query     string `json:"query"`
		Variables struct {
			Input map[string]any `json:"input"`
		} `json:"variables"`
	}
	_ = json.Unmarshal([]byte(written[0].Body), &body)
	if written[0].Method != http.MethodPost || written[0].Path != "/graphql" || !strings.Contains(body.Query, mutation+"(") {
		t.Errorf("the write was %s %s %s, want %s", written[0].Method, written[0].Path, written[0].Body, mutation)
	}
	return body.Variables.Input
}

// fieldsUnchanged fails the test unless the fields Status and Notes are as they were in before.
func fieldsUnchanged(t *testing.T, api *githubapi.Server, status, notes githubapi.ProjectField) {
	t.Helper()
	if now := fieldNow(api, "Status"); !reflect.DeepEqual(now, status) {
		t.Errorf("Status is %+v, want it unchanged, %+v", now, status)
	}
	if now := fieldNow(api, "Notes"); !reflect.DeepEqual(now, notes) {
		t.Errorf("Notes is %+v, want it unchanged, %+v", now, notes)
	}
}

// kindItem is the value item 1 has in the field named name.
func kindItem(api *githubapi.Server, name string) string {
	return api.ProjectItem("tunnel49", 2, 1, name)
}

// failedFieldApply plans configuration, applies the plan and fails the test unless the apply
// fails with a message holding each of wants, with no write and nothing of the resource in the
// state.
func failedFieldApply(t *testing.T, api *githubapi.Server, configuration string, wants ...string) {
	t.Helper()
	w := newWorkDir(t, configuration).at(api)
	refusedStatusApply(t, w, api, func() {}, wants...)
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project_field") {
		t.Errorf("the state holds a github_project_field:\n%s", state)
	}
}

// updatedField writes configuration, plans it reading the live objects, fails the test unless
// the plan proposes one update in place of kind changing only the attribute only (any when
// empty), applies it and returns the writes.
func updatedField(t *testing.T, w *workDir, api *githubapi.Server, configuration, only string) []githubapi.Request {
	t.Helper()
	w.write(configuration)
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=update", "-var=token=read-token")
	proposed := w.proposed("update")
	if len(proposed) != 1 || proposed[0].Address != kind || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one update in place of %s", proposed, kind)
	}
	for k, after := range proposed[0].Change.After {
		if was := proposed[0].Change.Before[k]; only != "" && k != only && !reflect.DeepEqual(was, after) {
			t.Errorf("the plan changes %s from %v to %v, want %s changed only", k, was, after, only)
		}
	}
	w.must("apply", "-input=false", "-var=token=write-token", "update")
	return writes(api.Requests()[before:])
}

// Scenario: A missing project field is made
func TestAMissingProjectFieldIsMade(t *testing.T) {
	api := fieldAPI(t)
	status, notes := fieldNow(api, "Status"), fieldNow(api, "Notes")
	w := applied(newWorkDir(t, fieldConfiguration).at(api))

	got := fieldNow(api, "Kind")
	if !reflect.DeepEqual(withoutIDs(got.Options), kindOptions) {
		t.Errorf("the field Kind has %+v, want %+v", got.Options, kindOptions)
	}
	if id := w.stateValues(kind)["id"]; got.NodeID == "" || id != got.NodeID {
		t.Errorf("the state's id is %v, want the field's node ID %q", id, got.NodeID)
	}
	input := oneFieldWrite(t, writes(api.Requests()), "createProjectV2Field")
	if input["dataType"] != "SINGLE_SELECT" || input["name"] != "Kind" {
		t.Errorf("the write's input is %v, want a single-select field Kind", input)
	}
	fieldsUnchanged(t, api, status, notes)
}

// Scenario: A project field that is already there is taken over
func TestAProjectFieldThatIsAlreadyThereIsTakenOver(t *testing.T) {
	api := fieldAPI(t)
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Kind", Options: []githubapi.ProjectOption{
		{Name: "Design", Color: "RED"}, {Name: "Code", Color: "BLUE"},
	}})
	api.SetProjectItem("tunnel49", 2, 1, "Kind", "Design")
	had := fieldNow(api, "Kind")
	applied(newWorkDir(t, fieldConfiguration).at(api))

	got := fieldNow(api, "Kind")
	if got.NodeID != had.NodeID || !reflect.DeepEqual(withoutIDs(got.Options), kindOptions) {
		t.Errorf("the field Kind is %+v, want the field %s with the options %+v", got, had.NodeID, kindOptions)
	}
	if v := kindItem(api, "Kind"); v != "Design" {
		t.Errorf("item 1 has the value %q, want Design", v)
	}
	oneFieldWrite(t, writes(api.Requests()), "updateProjectV2Field")
}

// Scenario: A field of another type is not taken over
func TestAFieldOfAnotherTypeIsNotTakenOver(t *testing.T) {
	failedFieldApply(t, fieldAPI(t), fieldFor("2", "Notes", kindDesign), "Notes", "project 2", "single-select")
}

// Scenario: A missing project gets no field
func TestAMissingProjectGetsNoField(t *testing.T) {
	failedFieldApply(t, fieldAPI(t), fieldFor("9", "Kind", kindDesign), "project 9", "tunnel49", "Not Found")
}

// Scenario: A renamed option of a project field keeps its items
// Scenario: The options of a project's own field are named by their IDs (object-writes)
func TestARenamedOptionOfAProjectFieldKeepsItsItems(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	api.SetProjectItem("tunnel49", 2, 1, "Kind", "Design")
	had := fieldNow(api, "Kind")
	input := oneFieldWrite(t, updatedField(t, w, api, fieldFor("2", "Kind", strings.Replace(kindDesign, "Design", "Proposal", 1), kindCode, kindOther), "options"), "updateProjectV2Field")

	if v := kindItem(api, "Kind"); v != "Proposal" {
		t.Errorf("item 1 has the value %q, want Proposal", v)
	}
	sent, _ := input["singleSelectOptions"].([]any)
	if len(sent) != 3 {
		t.Fatalf("the write holds %d options, want three: %+v", len(sent), sent)
	}
	for i, o := range had.Options {
		if got := sent[i].(map[string]any)["id"]; got != o.ID {
			t.Errorf("the write names option %d by the ID %v, want %q, the ID GitHub had for %s", i, got, o.ID, o.Name)
		}
	}
}

// Scenario: A renamed project field keeps its items
func TestARenamedProjectFieldKeepsItsItems(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	api.SetProjectItem("tunnel49", 2, 1, "Kind", "Design")
	updatedField(t, w, api, fieldFor("2", "PR kind", kindDesign, kindCode, kindOther), "name")

	if _, ok := api.ProjectFieldNamed("tunnel49", 2, "Kind"); ok {
		t.Errorf("project 2 still has the field Kind")
	}
	if v := kindItem(api, "PR kind"); v != "Design" {
		t.Errorf("item 1 has the value %q in PR kind, want Design", v)
	}
}

// Scenario: An option of a project field that the plan didn't show is not removed
func TestAnOptionOfAProjectFieldThatThePlanDidntShowIsNotRemoved(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	api.SetProjectItem("tunnel49", 2, 1, "Kind", "Design")
	w.write(fieldFor("2", "Kind", kindDesign, strings.Replace(kindCode, "blue", "green", 1), kindOther))
	refusedStatusApply(t, w, api, func() {
		f := fieldNow(api, "Kind")
		f.Options = append(f.Options, githubapi.ProjectOption{Name: "Archive", Color: "RED"})
		api.SetProjectField("tunnel49", 2, f)
	}, "Archive")
	if v := kindItem(api, "Kind"); v != "Design" {
		t.Errorf("item 1 has the value %q, want Design", v)
	}
}

// Scenario: A matching project field is left as it is
func TestAMatchingProjectFieldIsLeftAsItIs(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	if proposed := w.proposed("again"); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
}

// Scenario: A project field changed outside Tackler is set back
func TestAProjectFieldChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	f := fieldNow(api, "Kind")
	f.Options[1].Color = "RED"
	api.SetProjectField("tunnel49", 2, f)

	oneFieldWrite(t, updatedField(t, w, api, fieldConfiguration, "options"), "updateProjectV2Field")
	if got := withoutIDs(fieldNow(api, "Kind").Options); !reflect.DeepEqual(got, kindOptions) {
		t.Errorf("the field Kind has %+v, want %+v", got, kindOptions)
	}
}

// Scenario: A project field deleted outside Tackler is made again
func TestAProjectFieldDeletedOutsideTacklerIsMadeAgain(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	api.DeleteProjectField("tunnel49", 2, "Kind")

	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	proposed := w.proposed("again")
	if len(proposed) != 1 || proposed[0].Address != kind || !slices.Equal(proposed[0].Change.Actions, []string{"create"}) {
		t.Fatalf("the plan proposes %+v, want one creation of %s", proposed, kind)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "again")
	if got := withoutIDs(fieldNow(api, "Kind").Options); !reflect.DeepEqual(got, kindOptions) {
		t.Errorf("the field Kind has %+v, want %+v", got, kindOptions)
	}
}

// Scenario: A project field's project that can't be seen fails the plan
func TestAProjectFieldsProjectThatCantBeSeenFailsThePlan(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	api.DeleteProject("tunnel49", 2)
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if !strings.Contains(flat(out), "project 2") || !strings.Contains(flat(out), "tunnel49") {
		t.Errorf("the plan's output doesn't name project 2 and tunnel49:\n%s", out)
	}
	if state, _ := w.tofu("state", "list"); !strings.Contains(state, kind) {
		t.Errorf("the state no longer holds %s:\n%s", kind, state)
	}
}

// Scenario: Planning a project field from the state alone makes no request
func TestPlanningAProjectFieldFromTheStateAloneMakesNoRequest(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	w.write(fieldFor("2", "Kind", kindDesign, strings.Replace(kindCode, "blue", "pink", 1), kindOther))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=pink", "-var=token=none")
	proposed := w.proposed("pink")
	if len(proposed) != 1 || proposed[0].Address != kind || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Errorf("the plan proposes %+v, want one update in place of %s", proposed, kind)
	}
	if got := api.Requests()[before:]; len(got) != 0 {
		t.Errorf("the fake GitHub API got %d requests during the plan, want none: %+v", len(got), got)
	}
}

// Scenario: A project field taken out is only forgotten
func TestAProjectFieldTakenOutIsOnlyForgotten(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	head, _, _ := strings.Cut(fieldConfiguration, `resource "github_project_field"`)
	w.write(head)
	before := len(api.Requests())
	if out, code := w.tofu("apply", "-input=false", "-auto-approve", "-var=token=write-token"); code != 0 {
		t.Fatalf("the apply taking the field out exited %d, want 0:\n%s", code, out)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if got := withoutIDs(fieldNow(api, "Kind").Options); !reflect.DeepEqual(got, kindOptions) {
		t.Errorf("the field Kind has %+v, want it unchanged, %+v", got, kindOptions)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, kind) {
		t.Errorf("the state still holds %s:\n%s", kind, state)
	}
}

// Scenario: A refused token for a project field
func TestARefusedTokenForAProjectField(t *testing.T) {
	api := fieldAPI(t)
	w := applied(newWorkDir(t, fieldConfiguration).at(api))
	api.Fail(http.StatusUnauthorized, `{"message":"Bad credentials","status":"401"}`)
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if !strings.Contains(flat(out), "token was refused") || !strings.Contains(flat(out), "Bad credentials") {
		t.Errorf("the plan's output doesn't say the token was refused and hold Bad credentials:\n%s", out)
	}
}

// Scenario: A missing permission for a project field
func TestAMissingPermissionForAProjectField(t *testing.T) {
	api := fieldAPI(t)
	w := newWorkDir(t, fieldConfiguration).at(api)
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
