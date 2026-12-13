package gcpbootstrap_test

// Behaviour tests of the cut-over, one per scenario of the change cutover-takes-over-main
// (openspec/specs/cutover/spec.md). The fixture is in cutover_fixture_test.go.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// Requirement: The cut-over needs its settings and the pinned OpenTofu.

// Scenario: Missing settings stop it before any call
func TestCutoverMissingSettingsStopBeforeAnyCall(t *testing.T) {
	res := runCutover(t, cutoverOrg{unset: []string{"ORG", "OWNER_ID"}})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "ORG", "OWNER_ID")
	noCalls(t, res)
	noDownload(t, res)
}

// Scenario: A release that doesn't match its pin stops it
func TestCutoverReleaseNotMatchingItsPinStops(t *testing.T) {
	res := runCutover(t, cutoverOrg{pin: sha([]byte("another release"))})
	exitNonZero(t, res.Result)
	mentionsFold(t, res.Result, "doesn't match its pinned SHA-256")
	if len(res.downloads) == 0 {
		t.Errorf("downloaded nothing; want the pinned release downloaded and checked")
	}
	noTofu(t, res)
}

// Requirement: Missing keys or accounts stop it.

// keysWithout are the fixture's keys without those labelled with roles.
func keysWithout(roles ...string) []struct{ name, role string } {
	var out []struct{ name, role string }
	for _, k := range allKeys() {
		if !slices.Contains(roles, k.role) {
			out = append(out, k)
		}
	}
	return out
}

// stoppedChangingNothing checks that a stopped run changed nothing: only gcloud reads, no
// OpenTofu call that applies, moves or writes a state.
func stoppedChangingNothing(t *testing.T, res newRun) {
	t.Helper()
	exitNonZero(t, res.Result)
	onlyReads(t, res)
	noApplyNoMove(t, res)
	for _, c := range callsOf(res, "tofu") {
		for _, w := range []string{"import", "state mv", "state rm"} {
			if c.Is("tofu", strings.Fields(w)...) {
				t.Errorf("changed a state: %s", c.Line())
			}
		}
	}
}

// Scenario: A missing key stops it
func TestCutoverMissingKeyStops(t *testing.T) {
	res := runCutover(t, cutoverOrg{keys: keysWithout("state-2-workloads", "app-labels")})
	stoppedChangingNothing(t, res)
	mentions(t, res.Result, "tackler-role=state-2-workloads", "tackler-role=app-labels")
}

// Scenario: A key found twice stops it
func TestCutoverKeyFoundTwiceStops(t *testing.T) {
	keys := append(allKeys(), struct{ name, role string }{"t49-stres2", "state-1-resman"})
	res := runCutover(t, cutoverOrg{keys: keys})
	stoppedChangingNothing(t, res)
	mentions(t, res.Result, cutoverKeys["state-1-resman"], "t49-stres2")
}

// Scenario: A missing bootstrap account stops it
func TestCutoverMissingBootstrapAccountStops(t *testing.T) {
	rw := "tackler-bootstrap-rw@" + seed + ".iam.gserviceaccount.com"
	var accounts []string
	for _, a := range allAccounts() {
		if a != rw {
			accounts = append(accounts, a)
		}
	}
	res := runCutover(t, cutoverOrg{accounts: accounts})
	stoppedChangingNothing(t, res)
	mentions(t, res.Result, "tackler-bootstrap-rw")
}

// Scenario: Other missing accounts are left for the first Apply
func TestCutoverOtherMissingAccountsAreLeftForFirstApply(t *testing.T) {
	const addr = `google_service_account.tackler["resman-ro"]`
	resmanRO := "tackler-resman-ro@" + seed + ".iam.gserviceaccount.com"
	var accounts []string
	for _, a := range allAccounts() {
		if a != resmanRO {
			accounts = append(accounts, a)
		}
	}
	// Stage 0's rehearsal plan creates the account, which main's state doesn't hold.
	plan := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: addr,
		Actions: []string{"create"},
		After:   map[string]any{"project": seed, "account_id": "tackler-resman-ro"},
	}}}
	res := runCutover(t, cutoverOrg{preview: true, accounts: accounts, first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json").In("0-bootstrap"),
	}})
	exitZero(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	if !hasLineWith(section, addr, "creates") {
		t.Errorf("under the heading of 0-bootstrap, no line saying the first Apply creates %s\nstdout:\n%s\nstderr:\n%s", addr, res.Stdout, res.Stderr)
	}
	if strings.Contains(section, addr+" =") {
		t.Errorf("listed %s as imported\nstdout:\n%s", addr, res.Stdout)
	}
}

// Requirement: A state that can't be taken over safely stops it.

// Scenario: A bucket without versions stops it
func TestCutoverBucketWithoutVersionsStops(t *testing.T) {
	off := fakecli.Prefix(fakecli.Answer{Stdout: "\n"}, "gcloud", "storage", "buckets", "describe")
	res := runCutover(t, cutoverOrg{first: []fakecli.Rule{off}})
	stoppedChangingNothing(t, res)
	mentionsFold(t, res.Result, "main's states could not be kept")
}

