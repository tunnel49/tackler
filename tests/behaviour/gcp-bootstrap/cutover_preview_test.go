package gcpbootstrap_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Requirement: The cut-over preview shows every change and makes none.

// bucketWrite reports whether c writes, moves or deletes an object in a bucket: a gcloud
// storage call that isn't a read, or a tofu call that writes a backend's state.
func bucketWrite(c fakecli.Call) bool {
	switch c.Program {
	case "gcloud":
		if len(c.Args) < 2 || c.Args[0] != "storage" {
			return false
		}
		for _, a := range c.Args[1:] {
			switch a {
			case "cp", "mv", "rm", "rsync", "update", "compose", "restore":
				return true
			}
		}
	case "tofu":
		return c.Is("tofu", "state", "push") || hasArg(c, "-migrate-state") || hasArg(c, "-force-copy")
	}
	return false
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
		if bucketWrite(c) {
			t.Errorf("the preview wrote to the state bucket: %s", c.Line())
		}
		// The rehearsal's refresh (design.md Decision 2) is the only apply: it changes no object.
		if c.Is("tofu", "apply") && !hasArg(c, "-refresh-only") {
			t.Errorf("the preview applied a change: %s", c.Line())
		}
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
