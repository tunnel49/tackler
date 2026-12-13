// Package consoleimage builds the console's OCI image reproducibly from the checked-out code and
// pushes it to a container registry by digest (openspec/specs/console-image; design.md of
// console-sign-in, Decisions 4 and 6).
package consoleimage

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/run"
)

// Paths in the repository the image is built from.
const (
	mainDir   = "cmd/console"
	caBundle  = "internal/consoleimage/ca-certificates.crt"
	caSum     = "internal/consoleimage/ca-certificates.crt.sha256"
	appsDir   = "config/github/apps"
	mediaType = "application/vnd.oci.image.manifest.v1+json"
)

// Image is a built image: its manifest's digest and the OCI layout it is in.
type Image struct {
	Digest string // sha256:<hex>
	Dir    string
}

// file is one entry of the image's layer.
type file struct {
	name string
	mode int64
	data []byte // nil for a directory
}

// Build builds the console of the repository at repo into an OCI layout at out (emptied first).
// r runs the Go toolchain with env.
func Build(r run.Runner, repo, out string, env []string) (Image, error) {
	ca, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(caBundle)))
	if err != nil {
		return Image{}, fmt.Errorf("the CA bundle %s can't be read: %v", caBundle, err)
	}
	want, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(caSum)))
	if err != nil {
		return Image{}, fmt.Errorf("the CA bundle's checksum %s can't be read: %v", caSum, err)
	}
	if got := sum(ca); got != strings.TrimSpace(string(want)) {
		return Image{}, fmt.Errorf("the CA bundle %s has SHA-256 %s, but %s pins %s", caBundle, got, caSum, strings.TrimSpace(string(want)))
	}
	manifest, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(appsDir), "signin.json"))
	if err != nil {
		return Image{}, fmt.Errorf("the sign-in App's manifest can't be read: %v", err)
	}
	if err := os.RemoveAll(out); err != nil {
		return Image{}, err
	}
	if err := os.MkdirAll(filepath.Join(out, "blobs", "sha256"), 0o755); err != nil {
		return Image{}, err
	}
	bin := filepath.Join(filepath.Dir(out), filepath.Base(out)+"-console")
	defer os.Remove(bin)
	res, err := r.Run(run.Command{
		Name: "go",
		Args: []string{"build", "-trimpath", "-buildvcs=false", "-ldflags=-buildid=", "-o", bin, "."},
		Dir:  filepath.Join(repo, filepath.FromSlash(mainDir)),
		Env:  append(append([]string{}, env...), "CGO_ENABLED=0", "GOOS=linux", "GOARCH=amd64", "GOFLAGS="),
	})
	if f := res.Failed(err); f != nil {
		return Image{}, fmt.Errorf("go build of the console failed: %w", f)
	}
	binary, err := os.ReadFile(bin)
	if err != nil {
		return Image{}, err
	}
	files := []file{
		{name: "config/", mode: 0o755}, {name: "config/signin.json", mode: 0o644, data: manifest},
		{name: "console", mode: 0o755, data: binary},
		{name: "etc/", mode: 0o755}, {name: "etc/ssl/", mode: 0o755}, {name: "etc/ssl/certs/", mode: 0o755},
		{name: "etc/ssl/certs/ca-certificates.crt", mode: 0o644, data: ca},
	}
	if id, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(appsDir), "signin.client-id")); err == nil {
		files = append(files, file{name: "config/signin.client-id", mode: 0o644, data: id})
	}
	return write(out, files)
}

// write writes the image of files (one layer) into the OCI layout at out.
func write(out string, files []file) (Image, error) {
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	var tarball bytes.Buffer
	tw := tar.NewWriter(&tarball)
	for _, f := range files {
		h := &tar.Header{Name: f.name, Mode: f.mode, ModTime: time.Unix(0, 0), Format: tar.FormatUSTAR}
		if f.data == nil {
			h.Typeflag = tar.TypeDir
		} else {
			h.Typeflag, h.Size = tar.TypeReg, int64(len(f.data))
		}
		if err := tw.WriteHeader(h); err != nil {
			return Image{}, err
		}
		if _, err := tw.Write(f.data); err != nil {
			return Image{}, err
		}
	}
	if err := tw.Close(); err != nil {
		return Image{}, err
	}
	var layer bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&layer, gzip.BestCompression)
	if _, err := zw.Write(tarball.Bytes()); err != nil {
		return Image{}, err
	}
	if err := zw.Close(); err != nil {
		return Image{}, err
	}
	config, _ := json.Marshal(map[string]any{
		"architecture": "amd64", "os": "linux",
		"config": map[string]any{
			"User": "65532:65532", "Entrypoint": []string{"/console"}, "WorkingDir": "/",
			"Env": []string{"SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt", "CONFIG_DIR=/config"},
		},
		"rootfs": map[string]any{"type": "layers", "diff_ids": []string{"sha256:" + sum(tarball.Bytes())}},
	})
	manifest, _ := json.Marshal(map[string]any{
		"schemaVersion": 2, "mediaType": mediaType,
		"config": descriptor("application/vnd.oci.image.config.v1+json", config),
		"layers": []any{descriptor("application/vnd.oci.image.layer.v1.tar+gzip", layer.Bytes())},
	})
	for _, b := range [][]byte{config, layer.Bytes(), manifest} {
		if err := os.WriteFile(filepath.Join(out, "blobs", "sha256", sum(b)), b, 0o644); err != nil {
			return Image{}, err
		}
	}
	digest := "sha256:" + sum(manifest)
	index, _ := json.Marshal(map[string]any{"schemaVersion": 2, "mediaType": "application/vnd.oci.image.index.v1+json",
		"manifests": []any{map[string]any{"mediaType": mediaType, "digest": digest, "size": len(manifest)}}})
	if err := os.WriteFile(filepath.Join(out, "index.json"), index, 0o644); err != nil {
		return Image{}, err
	}
	if err := os.WriteFile(filepath.Join(out, "oci-layout"), []byte(`{"imageLayoutVersion":"1.0.0"}`), 0o644); err != nil {
		return Image{}, err
	}
	return Image{Digest: digest, Dir: out}, nil
}

func descriptor(mediaType string, b []byte) map[string]any {
	return map[string]any{"mediaType": mediaType, "digest": "sha256:" + sum(b), "size": len(b)}
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
