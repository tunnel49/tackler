package gcpbootstrap_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// Requirement: The cut-over preview shows every change and makes none.

// bucketWrites are the calls of res that write, move or delete an object in a bucket: a gcloud
// storage call that isn't a read, or a tofu call that writes a state through the gcs backend
// (one made in a directory initialised with a bucket, or one that migrates a state).
func bucketWrites(res newRun) []fakecli.Call {
	gcs := map[string]bool{}
	var out []fakecli.Call
	for _, c := range res.Calls {
		switch c.Program {
		case "gcloud":
			if len(c.Args) < 2 || c.Args[0] != "storage" {
				continue
			}
			for _, a := range c.Args[1:] {
				switch a {
				case "cp", "mv", "rm", "rsync", "update", "compose", "restore":
					out = append(out, c)
				}
			}
		case "tofu":
			if c.Is("tofu", "init") && hasArg(c, "-backend-config=bucket") {
				gcs[c.Dir] = true
			}
			if hasArg(c, "-migrate-state") || hasArg(c, "-force-copy") {
				out = append(out, c)
				continue
			}
			for _, w := range [][]string{{"state", "push"}, {"state", "mv"}, {"state", "rm"}, {"import"}, {"apply"}} {
				if c.Is("tofu", w...) && gcs[c.Dir] {
					out = append(out, c)
				}
			}
		}
	}
	return out
}

