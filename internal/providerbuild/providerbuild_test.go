package providerbuild_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/providerbuild"
)

// repoWith is a repository whose tofu/2-workloads/versions.tf is versions.
func repoWith(t *testing.T, versions string) string {
	t.Helper()
	repo := t.TempDir()
	dir := filepath.Join(repo, "tofu", "2-workloads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "versions.tf"), []byte(versions), 0o644); err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestVersionIsTheOneStage2Requires(t *testing.T) {
	repo := repoWith(t, `terraform {
  required_providers {
    github = {
      source  = "tunnel49.local/tackler/github"
      version = "1.2.3"
    }
  }
}
`)
	if v, err := providerbuild.Version(repo); err != nil || v != "1.2.3" {
		t.Errorf("Version = %q, %v; want 1.2.3", v, err)
	}
}

func TestVersionWithoutARequirementIsAnError(t *testing.T) {
	repo := repoWith(t, `terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}
`)
	if v, err := providerbuild.Version(repo); err == nil || !strings.Contains(err.Error(), "tofu/2-workloads/versions.tf") {
		t.Errorf("Version = %q, %v; want an error naming tofu/2-workloads/versions.tf", v, err)
	}
}
