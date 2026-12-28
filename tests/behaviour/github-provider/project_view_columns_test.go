package githubprovider_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// columnsConfiguration is the spec's "a columns configuration": the view configuration whose
// by_type shows Title, Labels, Type and Status.
var columnsConfiguration = viewsFor(withColumns(byTypeView, "Title", "Labels", "Type", "Status"), boardView)

// withColumns is view, a resource, with visible_fields of names.
func withColumns(view string, names ...string) string {
	list := `visible_fields = ["` + strings.Join(names, `", "`) + `"]`
	return strings.Replace(view, "\n}", "\n  "+list+"\n}", 1)
}

// columnsAPI is viewAPI's fake with project 2 also holding the field Labels.
func columnsAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := viewAPI(t)
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Labels", DataType: "labels"})
	return api
}

// appliedColumns applies configuration against columnsAPI's fake.
func appliedColumns(t *testing.T, configuration string) (*githubapi.Server, *workDir) {
	t.Helper()
	api := columnsAPI(t)
	return api, applied(newWorkDir(t, configuration).at(api))
}

// shows fails the test unless the view called name shows exactly the fields, in that order.
func shows(t *testing.T, api *githubapi.Server, name string, fields ...string) {
	t.Helper()
	if got := viewNamed(t, api, name).VisibleFields; got != strings.Join(fields, ",") {
		t.Errorf("%s shows %q, want %q", name, got, strings.Join(fields, ","))
	}
}

// onlyVisibleFields fails the test unless the plan's change of address changes visible_fields only.
func onlyVisibleFields(t *testing.T, c planChange) {
	t.Helper()
	for k, after := range c.Change.After {
		if was := c.Change.Before[k]; k != "visible_fields" && !reflect.DeepEqual(was, after) {
			t.Errorf("the plan changes %s from %v to %v, want visible_fields changed only", k, was, after)
		}
	}
}

// Scenario: A view is made with its visible fields
func TestAViewIsMadeWithItsVisibleFields(t *testing.T) {
	api, _ := appliedColumns(t, columnsConfiguration)
	shows(t, api, "By type", "Title", "Labels", "Type", "Status")
	shows(t, api, "Board") // what GitHub gives a new view
	if written := writes(api.Requests()); len(written) != 2 {
		t.Errorf("%d writes, want two, one for each view: %+v", len(written), written)
	}
}

// Scenario: Matching visible fields are left as they are
func TestMatchingVisibleFieldsAreLeftAsTheyAre(t *testing.T) {
	_, w := appliedColumns(t, columnsConfiguration)
	if proposed := livePlan(w, columnsConfiguration); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
}

// Scenario: New visible fields change the view in place
func TestNewVisibleFieldsChangeTheViewInPlace(t *testing.T) {
	api, w := appliedColumns(t, columnsConfiguration)
	had := viewNamed(t, api, "By type")
	changed := viewsFor(withColumns(byTypeView, "Title", "Status", "Labels"), boardView)
	proposed := livePlan(w, changed)
	proposes(t, proposed, byType, "update")
	onlyVisibleFields(t, proposed[0])
	status, labels := fieldNodeID(t, api, "Status"), fieldNodeID(t, api, "Labels")
	oneViewWrite(t, w, api, map[string]any{"viewId": had.NodeID, "configuration": map[string]any{"visibleFieldIds": []any{"PVTF_faketitle", status, labels}}})
	shows(t, api, "By type", "Title", "Status", "Labels")
	if now := viewNamed(t, api, "By type"); now.Number != had.Number || w.stateValues(byType)["id"] != viewID(had) {
		t.Errorf("the view is %+v, want it to keep its number, %d", now, had.Number)
	}
}

// fieldNodeID is the node ID of project 2's field called name, as the fake gives it in a view's
// settings: found by the fake's own answer of the project's fields.
func fieldNodeID(t *testing.T, api *githubapi.Server, name string) string {
	t.Helper()
	f, ok := api.ProjectFieldNamed("tunnel49", 2, name)
	if !ok {
		t.Fatalf("project 2 has no field %s", name)
	}
	return f.NodeID
}

// Scenario: A view that exists gets its first visible fields
func TestAViewThatExistsGetsItsFirstVisibleFields(t *testing.T) {
	api, w := appliedColumns(t, viewConfiguration)
	proposes(t, livePlan(w, viewsFor(byTypeView, withColumns(boardView, "Title", "Labels"))), board, "update")
	w.must("apply", "-input=false", "-var=token=write-token", "live")
	shows(t, api, "Board", "Title", "Labels")
}

