package bootstrap_test

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

var opaque = regexp.MustCompile(`^t49-[a-z0-9]{6}$`)

// Scenario: The names are opaque and all different (design.md Decision 5).
func TestPickNamesOpaqueAndDifferent(t *testing.T) {
	n, err := bootstrap.PickNames(rand.Reader, "t49-abc123")
	if err != nil {
		t.Fatal(err)
	}
	all := n.All()
	if len(all) != 11 || len(n.StateKeys) != 5 || len(n.AppKeys) != 4 {
		t.Fatalf("%+v", n)
	}
	for _, s := range []string{"0-org-setup", "1-resman", "2-project-factory", "2-github", "3-weave"} {
		if !opaque.MatchString(n.StateKeys[s]) {
			t.Errorf("state key %s = %q", s, n.StateKeys[s])
		}
	}
	for _, a := range []string{"readonly", "repos", "labels", "planning"} {
		if !opaque.MatchString(n.AppKeys[a]) {
			t.Errorf("App key %s = %q", a, n.AppKeys[a])
		}
	}
	if !opaque.MatchString(n.KeyRing) || !regexp.MustCompile(`^t49-tackler-state-[a-z0-9]{6}$`).MatchString(n.Bucket) {
		t.Errorf("%+v", n)
	}
}

// Scenario: The names are opaque and all different (a duplicate is drawn again).
func TestPickNamesRedrawsDuplicates(t *testing.T) {
	// Every draw of six bytes gives the same name until the reader runs into fresh bytes.
	same := bytes.Repeat([]byte{0, 1, 2, 3, 4, 5}, 3)
	var fresh []byte
	for i := byte(10); i < 30; i++ {
		fresh = append(fresh, i, i, i, i, i, i+1)
	}
	n, err := bootstrap.PickNames(bytes.NewReader(append(same, fresh...)), "t49-abc123")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, name := range n.All() {
		short := strings.TrimPrefix(strings.TrimPrefix(name, "t49-tackler-state-"), "t49-")
		if seen[short] {
			t.Errorf("%s drawn twice: %v", short, n.All())
		}
		seen[short] = true
	}
	// The seed project's own name is not used either.
	n, err = bootstrap.PickNames(bytes.NewReader(append([]byte{26, 27, 28, 0, 1, 2}, fresh...)), "t49-012abc")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range n.All() {
		if name == "t49-012abc" {
			t.Errorf("the seed project's name was picked")
		}
	}
}

// Scenario: A run uses the names its preview showed (kept in names.json).
func TestNamesInKeepsTheFirstNames(t *testing.T) {
	work := t.TempDir()
	first, err := bootstrap.NamesIn(work, rand.Reader, "t49-abc123")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(work, "names.json")); err != nil {
		t.Fatal(err)
	}
	again, err := bootstrap.NamesIn(work, rand.Reader, "t49-abc123")
	if err != nil || strings.Join(again.All(), " ") != strings.Join(first.All(), " ") {
		t.Fatalf("%v %v, want %v", again.All(), err, first.All())
	}
}
