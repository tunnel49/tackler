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

// stateBucket is the bucket of the place stage s names (its state-place.json; none: the state
// bucket).
func stateBucket(n names, s string) string {
	switch s {
	case "0-org-setup":
		return orgState
	case "2-project-factory":
		return stageState
	}
	return n.bucket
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
func TestNewOrgRunWritesProjectFactoryStateWithItsEncryption(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	n := planNames(t, res)
	calls, writes := stateCalls(res, stateBucket(n, "2-project-factory"), "2-project-factory")
	if !writes {
		t.Fatalf("no tofu apply wrote a state with the backend gs://%s/2-project-factory/\nstdout:\n%s\nstderr:\n%s", stageState, res.Stdout, res.Stderr)
	}
	key := n.stageKey(newSeed, "2-project-factory")
	for _, c := range calls {
		planEncryption(t, c, encryptionOf(t, c), key)
	}
}

// Scenario: A new organization's run starts both states
func TestNewOrgRunWritesWorkloadsStateWithItsEncryption(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	n := planNames(t, res)
	calls, writes := stateCalls(res, stateBucket(n, "2-workloads"), "2-workloads")
	if !writes {
		t.Fatalf("no tofu apply wrote a state with the backend gs://%s/2-workloads/\nstdout:\n%s\nstderr:\n%s", n.bucket, res.Stdout, res.Stderr)
	}
	key := n.stageKey(newSeed, "2-workloads")
	for _, c := range calls {
		planEncryption(t, c, encryptionOf(t, c), key)
	}
}

// Scenario: A new organization's run starts both states
func TestNewOrgRunStartsNoStateOfStage1(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	for _, c := range res.Calls {
		for _, a := range c.Args {
			if strings.Contains(a, "1-resman") {
				t.Errorf("a call about a state of 1-resman, which folded into stage 0: %s", c.Line())
			}
		}
	}
}

// Scenario: A new organization's run starts both states
func TestNewOrgRunReadsBackEachStartedStateBeforeSettingUp(t *testing.T) {
	stages := []string{"2-project-factory", "2-workloads"}
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	n := planNames(t, res)
	for _, s := range stages {
		calls, writes := stateCalls(res, stateBucket(n, s), s)
		if !writes {
			t.Errorf("no tofu apply wrote a state with the backend gs://%s/%s/", stateBucket(n, s), s)
			continue
		}
		last := -1
		for i, c := range calls {
			if isApply(c) {
				last = i
			}
		}
		readBack := false
		for _, c := range calls[last+1:] {
			if c.Is("tofu", "init") || isApply(c) {
				continue
			}
			planEncryption(t, c, encryptionOf(t, c), n.stageKey(newSeed, s))
			readBack = true
		}
		if !readBack {
			t.Errorf("the state of %s was not read back after it was written\nstdout:\n%s\nstderr:\n%s", s, res.Stdout, res.Stderr)
		}
	}

	// A read-back that fails stops the run before it says the organization is set up: every
	// tofu call with the backend of 2-workloads, other than its init and apply, fails.
	failed := runNew(t, newOrg{first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: "OpenTofu has been successfully initialized!\n"}, "tofu", "init").In("2-workloads"),
		fakecli.Prefix(fakecli.Answer{Stdout: "Apply complete! Resources: 0 added, 0 changed, 0 destroyed.\n"}, "tofu", "apply").In("2-workloads"),
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: decrypting the state: permission denied (read-back refused)\n", Exit: 1}, "tofu").In("2-workloads"),
	}})
	exitNonZero(t, failed.Result)
	mentions(t, failed.Result, "2-workloads")
	if out := output(failed.Result); strings.Contains(out, "GCP_STATE_BUCKET") {
		t.Errorf("the run gave the repository variables, as if the organization were set up, though reading back the state of 2-workloads failed:\n%s", out)
	}
}

