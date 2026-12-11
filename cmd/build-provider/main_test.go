package main

// Behaviour test: builds the real provider from cmd/terraform-provider-github with the real Go toolchain, and,
// when tofu is on PATH, has `tofu init` install it from the mirror the way the workflows do.
// Skipped with -short.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
)

func TestBuildsAndTofuInstallsIt(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the provider")
	}
	repo, _ := filepath.Abs("../..")
	tmp := t.TempDir()
	githubEnv := filepath.Join(tmp, "github_env")
	_ = os.WriteFile(githubEnv, nil, 0o644)
	vars := map[string]string{"GITHUB_WORKSPACE": repo, "RUNNER_TEMP": tmp, "GITHUB_ENV": githubEnv}
	var out strings.Builder
	if code := cli(context.Background(), func(k string) string { return vars[k] }, run.Exec{}, &out); code != 0 {
		t.Fatalf("code %d: %s", code, out.String())
	}
	b, _ := os.ReadFile(githubEnv)
	rc, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "TF_CLI_CONFIG_FILE=")
	if !ok {
		t.Fatalf("GITHUB_ENV: %q", b)
	}

	tofu, err := exec.LookPath("tofu")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("no tofu on PATH: ci must install OpenTofu before the tests")
		}
		t.Log("no tofu on PATH: built, not installed")
		return
	}
	dir := filepath.Join(tmp, "root")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`terraform {
  required_providers {
    github = { source = "tunnel49.local/tackler/github" }
  }
}
`), 0o644)
	cmd := exec.Command(tofu, "init", "-input=false", "-no-color")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TF_CLI_CONFIG_FILE="+rc)
	if b, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(b), "Installed tunnel49.local/tackler/github") {
		t.Fatalf("tofu init: %v\n%s", err, b)
	}
}

func TestNoProviderSource(t *testing.T) {
	vars := map[string]string{"GITHUB_WORKSPACE": t.TempDir(), "RUNNER_TEMP": t.TempDir()}
	var out strings.Builder
	if code := cli(context.Background(), func(k string) string { return vars[k] }, &run.Fake{}, &out); code != 1 || !strings.Contains(out.String(), "::error title=build-provider::") {
		t.Fatalf("code %d, %q", code, out.String())
	}
}
