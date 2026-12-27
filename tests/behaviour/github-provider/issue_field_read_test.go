package githubprovider_test

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// recoloured is a configuration where the option Idea is of the colour.
func recoloured(colour string) string {
	return issueFieldFor("Capture kind", signalOption, `{ name = "Idea", color = "`+colour+`" }`, choreOption)
}

// Scenario: A matching issue field is left as it is
func TestAMatchingIssueFieldIsLeftAsItIs(t *testing.T) {
	api, w := appliedCapture(t)
	api.IssueFieldOptionsReversed("tunnel49")
	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token")
	if code != 0 {
		t.Errorf("the plan reading the live objects exited %d, want 0 (no change):\n%s", code, out)
	}
	during := api.Requests()[before:]
	if !slices.ContainsFunc(during, func(r githubapi.Request) bool { return r.Method == http.MethodGet && r.Path == fieldsPath }) {
		t.Errorf("the plan didn't read the issue fields; requests: %+v", during)
	}
	if got := writes(during); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: An issue field changed outside Tackler is set back
func TestAnIssueFieldChangedOutsideTacklerIsSetBack(t *testing.T) {
	api, w := appliedCapture(t)
	had := captureNow(api, "Capture kind")

	red := captureNow(api, "Capture kind")
	red.Options = slices.Clone(red.Options)
	red.Options[1].Color = "red"
	api.SetIssueField("tunnel49", red)
	body := oneIssueFieldWrite(t, updatedIssueField(t, w, api, issueFieldConfiguration, "options"), http.MethodPatch, pathOf(had))
	if got := keysOf(body); !slices.Equal(got, []string{"options"}) {
		t.Errorf("the write held %v, want the options only", got)
	}
	fieldIs(t, api, "Capture kind", captureOptions)

	hidden := captureNow(api, "Capture kind")
	hidden.Visibility = githubapi.MembersOnly
	api.SetIssueField("tunnel49", hidden)
	body = oneIssueFieldWrite(t, updatedIssueField(t, w, api, issueFieldConfiguration, "visibility"), http.MethodPatch, pathOf(had))
	if got := keysOf(body); !slices.Equal(got, []string{"visibility"}) {
		t.Errorf("the write held %v, want the visibility only", got)
	}
	fieldIs(t, api, "Capture kind", captureOptions)
}

// Scenario: An issue field deleted outside Tackler is made again
func TestAnIssueFieldDeletedOutsideTacklerIsMadeAgain(t *testing.T) {
	api, w := appliedCapture(t)
	api.DeleteIssueField("tunnel49", "Capture kind")
	proposes(t, livePlan(w, issueFieldConfiguration), captureKind, "create")
	w.must("apply", "-input=false", "-var=token=write-token", "live")
	fieldIs(t, api, "Capture kind", captureOptions)
}

// Scenario: An issue field gone since the plan is not changed
func TestAnIssueFieldGoneSinceThePlanIsNotChanged(t *testing.T) {
	api, w := appliedCapture(t)
	failedIssueFieldUpdate(t, w, api, recoloured("green"), func() { api.DeleteIssueField("tunnel49", "Capture kind") }, "Capture kind", "can't be found")
}

// Scenario: Issue fields that can't be read fail the plan
func TestIssueFieldsThatCantBeReadFailThePlan(t *testing.T) {
	api, w := appliedCapture(t)
	api.FailPath(http.MethodGet, fieldsPath, http.StatusNotFound, `{"message":"Not Found","documentation_url":"https://docs.github.com/rest","status":"404"}`)
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	for _, want := range []string{"tunnel49", "Not Found"} {
		if !strings.Contains(flat(out), want) {
			t.Errorf("the plan's output doesn't hold %q:\n%s", want, out)
		}
	}
	if w.stateValues(captureKind) == nil {
		t.Errorf("the state doesn't hold %s any more", captureKind)
	}
}

// Scenario: Planning an issue field from the state alone makes no request
func TestPlanningAnIssueFieldFromTheStateAloneMakesNoRequest(t *testing.T) {
	api, w := appliedCapture(t)
	w.write(recoloured("pink"))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=offline", "-var=token=none")
	if during := api.Requests()[before:]; len(during) != 0 {
		t.Errorf("the plan from the state alone sent %d requests, want none: %+v", len(during), during)
	}
	proposes(t, w.proposed("offline"), captureKind, "update")
}

// Scenario: Other issue fields are left alone
func TestOtherIssueFieldsAreLeftAlone(t *testing.T) {
	api := issueFieldAPI(t)
	priority, target := captureNow(api, "Priority"), captureNow(api, "Target date")
	w := applied(newWorkDir(t, issueFieldConfiguration).at(api))
	updatedIssueField(t, w, api, recoloured("green"))

	for _, r := range writes(api.Requests()) {
		if r.Path == pathOf(priority) || r.Path == pathOf(target) || strings.Contains(r.Body, "Priority") || strings.Contains(r.Body, "Target date") {
			t.Errorf("the write %s %s %s names Priority or Target date", r.Method, r.Path, r.Body)
		}
	}
	if now := captureNow(api, "Priority"); !reflect.DeepEqual(now, priority) {
		t.Errorf("Priority is %+v, want it unchanged, %+v", now, priority)
	}
	if now := captureNow(api, "Target date"); !reflect.DeepEqual(now, target) {
		t.Errorf("Target date is %+v, want it unchanged, %+v", now, target)
	}
	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Priority"); v != "High" {
		t.Errorf("issue 1 has the value %q in Priority, want High", v)
	}
}

// Scenario: An issue field taken out is only forgotten
func TestAnIssueFieldTakenOutIsOnlyForgotten(t *testing.T) {
	api, w := appliedCapture(t)
	had := captureNow(api, "Capture kind")
	without, _, _ := strings.Cut(issueFieldConfiguration, `resource "github_issue_field"`)
	w.write(without)
	w.must("plan", "-input=false", "-refresh=true", "-out=removal", "-var=token=read-token")
	before := len(api.Requests())
	w.must("apply", "-input=false", "-var=token=write-token", "removal")

	if got := writes(api.Requests()[before:]); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
	if now := captureNow(api, "Capture kind"); !reflect.DeepEqual(now, had) {
		t.Errorf("Capture kind is %+v, want it as it was, %+v", now, had)
	}
	if v := api.IssueFieldValue("tunnel49/tackler", 1, "Capture kind"); v != "Signal" {
		t.Errorf("issue 1 has the value %q, want Signal", v)
	}
	if w.stateValues(captureKind) != nil {
		t.Errorf("the state still holds %s", captureKind)
	}
}

// Scenario: A refused token for an issue field
func TestARefusedTokenForAnIssueField(t *testing.T) {
	api, w := appliedCapture(t)
	api.Fail(http.StatusUnauthorized, `{"message":"Bad credentials","documentation_url":"https://docs.github.com/rest","status":"401"}`)
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if said := flat(out); !strings.Contains(said, "token was refused") || !strings.Contains(said, "Bad credentials") {
		t.Errorf("the plan's output doesn't say the token was refused and hold Bad credentials:\n%s", out)
	}
}

// Scenario: A missing permission for an issue field
func TestAMissingPermissionForAnIssueField(t *testing.T) {
	api := issueFieldAPI(t)
	w := newWorkDir(t, issueFieldConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest","status":"403"}`)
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
