package stage_test

// Unit tests of Plan's adoption check (design.md Decisions 1 and 6 of plan-refuses-adoption):
// the calls a stage with import blocks gets, in order, and the message's addresses.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

var stateShowCall = []string{"show", "-json"}

func importBlock(to string) string { return "import {\n  to = " + to + "\n  id = \"x\"\n}\n" }

// planResmanWith plans stage 1-resman with the given code files and state.
func planResmanWith(t *testing.T, code map[string]string, state string, planExit int) clitest.Result {
	f := resmanFake(t, planExit, fakecli.Exact(fakecli.Answer{Stdout: state}, "tofu", stateShowCall...))
	files := map[string]string{}
	for name, content := range code {
		files["tofu/1-resman/"+name] = content
	}
	return clitest.Run(t, f, clitest.Options{Command: "stage", Args: []string{"plan", "1-resman"},
		Env: planSettings(), Files: files})
}

// Scenario: An object already in the state is not adopted again
func TestImportBlocksAddOneShowOfTheStateAfterInit(t *testing.T) {
	res := planResmanWith(t, map[string]string{"adopt.tf": importBlock("google_folder.units")},
		`{"values":{"root_module":{"resources":[{"address":"google_folder.units","mode":"managed"}]}}}`, 2)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	wantCalls(t, res, tokenCall, describeCall, initCall, stateShowCall, planCall, showCall)
}

// Scenario: Every object to adopt is named
func TestAdoptedAddressesAreSortedOnce(t *testing.T) {
	res := planResmanWith(t, map[string]string{
		"a.tf": importBlock("google_folder.z") + importBlock("google_folder.b"),
		"b.tf": importBlock("google_folder.z"),
	}, `{}`, 2)
	if res.Code != 1 || !strings.Contains(res.Stderr, "stage 1-resman would adopt google_folder.b, google_folder.z (") {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	wantCalls(t, res, tokenCall, describeCall, initCall, stateShowCall)
}
