package cachekey_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/cachekey"
)

func TestEnvironIsTheProcesssEnvironment(t *testing.T) {
	t.Setenv("CACHEKEY_TEST", "1")
	if got := cachekey.Environ(); !slices.Equal(got, os.Environ()) {
		t.Errorf("Environ differs from os.Environ")
	}
}

func TestFilesReadsATreeAndToleratesAMissingPath(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.tf", "sub/b.yaml", ".terraform/providers/x"} {
		p := filepath.Join(dir, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cachekey.Files(t, dir, filepath.Join(dir, "missing"), filepath.Join(dir, "a.tf"))
}
