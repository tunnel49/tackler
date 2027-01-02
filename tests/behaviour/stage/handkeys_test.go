// Behaviour tests for the keys only a person can make: one per scenario of the hand-made-keys spec
// (openspec/specs/hand-made-keys/spec.md).
package behaviour_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

const (
	keysSection  = "## Keys to make by hand"
	keyTitle     = "The example key"
	keyStep      = "1. Make the key at Example."
	keyFile      = "config/keys/temporal-admin-key.md"
	keyText      = "---\nsecret: projects/{seed}/secrets/temporal-admin-key\nstage: 3-weave\nlifetime-days: 365\n---\n# " + keyTitle + "\n\n" + keyStep + "\n2. [Paste it]({versions}).\n"
	keyPage      = "https://console.cloud.google.com/security/secret-manager/secret/temporal-admin-key/versions?project=" + seed
	makeKeyFirst = "**Before you start Apply, make " + keyTitle + "**"
)

// described is a checkout that describes the key of 3-weave.
var described = map[string]string{keyFile: keyText}

// versions answers gcloud's list of the versions of the key's secret.
func versions(a fakecli.Answer) []fakecli.Rule {
	return []fakecli.Rule{fakecli.Prefix(a, "gcloud", "secrets", "versions", "list", "temporal-admin-key", "--project="+seed)}
}

// versionList answers as gcloud does, for versions given as a state and a time in turn. Only JSON
// gives the times whole: gcloud's other formats leave the time zone out.
func versionList(stateAndTime ...string) []fakecli.Rule {
	var list []map[string]string
	for i := 0; i < len(stateAndTime); i += 2 {
		list = append(list, map[string]string{"state": stateAndTime[i], "createTime": stateAndTime[i+1]})
	}
	out, err := json.Marshal(list)
	if err != nil {
		panic(err)
	}
	return []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: string(out) + "\n"},
		"gcloud", "secrets", "versions", "list", "temporal-admin-key", "--project="+seed, "--format=json(state,createTime)")}
}

// noValue is a secret whose only version is disabled.
var noValue = versionList("DISABLED", "2026-01-01T00:00:00.000000Z")

func madeDaysAgo(days int) []fakecli.Rule {
	return versionList("ENABLED", time.Now().UTC().AddDate(0, 0, -days).Format("2006-01-02T15:04:05.000000Z"),
		"ENABLED", "2020-01-01T00:00:00Z")
}

func wantNoValueRead(t *testing.T, res inproc.Result) {
	t.Helper()
	if reads := calls(res, "gcloud", "secrets", "versions", "access"); len(reads) != 0 {
		t.Errorf("a secret's value was read: %s", reads[0].Line())
	}
}

// textInOrder checks that page holds each of want, in this order.
func textInOrder(t *testing.T, page string, want ...string) {
	t.Helper()
	rest := page
	for _, w := range want {
		_, after, ok := strings.Cut(rest, w)
		if !ok {
			t.Fatalf("the run page doesn't hold %q after what comes before it in %q:\n%s", w, want, page)
		}
		rest = after
	}
}

// Scenario: A missing key is shown with its steps
func TestAMissingKeyIsShownWithItsSteps(t *testing.T) {
	res := startRun(t, planRun{files: described, answers: noValue})
	succeeded(t, res)
	textInOrder(t, res.Summary, keysSection, keyTitle, "no value yet", keyStep, keyPage, "## Nothing to apply")
	wantNoValueRead(t, res)
}

// Scenario: A key that is there isn't mentioned
func TestAKeyThatIsThereIsntMentioned(t *testing.T) {
	res := startRun(t, planRun{files: described, answers: madeDaysAgo(0)})
	succeeded(t, res)
	if strings.Contains(res.Summary, keysSection) {
		t.Errorf("the run page names a key to make:\n%s", res.Summary)
	}
}

// Scenario: A secret that isn't made yet
func TestASecretThatIsntMadeYet(t *testing.T) {
	res := startRun(t, planRun{files: described, answers: versions(fakecli.Answer{Stderr: "ERROR: (gcloud.secrets.versions.list) NOT_FOUND: Secret not found.\n", Exit: 1})})
	succeeded(t, res)
	if strings.Contains(res.Summary, keysSection) {
		t.Errorf("the run page names a key to make:\n%s", res.Summary)
	}
}

// Scenario: A key that expires soon
func TestAKeyThatExpiresSoon(t *testing.T) {
	res := startRun(t, planRun{files: described, answers: madeDaysAgo(340)})
	succeeded(t, res)
	textInOrder(t, res.Summary, keysSection, keyTitle, "renew it before "+time.Now().UTC().AddDate(0, 0, 25).Format(time.DateOnly), keyStep)
}

// Scenario: A key that doesn't expire
func TestAKeyThatDoesntExpire(t *testing.T) {
	text := strings.Replace(keyText, "lifetime-days: 365\n", "", 1)
	res := startRun(t, planRun{files: map[string]string{keyFile: text}, answers: madeDaysAgo(1000)})
	succeeded(t, res)
	if strings.Contains(res.Summary, keysSection) {
		t.Errorf("the run page names a key to make:\n%s", res.Summary)
	}
}

// Scenario: The stage to apply needs the key
func TestTheStageToApplyNeedsTheKey(t *testing.T) {
	res := startRun(t, planRun{files: described, answers: noValue, changes: "3-weave"})
	succeeded(t, res)
	textInOrder(t, lastSection(res.Summary), "## Stage to apply: 3-weave", makeKeyFirst, "Plan ID:")
}

