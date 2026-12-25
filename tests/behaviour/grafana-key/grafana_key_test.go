// Behaviour tests for the program that makes a key at Grafana Cloud: the scenarios of the requirements
// "A Grafana key goes only into its secret" and "A Grafana key that can't be stored isn't left behind"
// (openspec/specs/grafana-cloud/spec.md). The services are fakes.
package behaviour_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/grafanakey"
	"github.com/tunnel49/tackler/internal/testsupport/grafanacloud"
	"github.com/tunnel49/tackler/internal/testsupport/secretmanager"
)

const secret = "projects/example/secrets/grafana-key"

type result struct {
	code int
	out  string // both outputs
}

// makeKey runs the program as OpenTofu does, against the fakes, with tackler as Tackler's key.
func makeKey(t *testing.T, grafana *grafanacloud.Server, google *secretmanager.Server, tackler string) result {
	t.Helper()
	var out bytes.Buffer
	code := grafanakey.Main([]string{"-policy", "example-policy", "-region", "prod-eu-west-2", "-name", "loom-builds", "-secret", secret, "-days", "548"}, []string{
		"TF_VAR_token_grafana=" + tackler, "GOOGLE_OAUTH_ACCESS_TOKEN=" + secretmanager.Token,
		"GRAFANA_CLOUD_API_URL=" + grafana.URL, "SECRETMANAGER_API_URL=" + google.URL(),
	}, &out, &out)
	for _, hidden := range []string{grafanacloud.Key, grafanacloud.Token, secretmanager.Token} {
		if strings.Contains(out.String(), hidden) {
			t.Errorf("the output holds %q:\n%s", hidden, out.String())
		}
	}
	return result{code, out.String()}
}

func services(t *testing.T) (*grafanacloud.Server, *secretmanager.Server) {
	google := secretmanager.New(t)
	google.SetSecret("example", "grafana-key", "secretmanager.versions.add")
	return grafanacloud.New(t), google
}

func wantFailure(t *testing.T, res result, want ...string) {
	t.Helper()
	if res.code != 1 {
		t.Errorf("exit code = %d, want 1", res.code)
	}
	for _, w := range want {
		if !strings.Contains(res.out, w) {
			t.Errorf("the output doesn't hold %q:\n%s", w, res.out)
		}
	}
}

// Scenario: A Grafana key is made and stored
func TestAGrafanaKeyIsMadeAndStored(t *testing.T) {
	grafana, google := services(t)
	if res := makeKey(t, grafana, google, grafanacloud.Token); res.code != 0 {
		t.Fatalf("exit code = %d, want 0:\n%s", res.code, res.out)
	}
	if got := google.Versions("example", "grafana-key"); len(got) != 1 || string(got[0]) != grafanacloud.Key {
		t.Errorf("the secret's versions are %q, want only the key", got)
	}
	if len(grafana.Made) != 1 || grafana.Regions[0] != "prod-eu-west-2" {
		t.Fatalf("keys made: %v in %v, want one in prod-eu-west-2", grafana.Made, grafana.Regions)
	}
	made := grafana.Made[0]
	if made["accessPolicyId"] != "example-policy" || !strings.HasPrefix(made["name"].(string), "loom-builds") {
		t.Errorf("the key was asked for with %v", made)
	}
	expires, err := time.Parse(time.RFC3339, made["expiresAt"].(string))
	if days := time.Until(expires).Hours() / 24; err != nil || days < 547 || days > 549 {
		t.Errorf("the key expires at %v, want in 548 days", made["expiresAt"])
	}
	if !regexp.MustCompile(`^[a-z0-9_-]+$`).MatchString(made["name"].(string)) {
		t.Errorf("the name %q has other characters than lowercase letters, digits, hyphens and underscores", made["name"])
	}
}

// Scenario: A second key of the same name
func TestASecondKeyOfTheSameName(t *testing.T) {
	grafana, google := services(t)
	defer func(f func() time.Time) { grafanakey.Now = f }(grafanakey.Now)
	start := time.Date(2026, 7, 2, 10, 0, 0, 0, time.UTC)
	for _, at := range []time.Time{start, start.AddDate(1, 0, 0)} {
		grafanakey.Now = func() time.Time { return at }
		if res := makeKey(t, grafana, google, grafanacloud.Token); res.code != 0 {
			t.Fatalf("exit code = %d, want 0:\n%s", res.code, res.out)
		}
	}
	if len(grafana.Made) != 2 {
		t.Fatalf("%d keys were made, want 2", len(grafana.Made))
	}
	a, b := grafana.Made[0]["name"].(string), grafana.Made[1]["name"].(string)
	if a == b || !strings.HasPrefix(a, "loom-builds") || !strings.HasPrefix(b, "loom-builds") {
		t.Errorf("the names are %q and %q, want two different ones beginning with loom-builds", a, b)
	}
	if len(grafana.Existing) != 2 {
		t.Errorf("the first key was not left to expire: %v exist", grafana.Existing)
	}
}

// Scenario: The program is run at Plan
func TestTheProgramIsRunAtPlan(t *testing.T) {
	grafana, google := services(t)
	wantFailure(t, makeKey(t, grafana, google, "none"), "missing")
	if grafana.Calls != 0 || len(google.Requests()) != 0 {
		t.Errorf("%d calls to Grafana and %d to Google, want none", grafana.Calls, len(google.Requests()))
	}
}

// Scenario: The secret for a Grafana key can't be written
func TestTheSecretForAGrafanaKeyCantBeWritten(t *testing.T) {
	grafana, google := services(t)
	google.SetSecret("example", "grafana-key")
	wantFailure(t, makeKey(t, grafana, google, grafanacloud.Token), "no key was made", secret, "secretmanager.versions.add")
	if len(grafana.Made) != 0 {
		t.Error("a key was made")
	}
}

// Scenario: Grafana refuses to make the key
func TestGrafanaRefusesToMakeTheKey(t *testing.T) {
	grafana, google := services(t)
	grafana.Refuse = true
	wantFailure(t, makeKey(t, grafana, google, grafanacloud.Token), "no key was made", "example: no permission to make a key")
	if got := google.Versions("example", "grafana-key"); len(got) != 0 {
		t.Errorf("the secret got %d versions", len(got))
	}
}

// Scenario: Storing a Grafana key fails
func TestStoringAGrafanaKeyFails(t *testing.T) {
	grafana, google := services(t)
	google.RefuseAdd(503, "example-outage")
	wantFailure(t, makeKey(t, grafana, google, grafanacloud.Token), "example-outage", "deleted again")
	if len(grafana.Made) != 1 || len(grafana.Existing) != 0 {
		t.Errorf("%d keys were made and %d remain, want 1 and 0", len(grafana.Made), len(grafana.Existing))
	}
}

// Scenario: Deleting a Grafana key fails too
func TestDeletingAGrafanaKeyFailsToo(t *testing.T) {
	grafana, google := services(t)
	google.RefuseAdd(503, "example-outage")
	grafana.RefuseDelete = true
	wantFailure(t, makeKey(t, grafana, google, grafanacloud.Token), "example-outage", "example: no permission to delete a key", "key1")
}
