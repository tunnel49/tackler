package githubprovider_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// refusedStatusApply plans the directory's configuration, runs between, applies the plan, and
// fails the test unless the apply fails with a message holding each of wants and writes nothing.
func refusedStatusApply(t *testing.T, w *workDir, api *githubapi.Server, between func(), wants ...string) {
	t.Helper()
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=refused", "-var=token=read-token")
	between()
	before := len(api.Requests())
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "refused")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	for _, want := range wants {
		if !strings.Contains(flat(out), want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
	if got := writes(api.Requests()[before:]); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: A missing project's options are not set
func TestAMissingProjectsOptionsAreNotSet(t *testing.T) {
	api := statusAPI(t)
	w := newWorkDir(t, statusFor("9", backlog)).at(api)
	refusedStatusApply(t, w, api, func() {}, "project 9", "tunnel49", "Not Found")
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project_status_options") {
		t.Errorf("the state holds a github_project_status_options:\n%s", state)
	}
}

// Scenario: A project without a Status field fails the apply
func TestAProjectWithoutAStatusFieldFailsTheApply(t *testing.T) {
	api := statusAPI(t)
	refusedStatusApply(t, newWorkDir(t, statusFor("3", backlog)).at(api), api, func() {}, "project 3", "no Status field")
}

// Scenario: An option the plan didn't show is not removed
func TestAnOptionThePlanDidntShowIsNotRemoved(t *testing.T) {
	t.Run("nothing imported", func(t *testing.T) {
		api := statusAPI(t)
		refusedStatusApply(t, newWorkDir(t, statusFor("2", backlog, todo, inProgress)).at(api), api, func() {}, "Done")
		itemsHave(t, api, "In Progress", "Done")
	})
	t.Run("added since the plan", func(t *testing.T) {
		api := statusAPI(t)
		w := applied(newWorkDir(t, statusConfiguration).at(api))
		w.write(statusFor("2", backlog, strings.Replace(todo, "blue", "pink", 1), inProgress, done))
		refusedStatusApply(t, w, api, func() {
			f := statusNow(api)
			f.Options = append(f.Options, githubapi.ProjectOption{Name: "Blocked", Color: "RED"})
			api.SetProjectField("tunnel49", 2, f)
		}, "Blocked")
		itemsHave(t, api, "In progress", "Done")
	})
}

// updatedStatus writes configuration, plans it reading the live objects, fails the test unless
// the plan proposes one update in place of the Status options, applies it and returns the writes.
func updatedStatus(t *testing.T, w *workDir, api *githubapi.Server, configuration string) []githubapi.Request {
	t.Helper()
	w.write(configuration)
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=update", "-var=token=read-token")
	proposed := w.proposed("update")
	if len(proposed) != 1 || proposed[0].Address != weave || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one update in place of %s", proposed, weave)
	}
	for k, after := range proposed[0].Change.After {
		if was := proposed[0].Change.Before[k]; k != "options" && !reflect.DeepEqual(was, after) {
			t.Errorf("the plan changes %s from %v to %v, want options changed only", k, was, after)
		}
	}
	w.must("apply", "-input=false", "-var=token=write-token", "update")
	return writes(api.Requests()[before:])
}

// Scenario: A renamed option keeps its items
// Scenario: The options that stay are named by their IDs (object-writes)
func TestARenamedOptionKeepsItsItems(t *testing.T) {
	api := statusAPI(t)
	w := applied(newWorkDir(t, statusConfiguration).at(api))
	had := statusNow(api)
	sent := oneStatusWrite(t, updatedStatus(t, w, api, statusFor("2", backlog, todo, strings.Replace(inProgress, "In progress", "Doing", 1), done)), had.NodeID)

	itemsHave(t, api, "Doing", "Done")
	if len(sent) != 4 {
		t.Fatalf("the write holds %d options, want four: %+v", len(sent), sent)
	}
	for i, o := range had.Options {
		if sent[i]["id"] != o.ID {
			t.Errorf("the write names option %d by the ID %v, want %q, the ID GitHub had for %s", i, sent[i]["id"], o.ID, o.Name)
		}
	}
}

// Scenario: An option taken out is removed as planned
func TestAnOptionTakenOutIsRemovedAsPlanned(t *testing.T) {
	api := statusAPI(t)
	w := applied(newWorkDir(t, statusConfiguration).at(api))
	updatedStatus(t, w, api, statusFor("2", todo, inProgress, done))
	if got := withoutIDs(statusNow(api).Options); !reflect.DeepEqual(got, configuredOptions[1:]) {
		t.Errorf("the Status field has %+v, want %+v", got, configuredOptions[1:])
	}
	itemsHave(t, api, "In progress", "Done")
}
