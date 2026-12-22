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

// appliedViews is viewAPI's fake and a directory where configuration was applied against it.
func appliedViews(t *testing.T, configuration string) (*githubapi.Server, *workDir) {
	t.Helper()
	api := viewAPI(t)
	return api, applied(newWorkDir(t, configuration).at(api))
}

// livePlan writes configuration, plans it reading the live objects into the file live, and
// returns what the plan proposes.
func livePlan(w *workDir, configuration string) []planChange {
	w.t.Helper()
	w.write(configuration)
	w.must("plan", "-input=false", "-refresh=true", "-out=live", "-var=token=read-token")
	return w.proposed("live")
}

// proposes fails the test unless proposed is one change, of address, with actions.
func proposes(t *testing.T, proposed []planChange, address string, actions ...string) {
	t.Helper()
	if len(proposed) != 1 || proposed[0].Address != address || !slices.Equal(proposed[0].Change.Actions, actions) {
		t.Fatalf("the plan proposes %+v, want only %v of %s", proposed, actions, address)
	}
}

// forcedBy fails the test unless c is a replacement forced by attribute only.
func forcedBy(t *testing.T, c planChange, attribute string) {
	t.Helper()
	if !slices.Equal(c.Change.Actions, []string{"delete", "create"}) || !reflect.DeepEqual(c.Change.ReplacePaths, [][]any{{attribute}}) {
		t.Errorf("the plan proposes %v of %s forced by %v, want a replacement forced by %s only", c.Change.Actions, c.Address, c.Change.ReplacePaths, attribute)
	}
}

// oneViewWrite applies the plan in the file live and fails the test unless it made exactly one
// write, a GraphQL mutation with exactly input.
func oneViewWrite(t *testing.T, w *workDir, api *githubapi.Server, input map[string]any) {
	t.Helper()
	before := len(api.Requests())
	w.must("apply", "-input=false", "-var=token=write-token", "live")
	written := writes(api.Requests()[before:])
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var body struct {
		Variables struct {
			Input map[string]any `json:"input"`
		} `json:"variables"`
	}
	_ = json.Unmarshal([]byte(written[0].Body), &body)
	if written[0].Path != "/graphql" || !reflect.DeepEqual(body.Variables.Input, input) {
		t.Errorf("the write was %s %s %s, want one holding %v only", written[0].Method, written[0].Path, written[0].Body, input)
	}
}

// Scenario: Matching views are left as they are
func TestMatchingViewsAreLeftAsTheyAre(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	before := len(api.Requests())
	if proposed := livePlan(w, viewConfiguration); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
	if got := api.Requests()[before:]; len(got) == 0 || len(writes(got)) != 0 {
		t.Errorf("the plan made the requests %+v, want reads only", got)
	}
}

var renamedBoard = strings.Replace(viewConfiguration, `"Board"`, `"Kanban"`, 1)

// Scenario: A new name changes the view in place
func TestANewNameChangesTheViewInPlace(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	had := viewNamed(t, api, "Board")
	proposes(t, livePlan(w, renamedBoard), board, "update")
	oneViewWrite(t, w, api, map[string]any{"viewId": had.NodeID, "name": "Kanban"})
	if got := viewNamed(t, api, "Kanban"); got.Number != had.Number || w.stateValues(board)["id"] != viewID(had) {
		t.Errorf("the view is %+v, want it to keep its number, %d, in the state too", got, had.Number)
	}
}

// Scenario: A filter changed outside Tackler is set back
func TestAFilterChangedOutsideTacklerIsSetBack(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	v := viewNamed(t, api, "By type")
	v.Filter = "is:closed"
	api.SetProjectView("tunnel49", 2, v)

	proposed := livePlan(w, viewConfiguration)
	proposes(t, proposed, byType, "update")
	for k, after := range proposed[0].Change.After {
		if was := proposed[0].Change.Before[k]; k != "filter" && !reflect.DeepEqual(was, after) {
			t.Errorf("the plan changes %s from %v to %v, want filter changed only", k, was, after)
		}
	}
	oneViewWrite(t, w, api, map[string]any{"viewId": v.NodeID, "filter": "is:open"})
	if got := viewNamed(t, api, "By type").Filter; got != "is:open" {
		t.Errorf("the filter is %q, want is:open", got)
	}
}

// Scenario: A new grouping makes the view again
func TestANewGroupingMakesTheViewAgain(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	had, others := viewNamed(t, api, "By type"), []githubapi.ProjectView{viewNamed(t, api, "Board"), viewNamed(t, api, "View 1")}
	proposed := livePlan(w, strings.Replace(viewConfiguration, `"Type"`, `"Priority"`, 1))
	proposes(t, proposed, byType, "delete", "create")
	forcedBy(t, proposed[0], "group_by")
	w.must("apply", "-input=false", "-var=token=write-token", "live")

	viewIs(t, api, githubapi.ProjectView{Name: "By type", Layout: "table", Filter: "is:open", GroupBy: "Priority"})
	if now := viewNamed(t, api, "By type"); now.NodeID == had.NodeID || w.stateValues(byType)["id"] != viewID(now) {
		t.Errorf("the view is %+v and the state's id %v, want a new view, its number in the state", now, w.stateValues(byType)["id"])
	}
	for _, other := range others {
		if now := viewNamed(t, api, other.Name); now != other {
			t.Errorf("%s is %+v, want it unchanged, %+v", other.Name, now, other)
		}
	}
}

