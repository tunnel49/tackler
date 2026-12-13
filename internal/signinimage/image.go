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
	"slices"
	"strings"
	"time"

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
// (emptied first), on the base image the repository names, read from registry if not "" (else
// from the base's own registry). r runs the Go toolchain with env's kept variables and the fixed
// Go settings (buildEnv).
func Build(r run.Runner, registry, repo, out string, env []string) (Image, error) {
	base, err := readBase(repo, registry)
	if err != nil {
		return Image{}, err
	}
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
		Env:  buildEnv(env),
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
	config, err := imageConfig(base.config, digest(tarball))
	if err != nil {
		return Image{}, err
	}
	layers := []any{}
	for _, l := range base.parsed.Layers {
		layers = append(layers, l)
	}
	manifest, _ := json.Marshal(map[string]any{
		"schemaVersion": 2, "mediaType": manifestType,
		"config": descriptor(configType, config),
		"layers": append(layers, descriptor(layerType, layer)),
	})
	for _, b := range append(base.layers, config, layer, manifest) {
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

// kept are the caller's variables the Go build gets: where the toolchain, its caches and the
// modules are, and how modules are fetched and checked. None of them changes what is built.
var kept = []string{
	"PATH", "HOME", "GOCACHE", "GOMODCACHE", "GOPATH", "TMPDIR",
	"GOPROXY", "GOSUMDB", "GONOSUMDB", "GONOPROXY", "GOPRIVATE", "GOINSECURE",
	"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "NO_PROXY", "no_proxy",
	"SSL_CERT_FILE", "SSL_CERT_DIR",
}

// fixed are the Go settings that change what is built, the same for every build: no Go
// environment file, the toolchain on PATH (install-toolchain pins it), no flags, no
// experiments, no FIPS module, no cgo, and the baseline amd64 instruction set.
var fixed = []string{
	"GOENV=off", "GOTOOLCHAIN=local", "GOFLAGS=", "GOEXPERIMENT=", "GOFIPS140=off",
	"CGO_ENABLED=0", "GOOS=linux", "GOARCH=amd64", "GOAMD64=v1",
}

// buildEnv is the Go build's environment: the kept variables of env, then the fixed settings.
func buildEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		if k, _, ok := strings.Cut(kv, "="); ok && slices.Contains(kept, k) {
			out = append(out, kv)
		}
	}
	return append(out, fixed...)
}

// imageConfig is the base's configuration with the program's layer (diffID) on top, with a
// history entry of its own (no time), the program as entry point, user 65532 (distroless's
// nonroot, whatever the base names), and no creation time.
func imageConfig(baseConfig []byte, diffID string) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(baseConfig))
	dec.UseNumber()
	var c map[string]any
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("the base image's configuration can't be read: %v", err)
	}
	delete(c, "created")
	inner, _ := c["config"].(map[string]any)
	if inner == nil {
		inner = map[string]any{}
	}
	inner["Entrypoint"] = []string{"/signin"}
	inner["User"] = "65532"
	c["config"] = inner
	rootfs, _ := c["rootfs"].(map[string]any)
	if rootfs == nil {
		rootfs = map[string]any{"type": "layers"}
	}
	ids, _ := rootfs["diff_ids"].([]any)
	rootfs["diff_ids"] = append(ids, diffID)
	c["rootfs"] = rootfs
	history, _ := c["history"].([]any)
	c["history"] = append(history, map[string]any{"created_by": "build-signin-image: go build ./cmd/signin"})
	return json.Marshal(c)
}

// programLayer is the layer holding only the program: its tar and that tar gzip-compressed.
// Nothing in it depends on when or where it is built: the file's time, owner and mode are fixed,
// and the gzip header names no file and no time.
func programLayer(program []byte) (tarball, layer []byte, err error) {
	var tb bytes.Buffer
	tw := tar.NewWriter(&tb)
	h := &tar.Header{Typeflag: tar.TypeReg, Name: "signin", Mode: 0o755, Size: int64(len(program)),
		Uid: 0, Gid: 0, ModTime: time.Unix(0, 0), Format: tar.FormatUSTAR}
	if err := tw.WriteHeader(h); err != nil {
		return nil, nil, err
	}
	if _, err := tw.Write(program); err != nil {
		return nil, nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, nil, err
	}
	var gz bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	zw.Header = gzip.Header{ModTime: time.Time{}, OS: 255}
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
