package gcpbootstrap_test

// Behaviour tests of the new-organization run, one per scenario of the change
// bootstrap-runs-stage-0 (openspec/specs/bootstrap-program/spec.md).
// The fixture is in neworg_fixture_test.go.

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Requirement: The program takes no argument.

// Scenario: An argument stops it before any call
func TestAnArgumentStopsBeforeAnyCall(t *testing.T) {
	res := runNew(t, newOrg{args: []string{"access"}})
	exitNonZero(t, res.Result)
	mentionsFold(t, res.Result, "new organization", "no argument")
	noCalls(t, res)
	noDownload(t, res)
}

// Requirement: A new organization's run needs its settings.

// Scenario: Missing settings stop it before any call
func TestMissingNewOrgSettingsStopBeforeAnyCall(t *testing.T) {
	res := runNew(t, newOrg{unset: []string{"REPO_ID", "OWNER_ID", "ALERT_EMAIL"}})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "REPO_ID", "OWNER_ID", "ALERT_EMAIL")
	noCalls(t, res)
	noDownload(t, res)
}

// Scenario: A repository ID that is not digits stops it
func TestRepositoryIDNotDigitsStops(t *testing.T) {
	res := runNew(t, newOrg{env: map[string]string{"REPO_ID": "tunnel49/tackler"}})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "REPO_ID")
	noCalls(t, res)
	noDownload(t, res)
}

// Requirement: The program runs only the pinned OpenTofu.

// Scenario: The pinned release is downloaded, checked and run
func TestPinnedReleaseIsDownloadedCheckedAndRun(t *testing.T) {
	res := runNew(t, newOrg{preview: true})
	exitZero(t, res.Result)
	want := releasePath(pinnedVersion(t))
	got := false
	for _, d := range res.downloads {
		got = got || d == want
	}
	if !got {
		t.Errorf("the pinned release %s was not downloaded; downloads: %v", want, res.downloads)
	}
	// Every tofu the run ran is the served release's.
	if len(callsOf(res, "tofu")) == 0 {
		t.Errorf("no tofu call ran the program from the release\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	if len(res.tofuNotFromRelease) > 0 {
		t.Errorf("ran a tofu that isn't the release's: %v", res.tofuNotFromRelease)
	}
}

// Scenario: A release that doesn't match its pin stops it
func TestReleaseNotMatchingPinStops(t *testing.T) {
	served := []byte("not the pinned OpenTofu release\n")
	res := runNew(t, newOrg{serve: served, pin: sha([]byte("the pinned OpenTofu release\n"))})
	exitNonZero(t, res.Result)
	mentionsFold(t, res.Result, "match")
	noTofu(t, res)
	changesNothing(t, res.Result)
	if len(localState(t, res.home)) > 0 {
		t.Errorf("a local state was written")
	}
}

// Requirement: The new-organization run refuses an organization that already has Tackler's
// objects.

// Scenario: An organization set up from main is refused
func TestOrganizationFromMainIsRefused(t *testing.T) {
	for _, preview := range []bool{true, false} {
		name := "run"
		if preview {
			name = "PLAN=1"
		}
		t.Run(name, func(t *testing.T) {
			res := runNew(t, newOrg{preview: preview, found: fromMain})
			exitNonZero(t, res.Result)
			mentions(t, res.Result, bucket)
			mentionsFold(t, res.Result, "new organization")
			noTofu(t, res)
			changesNothing(t, res.Result)
			noUnscriptedGcloud(t, res)
		})
	}
}

// Scenario: A deleted identity pool is refused
func TestDeletedIdentityPoolIsRefused(t *testing.T) {
	res := runNew(t, newOrg{found: found{poolDeleted: true}})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "github")
	mentionsFold(t, res.Result, "pool")
	noTofu(t, res)
	changesNothing(t, res.Result)
	noUnscriptedGcloud(t, res)
}

// Scenario: A read that fails stops it
func TestFailedReadStopsNewOrgRun(t *testing.T) {
	cause := "PERMISSION_DENIED: The caller does not have permission (bucket list refused)"
	res := runNew(t, newOrg{first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: (gcloud.storage.buckets.list) " + cause + "\n", Exit: 1},
			"gcloud", "storage", "buckets", "list"),
	}})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, cause)
	noTofu(t, res)
	changesNothing(t, res.Result)
}

