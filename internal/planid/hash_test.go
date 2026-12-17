package planid_test

// Unit tests of the hash (design.md Decision 3; tasks.md 2.1).

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/planid"
)

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func sealedFiles() []planid.File {
	return []planid.File{
		{Path: "plan-meta.json", Content: []byte("{}\n")},
		{Path: "1-resman/plan.tfplan", Content: []byte("saved plan")},
		{Path: "1-resman/.terraform.lock.hcl", Content: []byte("lock")},
	}
}

// Scenario: The plan ID on the run page (the hash's form).
func TestHashIsTheFirst16DigitsOverSortedLinesAsLetters(t *testing.T) {
	lines := "1-resman/.terraform.lock.hcl\x00" + sum("lock") + "\n" +
		"1-resman/plan.tfplan\x00" + sum("saved plan") + "\n" +
		"plan-meta.json\x00" + sum("{}\n") + "\n"
	want := strings.NewReplacer("0", "a", "1", "b", "2", "c", "3", "d", "4", "e", "5", "f", "6", "g", "7", "h",
		"8", "i", "9", "j", "a", "k", "b", "l", "c", "m", "d", "n", "e", "o", "f", "p").Replace(sum(lines)[:16])
	if got := planid.Hash(sealedFiles()); got != want {
		t.Fatalf("Hash = %s, want %s", got, want)
	}
}

// Scenario: The same seal gives the same plan ID.
func TestHashDoesNotDependOnTheListingOrder(t *testing.T) {
	files := sealedFiles()
	reversed := []planid.File{files[2], files[0], files[1]}
	if a, b := planid.Hash(files), planid.Hash(reversed); a != b {
		t.Fatalf("%s != %s", a, b)
	}
}

// Scenario: A different seal gives a different plan ID.
func TestHashChangesWithAnythingSealed(t *testing.T) {
	base := planid.Hash(sealedFiles())
	changes := map[string]func([]planid.File) []planid.File{
		"a changed byte": func(f []planid.File) []planid.File { f[1].Content = []byte("saved plaN"); return f },
		"an added file": func(f []planid.File) []planid.File {
			return append(f, planid.File{Path: "1-resman/.terraform/x", Content: nil})
		},
		"a removed file": func(f []planid.File) []planid.File { return f[:2] },
		"a renamed file": func(f []planid.File) []planid.File { f[2].Path = "1-resman/.terraform/lock"; return f },
	}
	for name, change := range changes {
		if got := planid.Hash(change(sealedFiles())); got == base {
			t.Errorf("%s: hash unchanged", name)
		}
	}
}

// Scenario: The same seal gives the same plan ID (modes and times are not kept by the artifact).
func TestHashDirIgnoresModesAndTimes(t *testing.T) {
	write := func(dir string, mode os.FileMode, when time.Time) {
		for _, f := range sealedFiles() {
			p := filepath.Join(dir, filepath.FromSlash(f.Path))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, f.Content, mode); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(p, mode); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(p, when, when); err != nil {
				t.Fatal(err)
			}
		}
	}
	a, b := t.TempDir(), t.TempDir()
	write(a, 0o644, time.Unix(1, 0))
	write(b, 0o755, time.Unix(2_000_000_000, 0))
	ha, err := planid.HashDir(a)
	if err != nil {
		t.Fatal(err)
	}
	hb, err := planid.HashDir(b)
	if err != nil {
		t.Fatal(err)
	}
	if ha != hb || ha != planid.Hash(sealedFiles()) {
		t.Fatalf("HashDir: %s, %s, want both %s", ha, hb, planid.Hash(sealedFiles()))
	}
}
