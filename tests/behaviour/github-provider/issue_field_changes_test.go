package githubprovider_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// appliedCapture is issueFieldAPI's fake with issueFieldConfiguration applied and issue 1 given
// the value Signal.
func appliedCapture(t *testing.T) (*githubapi.Server, *workDir) {
	t.Helper()
	api := issueFieldAPI(t)
	w := applied(newWorkDir(t, issueFieldConfiguration).at(api))
	api.SetIssueFieldValue("tunnel49/tackler", 1, "Capture kind", "Signal")
	return api, w
}

// updatedIssueField writes configuration, plans it reading the live objects, fails the test unless
// the plan proposes one update in place of capture_kind changing exactly the attributes only
// (any when none are given), applies it and returns the writes.
func updatedIssueField(t *testing.T, w *workDir, api *githubapi.Server, configuration string, only ...string) []githubapi.Request {
	t.Helper()
	proposed := livePlan(w, configuration)
	proposes(t, proposed, captureKind, "update")
	if got := proposed[0].changed(); len(only) > 0 && !slices.Equal(got, only) {
		t.Errorf("the plan changes %v, want %v only", got, only)
	}
	before := len(api.Requests())
	w.must("apply", "-input=false", "-var=token=write-token", "live")
	return writes(api.Requests()[before:])
}

// failedIssueFieldUpdate plans configuration reading the live objects, runs between, applies the
// plan and fails the test unless the apply fails with a message holding each of wants, with no
// write.
func failedIssueFieldUpdate(t *testing.T, w *workDir, api *githubapi.Server, configuration string, between func(), wants ...string) {
	t.Helper()
	livePlan(w, configuration)
	between()
	before := len(api.Requests())
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "live")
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

// Scenario: Options changed, moved and added keep the issues' values
func TestOptionsChangedMovedAndAddedKeepTheIssuesValues(t *testing.T) {
	api, w := appliedCapture(t)
	question := `{ name = "Question", color = "pink" }`
	signal := `{ name = "Signal", color = "green", description = "Seen in use" }`
	written := updatedIssueField(t, w, api, issueFieldFor("Capture kind", ideaOption, question, signal, choreOption), "options")

	oneIssueFieldWrite(t, written, http.MethodPatch, pathOf(captureNow(api, "Capture kind")))
	fieldIs(t, api, "Capture kind", []githubapi.IssueFieldOption{
		{Name: "Idea", Color: "blue"}, {Name: "Question", Color: "pink"},
		{Name: "Signal", Color: "green", Description: "Seen in use"}, {Name: "Chore", Color: "gray"},
	})
	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Capture kind"); v != "Signal" {
		t.Errorf("issue 1 has the value %q, want Signal", v)
	}
}

// Scenario: A renamed option of an issue field keeps its issues
// Scenario: The options of an issue field are named by their IDs (object-writes)
func TestARenamedOptionOfAnIssueFieldKeepsItsIssues(t *testing.T) {
	api, w := appliedCapture(t)
	had := captureNow(api, "Capture kind")
	observation := `{ name = "Observation", color = "orange", description = "Something seen" }`
	body := oneIssueFieldWrite(t, updatedIssueField(t, w, api, issueFieldFor("Capture kind", observation, ideaOption, choreOption)), http.MethodPatch, pathOf(had))

	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Capture kind"); v != "Observation" {
		t.Errorf("issue 1 has the value %q, want Observation", v)
	}
	sent, _ := body["options"].([]any)
	if len(sent) != 3 {
		t.Fatalf("the write holds %d options, want three: %+v", len(sent), sent)
	}
	for i, o := range had.Options {
		if got, _ := sent[i].(map[string]any)["id"].(float64); int64(got) != o.ID {
			t.Errorf("the write names option %d by the ID %v, want %d, the ID GitHub had for %s", i, got, o.ID, o.Name)
		}
	}
}

