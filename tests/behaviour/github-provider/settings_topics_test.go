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

// topicsConfiguration is the spec's "topics configuration": the settings configuration that also
// sets the topics loom and factory.
var topicsConfiguration = withTopics(`["loom", "factory"]`)

func withTopics(topics string) string {
	return strings.Replace(settingsConfiguration, "  delete_branch_on_merge = true\n",
		"  delete_branch_on_merge = true\n  topics                 = "+topics+"\n", 1)
}

// topicsAPI is the settings fake with the topic old on tunnel49/tackler.
func topicsAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := settingsAPI(t)
	api.SetTopics("tunnel49/tackler", "old")
	return api
}

// hasTopics fails the test unless tunnel49/tackler has exactly these topics, in any order.
func hasTopics(t *testing.T, api *githubapi.Server, want ...string) {
	t.Helper()
	got := api.Topics("tunnel49/tackler")
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("tunnel49/tackler has the topics %v, want %v", got, want)
	}
}

// onlyWroteTopics fails the test unless written is exactly one write of tunnel49/tackler's topics
// loom and factory, holding nothing else.
func onlyWroteTopics(t *testing.T, written []githubapi.Request) {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var body map[string][]string
	_ = json.Unmarshal([]byte(written[0].Body), &body)
	slices.Sort(body["names"])
	if written[0].Method != http.MethodPut || written[0].Path != "/repos/tunnel49/tackler/topics" ||
		!reflect.DeepEqual(body, map[string][]string{"names": {"factory", "loom"}}) {
		t.Errorf("the write was %s %s %s, want the topics loom and factory only", written[0].Method, written[0].Path, written[0].Body)
	}
}

// Scenario: The topics are set with the other settings
func TestTheTopicsAreSetWithTheOtherSettings(t *testing.T) {
	api := topicsAPI(t)
	w := newWorkDir(t, topicsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	hasTopics(t, api, "loom", "factory")
	if !api.RepoSettings("tunnel49/tackler").DeleteBranchOnMerge {
		t.Error("tunnel49/tackler has delete_branch_on_merge off, want on")
	}
	written := writes(api.Requests())
	if len(written) != 2 {
		t.Fatalf("%d writes, want exactly two: %+v", len(written), written)
	}
	onlyWrote(t, written[:1], map[string]any{"delete_branch_on_merge": true})
	onlyWroteTopics(t, written[1:])
}

// appliedSettings is a directory where configuration was applied against api.
func appliedSettings(t *testing.T, api *githubapi.Server, configuration string) *workDir {
	t.Helper()
	w := newWorkDir(t, configuration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	return w
}

// Scenario: A topic added outside Tackler is taken off
func TestATopicAddedOutsideTacklerIsTakenOff(t *testing.T) {
	api := topicsAPI(t)
	w := appliedSettings(t, api, topicsConfiguration)

	api.SetTopics("tunnel49/tackler", "loom", "factory", "extra")
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")
	w.updatesOnly("drift", "topics")
	w.must("apply", "-input=false", "-var=token=write-token", "drift")

	onlyWroteTopics(t, writes(api.Requests()[before:]))
	hasTopics(t, api, "loom", "factory")
}

// Scenario: Topics in another order are no change
func TestTopicsInAnotherOrderAreNoChange(t *testing.T) {
	api := topicsAPI(t)
	w := appliedSettings(t, api, topicsConfiguration)

	opposite := api.Topics("tunnel49/tackler")
	slices.Reverse(opposite)
	api.SetTopics("tunnel49/tackler", opposite...)
	if out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token"); code != 0 {
		t.Errorf("the plan exited %d, want 0 (no change):\n%s", code, out)
	}
}

// Scenario: Configured without topics, a repository has none
func TestConfiguredWithoutTopicsARepositoryHasNone(t *testing.T) {
	api := topicsAPI(t)
	w := appliedSettings(t, api, topicsConfiguration)

	w.write(withTopics("[]"))
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	hasTopics(t, api)
}

// Scenario: Refused topics fail with GitHub's message
func TestRefusedTopicsFailWithGitHubsMessage(t *testing.T) {
	api := topicsAPI(t)
	w := appliedSettings(t, api, settingsConfiguration)

	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration"}`)
	w.write(topicsConfiguration)
	out, code := w.tofu("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"permission was refused", "tunnel49/tackler", "Resource not accessible by integration"} {
		if !strings.Contains(said, want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
}

// Scenario: Topics added to recorded settings plan alike with and without GitHub
func TestTopicsAddedToRecordedSettingsPlanAlikeWithAndWithoutGitHub(t *testing.T) {
	api := topicsAPI(t)
	w := appliedSettings(t, api, settingsConfiguration)

	api.SetTopics("tunnel49/tackler", "loom", "factory")
	w.write(topicsConfiguration)
	w.must("plan", "-input=false", "-refresh=false", "-out=from-state", "-var=token=none")
	w.updatesOnly("from-state", "topics")
	w.must("plan", "-input=false", "-refresh=true", "-out=from-github", "-var=token=read-token")
	w.updatesOnly("from-github", "topics")
}

// Scenario: Topics taken out of the configuration stay on GitHub
func TestTopicsTakenOutOfTheConfigurationStayOnGitHub(t *testing.T) {
	api := topicsAPI(t)
	w := appliedSettings(t, api, topicsConfiguration)

	w.write(settingsConfiguration)
	before := len(api.Requests())
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	hasTopics(t, api, "loom", "factory")
}
