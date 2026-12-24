package githubprovider_test

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// protectedToo is mainRuleset holding a pull request rule and the check audit as well.
func protectedToo() githubapi.Ruleset {
	rs := mainRuleset
	rs.Rules = []string{"deletion", "pull_request"}
	rs.Checks = map[string]int64{"ci": 15368, "audit": 6158538}
	return rs
}

// changedAttributes are the attributes whose values differ between c's before and after, sorted.
func changedAttributes(c planChange) []string {
	var names []string
	for name, after := range c.Change.After {
		if !reflect.DeepEqual(c.Change.Before[name], after) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// updates fails the test unless the plan's only change updates the ruleset in place, changing
// the attributes named, and returns that change.
func updates(t *testing.T, w *workDir, plan string, attributes ...string) planChange {
	t.Helper()
	changes := w.proposed(plan)
	if len(changes) != 1 || changes[0].Address != "github_repository_ruleset.main" || !slices.Equal(changes[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want only an update in place of github_repository_ruleset.main", changes)
	}
	if got := changedAttributes(changes[0]); !slices.Equal(got, attributes) {
		t.Errorf("the plan changes %v, want %v", got, attributes)
	}
	return changes[0]
}

// oneRulesetWrite fails the test unless the only write was one to the ruleset 42, which is now
// mainRuleset, bypass list included.
func oneRulesetWrite(t *testing.T, api *githubapi.Server) {
	t.Helper()
	if got := writes(api.Requests()); len(got) != 1 || got[0].Path != "/repos/tunnel49/tackler/rulesets/42" {
		t.Errorf("the fake GitHub API got the writes %+v, want one, to the ruleset 42", got)
	}
	got, _ := api.Ruleset("tunnel49/tackler", 42)
	if len(got.Exclude) == 0 {
		got.Exclude = nil
	}
	if !reflect.DeepEqual(got, mainRuleset) {
		t.Errorf("the ruleset is %+v, want %+v", got, mainRuleset)
	}
}

// Scenario: A ruleset is taken over with only the configured rules
func TestARulesetIsTakenOverWithOnlyTheConfiguredRules(t *testing.T) {
	api := newAPI(t)
	api.SetRuleset("tunnel49/tackler", protectedToo())
	w := newWorkDir(t, rulesetImport("tackler/42")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	c := updates(t, w, "tfplan", "required_checks", "rules")
	if c.Change.Importing == nil || c.Change.Importing.ID != "tackler/42" {
		t.Errorf("the change %+v doesn't import tackler/42", c)
	}
	if got, want := c.Change.Before["rules"], []any{"deletion", "pull_request"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the plan shows the rules %v before the change, want %v", got, want)
	}
	if got, want := c.Change.Before["required_checks"], map[string]any{"ci": float64(15368), "audit": float64(6158538)}; !reflect.DeepEqual(got, want) {
		t.Errorf("the plan shows the required checks %v before the change, want %v", got, want)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	oneRulesetWrite(t, api)

	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	if changes := w.proposed("again"); len(changes) != 0 {
		t.Errorf("a later plan proposes %+v, want no change", changes)
	}
}

// Scenario: A ruleset changed outside Tackler is set back
func TestARulesetChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := newAPI(t)
	w := importedRuleset(t, api)
	changed := mainRuleset
	changed.Enforcement, changed.Checks, changed.Include = "disabled", nil, []string{"~DEFAULT_BRANCH", "refs/heads/next"}
	api.SetRuleset("tunnel49/tackler", changed)

	w.must("plan", "-input=false", "-refresh=true", "-out=back", "-var=token=read-token")
	updates(t, w, "back", "enforcement", "include", "required_checks")
	w.must("apply", "-input=false", "-var=token=write-token", "back")
	oneRulesetWrite(t, api)
}

// Scenario: A ruleset requires an up-to-date branch where configured
func TestARulesetRequiresAnUpToDateBranchWhereConfigured(t *testing.T) {
	api := newAPI(t)
	w := importedRuleset(t, api)
	step := func(configuration string, upToDate bool) {
		t.Helper()
		w.write(configuration)
		w.must("plan", "-input=false", "-refresh=true", "-out=step", "-var=token=read-token")
		updates(t, w, "step", "require_up_to_date")
		before := len(writes(api.Requests()))
		w.must("apply", "-input=false", "-var=token=write-token", "step")
		if got := len(writes(api.Requests())) - before; got != 1 {
			t.Errorf("the apply made %d writes, want one", got)
		}
		want := mainRuleset
		want.UpToDate = upToDate
		if got, _ := api.Ruleset("tunnel49/tackler", 42); !reflect.DeepEqual(got, want) {
			t.Errorf("the ruleset is %+v, want %+v", got, want)
		}
		w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
		if changes := w.proposed("again"); len(changes) != 0 {
			t.Errorf("a later plan proposes %+v, want no change", changes)
		}
	}
	step(strings.Replace(rulesetConfiguration, "required_checks", "require_up_to_date = true\n  required_checks", 1), true)
	step(rulesetConfiguration, false)

	// Turned on by hand where the configuration doesn't ask for it.
	byHand := mainRuleset
	byHand.UpToDate = true
	api.SetRuleset("tunnel49/tackler", byHand)
	step(rulesetConfiguration, false)
}

// withQueue is rulesetConfiguration with a merge queue that tests build pull requests at a time.
func withQueue(build string) string {
	return strings.Replace(rulesetConfiguration, "required_checks", `merge_queue = {
    merge_method                      = "SQUASH"
    grouping_strategy                 = "ALLGREEN"
    max_entries_to_build              = `+build+`
    max_entries_to_merge              = 4
    min_entries_to_merge              = 1
    min_entries_to_merge_wait_minutes = 0
    check_response_timeout_minutes    = 30
  }
  required_checks`, 1)
}

// queue is what withQueue configures, as the fake GitHub API holds it.
func queue(build int) *githubapi.MergeQueue {
	return &githubapi.MergeQueue{MergeMethod: "SQUASH", GroupingStrategy: "ALLGREEN", MaxToBuild: build, MaxToMerge: 4,
		MinToMerge: 1, MinWaitMinutes: 0, TimeoutMinutes: 30}
}

// Scenario: A ruleset gets a merge queue where configured
// Scenario: A merge queue turned on outside Tackler is removed
func TestARulesetHasAMergeQueueWhereConfigured(t *testing.T) {
	api := newAPI(t)
	w := importedRuleset(t, api)
	step := func(configuration string, want *githubapi.MergeQueue) {
		t.Helper()
		w.write(configuration)
		w.must("plan", "-input=false", "-refresh=true", "-out=step", "-var=token=read-token")
		updates(t, w, "step", "merge_queue")
		before := len(writes(api.Requests()))
		w.must("apply", "-input=false", "-var=token=write-token", "step")
		if got := len(writes(api.Requests())) - before; got != 1 {
			t.Errorf("the apply made %d writes, want one", got)
		}
		ruleset := mainRuleset
		ruleset.MergeQueue = want
		if got, _ := api.Ruleset("tunnel49/tackler", 42); !reflect.DeepEqual(got, ruleset) {
			t.Errorf("the ruleset is %+v, want %+v", got, ruleset)
		}
		w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
		if changes := w.proposed("again"); len(changes) != 0 {
			t.Errorf("a later plan proposes %+v, want no change", changes)
		}
	}
	step(withQueue("5"), queue(5))
	step(withQueue("3"), queue(3))
	step(rulesetConfiguration, nil)

	byHand := mainRuleset
	byHand.MergeQueue = queue(5)
	api.SetRuleset("tunnel49/tackler", byHand)
	step(rulesetConfiguration, nil)
}

// Scenario: A merge queue with a setting left out is refused
func TestAMergeQueueWithASettingLeftOutIsRefused(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, strings.Replace(withQueue("5"), `merge_method                      = "SQUASH"`, "", 1)).at(api)
	w.must("init", "-input=false")
	holds(t, failedPlan(t, w, api), "merge_method")
	if got := api.Requests(); len(got) != 0 {
		t.Errorf("the fake GitHub API got the requests %+v, want none", got)
	}
}

// Scenario: A refused ruleset change fails with GitHub's message
func TestARefusedRulesetChangeFailsWithGitHubsMessage(t *testing.T) {
	api := newAPI(t)
	api.SetRuleset("tunnel49/tackler", protectedToo())
	w := newWorkDir(t, rulesetImport("tackler/42")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration"}`)
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "ruleset main", "tunnel49/tackler", "Resource not accessible by integration")
}

// holds fails the test unless out, its line breaks taken out, holds each of want.
func holds(t *testing.T, out string, want ...string) {
	t.Helper()
	out = strings.Join(strings.Fields(strings.ReplaceAll(out, "│", " ")), " ")
	for _, s := range want {
		if !strings.Contains(out, s) {
			t.Errorf("the message doesn't hold %q:\n%s", s, out)
		}
	}
}

// Scenario: A rule Tackler can't write is refused in the configuration
func TestARuleTacklerCannotWriteIsRefusedInTheConfiguration(t *testing.T) {
	api := newAPI(t)
	api.SetRuleset("tunnel49/tackler", protectedToo())
	w := newWorkDir(t, strings.Replace(rulesetImport("tackler/42"), `["deletion"]`, `["deletion", "pull_request"]`, 1)).at(api)
	w.must("init", "-input=false")
	holds(t, failedPlan(t, w, api), "pull_request", "only deletion and update")
	if got := api.Requests(); len(got) != 0 {
		t.Errorf("the fake GitHub API got the requests %+v, want none", got)
	}
}