// stateCopies are the files under dir that hold an OpenTofu state, plain or encrypted (a
// "lineage" or "encrypted_data" key), skipping the clone's code.
func stateCopies(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.HasSuffix(p, ".tf") || strings.HasSuffix(p, ".hcl") || strings.HasSuffix(p, ".yaml") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(data)
		if strings.HasSuffix(p, ".tfstate") || strings.HasSuffix(p, ".tfstate.backup") ||
			strings.Contains(s, `"lineage"`) || strings.Contains(s, `"encrypted_data"`) {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Scenario: The preview changes nothing
func TestCutoverPreviewChangesNothing(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	changesNothing(t, res.Result)
	for _, c := range res.Calls {
		if c.Program == "gcloud" && (c.Refused || isChanging(c)) {
			t.Errorf("the preview made a gcloud call that changes something: %s", c.Line())
		}
		// The rehearsal's refresh (design.md Decision 2) is the only apply: it changes no object.
		if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") {
			t.Errorf("the preview applied a change: %s", c.Line())
		}
	}
	for _, c := range bucketWrites(res) {
		t.Errorf("the preview wrote to the state bucket: %s", c.Line())
	}
	for _, dir := range []string{res.home, res.Dir} {
		if p := stateCopies(t, dir); len(p) > 0 {
			t.Errorf("the preview left a copy of a state behind: %v", p)
		}
	}
}

// Requirement: The cut-over takes main's states over.

// Scenario: Entries at the same address are kept
func TestCutoverEntriesAtTheSameAddressAreKept(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	for _, a := range []string{`google_folder.units`, `google_kms_crypto_key.state["resman"]`} {
		if strings.Contains(res.Stdout, a) {
			t.Errorf("the preview has a line for %s, which is kept at the same address\n%s", a, res.Stdout)
		}
	}
}

// stageSection is the part of out under the heading of stage: from the line that starts with
// "Stage <stage>" to the next line that starts with "Stage ".
func stageSection(out, stage string) string {
	var b strings.Builder
	in := false
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "Stage ") {
			in = strings.HasPrefix(line, "Stage "+stage)
			continue
		}
		if in {
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}

// hasLineWith reports whether a line of text holds every part.
func hasLineWith(text string, parts ...string) bool {
	for _, line := range strings.Split(text, "\n") {
		all := true
		for _, p := range parts {
			all = all && strings.Contains(line, p)
		}
		if all {
			return true
		}
	}
	return false
}

// Scenario: The preview lists the changes per stage
func TestCutoverPreviewListsMoves(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	for stage, moves := range map[string][][2]string{
		"0-bootstrap": {
			{`google_kms_crypto_key_iam_member.app_sign["labels apply"]`, `google_kms_crypto_key_iam_member.app_sign["labels"]`},
			{`google_secret_manager_secret_iam_member.gandi["gandi-write apply"]`, `google_secret_manager_secret_iam_member.gandi["gandi-write"]`},
			{`google_project_iam_member.seed["bootstrap-rw roles/iam.serviceAccountAdmin"]`, `google_project_iam_member.stage["bootstrap-rw roles/iam.serviceAccountAdmin"]`},
		},
		"1-resman": {
			{`google_folder_iam_member.workloads["weave rw roles/resourcemanager.projectCreator"]`, `google_folder_iam_member.unit["weave roles/resourcemanager.projectCreator"]`},
		},
	} {
		section := stageSection(res.Stdout, stage)
		for _, m := range moves {
			if !strings.Contains(section, m[0]+" → "+m[1]) {
				t.Errorf("under the heading of %s, no line %s → %s\nstdout:\n%s", stage, m[0], m[1], res.Stdout)
			}
		}
	}
}

// Requirement: Objects the rebuild doesn't manage leave the state and stay live.

// Scenario: Main-only objects are removed from the state and left live
func TestCutoverPreviewListsRemovals(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for _, a := range []string{
		`google_folder.foundation`,
		`google_project.logs`,
		`google_org_policy_policy.boolean["iam.disableServiceAccountKeyCreation"]`,
		`google_organization_iam_member.groups["gcp-organization-admins roles/resourcemanager.organizationAdmin"]`,
		`google_project_service.seed["logging.googleapis.com"]`,
		`random_string.key["state-1-resman"]`,
	} {
		if !hasLineWith(section, a, "stays live") {
			t.Errorf("under the heading of 0-bootstrap, no line removing %s from the state, saying it stays live\nstdout:\n%s", a, res.Stdout)
		}
	}
}

// Requirement: Grants the rebuild drops stay in the state.

// Scenario: A dropped read-only grant stays for the first Apply
func TestCutoverPreviewListsDroppedGrantsAsDestroyed(t *testing.T) {
	res := runCutover(t, cutoverOrg{preview: true})
	exitZero(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for _, a := range []string{
		`google_project_iam_member.seed["bootstrap-ro roles/viewer"]`,
		`google_kms_crypto_key_iam_member.app_sign["readonly plan"]`,
	} {
		if !hasLineWith(section, a, "destroy", "⚠") {
			t.Errorf("under the heading of 0-bootstrap, no flagged line saying the first Apply destroys %s\nstdout:\n%s", a, res.Stdout)
		}
		if hasLineWith(section, a, "→") || hasLineWith(section, a, "stays live") {
			t.Errorf("%s is moved or removed from the state, where it stays at its address\nstdout:\n%s", a, res.Stdout)
		}
	}
}

// Requirement: A replacement or destroy other than a grant stops it.

// Scenario: An address it can't place stops it
func TestCutoverAddressItCantPlaceStops(t *testing.T) {
	states := map[string][]string{
		"0-bootstrap": mainStates["0-bootstrap"],
		"1-resman":    append(append([]string(nil), mainStates["1-resman"]...), `google_folder.extra`),
	}
	for _, preview := range []bool{true, false} {
		t.Run(fmt.Sprintf("PLAN=1 %v", preview), func(t *testing.T) {
			res := runCutover(t, cutoverOrg{preview: preview, states: states})
			stoppedChangingNothing(t, res)
			mentions(t, res.Result, "1-resman", "google_folder.extra")
		})
	}
}

// Requirement: Live objects in no state are imported.

// Scenario: A program-made object outside main's state is imported
func TestCutoverPreviewListsImports(t *testing.T) {
	var held []string
	for _, a := range mainStates["0-bootstrap"] {
		if a != `google_folder.units` {
			held = append(held, a)
		}
	}
	rw := "serviceAccount:tackler-bootstrap-rw@" + seed + ".iam.gserviceaccount.com"
	grant := `google_billing_account_iam_member.stage["bootstrap-rw roles/billing.admin"]`
	// What OpenTofu plans for stage 0 once main's entries are moved and removed: both created.
	plan := tofuplan.Plan{Changes: []tofuplan.Change{
		{Address: `google_folder.units`, Actions: []string{"create"},
			After: map[string]any{"display_name": "units", "parent": "organizations/" + orgID}},
		{Address: grant, Actions: []string{"create"},
			After: map[string]any{"billing_account_id": billing, "role": "roles/billing.admin", "member": rw}},
	}}
	policy := `{"bindings": [{"role": "roles/billing.admin", "members": ["` + rw + `", "user:owner@example.com"]}]}` + "\n"
	res := runCutover(t, cutoverOrg{
		preview: true,
		states:  map[string][]string{"0-bootstrap": held, "1-resman": mainStates["1-resman"]},
		first: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json"),
			fakecli.Prefix(fakecli.Answer{Stdout: "folders/" + unitsFolder + "\n"}, "gcloud", "resource-manager", "folders", "list"),
			fakecli.Prefix(fakecli.Answer{Stdout: policy}, "gcloud", "billing", "accounts", "get-iam-policy", billing),
		},
	})
	exitZero(t, res.Result)
	changesNothing(t, res.Result)
	section := stageSection(res.Stdout, "0-bootstrap")
	for _, line := range []string{
		`google_folder.units = folders/` + unitsFolder,
		grant + ` = ` + billing + ` roles/billing.admin ` + rw,
	} {
		if !strings.Contains(section, line) {
			t.Errorf("under the heading of 0-bootstrap, no import %s\nstdout:\n%s", line, res.Stdout)
		}
	}
}
