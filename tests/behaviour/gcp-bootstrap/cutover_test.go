package gcpbootstrap_test

// Behaviour tests of the cut-over, one per scenario of the change cutover-takes-over-main
// (openspec/specs/cutover/spec.md). The fixture is in cutover_fixture_test.go.

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// Requirement: The cut-over needs its settings and the pinned OpenTofu.

// Scenario: Missing settings stop it before any call
func TestCutoverMissingSettingsStopBeforeAnyCall(t *testing.T) {
	res := runCutover(t, cutoverOrg{unset: []string{"ORG", "OWNER_ID", "ALERT_EMAIL"}})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "ORG", "OWNER_ID", "ALERT_EMAIL")
	noCalls(t, res)
	noDownload(t, res)
}

// Scenario: The alert address reaches stage 0 and is never printed
func TestCutoverGivesStage0TheAlertAddressAndNeverPrintsIt(t *testing.T) {
	for name, runIt := range map[string]func(*testing.T, cutoverOrg) newRun{
		"PLAN=1": func(t *testing.T, r cutoverOrg) newRun { r.preview = true; return runCutover(t, r) },
		"run":    runAfterPreview,
	} {
		t.Run(name, func(t *testing.T) {
			res := runIt(t, cutoverOrg{})
			exitZero(t, res.Result)
			for _, step := range []struct {
				name string
				is   func(fakecli.Call) bool
			}{
				{"refresh", func(c fakecli.Call) bool { return c.Is("tofu", "apply") && hasArg(c, "-refresh-only") }},
				{"plan", func(c fakecli.Call) bool { return c.Is("tofu", "plan") }},
			} {
				given := false
				for _, c := range res.Calls {
					if !step.is(c) {
						continue
					}
					if v, _ := c.Getenv("TF_VAR_alert_email"); v != alertEmail {
						t.Errorf("stage 0's rehearsed %s is given alert_email %q, not ALERT_EMAIL: %s", step.name, v, c.Line())
					}
					given = true
				}
				if !given {
					t.Errorf("no rehearsed %s of stage 0", step.name)
				}
			}
			if strings.Contains(output(res.Result), alertEmail) {
				t.Errorf("prints the alert address\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
			}
		})
	}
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

// Scenario: An object that isn't live is left for the first Apply
func TestCutoverBaselineNotLiveIsLeftForFirstApply(t *testing.T) {
	// No logs project (by label, nor main's in folder foundation, which isn't live either), and
	// no policy set on the organization: all of them are created by the first Apply.
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: `google_folder.foundation`, Actions: []string{"create"}, After: map[string]any{"display_name": "foundation"}},
		{Address: `random_string.logs`, Actions: []string{"create"}, After: map[string]any{"length": 6}},
		{Address: `google_project.logs`, Actions: []string{"create"}, After: map[string]any{"name": "t49-logs"}},
		{Address: `google_project_service.logs["logging.googleapis.com"]`, Actions: []string{"create"}, After: map[string]any{"service": "logging.googleapis.com"}},
		{Address: `google_logging_project_bucket_config.audit`, Actions: []string{"create"}, After: map[string]any{"bucket_id": "audit-logs", "location": location}},
		{Address: `google_project_iam_member.audit_sink`, Actions: []string{"create"}, After: map[string]any{"role": "roles/logging.bucketWriter"}},
		{Address: `google_bigquery_dataset.billing`, Actions: []string{"create"}, After: map[string]any{"dataset_id": "billing_export"}},
		{Address: `google_logging_organization_sink.audit`, Actions: []string{"create"}, After: map[string]any{"name": "audit-logs"}},
		{Address: `google_org_policy_policy.boolean["compute.requireOsLogin"]`, Actions: []string{"create"},
			After: map[string]any{"name": "organizations/" + orgID + "/policies/compute.requireOsLogin"}},
		{Address: `google_essential_contacts_contact.org["alerts"]`, Actions: []string{"create"}, After: map[string]any{"language_tag": "en"}},
	}}
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	res := runCutover(t, cutoverOrg{preview: true, first: []fakecli.Rule{
		fakecli.Prefix(ok(plan.JSON()), "tofu", "show", "-json").In("0-bootstrap"),
		fakecli.Prefix(ok(""), "gcloud", "resource-manager", "folders", "list"),
		fakecli.Prefix(ok(""), "gcloud", "projects", "list"),
		fakecli.Prefix(notFoundAnswer("sink audit-logs"), "gcloud", "logging", "sinks", "describe", "audit-logs"),
		fakecli.Prefix(ok("organizations/"+orgID+"/policies/iam.disableServiceAccountKeyCreation\n"), "gcloud", "org-policies", "list"),
		fakecli.Prefix(ok("[]\n"), "gcloud", "essential-contacts", "list"),
	}})
	exitZero(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for _, c := range plan.Changes {
		if !hasLineWith(section, c.Address, "creates") || strings.Contains(section, c.Address+" =") {
			t.Errorf("under the heading of 0-bootstrap, no line saying the first Apply creates %s, or listed as imported\nstdout:\n%s\nstderr:\n%s", c.Address, res.Stdout, res.Stderr)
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
	stoppedBeforeWriting(t, res)
	if !strings.Contains(res.Stderr, "PLAN=1") {
		t.Errorf("doesn't say to run it with PLAN=1 first\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// stoppedBeforeWriting checks that a run without PLAN=1 stopped changing nothing, as the
// preview (Scenario "The preview changes nothing"): the rehearsal on the run's own copies of
// the states (design.md Decision 2) may still happen, but nothing is written to the bucket, no
// copy of a state is left behind, and it doesn't say the states are taken over.
func stoppedBeforeWriting(t *testing.T, res newRun) {
	t.Helper()
	exitNonZero(t, res.Result)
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
	if strings.Contains(strings.ToLower(output(res.Result)), "taken over") {
		t.Errorf("says the states are taken over after stopping\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// Requirement: The cut-over takes main's states over.

// Scenario: Main's states end in the rebuild's layout
func TestCutoverRunWritesEachStateWithPlansEncryption(t *testing.T) {
	res := runAfterPreview(t, cutoverOrg{})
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

// Scenario: A state changed since the preview stops it
func TestCutoverStateChangedSincePreviewStops(t *testing.T) {
	home := t.TempDir()
	preview := runCutover(t, cutoverOrg{home: home, preview: true})
	exitZero(t, preview.Result)
	// 0-bootstrap/default.tfstate has been written since the preview: a newer generation than
	// the fixture's 1700000000000001, which the preview read.
	changed := fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "0-bootstrap/default.tfstate", "generation": "1700000000000099"}` + "\n"},
		"gcloud", "storage", "objects", "describe", stateObject("0-bootstrap"))
	res := runCutover(t, cutoverOrg{home: home, first: []fakecli.Rule{changed}})
	stoppedBeforeWriting(t, res)
	if !strings.Contains(res.Stderr, "0-bootstrap") {
		t.Errorf("doesn't name 0-bootstrap, whose state changed since the preview\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	if !strings.Contains(res.Stderr, "PLAN=1") {
		t.Errorf("doesn't say to preview again with PLAN=1\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// Scenario: Changes that differ from the preview stop it
func TestCutoverChangesThatDifferFromThePreviewStop(t *testing.T) {
	const addr = "google_project_iam_custom_role.key_lister"
	// Stage 0's rehearsal plan creates the custom role, which wasn't live at the preview.
	plan := tofuplan.Plan{Changes: []tofuplan.Change{{
		Address: addr,
		Actions: []string{"create"},
		After:   map[string]any{"project": seed, "role_id": "tacklerKeyLister"},
	}}}
	shown := fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json").In("0-bootstrap")
	home := t.TempDir()
	preview := runCutover(t, cutoverOrg{home: home, preview: true, first: []fakecli.Rule{shown,
		fakecli.Prefix(notFoundAnswer("projects/"+seed+"/roles/tacklerKeyLister"), "gcloud", "iam", "roles", "describe", "tacklerKeyLister"),
	}})
	exitZero(t, preview.Result)
	// It exists now: the run would import it, where the preview showed it created.
	res := runCutover(t, cutoverOrg{home: home, first: []fakecli.Rule{shown,
		fakecli.Prefix(fakecli.Answer{Stdout: "projects/" + seed + "/roles/tacklerKeyLister\n"}, "gcloud", "iam", "roles", "describe", "tacklerKeyLister"),
	}})
	stoppedBeforeWriting(t, res)
	if !strings.Contains(res.Stderr, "differ from the preview") {
		t.Errorf("doesn't say the changes differ from the preview\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// Right before writing a stage's state, the run reads its generation again and stops when it
// moved since the run read it (design.md Decision 4): naming the stage, writing nothing further.
//
// Scenario: A state changed since the preview stops it
func TestCutoverStateChangedBeforeItsWriteStops(t *testing.T) {
	home := t.TempDir()
	preview := runCutover(t, cutoverOrg{home: home, preview: true})
	exitZero(t, preview.Result)
	res := runCutover(t, cutoverOrg{home: home, movedAfterRead: "1-resman"})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "1-resman", "PLAN=1")
	for _, stage := range []string{"1-resman", "2-workloads"} {
		if w := stateWrite(res, stage); w >= 0 {
			t.Errorf("wrote %s after its generation moved: %s", stateObject(stage), res.Calls[w].Line())
		}
	}
	if strings.Contains(output(res.Result), "taken over") {
		t.Errorf("says the states are taken over\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// runAfterPreview runs the cut-over's preview and then a run without PLAN=1 in the same HOME,
// as the operator does; the preview must succeed. It returns the run.
func runAfterPreview(t *testing.T, r cutoverOrg) newRun {
	t.Helper()
	if r.home == "" {
		r.home = t.TempDir()
	}
	r.preview = true
	preview := runCutover(t, r)
	exitZero(t, preview.Result)
	r.preview = false
	return runCutover(t, r)
}

// stateWrite is the index in res.Calls of the first call that writes stage's state object in
// the bucket (one of bucketWrites: a gcloud storage call naming the object, or a tofu call in a
// directory initialised with the bucket at the stage's prefix), or -1.
func stateWrite(res newRun, stage string) int {
	prefix := map[string]string{}
	for _, c := range res.Calls {
		if c.Is("tofu", "init") && hasArg(c, "-backend-config=bucket") {
			if p, ok := argValue(c, "-backend-config=prefix"); ok {
				prefix[c.Dir] = p
			}
		}
	}
	writes := bucketWrites(res)
	for i, c := range res.Calls {
		if !slices.ContainsFunc(writes, func(w fakecli.Call) bool { return slices.Equal(w.Args, c.Args) && w.Dir == c.Dir }) {
			continue
		}
		if c.Program == "gcloud" && slices.Contains(c.Args, stateObject(stage)) {
			return i
		}
		if c.Program == "tofu" && prefix[c.Dir] == stage {
			return i
		}
	}
	return -1
}

// A write between the run's last read of a state's generation and its copy is not written
// over: the copy only succeeds at the generation read (none for a missing state).
//
// Scenario: A state changed since the preview stops it
func TestCutoverStateWrittenRightBeforeItsCopyIsNotWrittenOver(t *testing.T) {
	for _, stage := range []string{"0-bootstrap", "2-workloads"} {
		t.Run(stage, func(t *testing.T) {
			res := runAfterPreview(t, cutoverOrg{writtenBeforeCopy: stage})
			exitNonZero(t, res.Result)
			mentions(t, res.Result, stage, "changed since the preview")
			if _, ok := res.objects[stateObject(stage)]; ok {
				t.Errorf("wrote over %s, written by someone else right before the copy", stateObject(stage))
			}
			if strings.Contains(output(res.Result), "states are taken over") {
				t.Errorf("says the states are taken over\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
			}
		})
	}
}

// Scenario: Entries the rebuild keys differently are moved
func TestCutoverMovesEntriesTheRebuildKeysDifferently(t *testing.T) {
	res := runAfterPreview(t, cutoverOrg{})
	exitZero(t, res.Result)
	for _, c := range bucketWrites(res) {
		if c.Is("tofu", "state", "mv") {
			t.Errorf("moved an entry in main's state in the bucket, not in a copy: %s", c.Line())
		}
	}
	for stage, moves := range map[string][][2]string{
		"0-bootstrap": {
			{`google_kms_crypto_key_iam_member.app_sign["labels apply"]`, `google_kms_crypto_key_iam_member.app_sign["labels"]`},
			{`google_secret_manager_secret_iam_member.gandi["gandi-write apply"]`, `google_secret_manager_secret_iam_member.gandi["gandi-write"]`},
		},
		"1-resman": {
			{`google_folder_iam_member.workloads["weave rw roles/resourcemanager.projectCreator"]`, `google_folder_iam_member.unit["weave roles/resourcemanager.projectCreator"]`},
		},
	} {
		write := stateWrite(res, stage)
		if write < 0 {
			t.Errorf("the state of %s was not written to %s\nstderr:\n%s", stage, stateObject(stage), res.Stderr)
			continue
		}
		for _, m := range moves {
			// The written state is the copy the entries were moved in: the last move that
			// names either address before the write takes main's address to the rebuild's.
			last := fakecli.Call{}
			for _, c := range res.Calls[:write] {
				if c.Is("tofu", "state", "mv") && (slices.Contains(c.Args, m[0]) || slices.Contains(c.Args, m[1])) {
					last = c
				}
			}
			if !slices.Equal(last.Args, []string{"state", "mv", m[0], m[1]}) {
				t.Errorf("the state of %s written holds %s, not %s: the last move of it before the write is %q", stage, m[0], m[1], last.Line())
			}
		}
	}
}

// Requirement: Live objects in no state are imported.

// Scenario: A program-made object outside main's state is imported
func TestCutoverProgramMadeObjectIsImported(t *testing.T) {
	r, imports := programMadeImports()
	importedNeitherCreatedNorChanged(t, runAfterPreview(t, r), imports)
}

// importedNeitherCreatedNorChanged checks that the state of 0-bootstrap res wrote holds each of
// imports (address: ID), imported into a copy with that ID, and that no call created or
// changed any of them.
func importedNeitherCreatedNorChanged(t *testing.T, res newRun, imports map[string]string) {
	t.Helper()
	exitZero(t, res.Result)
	write := stateWrite(res, "0-bootstrap")
	if write < 0 {
		t.Fatalf("the state of 0-bootstrap was not written to %s\nstderr:\n%s", stateObject("0-bootstrap"), res.Stderr)
	}
	for _, c := range bucketWrites(res) {
		if c.Is("tofu", "import") {
			t.Errorf("imported into main's state in the bucket, not into a copy: %s", c.Line())
		}
	}
	for address, id := range imports {
		// The written state is the copy the object was imported into: an import of it with its
		// ID before the write, and a pull of that copy after the import and before the write.
		imported := -1
		for i, c := range res.Calls[:write] {
			if c.Is("tofu", "import") && slices.Contains(c.Args, address) {
				if c.Args[len(c.Args)-2] != address || c.Args[len(c.Args)-1] != id {
					t.Errorf("imported %s, not as %s = %s", c.Line(), address, id)
				}
				imported = i
			}
		}
		if imported < 0 {
			t.Errorf("the state of 0-bootstrap written doesn't hold %s: no import of it before the write", address)
			continue
		}
		pulled := slices.ContainsFunc(res.Calls[imported:write], func(c fakecli.Call) bool {
			return c.Is("tofu", "state", "pull") && c.Dir == res.Calls[imported].Dir
		})
		if !pulled {
			t.Errorf("the state of 0-bootstrap written is not the copy %s was imported into: no state pull of it after the import", address)
		}
		for _, c := range res.Calls {
			if c.Program == "tofu" && slices.Contains(c.Args, address) && !c.Is("tofu", "import") {
				t.Errorf("a call names %s, which is imported, neither created nor changed: %s", address, c.Line())
			}
		}
	}
	for _, c := range res.Calls {
		if c.Program == "gcloud" && (c.Refused || isChanging(c)) {
			t.Errorf("a gcloud call that changes something: %s", c.Line())
		}
		if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") && filepath.Base(c.Dir) == "0-bootstrap" {
			t.Errorf("applied a change to 0-bootstrap: %s", c.Line())
		}
	}
}

// Scenario: A baseline object outside main's state is imported
func TestCutoverBaselineObjectIsImported(t *testing.T) {
	const foundation, logs = "300000000001", "t49-ab12cd"
	var held []string
	for _, a := range mainStates["0-bootstrap"] {
		if a != `google_folder.foundation` && a != `google_project.logs` {
			held = append(held, a)
		}
	}
	// What OpenTofu plans for stage 0 when main's state holds neither: the folder, the project
	// and its random suffix created, the project's ID unknown until the suffix is made.
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: `google_folder.foundation`, Actions: []string{"create"},
			After: map[string]any{"display_name": "foundation", "parent": "organizations/" + orgID}},
		{Address: `random_string.logs`, Actions: []string{"create"},
			After: map[string]any{"length": 6, "upper": false, "special": false, "lower": true, "numeric": true}},
		{Address: `google_project.logs`, Actions: []string{"create"},
			After: map[string]any{"name": "t49-logs", "billing_account": billing,
				"labels": map[string]any{"tackler-role": "audit-logs", "integrity-tier": "control", "data-class": "confidential"}}},
	}}
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	r := cutoverOrg{
		states: map[string][]string{"0-bootstrap": held, "1-resman": mainStates["1-resman"]},
		first: []fakecli.Rule{
			fakecli.Prefix(ok(plan.JSON()), "tofu", "show", "-json"),
			fakecli.Prefix(ok("folders/"+foundation+"\n"), "gcloud", "resource-manager", "folders", "list",
				"--organization="+orgID, "--filter=displayName=foundation"),
			fakecli.Prefix(ok(logs+"\n"), "gcloud", "projects", "list"),
		},
	}
	// The rehearsal's copy after the imports: random 3.9.1 imports the string with upper and
	// special true, which stage 0's code sets false, forcing a new string and project ID.
	r.first = append(r.first, fakecli.Prefix(ok(`{"version": 4, "serial": 3, "lineage": "rehearsal-lineage", "resources": [
  {"mode": "managed", "type": "random_string", "name": "logs", "provider": "provider[\"registry.opentofu.org/hashicorp/random\"]",
   "instances": [{"schema_version": 2, "attributes": {"id": "ab12cd", "result": "ab12cd", "length": 6, "upper": true, "special": true, "lower": true, "numeric": true}}]}
]}`+"\n"), "tofu", "state", "pull").In("code/tofu/0-bootstrap"))
	res := runAfterPreview(t, r)
	importedNeitherCreatedNorChanged(t, res, map[string]string{
		`google_folder.foundation`: "folders/" + foundation,
		`google_project.logs`:      "projects/" + logs,
		`random_string.logs`:       "ab12cd",
	})
	// Its first Plan neither makes a new string nor so replaces the project: the string holds
	// the settings stage 0's code gives it.
	if state, ok := pushedState(t, res, "0-bootstrap"); ok {
		a := state[`random_string.logs`]
		if a["result"] != "ab12cd" || a["upper"] != false || a["special"] != false {
			t.Errorf("stage 0's state holds random_string.logs as %v, want result ab12cd with upper and special false", a)
		}
	}
}

// Scenario: A logs project whose ID stage 0 can't hold stops it
func TestCutoverLogsProjectIDStage0CantHoldStops(t *testing.T) {
	// random_string.logs can't hold "logs-2024": stage 0's first Plan would replace the project.
	const logs = "logs-2024"
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: `random_string.logs`, Actions: []string{"create"},
			After: map[string]any{"length": 6, "upper": false, "special": false, "lower": true, "numeric": true}},
		{Address: `google_project.logs`, Actions: []string{"create"}, After: map[string]any{"name": "t49-logs"}},
	}}
	ok := func(out string) fakecli.Answer { return fakecli.Answer{Stdout: out} }
	for _, preview := range []bool{true, false} {
		t.Run(fmt.Sprintf("PLAN=1 %v", preview), func(t *testing.T) {
			res := runCutover(t, cutoverOrg{preview: preview, first: []fakecli.Rule{
				fakecli.Prefix(ok(plan.JSON()), "tofu", "show", "-json").In("0-bootstrap"),
				fakecli.Prefix(ok(logs+"\n"), "gcloud", "projects", "list"),
			}})
			stoppedAfterRehearsal(t, res)
			mentions(t, res.Result, logs)
		})
	}
}

// billingDatasetRun is a cut-over whose stage 0 rehearsed plan creates the billing dataset, in a logs project
// found live by its label (bq answers the dataset's lookup).
func billingDatasetRun(preview bool, bq fakecli.Answer) cutoverOrg {
	const logs = "t49-ab12cd"
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: `google_bigquery_dataset.billing`, Actions: []string{"create"}, After: map[string]any{"dataset_id": "billing_export", "location": "EU"}},
	}}
	return cutoverOrg{preview: preview, first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json").In("0-bootstrap"),
		fakecli.Prefix(fakecli.Answer{Stdout: logs + "\n"}, "gcloud", "projects", "list", "--filter=labels.tackler-role=audit-logs"),
		fakecli.Prefix(bq, "bq", "show", "--format=prettyjson", logs+":billing_export"),
	}}
}

// Scenario: An object that isn't live is left for the first Apply
func TestCutoverBillingDatasetNotLiveIsLeftForFirstApply(t *testing.T) {
	// bq says so on its standard output, with a non-zero exit.
	res := runCutover(t, billingDatasetRun(true, fakecli.Answer{
		Stdout: "BigQuery error in show operation: Not found: Dataset t49-ab12cd:billing_export\n", Exit: 2}))
	exitZero(t, res.Result)
	changesNothing(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	if !hasLineWith(section, `google_bigquery_dataset.billing`, "creates") {
		t.Errorf("under the heading of 0-bootstrap, no line saying the first Apply creates the billing dataset\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// Scenario: A live lookup that fails stops it
func TestCutoverBillingDatasetLookupThatFailsStops(t *testing.T) {
	for _, preview := range []bool{true, false} {
		t.Run(fmt.Sprintf("PLAN=1 %v", preview), func(t *testing.T) {
			res := runCutover(t, billingDatasetRun(preview, fakecli.Answer{
				Stdout: "BigQuery error in show operation: Access Denied: Dataset t49-ab12cd:billing_export: Permission bigquery.datasets.get denied\n", Exit: 2}))
			stoppedAfterRehearsal(t, res)
			mentions(t, res.Result, "billing_export", "Access Denied")
		})
	}
}

// Requirement: Objects the rebuild doesn't manage stay in the state to be deleted.

// mainOnlyPlainState is main's stage 0 state as `tofu state pull` prints it, with the main-only
// objects of the scenario.
const mainOnlyPlainState = `{"version": 4, "serial": 7, "lineage": "main-lineage", "resources": [
  {"mode": "managed", "type": "random_string", "name": "key", "provider": "provider[\"registry.opentofu.org/hashicorp/random\"]",
   "instances": [{"index_key": "state-1-resman", "attributes": {"result": "abcd"}},
                 {"index_key": "app-labels", "attributes": {"result": "efgh"}}]}
]}
`

// plainResource is a resource instance of a plain state.
type plainResource struct {
	Mode, Type, Name string
	Instances        []struct {
		IndexKey   any            `json:"index_key"`
		Attributes map[string]any `json:"attributes"`
	}
}

// pushedState reads the plain state pushed into the state object of stage written by res, by
// address; false when none was written.
func pushedState(t *testing.T, res newRun, stage string) (map[string]map[string]any, bool) {
	t.Helper()
	data, ok := res.objects[stateObject(stage)]
	if !ok {
		return nil, false
	}
	var s standInState
	if err := json.Unmarshal([]byte(data), &s); err != nil || len(s.Pushed) == 0 {
		t.Fatalf("%s holds no state pushed into it: %q", stateObject(stage), data)
	}
	var plain struct{ Resources []plainResource }
	if err := json.Unmarshal(s.Pushed, &plain); err != nil {
		t.Fatalf("the state pushed into %s is not a state: %v", stateObject(stage), err)
	}
	out := map[string]map[string]any{}
	for _, r := range plain.Resources {
		a := r.Type + "." + r.Name
		if r.Mode == "data" {
			a = "data." + a
		}
		for _, i := range r.Instances {
			switch k := i.IndexKey.(type) {
			case nil:
				out[a] = i.Attributes
			case string:
				out[a+`["`+k+`"]`] = i.Attributes
			default:
				out[fmt.Sprintf("%s[%v]", a, k)] = i.Attributes
			}
		}
	}
	return out, true
}

// Scenario: An empty or missing stage 0 state is rehearsed
func TestCutoverRehearsesAnEmptyOrMissingStage0State(t *testing.T) {
	for _, name := range []string{"empty", "missing"} {
		t.Run(name, func(t *testing.T) {
			r, imports := programMadeImports()
			r.states = map[string][]string{"0-bootstrap": {}, "1-resman": mainStates["1-resman"]}
			if name == "missing" {
				r.first = append(r.first, fakecli.Prefix(notFoundAnswer(stateObject("0-bootstrap")),
					"gcloud", "storage", "objects", "describe", stateObject("0-bootstrap")))
			}
			res := runAfterPreview(t, r)
			exitZero(t, res.Result)
			data, ok := res.objects[stateObject("0-bootstrap")]
			if !ok {
				t.Fatalf("%s was not written\nstdout:\n%s\nstderr:\n%s", stateObject("0-bootstrap"), res.Stdout, res.Stderr)
			}
			var s standInState
			if err := json.Unmarshal([]byte(data), &s); err != nil {
				t.Fatalf("%s is not a state OpenTofu wrote: %q", stateObject("0-bootstrap"), data)
			}
			for address, id := range imports {
				if !slices.Contains(s.Entries, address) {
					t.Errorf("stage 0's state doesn't hold %s; it holds %q\nstdout:\n%s", address, s.Entries, res.Stdout)
				}
				imported := slices.ContainsFunc(res.Calls, func(c fakecli.Call) bool {
					return c.Is("tofu", "import") && slices.Equal(c.Args[len(c.Args)-2:], []string{address, id})
				})
				if !imported {
					t.Errorf("%s was not imported with the ID %s", address, id)
				}
			}
		})
	}
}

// Scenario: Main-only objects stay in the state to be deleted
func TestCutoverMainOnlyObjectsStayInTheStateToBeDeleted(t *testing.T) {
	mainOnly := []string{
		`random_string.key["state-1-resman"]`,
		`random_string.key["app-labels"]`,
	}
	// mainStates' stage 0 holds the first random key already.
	states := map[string][]string{
		"0-bootstrap": append(slices.Clone(mainStates["0-bootstrap"]), mainOnly[1]),
		"1-resman":    mainStates["1-resman"],
	}
	// Stage 0's first Plan destroys them: they stay in the state and the rebuild declares none.
	plan := tofuplan.Plan{}
	for _, a := range mainOnly {
		plan.Changes = append(plan.Changes, tofuplan.Change{Address: a, Actions: []string{"delete"}, Before: map[string]any{}})
	}
	r := cutoverOrg{home: t.TempDir(), states: states, first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json").In("0-bootstrap"),
		fakecli.Prefix(fakecli.Answer{Stdout: mainOnlyPlainState}, "tofu", "state", "pull").In("0-bootstrap"),
	}}

	r.preview = true
	preview := runCutover(t, r)
	exitZero(t, preview.Result)
	section := stageSection(preview.Stdout, "0-bootstrap")
	for _, a := range mainOnly {
		if !hasLineWith(section, a, "destroy", "⚠") {
			t.Errorf("under the heading of 0-bootstrap, no flagged line saying the first Apply destroys %s\nstdout:\n%s", a, preview.Stdout)
		}
		if hasLineWith(section, a, "stays live") {
			t.Errorf("says %s stays live, where the first Apply deletes it\nstdout:\n%s", a, preview.Stdout)
		}
	}

	r.preview = false
	res := runCutover(t, r)
	exitZero(t, res.Result)
	for _, c := range res.Calls {
		for _, a := range mainOnly {
			if c.Program == "tofu" && slices.Contains(c.Args, a) && !c.Is("tofu", "state", "show") {
				t.Errorf("a call names %s, which stays in the state untouched: %s", a, c.Line())
			}
		}
		if c.Program == "gcloud" && (c.Refused || isChanging(c)) {
			t.Errorf("a gcloud call that changes something: %s", c.Line())
		}
		if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") && len(states[filepath.Base(c.Dir)]) > 0 {
			t.Errorf("applied a change to %s: %s", filepath.Base(c.Dir), c.Line())
		}
	}
	written, ok := pushedState(t, res, "0-bootstrap")
	if !ok {
		t.Fatalf("the state of 0-bootstrap was not written\nstderr:\n%s", res.Stderr)
	}
	for _, a := range mainOnly {
		if _, ok := written[a]; !ok {
			t.Errorf("the state of 0-bootstrap written doesn't hold %s", a)
		}
	}
}

// Requirement: Main's organization baseline is kept.

// organizationBaseline are the entries of main's organization baseline of Scenario "The
// organization baseline is kept"; mainStates' stage 0 holds all but the contact.
var organizationBaseline = []string{
	`google_folder.foundation`,
	`google_project.logs`,
	`google_org_policy_policy.boolean["iam.disableServiceAccountKeyCreation"]`,
	`google_organization_iam_member.groups["gcp-organization-admins roles/resourcemanager.organizationAdmin"]`,
	`google_essential_contacts_contact.org["alerts"]`,
	`google_project_service.seed["logging.googleapis.com"]`,
}

// baselineStates are mainStates with the contact of organizationBaseline in stage 0's state.
func baselineStates() map[string][]string {
	return map[string][]string{
		"0-bootstrap": append(slices.Clone(mainStates["0-bootstrap"]), organizationBaseline[4]),
		"1-resman":    mainStates["1-resman"],
	}
}

// baselinePlainState is main's stage 0 state as `tofu state pull` prints it, with the entries
// of organizationBaseline and their IDs.
const baselinePlainState = `{"version": 4, "serial": 7, "lineage": "main-lineage", "resources": [
  {"mode": "managed", "type": "google_folder", "name": "foundation", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"attributes": {"id": "folders/111"}}]},
  {"mode": "managed", "type": "google_project", "name": "logs", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"attributes": {"id": "projects/t49-logs-wxyz"}}]},
  {"mode": "managed", "type": "google_org_policy_policy", "name": "boolean", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"index_key": "iam.disableServiceAccountKeyCreation", "attributes": {"id": "organizations/123/policies/iam.disableServiceAccountKeyCreation"}}]},
  {"mode": "managed", "type": "google_organization_iam_member", "name": "groups", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"index_key": "gcp-organization-admins roles/resourcemanager.organizationAdmin", "attributes": {"id": "123/roles/resourcemanager.organizationAdmin/group:gcp-organization-admins@example.org"}}]},
  {"mode": "managed", "type": "google_essential_contacts_contact", "name": "org", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"index_key": "alerts", "attributes": {"id": "organizations/123/contacts/9"}}]},
  {"mode": "managed", "type": "google_project_service", "name": "seed", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"index_key": "logging.googleapis.com", "attributes": {"id": "seed/logging.googleapis.com"}}]}
]}
`

// Scenario: The organization baseline is kept
func TestCutoverOrganizationBaselineIsKept(t *testing.T) {
	states := baselineStates()
	res := runAfterPreview(t, cutoverOrg{states: states, first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: baselinePlainState}, "tofu", "state", "pull").In("0-bootstrap"),
	}})
	exitZero(t, res.Result)
	written, ok := pushedState(t, res, "0-bootstrap")
	if !ok {
		t.Fatalf("the state of 0-bootstrap was not written\nstderr:\n%s", res.Stderr)
	}
	for _, a := range organizationBaseline {
		if attrs, ok := written[a]; !ok || attrs["id"] == nil {
			t.Errorf("the state of 0-bootstrap written doesn't hold %s with its ID", a)
		}
		// Kept at its address: no call moves, removes, imports or changes it.
		for _, c := range res.Calls {
			if c.Program != "tofu" || !slices.Contains(c.Args, a) {
				continue
			}
			if !c.Is("tofu", "state", "show") && !c.Is("tofu", "state", "list") {
				t.Errorf("a call names %s, which is kept at its address untouched: %s", a, c.Line())
			}
		}
	}
	for _, c := range res.Calls {
		if c.Program == "gcloud" && (c.Refused || isChanging(c)) {
			t.Errorf("a gcloud call that changes something: %s", c.Line())
		}
		if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") && len(states[filepath.Base(c.Dir)]) > 0 {
			t.Errorf("applied a change to %s: %s", filepath.Base(c.Dir), c.Line())
		}
	}
}

// Scenario: Data sources leave the state
func TestCutoverDataSourcesLeaveTheStatesOfStages1And2(t *testing.T) {
	data := `data.google_storage_bucket_object_content.resman`
	states := map[string][]string{
		"0-bootstrap": mainStates["0-bootstrap"],
		"1-resman":    mainStates["1-resman"],
		"2-workloads": {data, `module.labels.github_label.this["loom/bug"]`},
	}
	res := runAfterPreview(t, cutoverOrg{states: states, first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "2-workloads/default.tfstate", "generation": "1700000000000002"}` + "\n"},
			"gcloud", "storage", "objects", "describe", stateObject("2-workloads")),
	}})
	exitZero(t, res.Result)
	write := stateWrite(res, "2-workloads")
	if write < 0 {
		t.Fatalf("the state of 2-workloads was not written to %s\nstderr:\n%s", stateObject("2-workloads"), res.Stderr)
	}
	for _, c := range bucketWrites(res) {
		if c.Is("tofu", "state", "rm") {
			t.Errorf("removed an entry from main's state in the bucket, not from a copy: %s", c.Line())
		}
	}
	removed := slices.ContainsFunc(res.Calls[:write], func(c fakecli.Call) bool {
		return c.Is("tofu", "state", "rm") && slices.Contains(c.Args, data) && filepath.Base(c.Dir) == "2-workloads"
	})
	if !removed {
		t.Errorf("the state of 2-workloads written still holds %s: no state rm of it before the write", data)
	}
}

