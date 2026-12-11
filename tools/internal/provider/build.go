// Package provider builds tackler's OpenTofu provider into a filesystem mirror.
//
// No registry for ours: OpenTofu installs tunnel49.local/tunnel49/tackler only from this mirror.
// Providers for other systems (Gandi, Google) come from the OpenTofu registry, pinned by each
// root's .terraform.lock.hcl. Packed layout (a zip), so `tofu init` copies the binary into
// tofu/2-workloads/.terraform rather than linking to the mirror: Plan hands that directory to
// Apply, which then runs the same binary.
package provider

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/tunnel49/tackler/tools/internal/run"
)

var versionLine = regexp.MustCompile(`(?m)^var version = "([^"]+)"$`)

// Version reads the provider version from provider/main.go.
func Version(repoDir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(repoDir, "provider", "main.go"))
	if err != nil {
		return "", err
	}
	m := versionLine.FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf(`no 'var version = "…"' in provider/main.go`)
	}
	return string(m[1]), nil
}

// CLIConfig is the tofurc that installs ours from the mirror and everything else directly.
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

// Build compiles the provider for this machine into <work>/mirror and writes <work>/tofurc.
// It returns the tofurc path, for TF_CLI_CONFIG_FILE.
func Build(ctx context.Context, r run.Runner, repoDir, work string) (string, error) {
	version, err := Version(repoDir)
	if err != nil {
		return "", err
	}
	_ = os.RemoveAll(work)
	mirror := filepath.Join(work, "mirror")
	pkgDir := filepath.Join(mirror, "tunnel49.local", "tunnel49", "tackler")
	binDir := filepath.Join(work, "bin")
	for _, d := range []string{pkgDir, binDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", err
		}
	}
	bin := "terraform-provider-tackler_v" + version
	if _, err := run.Output(ctx, r, "go", []string{"build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(binDir, bin), "."},
		run.Opts{Dir: filepath.Join(repoDir, "provider"), Env: map[string]string{"CGO_ENABLED": "0"}}); err != nil {
		return "", err
	}
	zipPath := filepath.Join(pkgDir, fmt.Sprintf("terraform-provider-tackler_%s_%s_%s.zip", version, runtime.GOOS, runtime.GOARCH))
	if err := zipFile(zipPath, filepath.Join(binDir, bin)); err != nil {
		return "", err
	}
	rc := filepath.Join(work, "tofurc")
	if err := os.WriteFile(rc, []byte(CLIConfig(mirror)), 0o644); err != nil {
		return "", err
	}
	return rc, nil
}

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
	defer out.Close()
	zw := zip.NewWriter(out)
	h := &zip.FileHeader{Name: filepath.Base(src), Method: zip.Deflate}
	h.SetMode(0o755)
	w, err := zw.CreateHeader(h)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, in); err != nil {
		return err
	}
	return zw.Close()
}
