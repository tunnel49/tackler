package appimport_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// stopsBeforeAnyCall checks that the run stopped saying want, calling neither Cloud KMS nor
// GitHub.
func stopsBeforeAnyCall(t *testing.T, res inproc.Result, api *githubapi.Server, want string) {
	t.Helper()
	stopsWithoutImport(t, res, want)
	for _, c := range kmsCalls(res) {
		t.Errorf("Cloud KMS call before the string was checked: %s", c.Line())
	}
	if n := len(api.Requests()); n != 0 {
		t.Errorf("%d requests to GitHub, want none", n)
	}
}

// Scenario: A string without its App stops before any call (a bare code)
func TestAStringWithoutItsAppStopsBeforeAnyCall_BareCode(t *testing.T) {
	res, api := runImport(t, importRun{input: code})
	stopsBeforeAnyCall(t, res, api, "copy the whole string from the setup page")
}

// Scenario: A string without its App stops before any call (`:<code>`)
func TestAStringWithoutItsAppStopsBeforeAnyCall_EmptyApp(t *testing.T) {
	res, api := runImport(t, importRun{input: ":" + code})
	stopsBeforeAnyCall(t, res, api, "copy the whole string from the setup page")
}

// Scenario: A string naming an App that isn't Tackler's stops before any call
func TestAStringNamingAnAppThatIsntTacklersStopsBeforeAnyCall(t *testing.T) {
	res, api := runImport(t, importRun{input: "someone-else:" + code})
	stopsBeforeAnyCall(t, res, api, "someone-else")
	stopsWithoutImport(t, res, "isn't one of Tackler's Apps")
}

// Scenario: A string without its code stops before any call
func TestAStringWithoutItsCodeStopsBeforeAnyCall(t *testing.T) {
	res, api := runImport(t, importRun{input: labelsName(t) + ":"})
	stopsBeforeAnyCall(t, res, api, "copy the whole string from the setup page")
}

// Scenario: Spaces around the string are ignored
func TestSpacesAroundTheStringAreIgnored(t *testing.T) {
	res, _ := runImport(t, importRun{input: " " + labelsName(t) + ":" + code + " \n"})
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	if n := len(imports(res)); n != 1 {
		t.Errorf("%d key imports, want 1", n)
	}
}

// Scenario: The log names the App first
func TestTheLogNamesTheAppFirst(t *testing.T) {
	res, _ := runImport(t, importRun{listFails: true})
	if res.Code == 0 {
		t.Fatal("exit 0, want a stop: Google refused to list the key ring")
	}
	log := res.Stdout + res.Stderr
	if !strings.Contains(log, labelsName(t)) {
		t.Errorf("the log doesn't name %s:\n%s", labelsName(t), log)
	}
	for name, text := range map[string]string{"log": log, "run summary": res.Summary} {
		if strings.Contains(text, code) {
			t.Errorf("the %s holds the code:\n%s", name, text)
		}
	}
}
