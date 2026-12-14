package githubprovider_test

import "testing"

// Scenario: Settings GitHub doesn't show are kept as recorded
func TestSettingsGitHubDoesNotShowAreKeptAsRecorded(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	api.HideMergeSettings("tunnel49/tackler")
	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token")
	if code != 0 {
		t.Errorf("the plan reading a repository without its merge settings exited %d, want 0 (no change):\n%s", code, out)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
}