// Scenario: A renamed issue field keeps its issues
func TestARenamedIssueFieldKeepsItsIssues(t *testing.T) {
	api, w := appliedCapture(t)
	had := captureNow(api, "Capture kind")
	body := oneIssueFieldWrite(t, updatedIssueField(t, w, api, issueFieldFor("Kind of capture", signalOption, ideaOption, choreOption), "name"), http.MethodPatch, pathOf(had))

	if got := keysOf(body); !slices.Equal(got, []string{"name"}) || body["name"] != "Kind of capture" {
		t.Errorf("the write held %v, want the new name only", body)
	}
	if _, ok := api.IssueFieldNamed("tunnel49", "Capture kind"); ok {
		t.Errorf("tunnel49 still has the issue field Capture kind")
	}
	fieldIs(t, api, "Kind of capture", captureOptions)
	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Kind of capture"); v != "Signal" {
		t.Errorf("issue 1 has the value %q in Kind of capture, want Signal", v)
	}
}

// Scenario: An option taken out of an issue field is removed as planned
func TestAnOptionTakenOutOfAnIssueFieldIsRemovedAsPlanned(t *testing.T) {
	api, w := appliedCapture(t)
	updatedIssueField(t, w, api, issueFieldFor("Capture kind", signalOption, choreOption))

	fieldIs(t, api, "Capture kind", []githubapi.IssueFieldOption{captureOptions[0], captureOptions[2]})
	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Capture kind"); v != "Signal" {
		t.Errorf("issue 1 has the value %q, want Signal", v)
	}
}

// Scenario: An option of an issue field that the plan didn't show is not removed
func TestAnOptionOfAnIssueFieldThatThePlanDidntShowIsNotRemoved(t *testing.T) {
	t.Run("taken over", func(t *testing.T) {
		api := issueFieldAPI(t)
		api.SetIssueField("tunnel49", githubapi.IssueField{Name: "Capture kind", Options: []githubapi.IssueFieldOption{
			{Name: "Signal", Color: "orange"}, {Name: "Archive", Color: "gray"},
		}})
		api.SetIssueFieldValue("tunnel49/tackler", 1, "Capture kind", "Signal")
		failedIssueFieldApply(t, api, issueFieldConfiguration, "Archive")
		if v := api.IssueFieldValue("tunnel49/tackler", 1, "Capture kind"); v != "Signal" {
			t.Errorf("issue 1 has the value %q, want Signal", v)
		}
	})

	t.Run("added after the plan", func(t *testing.T) {
		api, w := appliedCapture(t)
		green := `{ name = "Idea", color = "green" }`
		failedIssueFieldUpdate(t, w, api, issueFieldFor("Capture kind", signalOption, green, choreOption), func() {
			f := captureNow(api, "Capture kind")
			f.Options = append(f.Options, githubapi.IssueFieldOption{Name: "Archive", Color: "gray"})
			api.SetIssueField("tunnel49", f)
		}, "Archive")
		if v := api.IssueFieldValue("tunnel49/tackler", 1, "Capture kind"); v != "Signal" {
			t.Errorf("issue 1 has the value %q, want Signal", v)
		}
		if v := api.IssueFieldValue("tunnel49/tackler", 1, "Priority"); v != "High" {
			t.Errorf("issue 1 has the value %q in Priority, want High", v)
		}
	})
}

// Scenario: A rename together with a new, a moved or a removed option fails the plan
func TestARenameTogetherWithANewAMovedOrARemovedOptionFailsThePlan(t *testing.T) {
	api, w := appliedCapture(t)
	observation := `{ name = "Observation", color = "orange", description = "Something seen" }`
	question := `{ name = "Question", color = "pink" }`
	for _, c := range []struct {
		options []string
		names   []string
	}{
		{[]string{question, observation, ideaOption, choreOption}, []string{"Signal", "Observation", "Question"}},
		{[]string{ideaOption, choreOption, observation}, []string{"Signal", "Observation"}},
		{[]string{observation, ideaOption}, []string{"Signal", "Observation", "Chore"}},
	} {
		w.write(issueFieldFor("Capture kind", c.options...))
		before := len(api.Requests())
		out, code := w.tofu("plan", "-input=false", "-refresh=false", "-var=token=none")
		if code == 0 {
			t.Errorf("the plan of %v exited 0, want a failure:\n%s", c.options, out)
		}
		for _, want := range append(c.names, "Rename an option at its place") {
			if !strings.Contains(flat(out), want) {
				t.Errorf("the plan's output doesn't hold %q:\n%s", want, out)
			}
		}
		if during := api.Requests()[before:]; len(during) != 0 {
			t.Errorf("the fake GitHub API got %+v during the plan, want no request", during)
		}
	}
}