// Requirement: The new-organization run picks opaque names once and keeps them.

var (
	opaqueName = regexp.MustCompile(`^t49-[a-z0-9]{6}$`)
	bucketName = regexp.MustCompile(`^t49-tackler-state-[a-z0-9]{6}$`)
)

// Scenario: The names are opaque and all different
func TestNamesAreOpaqueAndAllDifferent(t *testing.T) {
	res := runNew(t, newOrg{preview: true})
	exitZero(t, res.Result)
	n := planNames(t, res)
	if len(n.state) != 4 {
		t.Errorf("%d state keys, want 4: %v", len(n.state), n.state)
	}
	if len(n.app) != 4 {
		t.Errorf("%d App keys, want 4: %v", len(n.app), n.app)
	}
	all := n.all()
	for _, name := range all[:len(all)-1] {
		if !opaqueName.MatchString(name) {
			t.Errorf("name %q is not t49- and six lowercase letters or digits", name)
		}
	}
	if !bucketName.MatchString(n.bucket) {
		t.Errorf("bucket %q is not t49-tackler-state- and six lowercase letters or digits", n.bucket)
	}
	seen := map[string]bool{}
	for _, name := range all {
		if seen[name] {
			t.Errorf("name %q is used twice: %v", name, all)
		}
		seen[name] = true
		if name == newSeed {
			t.Errorf("name %q is the seed project's", name)
		}
	}
	mentions(t, res.Result, all...)
}

// Scenario: A run uses the names its preview showed
func TestRunUsesNamesPreviewShowed(t *testing.T) {
	preview := runNew(t, newOrg{preview: true})
	exitZero(t, preview.Result)
	shown := planNames(t, preview)
	mentions(t, preview.Result, shown.all()...)
	res := runNew(t, newOrg{home: preview.home})
	exitZero(t, res.Result)
	used := planNames(t, res)
	if strings.Join(used.all(), " ") != strings.Join(shown.all(), " ") || used.ringPath != shown.ringPath {
		t.Errorf("the run gave stage 0 other names than the preview showed\npreview: %v (%s)\nrun:     %v (%s)",
			shown.all(), shown.ringPath, used.all(), used.ringPath)
	}
}

// Scenario: Another seed project gets its own names
func TestAnotherSeedProjectGetsItsOwnNames(t *testing.T) {
	first := runNew(t, newOrg{preview: true})
	exitZero(t, first.Result)
	second := runNew(t, newOrg{preview: true, home: first.home, project: otherSeed})
	exitZero(t, second.Result)
	a, b := planNames(t, first), planNames(t, second)
	seen := map[string]bool{}
	for _, name := range a.all() {
		seen[name] = true
	}
	for _, name := range b.all() {
		if seen[name] {
			t.Errorf("the second seed project's preview reuses %q from the first's", name)
		}
	}
}

// Requirement: The new-organization preview shows the run and changes nothing.

// Scenario: The preview shows the plan and applies nothing
func TestNewOrgPreviewShowsPlanAndAppliesNothing(t *testing.T) {
	res := runNew(t, newOrg{preview: true})
	exitZero(t, res.Result)
	n := planNames(t, res)
	plan, _ := firstCall(res, isPlan)
	if hasArg(plan, "-target") || hasArg(plan, "-target-file") {
		t.Errorf("the plan isn't of the whole stage: %s", plan.Line())
	}
	mentions(t, res.Result, planMarker, "0-org-setup/", "tackler-role=iac-org-state", "tackler-role=state-0-org-setup")
	wantSettings(t, res.Result, newSeed, n)
	noApplyNoMove(t, res)
	changesNothing(t, res.Result)
	onlyReads(t, res)
	if p := localState(t, res.home); len(p) > 0 {
		t.Errorf("the preview left a local state: %v", p)
	}
}

// Requirement: The new-organization run applies the whole of stage 0's own code.

