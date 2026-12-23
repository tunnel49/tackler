// Behaviour tests for the program that makes a service account's key at Temporal Cloud: the scenarios of
// "A made key goes only into its secret" and "A key that can't be stored isn't left behind"
// (openspec/specs/temporal-cloud/spec.md). The services are fakes.
package behaviour_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/temporalkey"
	"github.com/tunnel49/tackler/internal/testsupport/secretmanager"
	"github.com/tunnel49/tackler/internal/testsupport/temporalcloud"
)

const secret = "projects/example/secrets/api-key"

type result struct {
	code int
	out  string // both outputs
}

// makeKey runs the program as OpenTofu does, against the fakes.
func makeKey(t *testing.T, temporal *temporalcloud.Server, google *secretmanager.Server) result {
	t.Helper()
	temporalkey.Wait = 0
	var out bytes.Buffer
	code := temporalkey.Main([]string{"-account", "account1", "-name", "loom-build", "-secret", secret, "-days", "548"}, []string{
		"TF_VAR_token_temporal=" + temporalcloud.Token, "GOOGLE_OAUTH_ACCESS_TOKEN=" + secretmanager.Token,
		"TEMPORAL_API_URL=" + temporal.URL, "SECRETMANAGER_API_URL=" + google.URL(),
	}, &out, &out)
	for _, hidden := range []string{temporalcloud.Key, temporalcloud.Token, secretmanager.Token} {
		if strings.Contains(out.String(), hidden) {
			t.Errorf("the output holds %q:\n%s", hidden, out.String())
		}
	}
	return result{code, out.String()}
}

// services are the two fakes, the secret there and the caller allowed to add a version to it.
func services(t *testing.T) (*temporalcloud.Server, *secretmanager.Server) {
	google := secretmanager.New(t)
	google.SetSecret("example", "api-key", "secretmanager.versions.add")
	return temporalcloud.New(t), google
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

// Scenario: The key is made and stored
func TestTheKeyIsMadeAndStored(t *testing.T) {
	for name, snake := range map[string]bool{"keyId": false, "key_id": true} {
		t.Run(name, func(t *testing.T) {
			temporal, google := services(t)
			temporal.Snake = snake
			if res := makeKey(t, temporal, google); res.code != 0 {
				t.Fatalf("exit code = %d, want 0:\n%s", res.code, res.out)
			}
			if got := google.Versions("example", "api-key"); len(got) != 1 || string(got[0]) != temporalcloud.Key {
				t.Errorf("the secret's versions are %q, want only the key", got)
			}
			if len(temporal.Made) != 1 || len(temporal.Deleted) != 0 {
				t.Fatalf("%d keys were made and %d deleted, want 1 and 0", len(temporal.Made), len(temporal.Deleted))
			}
			spec := temporal.Made[0]
			if spec["ownerId"] != "account1" || spec["ownerType"] != "OWNER_TYPE_SERVICE_ACCOUNT" || spec["displayName"] != "loom-build" {
				t.Errorf("the key was asked for with %v", spec)
			}
			expires, err := time.Parse(time.RFC3339, spec["expiryTime"].(string))
			if days := time.Until(expires).Hours() / 24; err != nil || days < 547 || days > 549 {
				t.Errorf("the key expires at %v, want in 548 days", spec["expiryTime"])
			}
		})
	}
}

// Scenario: The secret can't be written
func TestTheSecretCantBeWritten(t *testing.T) {
	temporal, google := services(t)
	google.SetSecret("example", "api-key")
	wantFailure(t, makeKey(t, temporal, google), "no key was made", secret, "secretmanager.versions.add")
	if len(temporal.Made) != 0 {
		t.Error("a key was made")
	}
}

// Scenario: Temporal refuses to make the key
func TestTemporalRefusesToMakeTheKey(t *testing.T) {
	temporal, google := services(t)
	temporal.Refuse = true
	wantFailure(t, makeKey(t, temporal, google), "no key was made", "example: no permission to make a key")
	if got := google.Versions("example", "api-key"); len(got) != 0 {
		t.Errorf("the secret got %d versions", len(got))
	}
}

// Scenario: Storing the key fails
func TestStoringTheKeyFails(t *testing.T) {
	temporal, google := services(t)
	google.RefuseAdd(503, "example-outage")
	wantFailure(t, makeKey(t, temporal, google), "example-outage", "deleted again")
	if len(temporal.Deleted) != 1 {
		t.Error("the key wasn't deleted")
	}
}

// Scenario: Temporal doesn't finish making the key
func TestTemporalDoesntFinishMakingTheKey(t *testing.T) {
	temporal, google := services(t)
	temporal.Outcome = "STATE_FAILED"
	wantFailure(t, makeKey(t, temporal, google), "example-reason", "deleted again")
	if got := google.Versions("example", "api-key"); len(got) != 0 || len(temporal.Deleted) != 1 {
		t.Errorf("the secret got %d versions and %d keys were deleted, want 0 and 1", len(got), len(temporal.Deleted))
	}
}