// Requirement: Grants the rebuild drops stay in the state.

// droppedGrantsPlainState is main's stage 0 state as `tofu state pull` prints it, with the
// dropped read-only grants of the scenario.
const droppedGrantsPlainState = `{"version": 4, "serial": 7, "lineage": "main-lineage", "resources": [
  {"mode": "managed", "type": "google_project_iam_member", "name": "seed", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"index_key": "bootstrap-ro roles/viewer", "attributes": {"role": "roles/viewer"}}]},
  {"mode": "managed", "type": "google_kms_crypto_key_iam_member", "name": "app_sign", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"index_key": "readonly plan", "attributes": {"role": "roles/cloudkms.signer"}}]}
]}
`

// Scenario: A dropped read-only grant stays for the first Apply
func TestCutoverDroppedReadOnlyGrantsStayInTheState(t *testing.T) {
	dropped := []string{
		`google_project_iam_member.seed["bootstrap-ro roles/viewer"]`,
		`google_kms_crypto_key_iam_member.app_sign["readonly plan"]`,
	}
	// mainStates' stage 0 holds both.
	res := runAfterPreview(t, cutoverOrg{first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: droppedGrantsPlainState}, "tofu", "state", "pull").In("0-bootstrap"),
	}})
	exitZero(t, res.Result)
	written, ok := pushedState(t, res, "0-bootstrap")
	if !ok {
		t.Fatalf("the state of 0-bootstrap was not written\nstderr:\n%s", res.Stderr)
	}
	for _, a := range dropped {
		if _, ok := written[a]; !ok {
			t.Errorf("the state of 0-bootstrap written doesn't hold %s", a)
		}
		for _, c := range res.Calls {
			if c.Program == "tofu" && slices.Contains(c.Args, a) && !c.Is("tofu", "state", "show") {
				t.Errorf("a call names %s, which stays in the state at its address: %s", a, c.Line())
			}
		}
	}
}