// Scenario: Stage 0 is applied whole
func TestStage0IsAppliedWhole(t *testing.T) {
	// The move fails, so the copy of the code the run planned is still there to read.
	res := runNew(t, newOrg{fail: stopMove})
	var plans, applies []fakecli.Call
	for _, c := range res.Calls {
		if isPlan(c) {
			plans = append(plans, c)
		}
		if isApply(c) {
			applies = append(applies, c)
		}
	}
	if len(plans) != 1 || len(applies) != 1 {
		t.Fatalf("%d plans and %d applies, want one of each\nstdout:\n%s\nstderr:\n%s", len(plans), len(applies), res.Stdout, res.Stderr)
	}
	plan, apply := plans[0], applies[0]

	// The whole stage: no target.
	for _, c := range []fakecli.Call{plan, apply} {
		if hasArg(c, "-target") || hasArg(c, "-target-file") {
			t.Errorf("a target: %s", c.Line())
		}
	}

	// Stage 0's own code, with the settings, the seed project's number and the names.
	if _, err := os.Stat(filepath.Join(plan.Dir, "access.tf")); err != nil {
		t.Errorf("the plan doesn't run in a copy of stage 0's code: %v", err)
	}
	for k, want := range map[string]string{
		"seed_project":        newSeed,
		"seed_project_number": newNumber,
		"org_id":              orgID,
		"billing_account":     billing,
		"repo":                newRepo,
		"repo_id":             repoID,
		"owner_id":            ownerID,
		"alert_email":         alertEmail,
	} {
		if got, _ := plan.Getenv("TF_VAR_" + k); got != want {
			t.Errorf("TF_VAR_%s = %q, want %q", k, got, want)
		}
	}
	n := namesOf(t, plan)
	if want := "projects/" + newSeed + "/locations/" + location + "/keyRings/" + n.ring; n.ringPath != want || !opaqueName.MatchString(n.ring) {
		t.Errorf("TF_VAR_kms_key_ring = %q, want %s with an opaque ring", n.ringPath, want)
	}
	for _, s := range []string{"0-org-setup", "1-resman", "2-project-factory", "2-github"} {
		if !opaqueName.MatchString(n.state[s]) {
			t.Errorf("state key of %s = %q, want an opaque name", s, n.state[s])
		}
	}
	for _, a := range []string{"readonly", "repos", "labels", "planning"} {
		if !opaqueName.MatchString(n.app[a]) {
			t.Errorf("App key of %s = %q, want an opaque name", a, n.app[a])
		}
	}
	if !bucketName.MatchString(n.bucket) {
		t.Errorf("TF_VAR_state_bucket = %q, want an opaque bucket name", n.bucket)
	}

	// It prints that plan and applies that saved plan.
	mentions(t, res.Result, planMarker)
	out, ok := argValue(plan, "-out")
	if !ok {
		t.Fatalf("the plan is not saved: %s", plan.Line())
	}
	saved := false
	for _, a := range apply.Args {
		saved = saved || a == out || (!filepath.IsAbs(out) && filepath.Join(plan.Dir, out) == filepath.Join(apply.Dir, a))
	}
	if !saved {
		t.Errorf("the apply doesn't apply the saved plan %s: %s", out, apply.Line())
	}
	_, pi := firstCall(res, isPlan)
	_, ai := firstCall(res, isApply)
	if ai < pi {
		t.Errorf("applied before planning")
	}
}

