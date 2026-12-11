package providerbuild_test

import (
	"github.com/tunnel49/tackler/internal/providerbuild"

	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
)

func TestBuild(t *testing.T) {
	repo := t.TempDir()
	_ = os.MkdirAll(filepath.Join(repo, "cmd", "terraform-provider-github"), 0o755)
	_ = os.WriteFile(filepath.Join(repo, "cmd", "terraform-provider-github", "main.go"), []byte("package main\n\nvar version = \"0.0.1\"\n"), 0o644)
	work := filepath.Join(t.TempDir(), "w")

	f := &run.Fake{OnRun: func(c run.Call) { // what `go build -o <bin>` leaves behind
		_ = os.WriteFile(c.Args[4], []byte("binary"), 0o755)
	}}
	rc, err := providerbuild.Build(context.Background(), f, repo, work)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Lines(); len(got) != 1 || !strings.HasPrefix(got[0], "go build -trimpath") || f.Calls[0].Opts.Env["CGO_ENABLED"] != "0" {
		t.Fatalf("calls: %v", got)
	}
	z := filepath.Join(work, "mirror", "tunnel49.local", "tackler", "github", "terraform-provider-github_0.0.1_"+runtime.GOOS+"_"+runtime.GOARCH+".zip")
	zr, err := zip.OpenReader(z)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	if len(zr.File) != 1 || zr.File[0].Name != "terraform-provider-github_v0.0.1" || zr.File[0].Mode().Perm()&0o100 == 0 {
		t.Fatalf("zip: %+v", zr.File)
	}
	b, _ := os.ReadFile(rc)
	if !strings.Contains(string(b), `path    = "`+filepath.Join(work, "mirror")+`"`) || !strings.Contains(string(b), "direct {") {
		t.Fatalf("tofurc: %s", b)
	}
}

func TestVersionMissing(t *testing.T) {
	repo := t.TempDir()
	_ = os.MkdirAll(filepath.Join(repo, "cmd", "terraform-provider-github"), 0o755)
	_ = os.WriteFile(filepath.Join(repo, "cmd", "terraform-provider-github", "main.go"), []byte("package main\n"), 0o644)
	if _, err := providerbuild.Version(repo); err == nil {
		t.Fatal("want an error")
	}
}
