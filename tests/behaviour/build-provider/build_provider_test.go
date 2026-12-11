package behaviour_test

// Behaviour test: the built command builds the real provider with the real Go toolchain, and
// tofu installs it from the mirror the way the workflows do. Skipped with -short.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

func TestBuildsAndTofuInstallsIt(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the provider")
	}
	bin := clitest.Build(t, "./cmd/build-provider")
	repo, _ := filepath.Abs("../../..")
	tmp := t.TempDir()
	githubEnv := filepath.Join(tmp, "github_env")
	_ = os.WriteFile(githubEnv, nil, 0o644)
	cmd := exec.Command(bin)
	cmd.Dir = repo
	cmd.Env = append(os.Environ(), "GITHUB_WORKSPACE="+repo, "RUNNER_TEMP="+tmp, "GITHUB_ENV="+githubEnv)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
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
		t.Skip("no tofu on PATH: built, not installed")
	}
	dir := filepath.Join(tmp, "root")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`terraform {
  required_providers {
    github = { source = "tunnel49.local/tackler/github" }
  }
}
`), 0o644)
	init := exec.Command(tofu, "init", "-input=false", "-no-color")
	init.Dir = dir
	init.Env = append(os.Environ(), "TF_CLI_CONFIG_FILE="+rc)
	if out, err := init.CombinedOutput(); err != nil || !strings.Contains(string(out), "Installed tunnel49.local/tackler/github") {
		t.Fatalf("tofu init: %v\n%s", err, out)
	}
}

func TestNoProviderSourceIsAnnotated(t *testing.T) {
	bin := clitest.Build(t, "./cmd/build-provider")
	ws := t.TempDir()
	f := clitest.NewFake(t, false)
	res := f.Run(bin, ws, map[string]string{"GITHUB_WORKSPACE": ws, "RUNNER_TEMP": t.TempDir()})
	if res.Code != 1 || !strings.Contains(res.Output, "::error title=build-provider::") {
		t.Fatalf("%+v", res)
	}
}
