// Package signinimage builds the sign-in service's container image from the checked-out code as
// an OCI image layout (openspec/changes/signin-deploy/design.md, Decisions 3 and 4).
package signinimage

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

	"github.com/tunnel49/tackler/internal/run"
)

// mainDir is the sign-in program's main package, relative to the repository.
const mainDir = "cmd/signin"

const (
	manifestType = "application/vnd.oci.image.manifest.v1+json"
	configType   = "application/vnd.oci.image.config.v1+json"
	layerType    = "application/vnd.oci.image.layer.v1.tar+gzip"
)

// Image is a built image: its manifest's digest and the OCI image layout it is in.
type Image struct {
	Digest string // sha256:<hex>
	Dir    string
}

// Build builds the sign-in image of the repository at repo into an OCI image layout at out
// (emptied first). r runs the Go toolchain with env.
func Build(r run.Runner, repo, out string, env []string) (Image, error) {
	if err := os.RemoveAll(out); err != nil {
		return Image{}, err
	}
	if err := os.MkdirAll(filepath.Join(out, "blobs", "sha256"), 0o755); err != nil {
		return Image{}, err
	}
	bin := filepath.Join(filepath.Dir(out), filepath.Base(out)+"-signin")
	defer os.Remove(bin)
	res, err := r.Run(run.Command{
		Name: "go",
		Args: []string{"build", "-trimpath", "-buildvcs=false", "-o", bin, "."},
		Dir:  filepath.Join(repo, filepath.FromSlash(mainDir)),
		Env:  append(append([]string{}, env...), "CGO_ENABLED=0", "GOOS=linux", "GOARCH=amd64"),
	})
	if f := res.Failed(err); f != nil {
		return Image{}, fmt.Errorf("go build of the sign-in program failed: %w", f)
	}
	program, err := os.ReadFile(bin)
	if err != nil {
		return Image{}, err
	}
	tarball, layer, err := programLayer(program)
	if err != nil {
		return Image{}, err
	}
	config, _ := json.Marshal(map[string]any{
		"architecture": "amd64", "os": "linux",
		"config": map[string]any{"Entrypoint": []string{"/signin"}},
		"rootfs": map[string]any{"type": "layers", "diff_ids": []string{digest(tarball)}},
	})
	manifest, _ := json.Marshal(map[string]any{
		"schemaVersion": 2, "mediaType": manifestType,
		"config": descriptor(configType, config),
		"layers": []any{descriptor(layerType, layer)},
	})
	for _, b := range [][]byte{config, layer, manifest} {
		if err := writeBlob(out, b); err != nil {
			return Image{}, err
		}
	}
	index, _ := json.Marshal(map[string]any{"schemaVersion": 2, "mediaType": "application/vnd.oci.image.index.v1+json",
		"manifests": []any{descriptor(manifestType, manifest)}})
	if err := os.WriteFile(filepath.Join(out, "index.json"), index, 0o644); err != nil {
		return Image{}, err
	}
	if err := os.WriteFile(filepath.Join(out, "oci-layout"), []byte(`{"imageLayoutVersion":"1.0.0"}`), 0o644); err != nil {
		return Image{}, err
	}
	return Image{Digest: digest(manifest), Dir: out}, nil
}

// programLayer is the layer holding only the program: its tar and that tar gzip-compressed.
func programLayer(program []byte) (tarball, layer []byte, err error) {
	var tb bytes.Buffer
	tw := tar.NewWriter(&tb)
	if err := tw.WriteHeader(&tar.Header{Name: "signin", Mode: 0o755, Size: int64(len(program)), Typeflag: tar.TypeReg}); err != nil {
		return nil, nil, err
	}
	if _, err := tw.Write(program); err != nil {
		return nil, nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, nil, err
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	if _, err := zw.Write(tb.Bytes()); err != nil {
		return nil, nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, nil, err
	}
	return tb.Bytes(), gz.Bytes(), nil
}

func writeBlob(out string, b []byte) error {
	s := sha256.Sum256(b)
	return os.WriteFile(filepath.Join(out, "blobs", "sha256", hex.EncodeToString(s[:])), b, 0o644)
}

func descriptor(mediaType string, b []byte) map[string]any {
	return map[string]any{"mediaType": mediaType, "digest": digest(b), "size": len(b)}
}

func digest(b []byte) string {
	s := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(s[:])
}
