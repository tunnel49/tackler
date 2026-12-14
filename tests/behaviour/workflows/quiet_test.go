// Every warning on the happy path is a defect. These checks keep the setup that silences the
// ones the workflows met: git's default-branch hint when actions/checkout runs git init.
package workflows_test

import (
	"strings"
	"testing"
)

// Each workflow that checks out the repository sets git's initial branch name for the whole job
// (GIT_CONFIG_COUNT, GIT_CONFIG_KEY_0 and GIT_CONFIG_VALUE_0), so git init prints no hint.
func TestCheckoutPrintsNoDefaultBranchHint(t *testing.T) {
	for _, w := range []string{"ci.yaml", planWorkflow, "apply.yaml", untaintWorkflow} {
		text, _ := read(t, w)
		for _, want := range []string{
			`GIT_CONFIG_COUNT: "1"`,
			"GIT_CONFIG_KEY_0: init.defaultBranch",
			"GIT_CONFIG_VALUE_0: main",
		} {
			if !strings.Contains(text, "\n      "+want+"\n") {
				t.Errorf("%s: the job's env doesn't hold %s, so actions/checkout's git init prints the default-branch hint", w, want)
			}
		}
	}
}