// Scenario: A grouping changed outside Tackler is shown
func TestAGroupingChangedOutsideTacklerIsShown(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	b, v := viewNamed(t, api, "Board"), viewNamed(t, api, "By type")
	b.VerticalGroupBy, v.GroupBy = "Priority", "Status"
	api.SetProjectView("tunnel49", 2, b)
	api.SetProjectView("tunnel49", 2, v)

	proposed := livePlan(w, viewConfiguration)
	if len(proposed) != 2 {
		t.Fatalf("the plan proposes %+v, want both views replaced", proposed)
	}
	for _, c := range proposed {
		forcedBy(t, c, map[string]string{byType: "group_by", board: "vertical_group_by"}[c.Address])
	}
}

// Scenario: A view deleted outside Tackler is created again
func TestAViewDeletedOutsideTacklerIsCreatedAgain(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	api.DeleteProjectView("tunnel49", 2, "Board")
	proposes(t, livePlan(w, viewConfiguration), board, "create")
}

// Scenario: A view gone since the plan is not changed
func TestAViewGoneSinceThePlanIsNotChanged(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	proposes(t, livePlan(w, renamedBoard), board, "update")
	api.DeleteProjectView("tunnel49", 2, "Board")
	before := len(api.Requests())
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "live")
	if code == 0 {
		t.Fatalf("the apply exited 0, want it to fail:\n%s", out)
	}
	for _, want := range []string{"Board", "project 2", "gone"} {
		if !strings.Contains(out, want) {
			t.Errorf("the apply's message doesn't contain %q:\n%s", want, out)
		}
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
}

// Scenario: Planning views from the state alone makes no request
func TestPlanningViewsFromTheStateAloneMakesNoRequest(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	w.write(renamedBoard)
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=renamed", "-var=token=none")
	proposes(t, w.proposed("renamed"), board, "update")
	if got := api.Requests()[before:]; len(got) != 0 {
		t.Errorf("the fake GitHub API got %d requests during the plan, want none: %+v", len(got), got)
	}
}

// Scenario: Only a grouping GitHub can't show is kept
func TestOnlyAGroupingGitHubCantShowIsKept(t *testing.T) {
	ungrouped := func(t *testing.T, configuration string) []planChange {
		api, w := appliedViews(t, configuration)
		v := viewNamed(t, api, "By type")
		v.GroupBy = ""
		api.SetProjectView("tunnel49", 2, v)
		return livePlan(w, configuration)
	}
	t.Run("Type", func(t *testing.T) {
		if proposed := ungrouped(t, viewConfiguration); len(proposed) != 0 {
			t.Errorf("the plan proposes %+v, want no change", proposed)
		}
	})
	t.Run("Priority", func(t *testing.T) {
		proposed := ungrouped(t, strings.Replace(viewConfiguration, `"Type"`, `"Priority"`, 1))
		proposes(t, proposed, byType, "delete", "create")
	})
}

// Scenario: A view taken out of the configuration is deleted
func TestAViewTakenOutOfTheConfigurationIsDeleted(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	gone, kept := viewNamed(t, api, "By type"), []githubapi.ProjectView{viewNamed(t, api, "View 1"), viewNamed(t, api, "Board")}
	proposes(t, livePlan(w, viewsFor(boardView)), byType, "delete")
	oneViewWrite(t, w, api, map[string]any{"viewId": gone.NodeID})
	if now := api.ProjectViews("tunnel49", 2); !slices.Equal(now, kept) {
		t.Errorf("project 2 has the views %+v, want %+v", now, kept)
	}
}

// Scenario: A view already gone is deleted without error
func TestAViewAlreadyGoneIsDeletedWithoutError(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	api.DeleteProjectView("tunnel49", 2, "By type")
	w.write(viewsFor(boardView))
	before := len(api.Requests())
	w.must("apply", "-input=false", "-refresh=false", "-auto-approve", "-var=token=write-token")
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, byType) || !strings.Contains(state, board) {
		t.Errorf("the state holds:\n%s\nwant only %s", state, board)
	}
}

// refusedViewPlan plans the directory's configuration reading the live objects and fails the
// test unless the plan fails with a message holding each of wants.
func refusedViewPlan(t *testing.T, w *workDir, wants ...string) {
	t.Helper()
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	for _, want := range wants {
		if !strings.Contains(flat(out), want) {
			t.Errorf("the plan's output doesn't hold %q:\n%s", want, out)
		}
	}
}

// Scenario: A project that can't be seen keeps its views in the state
func TestAProjectThatCantBeSeenKeepsItsViewsInTheState(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	api.DeleteProject("tunnel49", 2)
	refusedViewPlan(t, w, "project 2", "tunnel49", "Could not resolve to a ProjectV2 with the number 2.")
	if state, _ := w.tofu("state", "list"); !strings.Contains(state, byType) || !strings.Contains(state, board) {
		t.Errorf("the state holds:\n%s\nwant both views", state)
	}
}

// Scenario: A refused token for a view
func TestARefusedTokenForAView(t *testing.T) {
	api, w := appliedViews(t, viewConfiguration)
	api.Fail(http.StatusUnauthorized, `{"message":"Bad credentials","status":"401"}`)
	refusedViewPlan(t, w, "token was refused", "Bad credentials")
}

// Scenario: A missing permission for a view
func TestAMissingPermissionForAView(t *testing.T) {
	api := viewAPI(t)
	w := newWorkDir(t, viewConfiguration).at(api)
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