// Scenario: Visible fields changed outside Tackler are set back
func TestVisibleFieldsChangedOutsideTacklerAreSetBack(t *testing.T) {
	api, w := appliedColumns(t, columnsConfiguration)
	v := viewNamed(t, api, "By type")
	v.VisibleFields = "Title,Type,Status,Labels"
	api.SetProjectView("tunnel49", 2, v)
	proposed := livePlan(w, columnsConfiguration)
	proposes(t, proposed, byType, "update")
	onlyVisibleFields(t, proposed[0])
	w.must("apply", "-input=false", "-var=token=write-token", "live")
	shows(t, api, "By type", "Title", "Labels", "Type", "Status")
}

// Scenario: Visible fields nobody configured are left alone
func TestVisibleFieldsNobodyConfiguredAreLeftAlone(t *testing.T) {
	api, w := appliedColumns(t, viewConfiguration)
	v := viewNamed(t, api, "By type")
	v.VisibleFields = "Title"
	api.SetProjectView("tunnel49", 2, v)
	if proposed := livePlan(w, viewConfiguration); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
}

// Scenario: Visible fields taken out of the configuration stay
func TestVisibleFieldsTakenOutOfTheConfigurationStay(t *testing.T) {
	api, w := appliedColumns(t, columnsConfiguration)
	had := viewNamed(t, api, "By type")
	before := len(api.Requests())
	w.write(viewConfiguration)
	w.must("apply", "-input=false", "-refresh=true", "-auto-approve", "-var=token=write-token")
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	shows(t, api, "By type", "Title", "Labels", "Type", "Status")
	if now := viewNamed(t, api, "By type"); now.Number != had.Number {
		t.Errorf("the view is %+v, want number %d", now, had.Number)
	}
}

// Scenario: A visible field the project doesn't have changes nothing
func TestAVisibleFieldTheProjectDoesntHaveChangesNothing(t *testing.T) {
	api, w := appliedColumns(t, viewConfiguration)
	had := viewNamed(t, api, "By type")
	w.write(viewsFor(withColumns(byTypeView, "Title", "Lables"), boardView))
	w.must("plan", "-input=false", "-refresh=true", "-out=lables", "-var=token=read-token")
	before := len(api.Requests())
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "lables")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	for _, want := range []string{"Lables", "Title, Status, Priority, Type, Labels"} {
		if !strings.Contains(flat(out), want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if now := viewNamed(t, api, "By type"); now != had {
		t.Errorf("the view is %+v, want it unchanged, %+v", now, had)
	}
}

// Scenario: A list of visible fields that can't be set fails the plan
func TestAListOfVisibleFieldsThatCantBeSetFailsThePlan(t *testing.T) {
	roadmap := strings.Replace(withColumns(byTypeView, "Title"), `"table"`, `"roadmap"`, 1)
	roadmap = strings.Replace(roadmap, `group_by = "Type"`, "", 1)
	for name, view := range map[string]string{
		"empty":   strings.Replace(byTypeView, "\n}", "\n  visible_fields = []\n}", 1),
		"twice":   withColumns(byTypeView, "Title", "Title"),
		"roadmap": roadmap,
	} {
		t.Run(name, func(t *testing.T) {
			api := columnsAPI(t)
			w := newWorkDir(t, viewsFor(view)).at(api)
			w.must("init", "-input=false")
			out, code := w.tofu("plan", "-input=false", "-var=token=read-token")
			if code == 0 || !strings.Contains(flat(out), "visible_fields") {
				t.Errorf("the plan exited %d, want a failure naming visible_fields:\n%s", code, out)
			}
			if got := api.Requests(); len(got) != 0 {
				t.Errorf("the fake GitHub API got %d requests, want none: %+v", len(got), got)
			}
		})
	}
}

// Scenario: A visible field GitHub can't name is no difference
func TestAVisibleFieldGitHubCantNameIsNoDifference(t *testing.T) {
	// The fake's GraphQL never names the issue Type field, so Type stays out of the view's fields.
	_, w := appliedColumns(t, columnsConfiguration)
	if proposed := livePlan(w, columnsConfiguration); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
}

// Scenario: A named field that is hidden is seen
func TestANamedFieldThatIsHiddenIsSeen(t *testing.T) {
	api, w := appliedColumns(t, columnsConfiguration)
	v := viewNamed(t, api, "By type")
	v.VisibleFields = "Title,Type,Status"
	api.SetProjectView("tunnel49", 2, v)
	proposed := livePlan(w, columnsConfiguration)
	proposes(t, proposed, byType, "update")
	onlyVisibleFields(t, proposed[0])
}