// Requirement: Stage 0's rewritten state matches the live objects.

// poolPlainState is main's stage 0 state as `tofu state pull` prints it, with the identity pool
// `github` and main's last known description of it.
const poolPlainState = `{"version": 4, "serial": 7, "lineage": "main-lineage", "resources": [
  {"mode": "managed", "type": "google_iam_workload_identity_pool", "name": "github", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
   "instances": [{"attributes": {"project": "` + seed + `", "workload_identity_pool_id": "github", "description": "main's description"}}]}
]}
`

// Scenario: A kept entry holds the live value
func TestCutoverKeptEntryHoldsTheLiveValue(t *testing.T) {
	const pool = "google_iam_workload_identity_pool.github"
	const liveDescription = "the live description"
	states := map[string][]string{
		"0-bootstrap": append(slices.Clone(mainStates["0-bootstrap"]), pool),
		"1-resman":    mainStates["1-resman"],
	}
	// A refresh-only apply finds the pool's live description (cutover_fixture_test.go).
	res := runAfterPreview(t, cutoverOrg{states: states,
		live: map[string]map[string]any{pool: {"description": liveDescription}},
		first: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: poolPlainState}, "tofu", "state", "pull").In("0-bootstrap"),
		}})
	exitZero(t, res.Result)

	written, ok := pushedState(t, res, "0-bootstrap")
	if !ok {
		t.Fatalf("the state of 0-bootstrap was not written\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	if got := written[pool]["description"]; got != liveDescription {
		t.Errorf("the state of 0-bootstrap written holds %s's description %q, want the live %q", pool, got, liveDescription)
	}

	// The refresh is of the rehearsal's copy with the rebuild's stage 0 code and Plan's inputs
	// (as its plan), before the state is written.
	write := stateWrite(res, "0-bootstrap")
	if write < 0 {
		t.Fatalf("the state of 0-bootstrap was not written to %s\nstderr:\n%s", stateObject("0-bootstrap"), res.Stderr)
	}
	var plan fakecli.Call
	for _, c := range res.Calls[:write] {
		if c.Is("tofu", "plan") && strings.HasSuffix(filepath.ToSlash(c.Dir), "tofu/0-bootstrap") {
			plan = c
		}
	}
	tfVars := func(c fakecli.Call) []string {
		var out []string
		for _, e := range c.Env {
			if strings.HasPrefix(e, "TF_VAR_") {
				out = append(out, e)
			}
		}
		slices.Sort(out)
		return out
	}
	refreshed := false
	for _, c := range res.Calls[:write] {
		if c.Is("tofu", "apply") && hasArg(c, "-refresh-only") && strings.HasSuffix(filepath.ToSlash(c.Dir), "tofu/0-bootstrap") {
			refreshed = true
			if !slices.Equal(tfVars(c), tfVars(plan)) {
				t.Errorf("the refresh is given %v, not stage 0's inputs as its plan: %v", tfVars(c), tfVars(plan))
			}
		}
	}
	if !refreshed {
		t.Errorf("no refresh-only apply of stage 0's code before the state of 0-bootstrap was written")
	}
}