// Scenario: A new organization's run starts both states
func TestNewOrgRunChecksEachStartedStateHoldsNoResource(t *testing.T) {
	// Read back, each started state lists no resource: the run says the organization is set up.
	empty := runNew(t, newOrg{first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: ""}, "tofu", "state", "list").In("2-project-factory"),
		fakecli.Prefix(fakecli.Answer{Stdout: ""}, "tofu", "state", "list").In("2-workloads"),
	}})
	exitZero(t, empty.Result)
	n := planNames(t, empty)
	wantVariables(t, empty.Result, newSeed, n)

	// Read back, the state of 2-project-factory lists a resource: the run stops naming 2-project-factory and
	// doesn't say the organization is set up.
	held := runNew(t, newOrg{first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: "google_folder.stray\n"}, "tofu", "state", "list").In("2-project-factory"),
		fakecli.Prefix(fakecli.Answer{Stdout: ""}, "tofu", "state", "list").In("2-workloads"),
	}})
	exitNonZero(t, held.Result)
	mentions(t, held.Result, "2-project-factory")
	if out := output(held.Result); strings.Contains(out, "GCP_STATE_BUCKET") {
		t.Errorf("the run gave the repository variables, as if the organization were set up, though the state of 2-project-factory holds a resource:\n%s", out)
	}
	onlyReads(t, held)
}

// Scenario: Each state uses its own stage's key only
func TestEachStartedStateGetsOnlyItsOwnStageKey(t *testing.T) {
	stages := []string{"2-project-factory", "2-workloads"}
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	n := planNames(t, res)
	apply, _ := firstCall(res, isApply)
	pass := encryptionOf(t, apply).passphrase()
	if pass == "" {
		t.Fatalf("no passphrase given to stage 0's apply")
	}
	for _, s := range stages {
		calls, writes := stateCalls(res, stateBucket(n, s), s)
		if !writes {
			t.Errorf("no tofu apply wrote a state with the backend gs://%s/%s/", stateBucket(n, s), s)
			continue
		}
		forbidden := map[string]string{"the local state's passphrase": pass}
		for _, other := range append([]string{"0-org-setup", "1-resman"}, stages...) {
			if other != s {
				forbidden["the key of "+other] = n.state[other]
			}
		}
		for _, c := range calls {
			// What the call is given: its arguments and its environment, TF_VAR_* included.
			given := append(append([]string{}, c.Args...), c.Env...)
			for what, v := range forbidden {
				for _, g := range given {
					if v != "" && strings.Contains(g, v) {
						t.Errorf("%s (state of %s) is given %s", c.Line(), s, what)
						break
					}
				}
			}
		}
	}
}

// Requirement: A stage's state is never touched once it exists.

// stageObject is the object of stage s's state in bucket.
func stageObject(bucket, s string) string { return "gs://" + bucket + "/" + s + "/default.tfstate" }

