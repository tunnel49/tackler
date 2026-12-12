package gcpbootstrap_test

// Behaviour tests of the stages' states the new-organization run starts, one per scenario of
// the change bootstrap-starts-stage-states (its specs/bootstrap-program/spec.md).

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// backendConfig is the value of each -backend-config=<key>=<value> argument of c.
func backendConfig(c fakecli.Call) map[string]string {
	out := map[string]string{}
	for _, a := range c.Args {
		if kv, ok := strings.CutPrefix(a, "-backend-config="); ok {
			if k, v, ok := strings.Cut(kv, "="); ok {
				out[k] = v
			}
		}
	}
	return out
}

// stateCalls are the tofu calls of res made in a directory initialised with the gcs backend at
// prefix in bucket (its `tofu init -backend-config=bucket=… -backend-config=prefix=…`), and
// whether one of them applies, so writes that state.
func stateCalls(res newRun, bucket, prefix string) (calls []fakecli.Call, writes bool) {
	dirs := map[string]bool{}
	for _, c := range callsOf(res, "tofu") {
		if b := backendConfig(c); c.Is("tofu", "init") && b["bucket"] == bucket && b["prefix"] == prefix {
			dirs[c.Dir] = true
		}
	}
	for _, c := range callsOf(res, "tofu") {
		if dirs[c.Dir] {
			calls = append(calls, c)
			writes = writes || isApply(c)
		}
	}
	return calls, writes
}

// stageKey is the full name of the state key of stage s.
func (n names) stageKey(project, s string) string {
	return "projects/" + project + "/locations/" + location + "/keyRings/" + n.ring + "/cryptoKeys/" + n.state[s]
}

// planEncryption checks that e is the encryption Plan gives a stage: its key in Cloud KMS
// alone, enforced, one method and no fallback, named as Plan names them ("stage").
func planEncryption(t *testing.T, c fakecli.Call, e encryption, key string) {
	t.Helper()
	if len(e.providers) != 1 || e.providers["gcp_kms.stage"] != "gcp_kms" {
		t.Errorf("%s: the key providers are not the stage's key alone: %v\n%s", c.Line(), e.providers, e.raw)
	}
	if bodies := e.kmsBodies(); len(bodies) != 1 || !strings.Contains(bodies[0], `"`+key+`"`) {
		t.Errorf("%s: the key is not %s:\n%s", c.Line(), key, e.raw)
	}
	if len(e.methods) != 1 || e.statePrimary != "stage" || e.methodType["stage"] != "aes_gcm" {
		t.Errorf("%s: the state's method is not aes_gcm \"stage\" alone:\n%s", c.Line(), e.raw)
	}
	if e.stateFallback != "" {
		t.Errorf("%s: the state has a fallback:\n%s", c.Line(), e.raw)
	}
	if !e.stateEnforced {
		t.Errorf("%s: encryption is not enforced:\n%s", c.Line(), e.raw)
	}
}

// Requirement: The new-organization run starts the other stages' states.

// Scenario: A new organization's run starts both states
func TestNewOrgRunWritesResmanStateWithItsEncryption(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	n := planNames(t, res)
	calls, writes := stateCalls(res, n.bucket, "1-resman")
	if !writes {
		t.Fatalf("no tofu apply wrote a state with the backend gs://%s/1-resman/\nstdout:\n%s\nstderr:\n%s", n.bucket, res.Stdout, res.Stderr)
	}
	key := n.stageKey(newSeed, "1-resman")
	for _, c := range calls {
		planEncryption(t, c, encryptionOf(t, c), key)
	}
}

// Scenario: A new organization's run starts both states
func TestNewOrgRunWritesWorkloadsStateWithItsEncryption(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	n := planNames(t, res)
	calls, writes := stateCalls(res, n.bucket, "2-workloads")
	if !writes {
		t.Fatalf("no tofu apply wrote a state with the backend gs://%s/2-workloads/\nstdout:\n%s\nstderr:\n%s", n.bucket, res.Stdout, res.Stderr)
	}
	key := n.stageKey(newSeed, "2-workloads")
	for _, c := range calls {
		planEncryption(t, c, encryptionOf(t, c), key)
	}
}