// Requirement: A run makes exactly the previewed changes.

// cutoverChangeLines are the lines of a cut-over's output under its stage headings: the headings and
// the change lines indented under them.
func cutoverChangeLines(stdout string) []string {
	var out []string
	for _, l := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(l, "Stage ") || strings.HasPrefix(l, "  ") {
			out = append(out, l)
		}
	}
	return out
}

// Scenario: A run prints what the preview showed
func TestCutoverRunPrintsWhatThePreviewShowed(t *testing.T) {
	r := cutoverOrg{home: t.TempDir(), preview: true}
	preview := runCutover(t, r)
	exitZero(t, preview.Result)
	r.preview = false
	res := runCutover(t, r)
	exitZero(t, res.Result)

	shown := cutoverChangeLines(preview.Stdout)
	if len(shown) == 0 {
		t.Fatalf("the preview printed no change lines\nstdout:\n%s", preview.Stdout)
	}
	if got := cutoverChangeLines(res.Stdout); !slices.Equal(got, shown) {
		t.Errorf("the run prints\n%s\nnot what the preview showed:\n%s", strings.Join(got, "\n"), strings.Join(shown, "\n"))
	}
	lines := strings.Split(strings.TrimSpace(res.Stdout), "\n")
	if last := lines[len(lines)-1]; !strings.Contains(strings.ToLower(last), "taken over") {
		t.Errorf("the run doesn't end saying the states are taken over: its last line is %q\nstdout:\n%s", last, res.Stdout)
	}
}