// Scenario: Another stage goes on without the key
func TestAnotherStageGoesOnWithoutTheKey(t *testing.T) {
	res := startRun(t, planRun{files: described, answers: noValue, changes: "2-github"})
	succeeded(t, res)
	last := lastSection(res.Summary)
	textInOrder(t, last, "## Stage to apply: 2-github", "Plan ID:")
	if strings.Contains(last, keyTitle) {
		t.Errorf("the last section names a key to make first:\n%s", last)
	}
}

// wantOnlyALine checks that the run page has one line that says why the key couldn't be looked
// for, without gcloud's message or the steps, and that the log has the message.
func wantOnlyALine(t *testing.T, res inproc.Result, why, message string) {
	t.Helper()
	textInOrder(t, res.Summary, "Whether "+keyTitle+" has to be made or renewed can't be told ("+why+")")
	for _, no := range []string{keysSection, keyStep, message} {
		if strings.Contains(res.Summary, no) {
			t.Errorf("the run page holds %q:\n%s", no, res.Summary)
		}
	}
	mentions(t, res.Stderr, message)
}

// Scenario: The versions can't be listed
func TestTheVersionsCantBeListed(t *testing.T) {
	refused := versions(fakecli.Answer{Stderr: "ERROR: (gcloud.secrets.versions.list) PERMISSION_DENIED: example-refusal\n", Exit: 1})
	t.Run("Plan", func(t *testing.T) {
		res := startRun(t, planRun{files: described, answers: refused})
		succeeded(t, res)
		wantOnlyALine(t, res, "PERMISSION_DENIED", "PERMISSION_DENIED: example-refusal")
	})
	t.Run("Apply", func(t *testing.T) {
		res := startApply(t, apply{files: described, answers: refused})
		wantApplied(t, res)
		wantOnlyALine(t, res, "PERMISSION_DENIED", "PERMISSION_DENIED: example-refusal")
	})
}

// Scenario: The list can't be read
func TestTheListCantBeRead(t *testing.T) {
	res := startRun(t, planRun{files: described, answers: versions(fakecli.Answer{Stdout: "example-text\n"})})
	succeeded(t, res)
	wantOnlyALine(t, res, "gcloud's list can't be read", "invalid character")
}

// Scenario: Apply stops on a missing key
func TestApplyStopsOnAMissingKey(t *testing.T) {
	files := map[string]string{keyFile: strings.Replace(keyText, "3-weave", stage, 1)}
	for k, v := range asksForTemporal {
		files[k] = v
	}
	res := startApply(t, apply{files: files, answers: secretAnswer(fakecli.Answer{Stderr: noSecretVersion, Exit: 1})})
	if res.Code != 1 || len(applies(res)) != 0 {
		t.Errorf("exit code = %d with %d applies, want 1 and none", res.Code, len(applies(res)))
	}
	mentions(t, res.Stderr, "nothing was applied", "temporal-admin-key", "NOT_FOUND")
	textInOrder(t, res.Summary, keysSection, keyTitle, keyStep, keyPage)
}

// Scenario: Apply shows what to make next
func TestApplyShowsWhatToMakeNext(t *testing.T) {
	res := startApply(t, apply{files: described, answers: noValue})
	wantApplied(t, res)
	textInOrder(t, res.Summary, ": applied", keysSection, keyTitle, "no value yet", keyStep)
	wantNoValueRead(t, res)
}

// Scenario: A description without a secret
func TestADescriptionWithoutASecret(t *testing.T) {
	for name, tc := range map[string]struct{ old, new, want string }{
		"no secret":     {"secret: projects/{seed}/secrets/temporal-admin-key\n", "", "secret"},
		"no lifetime":   {"365", "soon", "lifetime-days"},
		"other stage":   {"3-weave", "9-none", "9-none"},
		"no title":      {"# ", "", "title"},
		"no head":       {"---\nsecret", "secret", "head"},
		"nothing to do": {keyStep + "\n2. [Paste it]({versions}).\n", "", "steps"},
	} {
		t.Run(name, func(t *testing.T) {
			res := startRun(t, planRun{files: map[string]string{keyFile: strings.Replace(keyText, tc.old, tc.new, 1)}})
			if res.Code != 1 {
				t.Errorf("exit code = %d, want 1", res.Code)
			}
			mentions(t, res.Stderr, keyFile, tc.want)
			if len(res.Calls) != 0 {
				t.Errorf("programs were called:\n%s", callList(res))
			}
		})
	}
}

// Scenario: The repository's own descriptions
func TestTheRepositorysOwnDescriptions(t *testing.T) {
	for secret, title := range map[string]string{
		"temporal-admin-key": "Tackler's key for Temporal Cloud", "grafana-admin-key": "Tackler's key for Grafana Cloud",
		"claude-thread-key": "Grafana's key for Claude",
	} {
		t.Run(secret, func(t *testing.T) {
			path := "config/keys/" + secret + ".md"
			data, err := os.ReadFile("../../../" + path)
			if err != nil {
				t.Fatal(err)
			}
			// No version of it has a value.
			none := []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: "[]\n"},
				"gcloud", "secrets", "versions", "list", secret, "--project="+seed)}
			res := startRun(t, planRun{files: map[string]string{path: string(data)}, answers: none, changes: "3-weave"})
			succeeded(t, res)
			textInOrder(t, res.Summary, keysSection, "### "+title, strings.Replace(keyPage, "temporal-admin-key", secret, 1),
				"**Before you start Apply, make "+title+"**")
			if strings.ContainsAny(res.Summary, "{}") {
				t.Errorf("a placeholder is left on the run page:\n%s", res.Summary)
			}
		})
	}
}