// Scenario: A locked state stops it
func TestCutoverLockedStateStops(t *testing.T) {
	lock := fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "1-resman/default.tflock"}` + "\n"},
		"gcloud", "storage", "objects", "describe", lockObject("1-resman"))
	res := runCutover(t, cutoverOrg{first: []fakecli.Rule{lock}})
	stoppedChangingNothing(t, res)
	mentions(t, res.Result, "1-resman", "default.tflock")
}

// Scenario: An unreadable state stops it
func TestCutoverUnreadableStateStops(t *testing.T) {
	// The fake tofu reads a stage's state in a working directory named after the stage.
	unreadable := fakecli.Prefix(fakecli.Answer{
		Stderr: "Error: decrypting the state: no method could decrypt it (unreadable)\n",
		Exit:   1,
	}, "tofu").In("0-bootstrap")
	res := runCutover(t, cutoverOrg{first: []fakecli.Rule{unreadable}})
	stoppedChangingNothing(t, res)
	mentions(t, res.Result, "0-bootstrap")
	if len(callsOf(res, "tofu")) == 0 {
		t.Errorf("no tofu call: the state was not read")
	}
}

// Requirement: Live objects in no state are imported.

// Scenario: An object that isn't live is left for the first Apply
func TestCutoverObjectNotLiveIsLeftForFirstApply(t *testing.T) {
	const addr = "google_project_iam_custom_role.key_lister"
	// Stage 0's rehearsal plan creates the custom role; the live read doesn't find it.
	plan := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: addr,
		Actions: []string{"create"},
		After:   map[string]any{"project": seed, "role_id": "tacklerKeyLister"},
	}}}
	rules := []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json").In("0-bootstrap"),
		fakecli.Prefix(notFoundAnswer("projects/"+seed+"/roles/tacklerKeyLister"), "gcloud", "iam", "roles", "describe", "tacklerKeyLister"),
	}
	res := runCutover(t, cutoverOrg{preview: true, first: rules})
	exitZero(t, res.Result)

	created := false
	for _, l := range strings.Split(output(res.Result), "\n") {
		if strings.Contains(l, addr+" =") {
			t.Errorf("listed %s as imported: %q", addr, l)
		}
		if strings.Contains(l, addr) && strings.Contains(strings.ToLower(l), "creat") {
			created = true
		}
	}
	if !created {
		t.Errorf("doesn't list %s among the objects stage 0's first Apply will create\nstdout:\n%s\nstderr:\n%s", addr, res.Stdout, res.Stderr)
	}
	mentions(t, res.Result, "0-bootstrap")
	// The rehearsal is what a run writes (design.md Decision 2): no import of it there.
	for _, c := range callsOf(res, "tofu") {
		if c.Is("tofu", "import") && slices.Contains(c.Args, addr) {
			t.Errorf("imported an object that isn't live: %s", c.Line())
		}
	}
}

// Scenario: An object that isn't live is left for the first Apply
func TestCutoverNewObjectsOfStage0AreLeftForFirstApply(t *testing.T) {
	object := "gs://" + bucket + "/outputs/0-bootstrap.json"
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: "terraform_data.config", Actions: []string{"create"}, After: map[string]any{}},
		{Address: "google_storage_bucket_object.handed_on", Actions: []string{"create"},
			After: map[string]any{"bucket": bucket, "name": "outputs/0-bootstrap.json"}},
	}}
	res := runCutover(t, cutoverOrg{preview: true, first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json").In("0-bootstrap"),
		fakecli.Prefix(notFoundAnswer(object), "gcloud", "storage", "objects", "describe", object),
	}})
	exitZero(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for _, addr := range []string{"terraform_data.config", "google_storage_bucket_object.handed_on"} {
		if !hasLineWith(section, addr, "creates") || strings.Contains(section, addr+" =") {
			t.Errorf("under the heading of 0-bootstrap, no line saying the first Apply creates %s, or listed as imported\nstdout:\n%s\nstderr:\n%s", addr, res.Stdout, res.Stderr)
		}
	}
}

// Scenario: A program-made object outside main's state is imported
func TestCutoverCreateOfATypeItCantLookUpStops(t *testing.T) {
	const addr = `google_kms_crypto_key_version.extra`
	plan := tofuplan.Plan{Changes: []tofuplan.Change{{Address: addr, Actions: []string{"create"}, After: map[string]any{}}}}
	for _, preview := range []bool{true, false} {
		t.Run(fmt.Sprintf("PLAN=1 %v", preview), func(t *testing.T) {
			res := runCutover(t, cutoverOrg{preview: preview, first: []fakecli.Rule{
				fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json").In("0-bootstrap"),
			}})
			stoppedAfterRehearsal(t, res)
			mentions(t, res.Result, addr)
		})
	}
}

// stoppedAfterRehearsal checks that a run stopped at or after the rehearsal changed nothing: only
// gcloud reads, no write to the state bucket, no apply but the rehearsal's refresh, and no copy of
// a state left behind (the rehearsal moves entries in its own local copy only).
func stoppedAfterRehearsal(t *testing.T, res newRun) {
	t.Helper()
	exitNonZero(t, res.Result)
	onlyReads(t, res)
	for _, c := range bucketWrites(res) {
		t.Errorf("wrote to the state bucket: %s", c.Line())
	}
	for _, c := range callsOf(res, "tofu") {
		if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") {
			t.Errorf("applied a change: %s", c.Line())
		}
	}
	for _, dir := range []string{res.home, res.Dir} {
		if p := stateCopies(t, dir); len(p) > 0 {
			t.Errorf("left a copy of a state behind: %v", p)
		}
	}
}

// Requirement: A replacement or destroy other than a grant stops it.

// Scenario: A planned replacement of a kept object stops it
func TestCutoverPlannedReplacementOfKeptObjectStops(t *testing.T) {
	const addr = `google_kms_crypto_key.state["resman"]`
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: addr, Actions: []string{"delete", "create"}, Before: map[string]any{}, After: map[string]any{}},
		{Address: `google_storage_bucket_iam_member.state["resman-rw"]`, Actions: []string{"delete", "create"}, Before: map[string]any{}, After: map[string]any{}},
	}}
	for _, preview := range []bool{true, false} {
		t.Run(fmt.Sprintf("PLAN=1 %v", preview), func(t *testing.T) {
			res := runCutover(t, cutoverOrg{preview: preview, first: []fakecli.Rule{
				fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json").In("0-bootstrap"),
			}})
			stoppedAfterRehearsal(t, res)
			if !strings.Contains(res.Stderr, addr) {
				t.Errorf("doesn't name %s\nstderr:\n%s", addr, res.Stderr)
			}
			if strings.Contains(res.Stderr, `google_storage_bucket_iam_member.state["resman-rw"]`) {
				t.Errorf("names a grant's replacement among the reasons to stop\nstderr:\n%s", res.Stderr)
			}
		})
	}
}

// Scenario: A plan that fails stops it
func TestCutoverPlanThatFailsStops(t *testing.T) {
	const tofuError = "Error: Instance cannot be destroyed: google_folder.units has lifecycle.prevent_destroy set"
	for _, preview := range []bool{true, false} {
		t.Run(fmt.Sprintf("PLAN=1 %v", preview), func(t *testing.T) {
			res := runCutover(t, cutoverOrg{preview: preview, first: []fakecli.Rule{
				fakecli.Prefix(fakecli.Answer{Stderr: tofuError + "\n", Exit: 1}, "tofu", "plan").In("0-bootstrap"),
			}})
			stoppedAfterRehearsal(t, res)
			mentions(t, res.Result, "0-bootstrap", tofuError)
		})
	}
}

// Requirement: A run makes exactly the previewed changes.

// Scenario: A run without a preview stops
func TestCutoverRunWithoutPreviewStops(t *testing.T) {
	// A fresh HOME: no preview of this seed project was made.
	res := runCutover(t, cutoverOrg{})
	exitNonZero(t, res.Result)
	// Changes nothing, as the preview (Scenario "The preview changes nothing"): the rehearsal
	// on the run's own copies of the states (design.md Decision 2) may still happen.
	changesNothing(t, res.Result)
	for _, c := range res.Calls {
		if c.Program == "gcloud" && (c.Refused || isChanging(c)) {
			t.Errorf("a gcloud call that changes something: %s", c.Line())
		}
		if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") {
			t.Errorf("applied a change: %s", c.Line())
		}
	}
	for _, c := range bucketWrites(res) {
		t.Errorf("wrote to the state bucket: %s", c.Line())
	}
	for _, dir := range []string{res.home, res.Dir} {
		if p := stateCopies(t, dir); len(p) > 0 {
			t.Errorf("left a copy of a state behind: %v", p)
		}
	}
	if !strings.Contains(res.Stderr, "PLAN=1") {
		t.Errorf("doesn't say to run it with PLAN=1 first\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	if strings.Contains(strings.ToLower(output(res.Result)), "taken over") {
		t.Errorf("says the states are taken over after stopping\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// Requirement: The cut-over takes main's states over.

// Scenario: Main's states end in the rebuild's layout
func TestCutoverRunWritesEachStateWithPlansEncryption(t *testing.T) {
	home := t.TempDir()
	exitZero(t, runCutover(t, cutoverOrg{home: home, preview: true}).Result)
	res := runCutover(t, cutoverOrg{home: home})
	exitZero(t, res.Result)
	for _, stage := range []string{"0-bootstrap", "1-resman", "2-workloads"} {
		object := stateObject(stage)
		data, ok := res.objects[object]
		if !ok {
			t.Errorf("%s was not written\nstdout:\n%s\nstderr:\n%s", object, res.Stdout, res.Stderr)
			continue
		}
		var s standInState
		if err := json.Unmarshal([]byte(data), &s); err != nil || s.EncryptedData == "" {
			t.Errorf("%s is not a state OpenTofu wrote: %q", object, data)
			continue
		}
		key := "projects/" + seed + "/locations/" + location + "/keyRings/" + ring + "/cryptoKeys/" + cutoverKeys["state-"+stage]
		planEncryption(t, object, parseEncryption(s.Encryption), key)
	}
}