// Requirement: The cut-over changes only states.

// gcloudChanges reports whether a gcloud call would change anything in Google Cloud: a verb
// that creates, changes or deletes, or a storage copy, move or removal.
func gcloudChanges(c fakecli.Call) bool {
	if c.Refused || isChanging(c) {
		return true
	}
	for _, a := range c.Args {
		if strings.HasPrefix(a, "-") {
			continue
		}
		if slices.Contains([]string{"cp", "mv", "rm", "rsync", "update", "patch", "set", "add", "remove", "enable", "disable", "destroy", "restore"}, a) {
			return true
		}
		for _, p := range []string{"add-", "remove-", "set-", "update-", "enable", "disable", "destroy"} {
			if strings.HasPrefix(a, p) {
				return true
			}
		}
	}
	return false
}

// Scenario: A run changes only the states
func TestCutoverRunChangesOnlyTheStates(t *testing.T) {
	// GitHub and Gandi credentials in the operator's environment.
	credentials := map[string]string{
		"GITHUB_TOKEN":                "ghs_ambient",
		"GH_TOKEN":                    "gho_ambient",
		"GANDI_PERSONAL_ACCESS_TOKEN": "gandi-pat",
		"TF_VAR_token_labels":         "ghs_labels",
		"TF_VAR_token_gandi":          "gandi-token",
	}
	res := runAfterPreview(t, cutoverOrg{env: credentials})
	exitZero(t, res.Result)

	// The local files a state object is copied from: what OpenTofu wrote there is the state.
	copied := map[string]bool{}
	for _, c := range res.Calls {
		if p := copyPaths(c); len(p) == 2 && slices.Contains(stateObjects(), p[1]) {
			copied[filepath.Dir(p[0])] = true
		}
	}
	for _, c := range res.Calls {
		switch c.Program {
		case "gcloud":
			if p := copyPaths(c); len(p) == 2 && slices.Contains(stateObjects(), p[1]) {
				continue
			}
			if gcloudChanges(c) {
				t.Errorf("a gcloud call that changes something other than a state: %s", c.Line())
			}
		case "tofu":
			if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") && !copied[c.Dir] {
				t.Errorf("an OpenTofu apply that isn't a refresh nor the writing of a state: %s", c.Line())
			}
			for _, e := range c.Env {
				name, _, _ := strings.Cut(e, "=")
				if _, ok := credentials[name]; ok {
					t.Errorf("OpenTofu is given %s: %s", name, c.Line())
				}
			}
		}
	}
}

