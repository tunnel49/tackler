// Package providerbuild builds Tackler's GitHub provider (cmd/terraform-provider-github) into a
// packed filesystem mirror and writes the OpenTofu CLI configuration that installs it from
// there (openspec/changes/archive/2026-12-12-stage-2-labels/design.md, Decision 1). Packed (a zip), so `tofu init`
// unpacks the provider into the stage's .terraform/ as a regular file, which the sealed plan
// carries to Apply, instead of linking to the build.
package providerbuild

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Source is the provider's source address.
const Source = "tunnel49.local/tackler/github"

// mainDir is the provider's main package, and versionsFile the stage code that requires it,
// both relative to the repository.
const (
	mainDir      = "cmd/terraform-provider-github"
	versionsFile = "tofu/2-workloads/versions.tf"
)

// requirement is the provider's entry in versionsFile's required_providers: its source, then
// its version.
var requirement = regexp.MustCompile(`source\s*=\s*"` + regexp.QuoteMeta(Source) + `"\s*\n\s*version\s*=\s*"([^"]+)"`)

// Version is the provider version stage 2 requires: the one source of it, which the lock file
// follows (tofu init) and the mirrors are built under.
func Version(repo string) (string, error) {
	b, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(versionsFile)))
	if err != nil {
		return "", err
	}
	m := requirement.FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf("%s requires no version of %s (source, then version)", versionsFile, Source)
	}
	return string(m[1]), nil
}

// CLIConfig is a CLI configuration that installs tunnel49.local/*/* from mirror only and
// everything else directly.
func CLIConfig(mirror string) string {
	return fmt.Sprintf(`provider_installation {
  filesystem_mirror {
    path    = %q
    include = ["tunnel49.local/*/*"]
  }
  direct {
    exclude = ["tunnel49.local/*/*"]
  }
}
`, mirror)
}

// Build builds the provider of the repository at repo for this machine into a packed mirror
// under work (emptied first) and writes the CLI configuration beside it. It returns the
// configuration's path, for TF_CLI_CONFIG_FILE. r runs the Go toolchain; env is its environment.
func Build(r run.Runner, repo, work string, env []string) (string, error) {
	version, err := Version(repo)
	if err != nil {
		return "", err
	}
	if err := os.RemoveAll(work); err != nil {
		return "", err
	}
	mirror := filepath.Join(work, "mirror")
	pkgDir := filepath.Join(mirror, filepath.FromSlash(Source))
	binDir := filepath.Join(work, "bin")
	for _, d := range []string{pkgDir, binDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", err
		}
	}
	// The same commit builds the same bytes: Plan's tofu init records the build's hash and
	// Apply builds again, so neither the checkout's path nor its state (VCS stamp) goes in.
	bin := filepath.Join(binDir, "terraform-provider-github_v"+version)
	res, err := r.Run(run.Command{
		Name: "go",
		Args: []string{"build", "-trimpath", "-buildvcs=false", "-o", bin, "."},
		Dir:  filepath.Join(repo, filepath.FromSlash(mainDir)),
		Env:  append(append([]string{}, env...), "CGO_ENABLED=0"),
	})
	if err != nil {
		return "", fmt.Errorf("go build: %w", err)
	}
	if res.Code != 0 {
		return "", fmt.Errorf("go build exited %d: %s", res.Code, strings.TrimSpace(res.Stderr))
	}
	zipPath := filepath.Join(pkgDir, fmt.Sprintf("terraform-provider-github_%s_%s_%s.zip", version, runtime.GOOS, runtime.GOARCH))
	if err := zipFile(zipPath, bin); err != nil {
		return "", err
	}
	rc := filepath.Join(work, "tofu.tfrc")
	if err := os.WriteFile(rc, []byte(CLIConfig(mirror)), 0o644); err != nil {
		return "", err
	}
	return rc, nil
}

// zipFile writes a zip at dst holding src, executable, under its base name.
func zipFile(dst, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(out)
	h := &zip.FileHeader{Name: filepath.Base(src), Method: zip.Deflate}
	h.SetMode(0o755)
	w, err := zw.CreateHeader(h)
	if err == nil {
		_, err = io.Copy(w, in)
	}
	if err == nil {
		err = zw.Close()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}