// objectFound and objectNotFound are the fake gcloud's answers to looking up the object of
// stage s's state in bucket.
func objectFound(bucket, s string) fakecli.Rule {
	return fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "` + s + `/default.tfstate", "size": 1024}` + "\n"},
		"gcloud", "storage", "objects", "describe", stageObject(bucket, s))
}

func objectNotFound(bucket, s string) fakecli.Rule {
	return fakecli.Prefix(fakecli.Answer{
		Stderr: "ERROR: (gcloud.storage.objects.describe) " + stageObject(bucket, s) + " not found: 404.\n",
		Exit:   1,
	}, "gcloud", "storage", "objects", "describe", stageObject(bucket, s))
}

// stopStartingWorkloads draws the names with a preview (the runs after it keep them, so the
// lookups can be answered by object), then makes a first run whose creation of the state of
// 2-workloads fails, and returns the names and that run. Both stages' states are missing.
func stopStartingWorkloads(t *testing.T) (names, newRun) {
	t.Helper()
	preview := runNew(t, newOrg{preview: true})
	exitZero(t, preview.Result)
	n := planNames(t, preview)
	stopped := runNew(t, newOrg{home: preview.home, first: []fakecli.Rule{
		objectNotFound(stateBucket(n, "2-project-factory"), "2-project-factory"),
		objectNotFound(stateBucket(n, "2-workloads"), "2-workloads"),
		fakecli.Prefix(fakecli.Answer{
			Stderr: "Error: writing the state: permission denied (creation refused)\n",
			Exit:   1,
		}, "tofu", "apply").In("2-workloads"),
	}})
	exitNonZero(t, stopped.Result)
	mentions(t, stopped.Result, "2-workloads")
	return n, stopped
}

// Scenario: A state already there is left as it is
func TestExistingStageStateIsLeftAsItIs(t *testing.T) {
	// A first run stops while starting the state of 2-workloads: stage 0's state is in the
	// bucket and so is the state of 2-project-factory.
	n, stopped := stopStartingWorkloads(t)

	res := runNew(t, newOrg{home: stopped.home, found: fromMain, bucket: alreadyInBucket, first: []fakecli.Rule{
		objectFound(stateBucket(n, "2-project-factory"), "2-project-factory"),
		objectNotFound(stateBucket(n, "2-workloads"), "2-workloads"),
	}})
	exitZero(t, res.Result)
	noUnscriptedGcloud(t, res)
	onlyReads(t, res)

	// The state of 2-project-factory was looked up, and nothing ran OpenTofu with its backend.
	lookedUp := false
	for _, c := range callsOf(res, "gcloud") {
		lookedUp = lookedUp || hasArg(c, stageObject(stateBucket(n, "2-project-factory"), "2-project-factory"))
	}
	if !lookedUp {
		t.Errorf("the run didn't look up %s before deciding to leave it", stageObject(stateBucket(n, "2-project-factory"), "2-project-factory"))
	}
	for _, c := range callsOf(res, "tofu") {
		if strings.HasSuffix(c.Dir, "2-project-factory") || hasArg(c, "-backend-config=prefix=2-project-factory") {
			t.Errorf("a tofu call for the state of 2-project-factory, which exists: %s", c.Line())
		}
	}

	// The state of 2-workloads, missing, is started with its stage's encryption.
	calls, writes := stateCalls(res, stateBucket(n, "2-workloads"), "2-workloads")
	if !writes {
		t.Errorf("no tofu apply wrote the missing state with the backend gs://%s/2-workloads/\nstdout:\n%s\nstderr:\n%s", n.bucket, res.Stdout, res.Stderr)
	}
	for _, c := range calls {
		planEncryption(t, c, encryptionOf(t, c), n.stageKey(newSeed, "2-workloads"))
	}
	wantVariables(t, res.Result, newSeed, n)
	goneLocal(t, res.home)
}

// Scenario: A finished run starts no state
func TestFinishedRunStartsNoStageState(t *testing.T) {
	done := runNew(t, newOrg{})
	exitZero(t, done.Result)
	n := planNames(t, done)
	for _, preview := range []bool{true, false} {
		name := "run"
		if preview {
			name = "PLAN=1"
		}
		t.Run(name, func(t *testing.T) {
			res := runNew(t, newOrg{home: done.home, preview: preview, found: fromMain, bucket: alreadyInBucket})
			exitZero(t, res.Result)
			noTofu(t, res)
			onlyReads(t, res)
			for _, c := range callsOf(res, "gcloud") {
				for _, a := range c.Args {
					for _, s := range []string{"2-project-factory", "2-workloads"} {
						if strings.Contains(a, "gs://"+stateBucket(n, s)+"/"+s+"/") {
							t.Errorf("a gcloud call about the state of %s, after a run that finished: %s", s, c.Line())
						}
					}
				}
			}
		})
	}
}

// Requirement: A stage's state that can't be started stops the run.

// Scenario: A state that can't be looked up is not created
func TestStageStateThatCantBeLookedUpIsNotCreated(t *testing.T) {
	// A preview draws the names (the run after it keeps them), so the lookup of 2-project-factory's
	// state can be answered by object: it fails with an error other than "not found". The
	// state of 2-workloads is not in the bucket (the fixture's default).
	preview := runNew(t, newOrg{preview: true})
	exitZero(t, preview.Result)
	n := planNames(t, preview)
	const cause = "does not have storage.objects.get access"
	res := runNew(t, newOrg{home: preview.home, first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{
			Stderr: "ERROR: (gcloud.storage.objects.describe) HTTPError 403: operator@example.com " + cause + " to the Google Cloud Storage object.\n",
			Exit:   1,
		}, "gcloud", "storage", "objects", "describe", stageObject(stateBucket(n, "2-project-factory"), "2-project-factory")),
	}})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "2-project-factory", cause)
	noUnscriptedGcloud(t, res)
	onlyReads(t, res)

	// The lookup was made, and nothing ran OpenTofu with the backend of 2-project-factory.
	lookedUp := false
	for _, c := range callsOf(res, "gcloud") {
		lookedUp = lookedUp || hasArg(c, stageObject(stateBucket(n, "2-project-factory"), "2-project-factory"))
	}
	if !lookedUp {
		t.Errorf("the run didn't look up %s", stageObject(stateBucket(n, "2-project-factory"), "2-project-factory"))
	}
	for _, c := range callsOf(res, "tofu") {
		if strings.HasSuffix(c.Dir, "2-project-factory") || hasArg(c, "-backend-config=prefix=2-project-factory") {
			t.Errorf("a tofu call with the backend of 2-project-factory, whose state couldn't be looked up: %s", c.Line())
		}
	}
	if out := output(res.Result); strings.Contains(out, "GCP_STATE_BUCKET") {
		t.Errorf("the run gave the repository variables, as if the organization were set up, though looking up the state of 2-project-factory failed:\n%s", out)
	}
}

// Scenario: A failed creation is picked up
func TestFailedStageStateCreationIsPickedUp(t *testing.T) {
	n, stopped := stopStartingWorkloads(t)
	if out := output(stopped.Result); strings.Contains(out, "GCP_STATE_BUCKET") {
		t.Errorf("the run gave the repository variables, as if the organization were set up, though creating the state of 2-workloads failed:\n%s", out)
	}

	// The run made again finds what the first one left: the state of 2-project-factory if it started it
	// before it stopped, never that of 2-workloads, whose creation failed.
	_, factoryStarted := stateCalls(stopped, stateBucket(n, "2-project-factory"), "2-project-factory")
	factory := objectNotFound(stateBucket(n, "2-project-factory"), "2-project-factory")
	if factoryStarted {
		factory = objectFound(stateBucket(n, "2-project-factory"), "2-project-factory")
	}
	res := runNew(t, newOrg{home: stopped.home, found: fromMain, bucket: alreadyInBucket, first: []fakecli.Rule{
		factory,
		objectNotFound(stateBucket(n, "2-workloads"), "2-workloads"),
	}})
	exitZero(t, res.Result)
	noUnscriptedGcloud(t, res)
	onlyReads(t, res)

	// The state of 2-workloads is started with its stage's encryption.
	calls, writes := stateCalls(res, stateBucket(n, "2-workloads"), "2-workloads")
	if !writes {
		t.Errorf("the run made again didn't start the state of 2-workloads (no tofu apply with the backend gs://%s/2-workloads/)\nstdout:\n%s\nstderr:\n%s", n.bucket, res.Stdout, res.Stderr)
	}
	for _, c := range calls {
		planEncryption(t, c, encryptionOf(t, c), n.stageKey(newSeed, "2-workloads"))
	}

	// The state of 2-project-factory, started by the first run, is left as it is.
	if factoryStarted {
		for _, c := range callsOf(res, "tofu") {
			if strings.HasSuffix(c.Dir, "2-project-factory") || hasArg(c, "-backend-config=prefix=2-project-factory") {
				t.Errorf("a tofu call for the state of 2-project-factory, which the first run started: %s", c.Line())
			}
		}
	} else if _, w := stateCalls(res, stateBucket(n, "2-project-factory"), "2-project-factory"); !w {
		t.Errorf("the state of 2-project-factory was started by neither run")
	}
	wantVariables(t, res.Result, newSeed, n)
	goneLocal(t, res.home)
}

// Requirement: The new-organization preview shows the run and changes nothing.

// stageBlock is the text of out from the first line that names gs://<bucket>/<s>/ up to the
// next line that names another gs:// location, so what the output says about that stage's
// state; "" if no line names it.
func stageBlock(out, bucket, s string) string {
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		if !strings.Contains(l, "gs://"+bucket+"/"+s+"/") {
			continue
		}
		block := []string{l}
		for _, next := range lines[i+1:] {
			if strings.Contains(next, "gs://") {
				break
			}
			block = append(block, next)
		}
		return strings.Join(block, "\n")
	}
	return ""
}

// Scenario: The preview names the states a run would start
func TestNewOrgPreviewNamesStatesARunWouldStart(t *testing.T) {
	stages := []string{"2-project-factory", "2-workloads"}
	res := runNew(t, newOrg{preview: true})
	exitZero(t, res.Result)
	n := planNames(t, res)
	out := output(res.Result)
	places := map[string]string{
		"2-project-factory": "2-project-factory/ in the bucket labelled tackler-role=iac-stage-state",
		"2-workloads":       "gs://" + n.bucket + "/2-workloads/",
	}
	for _, s := range stages {
		named := false
		for _, l := range strings.Split(out, "\n") {
			if !strings.Contains(l, places[s]) {
				continue
			}
			named = true
			if !strings.Contains(l, "tackler-role=state-"+s+")") || !strings.Contains(l, n.stageKey(newSeed, s)) {
				t.Errorf("the preview names the state of %s without its key: %s", s, l)
			}
		}
		if !named {
			t.Errorf("the preview doesn't name the state %s a run would start:\n%s", places[s], out)
		}
	}
	if strings.Contains(out, "1-resman/") {
		t.Errorf("the preview names a state of 1-resman, which folded into stage 0:\n%s", out)
	}

	// It starts none: no OpenTofu call with the backend of either stage.
	for _, s := range stages {
		for _, c := range callsOf(res, "tofu") {
			if strings.HasSuffix(c.Dir, s) || hasArg(c, "-backend-config=prefix="+s) {
				t.Errorf("the preview made a tofu call with the backend of %s: %s", s, c.Line())
			}
		}
	}
	noApplyNoMove(t, res)
	changesNothing(t, res.Result)
	onlyReads(t, res)
}

// Scenario: The preview of a picked-up run names only the missing states
func TestPickedUpPreviewNamesOnlyMissingStates(t *testing.T) {
	// A first run stops while starting the state of 2-workloads: stage 0's state is in the
	// bucket, the state of 2-project-factory exists and that of 2-workloads doesn't.
	n, stopped := stopStartingWorkloads(t)

	res := runNew(t, newOrg{home: stopped.home, preview: true, found: fromMain, bucket: alreadyInBucket, first: []fakecli.Rule{
		objectFound(stateBucket(n, "2-project-factory"), "2-project-factory"),
		objectNotFound(stateBucket(n, "2-workloads"), "2-workloads"),
	}})
	exitZero(t, res.Result)
	out := output(res.Result)

	// It names the state of 2-workloads, with its stage's key, as one a run would start.
	block := stageBlock(out, stateBucket(n, "2-workloads"), "2-workloads")
	if block == "" {
		t.Errorf("the preview doesn't name the missing state gs://%s/2-workloads/ a run would start:\n%s", n.bucket, out)
	} else if !strings.Contains(block, "tackler-role=state-2-workloads") {
		t.Errorf("the preview names gs://%s/2-workloads/ without the key labelled tackler-role=state-2-workloads:\n%s", n.bucket, block)
	}

	// It doesn't name the state of 2-project-factory, which exists, as one to start: no line about it
	// carries its stage's key.
	if block := stageBlock(out, stateBucket(n, "2-project-factory"), "2-project-factory"); strings.Contains(block, "tackler-role=state-2-project-factory") {
		t.Errorf("the preview names gs://%s/2-project-factory/, which exists, as a state a run would start:\n%s", stageState, block)
	}

	// It starts none: no OpenTofu call with the backend of either stage.
	for _, s := range []string{"2-project-factory", "2-workloads"} {
		for _, c := range callsOf(res, "tofu") {
			if strings.HasSuffix(c.Dir, s) || hasArg(c, "-backend-config=prefix="+s) {
				t.Errorf("the preview made a tofu call with the backend of %s: %s", s, c.Line())
			}
		}
	}
	noApplyNoMove(t, res)
	changesNothing(t, res.Result)
	noUnscriptedGcloud(t, res)
	onlyReads(t, res)
}