// copyPaths are the source and destination of a gcloud storage cp call (its arguments that
// aren't flags), or nil for any other call.
func copyPaths(c fakecli.Call) []string {
	if !c.Is("gcloud", "storage", "cp") {
		return nil
	}
	var out []string
	for _, a := range c.Args[2:] {
		if !strings.HasPrefix(a, "-") {
			out = append(out, a)
		}
	}
	return out
}

// stateObjects are the three state objects in the state bucket.
func stateObjects() []string {
	return []string{stateObject("0-bootstrap"), stateObject("1-resman"), stateObject("2-workloads")}
}

// Requirement: Main's states are kept as previous versions.

// Scenario: Main's state stays readable after the run
func TestCutoverKeepsMainsStateAsPreviousVersion(t *testing.T) {
	// Main's states, each at a generation of its own (the fixture's bucket is versioned).
	generations := map[string]string{"0-bootstrap": "1700000000000011", "1-resman": "1700000000000012"}
	var first []fakecli.Rule
	for stage, g := range generations {
		first = append(first, fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "` + stage + `/default.tfstate", "generation": "` + g + `"}` + "\n"},
			"gcloud", "storage", "objects", "describe", stateObject(stage)))
	}
	res := runAfterPreview(t, cutoverOrg{first: first})
	exitZero(t, res.Result)

	writes := bucketWrites(res)
	if len(writes) == 0 {
		t.Fatalf("wrote nothing to the state bucket\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	for stage, g := range generations {
		if !hasLineWith(stageSection(res.Stdout, stage), g) {
			t.Errorf("under the heading of %s, no line naming generation %s of %s, the version that holds main's state\nstdout:\n%s", stage, g, stateObject(stage), res.Stdout)
		}
		if _, ok := res.objects[stateObject(stage)]; !ok {
			t.Errorf("%s was not rewritten\nstderr:\n%s", stateObject(stage), res.Stderr)
		}
	}

	// The version holding main's state stays in the bucket, unchanged: the bucket's versioning
	// is read before the first write, and every write adds a version of a state object (a copy
	// of a local file to it); none removes, moves, restores or rewrites a version.
	firstWrite := slices.IndexFunc(res.Calls, func(c fakecli.Call) bool {
		return slices.ContainsFunc(writes, func(w fakecli.Call) bool { return slices.Equal(w.Args, c.Args) && w.Dir == c.Dir })
	})
	versioningRead := slices.ContainsFunc(res.Calls[:firstWrite], func(c fakecli.Call) bool {
		return c.Is("gcloud", "storage", "buckets", "describe") &&
			(slices.Contains(c.Args, bucket) || slices.Contains(c.Args, "gs://"+bucket))
	})
	if !versioningRead {
		t.Errorf("the run didn't read the state bucket's versioning before its first write: %s", res.Calls[firstWrite].Line())
	}
	for _, c := range writes {
		var paths []string
		for _, a := range c.Args[2:] {
			if !strings.HasPrefix(a, "-") {
				paths = append(paths, a)
			}
		}
		kept := c.Is("gcloud", "storage", "cp") && len(paths) == 2 && !strings.HasPrefix(paths[0], "gs://") &&
			slices.ContainsFunc([]string{"0-bootstrap", "1-resman", "2-workloads"}, func(s string) bool { return paths[1] == stateObject(s) })
		if !kept {
			t.Errorf("a write to the state bucket that isn't a new version of a state object: %s", c.Line())
		}
		for _, a := range c.Args {
			if strings.Contains(a, "#") || strings.HasPrefix(a, "--all-versions") || strings.HasPrefix(a, "--no-preserve") {
				t.Errorf("a write that names or drops a version: %s", c.Line())
			}
		}
	}
	// Main's version is read with main's encryption only: no OpenTofu call writes it through
	// the bucket.
	for _, c := range writes {
		if c.Program == "tofu" {
			t.Errorf("OpenTofu wrote to the state bucket, over main's state: %s", c.Line())
		}
	}
}

// Requirement: The other stages' states are rewritten or started.

// Scenario: An empty state of main's is rewritten
func TestCutoverRewritesAnEmptyStateOfMains(t *testing.T) {
	// 1-resman/default.tfstate is there, an empty state main wrote.
	empty := `{"version": 4, "serial": 3, "lineage": "main-resman", "resources": []}` + "\n"
	states := map[string][]string{"0-bootstrap": mainStates["0-bootstrap"], "1-resman": nil}
	res := runAfterPreview(t, cutoverOrg{states: states, first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: empty}, "tofu", "state", "pull").In("1-resman"),
	}})
	exitZero(t, res.Result)
	object := stateObject("1-resman")
	data, ok := res.objects[object]
	if !ok {
		t.Fatalf("%s was not rewritten\nstdout:\n%s\nstderr:\n%s", object, res.Stdout, res.Stderr)
	}
	var s standInState
	if err := json.Unmarshal([]byte(data), &s); err != nil {
		t.Fatalf("%s is not a state OpenTofu wrote: %q", object, data)
	}
	var held struct {
		Lineage   string            `json:"lineage"`
		Resources []json.RawMessage `json:"resources"`
	}
	if err := json.Unmarshal(s.Pushed, &held); err != nil || held.Lineage != "main-resman" {
		t.Errorf("%s is not main's empty state rewritten: %q", object, data)
	}
	if len(held.Resources) != 0 {
		t.Errorf("%s holds resources: %s", object, s.Pushed)
	}
	key := "projects/" + seed + "/locations/" + location + "/keyRings/" + ring + "/cryptoKeys/" + cutoverKeys["state-1-resman"]
	planEncryption(t, object, parseEncryption(s.Encryption), key)
}

// Scenario: A missing state is started
func TestCutoverStartsAMissingState(t *testing.T) {
	// The fixture's organization has no 2-workloads/default.tfstate.
	res := runAfterPreview(t, cutoverOrg{})
	exitZero(t, res.Result)
	object := stateObject("2-workloads")
	data, ok := res.objects[object]
	if !ok {
		t.Fatalf("%s was not started\nstdout:\n%s\nstderr:\n%s", object, res.Stdout, res.Stderr)
	}
	var s standInState
	if err := json.Unmarshal([]byte(data), &s); err != nil || s.EncryptedData == "" {
		t.Fatalf("%s is not a state OpenTofu wrote: %q", object, data)
	}
	if len(s.Pushed) != 0 {
		t.Errorf("%s holds a state pushed into it, not an empty one: %s", object, s.Pushed)
	}
	// It holds no resource: the only change made in the directory it was written from is an
	// apply that adds nothing (no state push, move, import or target).
	write := stateWrite(res, "2-workloads")
	if write < 0 {
		t.Fatalf("no call wrote %s", object)
	}
	from := ""
	for _, a := range res.Calls[write].Args {
		if strings.HasSuffix(a, "terraform.tfstate") {
			from = filepath.Dir(a)
		}
	}
	for _, c := range res.Calls[:write] {
		if c.Program != "tofu" || c.Dir != from {
			continue
		}
		if c.Is("tofu", "state") || c.Is("tofu", "import") || slices.ContainsFunc(c.Args, func(a string) bool { return strings.HasPrefix(a, "-target") }) {
			t.Errorf("%s was started with more than an empty state: %s", object, c.Line())
		}
	}
	key := "projects/" + seed + "/locations/" + location + "/keyRings/" + ring + "/cryptoKeys/" + cutoverKeys["state-2-workloads"]
	planEncryption(t, object, parseEncryption(s.Encryption), key)
}

// Requirement: Every written state is read back.

// Scenario: A state that can't be read back stops it
func TestCutoverStateThatCantBeReadBackStops(t *testing.T) {
	res := runAfterPreview(t, cutoverOrg{unreadable: "0-bootstrap"})
	exitNonZero(t, res.Result)
	mentions(t, res.Result, "0-bootstrap", "read back")
	if strings.Contains(output(res.Result), "taken over") {
		t.Errorf("says the states are taken over\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	// It stops before it goes on: no other stage's state is written.
	for _, stage := range []string{"1-resman", "2-workloads"} {
		if _, ok := res.objects[stateObject(stage)]; ok {
			t.Errorf("went on to write %s after stage 0's state couldn't be read back", stateObject(stage))
		}
	}
}

// The read-back checks that the written state holds the entries the preview showed (Requirement
// "Every written state is read back"): a missing or an extra address stops it, naming the stage.
//
// Scenario: A state that can't be read back stops it
func TestCutoverReadBackWithoutThePreviewedEntriesStops(t *testing.T) {
	moved := `google_kms_crypto_key_iam_member.app_sign["labels"]`
	stray := `google_storage_bucket.stray`
	for name, alter := range map[string]func([]string) []string{
		"missing": func(e []string) []string {
			return slices.DeleteFunc(slices.Clone(e), func(a string) bool { return a == moved })
		},
		"extra": func(e []string) []string { return append(slices.Clone(e), stray) },
	} {
		t.Run(name, func(t *testing.T) {
			res := runAfterPreview(t, cutoverOrg{altered: map[string]func([]string) []string{"0-bootstrap": alter}})
			exitNonZero(t, res.Result)
			mentions(t, res.Result, "0-bootstrap", "read back")
			if !strings.Contains(res.Stderr, map[string]string{"missing": moved, "extra": stray}[name]) {
				t.Errorf("doesn't name the address the state read back differs in\nstderr:\n%s", res.Stderr)
			}
			if strings.Contains(output(res.Result), "taken over") {
				t.Errorf("says the states are taken over\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
			}
			for _, stage := range []string{"1-resman", "2-workloads"} {
				if _, ok := res.objects[stateObject(stage)]; ok {
					t.Errorf("went on to write %s after stage 0's state read back without the previewed entries", stateObject(stage))
				}
			}
		})
	}
}

// Scenario: A stop after a write names the states written
func TestCutoverStopAfterAWriteNamesTheStatesWritten(t *testing.T) {
	res := runAfterPreview(t, cutoverOrg{failCopy: "1-resman"})
	exitNonZero(t, res.Result)
	if !hasLineWith(res.Stdout, stateObject("0-bootstrap"), "read back") {
		t.Errorf("no line saying %s was written and read back\nstdout:\n%s", stateObject("0-bootstrap"), res.Stdout)
	}
	if hasLineWith(res.Stdout, stateObject("1-resman"), "read back") {
		t.Errorf("says %s was written and read back\nstdout:\n%s", stateObject("1-resman"), res.Stdout)
	}
	stop := res.Stderr[strings.LastIndex(res.Stderr, "Stopped"):]
	if !strings.Contains(stop, "1-resman") || !hasLineWith(stop, "already written", "0-bootstrap") {
		t.Errorf("the stop doesn't name 1-resman and say 0-bootstrap's state is already written\nstderr:\n%s", res.Stderr)
	}
}

// Requirement: A stopped cut-over is picked up.

// Scenario: A stopped run is picked up
func TestCutoverStoppedRunIsPickedUp(t *testing.T) {
	home := t.TempDir()
	// A run that wrote stage 0's state and stopped writing 1-resman's.
	stopped := runAfterPreview(t, cutoverOrg{home: home, failCopy: "1-resman"})
	exitNonZero(t, stopped.Result)
	written, ok := stopped.objects[stateObject("0-bootstrap")]
	if !ok {
		t.Fatalf("the stopped run didn't write stage 0's state\nstdout:\n%s\nstderr:\n%s", stopped.Stdout, stopped.Stderr)
	}
	for _, stage := range []string{"1-resman", "2-workloads"} {
		if _, ok := stopped.objects[stateObject(stage)]; ok {
			t.Fatalf("the stopped run wrote %s", stateObject(stage))
		}
	}

	// Run again: stage 0's object is the one the stopped run wrote, at a generation of its own;
	// 1-resman's is still main's.
	res := runCutover(t, cutoverOrg{home: home,
		objects: map[string]string{stateObject("0-bootstrap"): written},
		first: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "0-bootstrap/default.tfstate", "generation": "1700000000000002"}` + "\n"},
			"gcloud", "storage", "objects", "describe", stateObject("0-bootstrap"))},
	})
	exitZero(t, res.Result)

	// It reads stage 0's state with the rebuild's encryption alone, before it writes anything
	// (not only as the read-back of a write).
	writes := bucketWrites(res)
	firstWrite := slices.IndexFunc(res.Calls, func(c fakecli.Call) bool {
		return slices.ContainsFunc(writes, func(w fakecli.Call) bool { return slices.Equal(w.Args, c.Args) && w.Dir == c.Dir })
	})
	if firstWrite < 0 {
		firstWrite = len(res.Calls)
	}
	prefix := map[string]string{}
	key0 := "projects/" + seed + "/locations/" + location + "/keyRings/" + ring + "/cryptoKeys/" + cutoverKeys["state-0-bootstrap"]
	read := false
	for _, c := range res.Calls[:firstWrite] {
		if c.Is("tofu", "init") {
			if p, ok := argValue(c, "-backend-config=prefix"); ok {
				prefix[c.Dir] = p
			}
			continue
		}
		if c.Program != "tofu" || prefix[c.Dir] != "0-bootstrap" || !c.Is("tofu", "state") {
			continue
		}
		enc, _ := c.Getenv("TF_ENCRYPTION")
		e := parseEncryption(enc)
		if len(e.providers) == 1 && e.stateFallback == "" && slices.ContainsFunc(e.kmsBodies(), func(b string) bool { return strings.Contains(b, `"`+key0+`"`) }) {
			read = true
		}
	}
	if !read {
		t.Errorf("didn't read stage 0's state with the rebuild's encryption alone before its first write")
	}
	// And writes nothing there.
	if w := stateWrite(res, "0-bootstrap"); w >= 0 {
		t.Errorf("wrote stage 0's state again: %s", res.Calls[w].Line())
	}
	if res.objects[stateObject("0-bootstrap")] != written {
		t.Errorf("%s changed", stateObject("0-bootstrap"))
	}

	// It writes 1-resman and 2-workloads, with the encryption Plan gives each.
	for _, stage := range []string{"1-resman", "2-workloads"} {
		data, ok := res.objects[stateObject(stage)]
		if !ok {
			t.Errorf("%s was not written\nstdout:\n%s\nstderr:\n%s", stateObject(stage), res.Stdout, res.Stderr)
			continue
		}
		var s standInState
		if err := json.Unmarshal([]byte(data), &s); err != nil || s.EncryptedData == "" {
			t.Errorf("%s is not a state OpenTofu wrote: %q", stateObject(stage), data)
			continue
		}
		key := "projects/" + seed + "/locations/" + location + "/keyRings/" + ring + "/cryptoKeys/" + cutoverKeys["state-"+stage]
		planEncryption(t, stateObject(stage), parseEncryption(s.Encryption), key)
	}
	if !strings.Contains(output(res.Result), "taken over") {
		t.Errorf("doesn't say the states are taken over\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// cutoverStageLines are the lines of a cut-over's output under the heading of stage, up to the next
// heading.
func cutoverStageLines(stdout, stage string) []string {
	var out []string
	in := false
	for _, l := range cutoverChangeLines(stdout) {
		if strings.HasPrefix(l, "Stage ") {
			in = strings.HasPrefix(l, "Stage "+stage+":")
			continue
		}
		if in {
			out = append(out, l)
		}
	}
	return out
}

// Scenario: A preview after a stopped run shows what is left
func TestCutoverPreviewAfterAStoppedRunShowsWhatIsLeft(t *testing.T) {
	home := t.TempDir()
	// A run that wrote stage 0's state and stopped writing 1-resman's.
	stopped := runAfterPreview(t, cutoverOrg{home: home, failCopy: "1-resman"})
	exitNonZero(t, stopped.Result)
	written, ok := stopped.objects[stateObject("0-bootstrap")]
	if !ok {
		t.Fatalf("the stopped run didn't write stage 0's state\nstdout:\n%s\nstderr:\n%s", stopped.Stdout, stopped.Stderr)
	}
	after := cutoverOrg{home: home,
		objects: map[string]string{stateObject("0-bootstrap"): written},
		first: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "0-bootstrap/default.tfstate", "generation": "1700000000000002"}` + "\n"},
			"gcloud", "storage", "objects", "describe", stateObject("0-bootstrap"))},
	}

	after.preview = true
	preview := runCutover(t, after)
	exitZero(t, preview.Result)
	changesNothing(t, preview.Result)
	for _, c := range bucketWrites(preview) {
		t.Errorf("the preview wrote to the state bucket: %s", c.Line())
	}
	// Stage 0 is listed as already taken over, with no change lines.
	block := cutoverStageLines(preview.Stdout, "0-bootstrap")
	if !slices.ContainsFunc(block, func(l string) bool { return strings.Contains(strings.ToLower(l), "already taken over") }) {
		t.Errorf("the preview doesn't list 0-bootstrap as already taken over: %q\nstdout:\n%s\nstderr:\n%s", block, preview.Stdout, preview.Stderr)
	}
	for _, l := range block {
		for _, verb := range []string{"move ", "import ", "create ", "update ", "remove ", "⚠", "state "} {
			if strings.HasPrefix(strings.TrimSpace(l), verb) {
				t.Errorf("the preview lists a change for 0-bootstrap: %q", l)
			}
		}
	}
	// The other stages are previewed as usual.
	for _, stage := range []string{"1-resman", "2-workloads"} {
		if !slices.ContainsFunc(cutoverStageLines(preview.Stdout, stage), func(l string) bool {
			return strings.Contains(l, "written to gs://"+bucket+"/"+stage+"/default.tfstate")
		}) {
			t.Errorf("the preview doesn't preview %s\nstdout:\n%s", stage, preview.Stdout)
		}
	}

	// A run after it makes the changes it listed.
	after.preview = false
	res := runCutover(t, after)
	exitZero(t, res.Result)
	if got, shown := cutoverChangeLines(res.Stdout), cutoverChangeLines(preview.Stdout); !slices.Equal(got, shown) {
		t.Errorf("the run prints\n%s\nnot what the preview showed:\n%s", strings.Join(got, "\n"), strings.Join(shown, "\n"))
	}
	if w := stateWrite(res, "0-bootstrap"); w >= 0 {
		t.Errorf("wrote stage 0's state again: %s", res.Calls[w].Line())
	}
	for _, stage := range []string{"1-resman", "2-workloads"} {
		if _, ok := res.objects[stateObject(stage)]; !ok {
			t.Errorf("%s was not written\nstdout:\n%s\nstderr:\n%s", stateObject(stage), res.Stdout, res.Stderr)
		}
	}
	if !strings.Contains(output(res.Result), "taken over") {
		t.Errorf("doesn't say the states are taken over\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
}

// Scenario: A preview after a stopped run stops on a state that doesn't hold what was previewed
func TestCutoverPreviewAfterAStoppedRunStopsOnAStateNotHoldingThePreviewedEntries(t *testing.T) {
	home := t.TempDir()
	moved := `google_kms_crypto_key_iam_member.app_sign["labels"]`
	// A run that wrote stage 0's state without an entry the preview showed, and stopped
	// reading it back.
	stopped := runAfterPreview(t, cutoverOrg{home: home, altered: map[string]func([]string) []string{
		"0-bootstrap": func(e []string) []string {
			return slices.DeleteFunc(slices.Clone(e), func(a string) bool { return a == moved })
		},
	}})
	exitNonZero(t, stopped.Result)
	written, ok := stopped.objects[stateObject("0-bootstrap")]
	if !ok {
		t.Fatalf("the stopped run didn't write stage 0's state\nstdout:\n%s\nstderr:\n%s", stopped.Stdout, stopped.Stderr)
	}
	res := runCutover(t, cutoverOrg{home: home, preview: true,
		objects: map[string]string{stateObject("0-bootstrap"): written},
		first: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: `{"name": "0-bootstrap/default.tfstate", "generation": "1700000000000002"}` + "\n"},
			"gcloud", "storage", "objects", "describe", stateObject("0-bootstrap"))},
	})
	stoppedChangingNothing(t, res)
	for _, c := range bucketWrites(res) {
		t.Errorf("the preview wrote to the state bucket: %s", c.Line())
	}
	mentions(t, res.Result, "0-bootstrap", "entries the preview showed")
	if strings.Contains(strings.ToLower(res.Stdout), "already taken over") {
		t.Errorf("lists a stage as already taken over\nstdout:\n%s", res.Stdout)
	}
}

// Scenario: A finished run changes nothing
func TestCutoverFinishedRunChangesNothing(t *testing.T) {
	for name, preview := range map[string]bool{"PLAN=1": true, "run": false} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			finished := runAfterPreview(t, cutoverOrg{home: home})
			exitZero(t, finished.Result)
			res := runCutover(t, cutoverOrg{home: home, preview: preview, objects: finished.objects})
			exitZero(t, res.Result)
			mentionsFold(t, res.Result, "already taken over")
			changesNothing(t, res.Result)
			for _, c := range bucketWrites(res) {
				t.Errorf("wrote to the state bucket: %s", c.Line())
			}
			for _, c := range res.Calls {
				if c.Program == "gcloud" && (c.Refused || isChanging(c)) {
					t.Errorf("a gcloud call that changes something: %s", c.Line())
				}
				if c.Is("tofu", "apply") || c.Is("tofu", "state", "push") || c.Is("tofu", "import") {
					t.Errorf("a tofu call that writes a state: %s", c.Line())
				}
			}
		})
	}
}

// Requirement (bootstrap-program): The program's argument names its job.

// Scenario: The cut-over runs only when asked for
func TestCutoverRunsOnlyWhenAskedFor(t *testing.T) {
	for name, args := range map[string][]string{"no argument": {}, "access": {"access"}} {
		t.Run(name, func(t *testing.T) {
			// Against an organization set up from main, where the cut-over was previewed: a
			// cut-over run would now write the states.
			home := t.TempDir()
			exitZero(t, runCutover(t, cutoverOrg{home: home, preview: true}).Result)
			res := runCutover(t, cutoverOrg{home: home, args: args})
			for _, c := range bucketWrites(res) {
				t.Errorf("wrote to the state bucket: %s", c.Line())
			}
			for object := range res.objects {
				t.Errorf("wrote %s", object)
			}
		})
	}
}

// Requirement (bootstrap-program): The bootstrap program is tested without Google Cloud (the
// cut-over; the sweep's half is TestBootstrapTestsRunWithoutCredentials, the new-organization
// run's TestNewOrgTestsRunWithoutCredentials).

// Scenario: The bootstrap tests run without credentials
func TestCutoverTestsRunWithoutCredentials(t *testing.T) {
	home := t.TempDir()
	preview := runCutover(t, cutoverOrg{home: home, preview: true})
	exitZero(t, preview.Result)
	res := runCutover(t, cutoverOrg{home: home})
	exitZero(t, res.Result)
	for name, r := range map[string]newRun{"preview": preview, "run": res} {
		noUnscriptedGcloud(t, r)
		if len(callsOf(r, "tofu")) == 0 {
			t.Errorf("%s: no call of the fake tofu from the served release", name)
		}
		for _, p := range r.tofuNotFromRelease {
			t.Errorf("%s: ran %s, not the served release's tofu", name, p)
		}
		for _, c := range r.Calls {
			if c.Program != "gcloud" && c.Program != "tofu" {
				t.Errorf("%s: ran %s, not a fake: %s", name, c.Program, c.Line())
			}
		}
		for _, c := range callsOf(r, "gcloud") {
			for _, kv := range c.Env {
				k, _, _ := strings.Cut(kv, "=")
				if strings.HasPrefix(k, "GOOGLE_") || (strings.HasPrefix(k, "CLOUDSDK_") && k != "CLOUDSDK_CORE_PROJECT") {
					t.Errorf("%s: a gcloud call got %s in its environment: %s", name, k, c.Line())
				}
			}
		}
		for _, d := range r.downloads {
			if d != releasePath(pinnedVersion(t)) {
				t.Errorf("%s: downloaded %s from the stand-in release server", name, d)
			}
		}
	}
}