// Scenario: The seed project is taken into stage 0
func TestTheSeedProjectIsTakenIntoStage0(t *testing.T) {
	// The move fails, so the copy of the code the run planned is still there to read. The clone's
	// state maintenance imports another organization's seed project.
	res := runNew(t, newOrg{fail: stopMove, plant: map[string]string{
		"tofu/0-org-setup/maintenance.tf":                       "# 2026-12-18: the live organization's seed project\nimport {\n  to = google_project.seed\n  id = \"t49-live00\"\n}\n",
		"tofu/0-org-setup/imports/2026-12-18-seed-project.json": `{"to":"google_project.seed","id":"t49-live00","provider":"provider[\\"registry.opentofu.org/hashicorp/google\\"]","schema_version":1,"attributes":{}}`,
	}})
	plan, i := firstCall(res, isPlan)
	if i < 0 {
		t.Fatalf("no plan\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	blocks, err := stage.FindImports(plan.Dir)
	if err != nil {
		t.Fatalf("the planned code's import blocks can't be read: %v", err)
	}
	var got []string
	for _, b := range blocks {
		got = append(got, b.To+" "+b.ID)
	}
	if want := []string{"google_project.seed \"" + newSeed + "\""}; !slices.Equal(got, want) {
		t.Errorf("the planned code imports %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(plan.Dir, "imports")); err == nil {
		t.Errorf("the planned code holds the clone's imports/")
	}
}

// Requirement: The alert address is never printed.

// Scenario: The alert address stays out of the output and the arguments
func TestAlertAddressStaysOutOfOutputAndArguments(t *testing.T) {
	for _, preview := range []bool{false, true} {
		res := runNew(t, newOrg{preview: preview})
		exitZero(t, res.Result)
		if strings.Contains(output(res.Result), alertEmail) {
			t.Errorf("preview %v: the output holds the alert address", preview)
		}
		for _, c := range res.Calls {
			if strings.Contains(c.Line(), alertEmail) {
				t.Errorf("preview %v: an argument holds the alert address: %s", preview, c.Line())
			}
		}
	}
}

// Scenario: A failed apply stops it before the state moves
func TestFailedApplyStopsBeforeStateMoves(t *testing.T) {
	res := runNew(t, newOrg{fail: stopApply})
	exitNonZero(t, res.Result)
	mentionsFold(t, res.Result, "apply")
	for _, c := range res.Calls {
		if isMove(c) {
			t.Errorf("moved the state after a failed apply: %s", c.Line())
		}
	}
	keptLocal(t, res.home)
}

// Requirement: The local state is encrypted and kept private.

// Scenario: The local state is encrypted with a passphrase only the operator can read
func TestLocalStateIsEncryptedWithPrivatePassphrase(t *testing.T) {
	// The move fails, so the local state and the passphrase are there to look at.
	res := runNew(t, newOrg{fail: stopMove})
	keptLocal(t, res.home)
	ps := passphrases(t, res.home)
	if len(ps) == 0 {
		t.FailNow()
	}
	pass := strings.TrimSpace(readFile(t, ps[0]))
	if pass == "" {
		t.Fatalf("the passphrase file %s is empty", ps[0])
	}

	_, mi := firstCall(res, isMove)
	local := 0
	for i, c := range res.Calls {
		if c.Program != "tofu" || !readsLocalState(c) || (mi >= 0 && i >= mi) {
			continue
		}
		local++
		e := encryptionOf(t, c)
		if e.providerOf(e.statePrimary) != "pbkdf2" {
			t.Errorf("the state is not encrypted with a passphrase for %s:\n%s", c.Line(), e.raw)
		}
		if e.methodType[e.statePrimary] == "unencrypted" {
			t.Errorf("the state's method is unencrypted for %s", c.Line())
		}
		if e.passphrase() != pass {
			t.Errorf("the passphrase given to %s is not the kept one", c.Line())
		}
		if !e.stateEnforced {
			t.Errorf("encryption is not enforced for %s:\n%s", c.Line(), e.raw)
		}
	}
	if local == 0 {
		t.Errorf("no tofu call read or wrote the local state")
	}
	for _, c := range callsOf(res, "tofu") {
		if raw, _ := c.Getenv("TF_ENCRYPTION"); strings.Contains(raw, "unencrypted") {
			t.Errorf("an unencrypted method for %s:\n%s", c.Line(), raw)
		}
	}

	// Under HOME, in a directory only the operator may read.
	for _, p := range append(localState(t, res.home), ps...) {
		private := false
		for d := filepath.Dir(p); d != res.home && strings.HasPrefix(d, res.home); d = filepath.Dir(d) {
			if fi, err := os.Stat(d); err == nil && fi.Mode().Perm()&0o077 == 0 {
				private = true
			}
		}
		if !private {
			t.Errorf("%s is not in a directory under HOME that only the operator may read", p)
		}
	}

	// The passphrase appears in no output and no argument.
	if strings.Contains(output(res.Result), pass) {
		t.Errorf("the output holds the passphrase")
	}
	for _, c := range res.Calls {
		if strings.Contains(c.Line(), pass) {
			t.Errorf("an argument holds the passphrase: %s", c.Program)
		}
	}
}

// Requirement: The state moves into the bucket under stage 0's key.

// Scenario: The state ends in the bucket, readable with the stage's key alone
func TestStateEndsInBucketReadableWithStageKey(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	n := planNames(t, res)
	key := n.stateKey(newSeed)
	apply, _ := firstCall(res, isApply)
	pass := encryptionOf(t, apply).passphrase()

	move, mi := firstCall(res, isMove)
	if mi < 0 {
		t.Fatalf("the state was not moved\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	if b := backendConfig(move); b["bucket"] != orgState || b["prefix"] != "0-org-setup" {
		t.Errorf("the state is not moved to gs://%s/0-org-setup/: %s", orgState, move.Line())
	}
	e := encryptionOf(t, move)
	if e.providerOf(e.statePrimary) != "gcp_kms" {
		t.Errorf("the moved state is not encrypted with the state key:\n%s", e.raw)
	}
	if bodies := e.kmsBodies(); len(bodies) != 1 || !strings.Contains(bodies[0], key) {
		t.Errorf("the move's key is not %s:\n%s", key, e.raw)
	}
	if e.providerOf(e.stateFallback) != "pbkdf2" || e.passphrase() != pass {
		t.Errorf("the move doesn't read the local state with the passphrase as its fallback:\n%s", e.raw)
	}

	readBack := false
	for _, c := range res.Calls[mi+1:] {
		if c.Program != "tofu" || !readsLocalState(c) {
			continue
		}
		r := encryptionOf(t, c)
		if r.hasProvider("pbkdf2") || r.stateFallback != "" || (pass != "" && strings.Contains(r.raw, pass)) {
			t.Errorf("after the move, %s still gets the passphrase:\n%s", c.Line(), r.raw)
			continue
		}
		if r.providerOf(r.statePrimary) == "gcp_kms" && len(r.kmsBodies()) == 1 && strings.Contains(r.kmsBodies()[0], key) {
			readBack = true
		}
	}
	if !readBack {
		t.Errorf("the moved state was not read with the state key alone")
	}
	mentions(t, res.Result, "gs://"+orgState+"/0-org-setup/")
	goneLocal(t, res.home)
}

// Scenario: The state's bucket can't be found
func TestStateBucketNotFoundKeepsLocalState(t *testing.T) {
	for name, listed := range map[string]string{"0 buckets": "", "2 buckets": orgState + "\nt49-other1\n"} {
		t.Run(name, func(t *testing.T) {
			res := runNew(t, newOrg{first: []fakecli.Rule{
				fakecli.Prefix(fakecli.Answer{Stdout: listed}, "gcloud", "storage", "buckets", "list", "--project="+newSeed, "--filter=labels.tackler-role=iac-org-state"),
			}})
			exitNonZero(t, res.Result)
			mentions(t, res.Result, name+" labelled tackler-role=iac-org-state")
			if _, ai := firstCall(res, isApply); ai < 0 {
				t.Errorf("stage 0 was not applied")
			}
			if move, mi := firstCall(res, isMove); mi >= 0 {
				t.Errorf("the state was moved: %s", move.Line())
			}
			keptLocal(t, res.home)
		})
	}
}

// Scenario: A failed move keeps the local state
func TestFailedMoveKeepsLocalState(t *testing.T) {
	res := runNew(t, newOrg{fail: stopMove})
	exitNonZero(t, res.Result)
	mentionsFold(t, res.Result, "mov")
	keptLocal(t, res.home)
}

// Scenario: A state that can't be read back keeps the local state
func TestStateNotReadBackKeepsLocalState(t *testing.T) {
	res := runNew(t, newOrg{fail: stopReadBack})
	exitNonZero(t, res.Result)
	if _, mi := firstCall(res, isMove); mi < 0 {
		t.Errorf("the state was not moved before the read-back")
	}
	mentionsFold(t, res.Result, "read")
	keptLocal(t, res.home)
}

// Requirement: A stopped run is picked up by running it again.

// Scenario: A run stopped after the apply is picked up
func TestRunStoppedAfterApplyIsPickedUp(t *testing.T) {
	stopped := runNew(t, newOrg{fail: stopMove})
	exitNonZero(t, stopped.Result)
	keptLocal(t, stopped.home)
	n := planNames(t, stopped)
	apply, _ := firstCall(stopped, isApply)
	pass := encryptionOf(t, apply).passphrase()

	// The objects that run created are now in the seed project.
	res := runNew(t, newOrg{home: stopped.home, found: fromMain, bucket: afterMove})
	exitZero(t, res.Result)
	noUnscriptedGcloud(t, res)
	plan, pi := firstCall(res, isPlan)
	if pi < 0 {
		t.Fatalf("no plan")
	}
	if hasArg(plan, "-target") || hasArg(plan, "-target-file") {
		t.Errorf("the plan isn't of the whole stage: %s", plan.Line())
	}
	if encryptionOf(t, plan).passphrase() != pass {
		t.Errorf("the plan doesn't read the kept local state with its passphrase")
	}
	if strings.Join(namesOf(t, plan).all(), " ") != strings.Join(n.all(), " ") {
		t.Errorf("the names changed: %v, were %v", namesOf(t, plan).all(), n.all())
	}
	if _, ai := firstCall(res, isApply); ai < pi {
		t.Errorf("no apply after the plan")
	}
	if _, mi := firstCall(res, isMove); mi < 0 {
		t.Errorf("the state was not moved")
	}
	wantSettings(t, res.Result, newSeed, n)
	goneLocal(t, res.home)
}

// Scenario: The preview of a stopped run shows what is left
func TestPreviewOfStoppedRunShowsWhatIsLeft(t *testing.T) {
	stopped := runNew(t, newOrg{fail: stopMove})
	exitNonZero(t, stopped.Result)
	keptLocal(t, stopped.home)
	statePath, passPath := localState(t, stopped.home)[0], passphrases(t, stopped.home)[0]
	state, pass := readFile(t, statePath), readFile(t, passPath)

	res := runNew(t, newOrg{home: stopped.home, preview: true, found: fromMain, bucket: notInBucket})
	noUnscriptedGcloud(t, res)
	plan, pi := firstCall(res, isPlan)
	if pi < 0 {
		t.Fatalf("no plan\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	if hasArg(plan, "-target") || hasArg(plan, "-target-file") {
		t.Errorf("the plan isn't of the whole stage: %s", plan.Line())
	}
	if encryptionOf(t, plan).passphrase() != strings.TrimSpace(pass) {
		t.Errorf("the plan doesn't read the kept local state with its passphrase")
	}
	mentions(t, res.Result, planMarker, "gs://"+orgState+"/0-org-setup/")
	mentionsFold(t, res.Result, "move")
	noApplyNoMove(t, res)
	changesNothing(t, res.Result)
	if readFile(t, statePath) != state || readFile(t, passPath) != pass {
		t.Errorf("the preview changed the kept local state or passphrase")
	}
}

// Scenario: A state already in the bucket is never overwritten
func TestStateInBucketIsNeverOverwritten(t *testing.T) {
	stopped := runNew(t, newOrg{fail: stopReadBack})
	exitNonZero(t, stopped.Result)
	keptLocal(t, stopped.home)
	n := planNames(t, stopped)
	key := n.stateKey(newSeed)

	res := runNew(t, newOrg{home: stopped.home, found: fromMain, bucket: alreadyInBucket})
	exitZero(t, res.Result)
	noUnscriptedGcloud(t, res)
	read := false
	for _, c := range callsOf(res, "tofu") {
		b := backendConfig(c)
		read = read || c.Is("tofu", "init") && b["bucket"] == orgState && b["prefix"] == "0-org-setup"
	}
	if !read {
		t.Errorf("the state was not read at gs://%s/0-org-setup/", orgState)
	}
	// Stage 0's state alone: the missing stages' states are started (A failed creation is
	// picked up).
	noApplyNoMoveIn(t, res, stage0Dir)
	readBack := false
	for _, c := range callsOf(res, "tofu") {
		if !c.Is("tofu", "state") {
			continue
		}
		e := encryptionOf(t, c)
		if !e.hasProvider("pbkdf2") && e.providerOf(e.statePrimary) == "gcp_kms" &&
			len(e.kmsBodies()) == 1 && strings.Contains(e.kmsBodies()[0], key) {
			readBack = true
		}
	}
	if !readBack {
		t.Errorf("the state in the bucket was not read with the state key alone")
	}
	goneLocal(t, res.home)
	wantSettings(t, res.Result, newSeed, n)
}

// Scenario: A finished run changes nothing
func TestFinishedRunChangesNothing(t *testing.T) {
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
			mentionsFold(t, res.Result, "set up")
			wantSettings(t, res.Result, newSeed, n)
			noTofu(t, res)
			changesNothing(t, res.Result)
			onlyReads(t, res)
		})
	}
}

// Scenario: A local state without its passphrase stops it
func TestLocalStateWithoutPassphraseStops(t *testing.T) {
	stopped := runNew(t, newOrg{fail: stopMove})
	exitNonZero(t, stopped.Result)
	keptLocal(t, stopped.home)
	for _, p := range passphrases(t, stopped.home) {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	res := runNew(t, newOrg{home: stopped.home, found: fromMain, bucket: notInBucket})
	exitNonZero(t, res.Result)
	mentionsFold(t, res.Result, "passphrase")
	noTofu(t, res)
	changesNothing(t, res.Result)
	if len(localState(t, res.home)) == 0 {
		t.Errorf("the local state is gone")
	}
}

// Requirement: The new-organization run prints the settings to commit.

// Scenario: The settings match what was created
func TestTheSettingsMatchWhatWasCreated(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	n := planNames(t, res)
	wantSettings(t, res.Result, newSeed, n)
	apply, _ := firstCall(res, isApply)
	if pass := encryptionOf(t, apply).passphrase(); pass == "" {
		t.Errorf("no passphrase given to the apply")
	} else if strings.Contains(output(res.Result), pass) {
		t.Errorf("the output holds the passphrase")
	}
	if strings.Contains(output(res.Result), accessToken) {
		t.Errorf("the output holds the access token")
	}
}

// Scenario: The committed settings are the ones the run prints
func TestTheCommittedSettingsAreTheOnesTheRunPrints(t *testing.T) {
	data, err := os.ReadFile("../../../config/gcp/bootstrap.env")
	if err != nil {
		t.Fatal(err)
	}
	committed := map[string]string{}
	var names []string
	for _, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		name, value, _ := strings.Cut(l, "=")
		names, committed[name] = append(names, name), value
	}
	var printed []string
	for _, v := range bootstrap.Variables(bootstrap.Settings{}, "", bootstrap.Names{}) {
		printed = append(printed, v[0])
	}
	if !slices.Equal(names, printed) {
		t.Fatalf("config/gcp/bootstrap.env sets %v, want %v", names, printed)
	}
	// The values that are made from others.
	if got, want := committed["WIF_PROVIDER"], "projects/"+committed["SEED_PROJECT_NUMBER"]+"/locations/global/workloadIdentityPools/github/providers/tackler"; got != want {
		t.Errorf("WIF_PROVIDER is %q, want %q", got, want)
	}
	if got, want := committed["KEYRING"], "projects/"+committed["SEED_PROJECT"]+"/locations/"; !strings.HasPrefix(got, want) {
		t.Errorf("KEYRING is %q, want one in the seed project (%s…)", got, want)
	}
}

// Requirement: The bootstrap program is tested without Google Cloud.

// Scenario: The bootstrap tests run without credentials
func TestNewOrgTestsRunWithoutCredentials(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	noUnscriptedGcloud(t, res)
	if len(callsOf(res, "tofu")) == 0 {
		t.Errorf("no call of the fake tofu from the served release")
	}
	for _, c := range res.Calls {
		if c.Program != "gcloud" && c.Program != "tofu" {
			t.Errorf("ran %s, not a fake: %s", c.Program, c.Line())
		}
	}
	for _, c := range callsOf(res, "gcloud") {
		for _, kv := range c.Env {
			k, _, _ := strings.Cut(kv, "=")
			if strings.HasPrefix(k, "GOOGLE_") || (strings.HasPrefix(k, "CLOUDSDK_") && k != "CLOUDSDK_CORE_PROJECT") {
				t.Errorf("a gcloud call got %s in its environment: %s", k, c.Line())
			}
		}
	}
	for _, d := range res.downloads {
		if d != releasePath(pinnedVersion(t)) {
			t.Errorf("downloaded %s from the stand-in release server", d)
		}
	}
}

// Requirement: The bootstrap program changes objects only through stage code.

// Scenario: The new-organization run changes objects only through stage 0's code
func TestNewOrgRunChangesObjectsOnlyThroughStage0(t *testing.T) {
	res := runNew(t, newOrg{})
	exitZero(t, res.Result)
	noUnscriptedGcloud(t, res)
	onlyReads(t, res)
	for _, c := range res.Calls {
		if c.Refused || strings.Contains(c.Line(), "set-iam-policy") {
			t.Errorf("a call sets a whole access policy: %s", c.Line())
		}
	}
	if _, ai := firstCall(res, isApply); ai < 0 {
		t.Errorf("stage 0 was not applied")
	}
}
