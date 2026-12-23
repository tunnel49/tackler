// Behaviour tests for `build-signin-image`, the Plan and Apply workflows' step that builds the
// sign-in service's image from the checked-out code (spec signin-image,
// openspec/changes/signin-deploy/specs/signin-image/spec.md). They call signinimage.Main
// in-process on a copy of the code the image is built from, with a runner that starts only the
// real Go toolchain and a stand-in registry serving the base image the copy names by digest.
package buildsigninimage_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/signinimage"
	"github.com/tunnel49/tackler/internal/testsupport/cachekey"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/registry"
)

// baseFile is where the repository names the base image, and baseRepo the repository it names.
const (
	baseFile = "internal/signinimage/base-image"
	baseRepo = "distroless/static-debian12"
)

// goEnv are the variables the Go toolchain needs from the test's own environment to build
// (caches, module proxy, the network proxy and its CA); nothing else is passed on.
var goEnv = []string{
	"HOME", "GOPATH", "GOCACHE", "GOMODCACHE", "GOPROXY", "GOSUMDB", "GONOSUMDB", "GOPRIVATE",
	"GOFLAGS", "GOTOOLCHAIN", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy",
	"NO_PROXY", "no_proxy", "SSL_CERT_FILE", "SSL_CERT_DIR",
}

// goOnly runs the Go toolchain and nothing else.
type goOnly struct{ t *testing.T }

func (g goOnly) Run(c run.Command) (run.Result, error) {
	if c.Name != "go" {
		g.t.Errorf("build-signin-image ran %s; only go is expected", c.Name)
	}
	return run.Exec{}.Run(c)
}

// workspace is a copy of what the image is built from: the module and its code.
func workspace(t *testing.T) string {
	t.Helper()
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{"go.mod", "go.sum", "cmd/signin", "internal"}
	var abs []string
	for _, p := range paths {
		abs = append(abs, filepath.Join(root, filepath.FromSlash(p)))
	}
	cachekey.Files(t, abs...)
	dst := t.TempDir()
	for _, p := range paths {
		copyTree(t, filepath.Join(root, filepath.FromSlash(p)), filepath.Join(dst, filepath.FromSlash(p)))
	}
	return dst
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		to := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(to, data, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

// layer is a gzip-compressed tar of files (name -> content).
func layer(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var tb bytes.Buffer
	tw := tar.NewWriter(&tb)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(tw, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write(tb.Bytes())
	_ = zw.Close()
	return gz.Bytes()
}

// base is the stand-in base image: its manifest's digest and its parts.
type base struct {
	digest, config string
	layers         []string
}

// baseHistory is the stand-in base's history: one entry for each of its layers, as the real
// base's.
var baseHistory = []map[string]any{
	{"created": "1970-01-01T00:00:00Z", "created_by": "bazel build //base:certificates", "comment": "stand-in"},
	{"created": "1970-01-01T00:00:00Z", "created_by": "bazel build //base:passwd"},
}

// serveBase puts a linux/amd64 base image of two layers, running as a non-root user, on reg.
func serveBase(t *testing.T, reg *registry.Server) base {
	t.Helper()
	return serveBaseAs(t, reg, map[string]any{"User": "65532"})
}

// serveBaseAs is serveBase with user (the configuration's "User" member, or none when user
// holds none) in the base's configuration.
func serveBaseAs(t *testing.T, reg *registry.Server, user map[string]any) base {
	t.Helper()
	var b base
	var descs []any
	for _, files := range []map[string]string{
		{"etc/ssl/certs/ca-certificates.crt": "stand-in CA bundle\n"},
		{"etc/passwd": "root:x:0:0:root:/root:/sbin/nologin\nnonroot:x:65532:65532:nonroot:/home/nonroot:/sbin/nologin\n"},
	} {
		l := layer(t, files)
		d := reg.AddBlob(baseRepo, l)
		b.layers = append(b.layers, d)
		descs = append(descs, map[string]any{"mediaType": "application/vnd.oci.image.layer.v1.tar+gzip", "digest": d, "size": len(l)})
	}
	config, _ := json.Marshal(map[string]any{
		"architecture": "amd64", "os": "linux", "created": "1970-01-01T00:00:00Z",
		"config":  withUser(user, map[string]any{"Env": []string{"PATH=/usr/local/bin:/usr/bin:/bin"}, "WorkingDir": "/home/nonroot"}),
		"rootfs":  map[string]any{"type": "layers", "diff_ids": []string{"sha256:" + strings.Repeat("1", 64), "sha256:" + strings.Repeat("2", 64)}},
		"history": baseHistory,
	})
	b.config = reg.AddBlob(baseRepo, config)
	manifest, _ := json.Marshal(map[string]any{
		"schemaVersion": 2, "mediaType": "application/vnd.oci.image.manifest.v1+json",
		"config": map[string]any{"mediaType": "application/vnd.oci.image.config.v1+json", "digest": b.config, "size": len(config)},
		"layers": descs,
	})
	b.digest = reg.AddManifest(baseRepo, manifest)
	return b
}

// withUser is config with the members of user added.
func withUser(user, config map[string]any) map[string]any {
	for k, v := range user {
		config[k] = v
	}
	return config
}

// nameBase makes the workspace name the base image as ref.
func nameBase(t *testing.T, ws, ref string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(ws, filepath.FromSlash(baseFile)), []byte(ref+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// built is one run of build-signin-image.
type built struct {
	res        inproc.Result
	runnerTemp string
	githubEnv  string // what it wrote to GITHUB_ENV
	settings   map[string]string
}

// build runs build-signin-image as the workflows' step does, from ws into a new runner
// temporary directory, with reg standing in for the base's registry.
func build(t *testing.T, ws string, reg *registry.Server, extra map[string]string) built {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("go is not on PATH: the build needs the Go toolchain")
	}
	githubEnv := filepath.Join(t.TempDir(), "github-env")
	if err := os.WriteFile(githubEnv, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	runnerTemp := t.TempDir()
	env := map[string]string{"PATH": filepath.Dir(goBin), "GITHUB_WORKSPACE": ws, "RUNNER_TEMP": runnerTemp, "GITHUB_ENV": githubEnv}
	for _, name := range goEnv {
		if v, ok := os.LookupEnv(name); ok {
			env[name] = v
		}
	}
	for k, v := range extra {
		env[k] = v
	}
	res := inproc.Invoke(t, inproc.Invocation{Env: env}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return signinimage.Main(goOnly{t}, reg.URL(), dir, nil, env, stdout, stderr)
	})
	data, err := os.ReadFile(githubEnv)
	if err != nil {
		t.Fatal(err)
	}
	settings := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			settings[k] = v
		}
	}
	return built{res, runnerTemp, string(data), settings}
}

// validBuild is "a valid build": a fresh workspace naming a base the stand-in registry serves.
func validBuild(t *testing.T, extra map[string]string) (built, *registry.Server, base) {
	t.Helper()
	reg := registry.New(t)
	b := serveBase(t, reg)
	ws := workspace(t)
	nameBase(t, ws, "gcr.io/"+baseRepo+"@"+b.digest)
	return build(t, ws, reg, extra), reg, b
}

func succeeded(t *testing.T, b built) {
	t.Helper()
	if b.res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout:\n%s\nstderr:\n%s", b.res.Code, b.res.Stdout, b.res.Stderr)
	}
}

var digestForm = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// readJSON reads the JSON file at path into v.
func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

type descriptor struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
}

type manifest struct {
	Config descriptor   `json:"config"`
	Layers []descriptor `json:"layers"`
}

// blob is the layout's blob of digest d, failing the test without one that matches it.
func blob(t *testing.T, layout, d string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(layout, "blobs", "sha256", strings.TrimPrefix(d, "sha256:")))
	if err != nil {
		t.Fatalf("the layout holds no blob %s: %v", d, err)
	}
	if registry.Digest(data) != d {
		t.Fatalf("the layout's blob %s has digest %s", d, registry.Digest(data))
	}
	return data
}

// Scenario: The image is handed on
func TestTheImageIsHandedOn(t *testing.T) {
	b, _, _ := validBuild(t, nil)
	succeeded(t, b)
	digest, layout := b.settings["SIGNIN_IMAGE"], b.settings["SIGNIN_IMAGE_LAYOUT"]
	if !digestForm.MatchString(digest) {
		t.Errorf("GITHUB_ENV's SIGNIN_IMAGE = %q, want sha256:<64 hexadecimal digits>\nGITHUB_ENV:\n%s", digest, b.githubEnv)
	}
	if rel, err := filepath.Rel(b.runnerTemp, layout); err != nil || !filepath.IsAbs(layout) || rel == "." || strings.HasPrefix(rel, "..") {
		t.Fatalf("GITHUB_ENV's SIGNIN_IMAGE_LAYOUT = %q, want a directory under RUNNER_TEMP %s", layout, b.runnerTemp)
	}
	var ociLayout struct {
		Version string `json:"imageLayoutVersion"`
	}
	readJSON(t, filepath.Join(layout, "oci-layout"), &ociLayout)
	if ociLayout.Version != "1.0.0" {
		t.Errorf("oci-layout's imageLayoutVersion = %q, want 1.0.0", ociLayout.Version)
	}
	var index struct {
		Manifests []descriptor `json:"manifests"`
	}
	readJSON(t, filepath.Join(layout, "index.json"), &index)
	if len(index.Manifests) != 1 || index.Manifests[0].Digest != digest {
		t.Fatalf("index.json names %v, want exactly one image, %s", index.Manifests, digest)
	}
	var m manifest
	if err := json.Unmarshal(blob(t, layout, digest), &m); err != nil {
		t.Fatalf("the image's manifest: %v", err)
	}
	for _, d := range append([]descriptor{m.Config}, m.Layers...) {
		if data := blob(t, layout, d.Digest); int64(len(data)) != d.Size {
			t.Errorf("blob %s holds %d bytes, the manifest says %d", d.Digest, len(data), d.Size)
		}
	}
	if len(m.Layers) == 0 {
		t.Errorf("the image's manifest names no layer")
	}
}

// builtImage is the built image's manifest, read from its layout.
func builtImage(t *testing.T, b built) (string, manifest) {
	t.Helper()
	layout := b.settings["SIGNIN_IMAGE_LAYOUT"]
	var m manifest
	if err := json.Unmarshal(blob(t, layout, b.settings["SIGNIN_IMAGE"]), &m); err != nil {
		t.Fatalf("the image's manifest: %v", err)
	}
	return layout, m
}

// tarEntries are the entries of a gzip-compressed tar.
func tarEntries(t *testing.T, gz []byte) map[*tar.Header][]byte {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatalf("the layer is not gzip-compressed: %v", err)
	}
	tr := tar.NewReader(zr)
	out := map[*tar.Header][]byte{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatalf("the layer is not a tar: %v", err)
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		out[h] = data
	}
}

// Scenario: What the image holds
func TestWhatTheImageHolds(t *testing.T) {
	b, _, base := validBuild(t, nil)
	succeeded(t, b)
	layout, m := builtImage(t, b)
	if len(m.Layers) != len(base.layers)+1 {
		t.Fatalf("the image has %d layers, want the base's %d and one more", len(m.Layers), len(base.layers))
	}
	for i, d := range base.layers {
		if m.Layers[i].Digest != d {
			t.Errorf("layer %d is %s, want the base's %s", i, m.Layers[i].Digest, d)
		}
	}
	entries := tarEntries(t, blob(t, layout, m.Layers[len(base.layers)].Digest))
	if len(entries) != 1 {
		t.Fatalf("the last layer holds %d entries, want one file", len(entries))
	}
	var program string
	for h, data := range entries {
		program = "/" + strings.TrimPrefix(h.Name, "/")
		if h.Typeflag != tar.TypeReg || h.Mode&0o111 == 0 {
			t.Errorf("%s is type %q mode %o, want an executable file", h.Name, h.Typeflag, h.Mode)
		}
		if !bytes.HasPrefix(data, []byte("\x7fELF")) {
			t.Errorf("%s is not a program (no ELF header)", h.Name)
		}
	}
	var config struct {
		OS           string `json:"os"`
		Architecture string `json:"architecture"`
		Config       struct {
			User       string   `json:"User"`
			Entrypoint []string `json:"Entrypoint"`
		} `json:"config"`
	}
	if err := json.Unmarshal(blob(t, layout, m.Config.Digest), &config); err != nil {
		t.Fatalf("the image's configuration: %v", err)
	}
	if config.OS != "linux" || config.Architecture != "amd64" {
		t.Errorf("the configuration names %s/%s, want linux/amd64", config.OS, config.Architecture)
	}
	if len(config.Config.Entrypoint) != 1 || config.Config.Entrypoint[0] != program {
		t.Errorf("the entry point is %q, want [%q]", config.Config.Entrypoint, program)
	}
	if u, _, _ := strings.Cut(config.Config.User, ":"); u == "" || u == "0" || u == "root" {
		t.Errorf("the configuration's user is %q, want one that is not root", config.Config.User)
	}
}

// Scenario: The image runs as 65532 whatever the base says (change signin-deploy-review-fixes)
func TestTheImageRunsAs65532WhateverTheBaseSays(t *testing.T) {
	for name, user := range map[string]map[string]any{
		"a base that names no user": {},
		"a base that names root":    {"User": "root"},
	} {
		t.Run(name, func(t *testing.T) {
			reg := registry.New(t)
			b := serveBaseAs(t, reg, user)
			ws := workspace(t)
			nameBase(t, ws, "gcr.io/"+baseRepo+"@"+b.digest)
			built := build(t, ws, reg, nil)
			succeeded(t, built)
			layout, m := builtImage(t, built)
			var config struct {
				Config struct {
					User *string `json:"User"`
				} `json:"config"`
			}
			if err := json.Unmarshal(blob(t, layout, m.Config.Digest), &config); err != nil {
				t.Fatalf("the image's configuration: %v", err)
			}
			if config.Config.User == nil || *config.Config.User != "65532" {
				got := "none"
				if config.Config.User != nil {
					got = *config.Config.User
				}
				t.Errorf("the configuration's user is %s, want 65532", got)
			}
		})
	}
}

// Scenario: The image's history matches its layers
func TestTheImagesHistoryMatchesItsLayers(t *testing.T) {
	b, _, _ := validBuild(t, nil)
	succeeded(t, b)
	layout, m := builtImage(t, b)
	var config struct {
		History []map[string]any `json:"history"`
	}
	if err := json.Unmarshal(blob(t, layout, m.Config.Digest), &config); err != nil {
		t.Fatalf("the image's configuration: %v", err)
	}
	var layered []map[string]any
	for _, h := range config.History {
		if h["empty_layer"] != true {
			layered = append(layered, h)
		}
	}
	if len(layered) != len(m.Layers) {
		t.Fatalf("the history has %d entries for layers, the image %d layers: want one entry for each\nhistory: %v", len(layered), len(m.Layers), config.History)
	}
	for i, want := range baseHistory {
		got, _ := json.Marshal(layered[i])
		w, _ := json.Marshal(want)
		if string(got) != string(w) {
			t.Errorf("history entry %d is %s, want the base's %s", i, got, w)
		}
	}
	last := layered[len(layered)-1]
	if by, _ := last["created_by"].(string); !strings.Contains(by, "build-signin-image") || !strings.Contains(by, "cmd/signin") {
		t.Errorf("the program's history entry's created_by is %q, want one naming the build of the sign-in program (build-signin-image, cmd/signin)", by)
	}
	if _, ok := last["created"]; ok {
		t.Errorf("the program's history entry holds a time %v, want none", last["created"])
	}
}

// byDigest is a request for the base's manifest or a blob, by digest.
var byDigest = regexp.MustCompile(`^/v2/` + regexp.QuoteMeta(baseRepo) + `/(manifests|blobs)/sha256:[0-9a-f]{64}$`)

// Scenario: The base is fetched by its digest only
// (requests for the registry's anonymous token, at the realm it names, name no image.)
func TestTheBaseIsFetchedByItsDigestOnly(t *testing.T) {
	b, reg, base := validBuild(t, nil)
	succeeded(t, b)
	manifests := 0
	for _, r := range reg.Requests() {
		if r.Path == "/token" {
			continue
		}
		if !byDigest.MatchString(r.Path) {
			t.Errorf("%s %s names neither the base nor a blob by digest", r.Method, r.Path)
		}
		if strings.Contains(r.Path, "/manifests/") {
			manifests++
			if !strings.HasSuffix(r.Path, "/"+base.digest) {
				t.Errorf("%s %s asks for a manifest other than the base's %s", r.Method, r.Path, base.digest)
			}
		}
	}
	if manifests == 0 {
		t.Errorf("no request asked for the base's manifest")
	}
}

// stopped checks "Stops": exit code 1, one line on stderr that starts with ::error::, and
// nothing written to GITHUB_ENV. It returns that line.
func stopped(t *testing.T, b built) string {
	t.Helper()
	if b.res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", b.res.Code, b.res.Stderr)
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimRight(b.res.Stderr, "\n"), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "::error::") {
		t.Errorf("want one ::error:: line on stderr, got:\n%s", b.res.Stderr)
	}
	if b.githubEnv != "" {
		t.Errorf("GITHUB_ENV written on a stop:\n%s", b.githubEnv)
	}
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}

func mentions(t *testing.T, msg string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(msg, w) {
			t.Errorf("the message does not name %q:\n%s", w, msg)
		}
	}
}

// Scenario: A base named by tag is refused
func TestABaseNamedByTagIsRefused(t *testing.T) {
	reg := registry.New(t)
	serveBase(t, reg)
	ws := workspace(t)
	ref := "gcr.io/" + baseRepo + ":nonroot"
	nameBase(t, ws, ref)
	b := build(t, ws, reg, nil)
	msg := stopped(t, b)
	mentions(t, msg, ref, "must be named by digest")
	for _, r := range reg.Requests() {
		t.Errorf("request to the stand-in registry: %s %s", r.Method, r.Path)
	}
}

// noImage checks that the build left no image under RUNNER_TEMP.
func noImage(t *testing.T, b built) {
	t.Helper()
	_ = filepath.Walk(b.runnerTemp, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			t.Errorf("the build left %s under RUNNER_TEMP", path)
		}
		return nil
	})
}

// Scenario: A part that doesn't match its digest
func TestAPartThatDoesntMatchItsDigest(t *testing.T) {
	for _, part := range []string{"manifest", "configuration", "layer"} {
		t.Run(part, func(t *testing.T) {
			reg := registry.New(t)
			base := serveBase(t, reg)
			asked := map[string]string{"manifest": base.digest, "configuration": base.config, "layer": base.layers[1]}[part]
			reg.Serve(asked, []byte(`{"not":"the part asked for"}`))
			ws := workspace(t)
			nameBase(t, ws, "gcr.io/"+baseRepo+"@"+base.digest)
			b := build(t, ws, reg, nil)
			mentions(t, stopped(t, b), asked)
			noImage(t, b)
		})
	}
}

// Scenario: The base registry fails
func TestTheBaseRegistryFails(t *testing.T) {
	reg := registry.New(t)
	base := serveBase(t, reg)
	const message = "registry stand-in is down for maintenance"
	reg.FailManifests(503, `{"errors":[{"code":"UNAVAILABLE","message":"`+message+`"}]}`)
	ws := workspace(t)
	nameBase(t, ws, "gcr.io/"+baseRepo+"@"+base.digest)
	b := build(t, ws, reg, nil)
	mentions(t, stopped(t, b), message)
	noImage(t, b)
}

// Scenario: The build only reads
func TestTheBuildOnlyReads(t *testing.T) {
	const ambient = "ya29.ambient"
	b, reg, _ := validBuild(t, map[string]string{"GOOGLE_OAUTH_ACCESS_TOKEN": ambient})
	succeeded(t, b)
	rs := reg.Requests()
	if len(rs) == 0 {
		t.Fatalf("no request to the stand-in registry")
	}
	for _, r := range rs {
		if r.Method != "GET" && r.Method != "HEAD" {
			t.Errorf("%s %s is neither a GET nor a HEAD", r.Method, r.Path)
		}
		if strings.Contains(r.Authorization+r.Query+r.Path, ambient) {
			t.Errorf("%s %s carries %s", r.Method, r.Path, ambient)
		}
	}
}

// blobs are the layout's blobs the built image refers to (its manifest, configuration and
// layers), by digest.
func blobs(t *testing.T, b built) map[string][]byte {
	t.Helper()
	layout, m := builtImage(t, b)
	out := map[string][]byte{b.settings["SIGNIN_IMAGE"]: blob(t, layout, b.settings["SIGNIN_IMAGE"])}
	for _, d := range append([]descriptor{m.Config}, m.Layers...) {
		out[d.Digest] = blob(t, layout, d.Digest)
	}
	return out
}

// Scenario: Two builds of one commit give one digest
func TestTwoBuildsOfOneCommitGiveOneDigest(t *testing.T) {
	reg := registry.New(t)
	base := serveBase(t, reg)
	ref := "gcr.io/" + baseRepo + "@" + base.digest
	first := workspace(t)
	nameBase(t, first, ref)
	one := build(t, first, reg, nil)
	succeeded(t, one)

	// Later, in another directory, with an untracked file in the checkout and every file's
	// modification time now.
	time.Sleep(1100 * time.Millisecond)
	second := workspace(t)
	nameBase(t, second, ref)
	if err := os.WriteFile(filepath.Join(second, "untracked.txt"), []byte("not committed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	two := build(t, second, reg, nil)
	succeeded(t, two)

	if one.runnerTemp == two.runnerTemp || first == second {
		t.Fatalf("the builds share a directory")
	}
	if one.settings["SIGNIN_IMAGE"] != two.settings["SIGNIN_IMAGE"] {
		t.Errorf("the builds name %s and %s, want one digest", one.settings["SIGNIN_IMAGE"], two.settings["SIGNIN_IMAGE"])
	}
	a, b := blobs(t, one), blobs(t, two)
	for d, content := range a {
		if !bytes.Equal(content, b[d]) {
			t.Errorf("blob %s differs between the builds", d)
		}
	}
	if len(a) != len(b) {
		t.Errorf("the builds' images refer to %d and %d blobs", len(a), len(b))
	}
}

// Scenario: The caller's Go settings don't change the digest
func TestTheCallersGoSettingsDontChangeTheDigest(t *testing.T) {
	reg := registry.New(t)
	base := serveBase(t, reg)
	ws := workspace(t)
	nameBase(t, ws, "gcr.io/"+baseRepo+"@"+base.digest)
	plain := build(t, ws, reg, nil)
	succeeded(t, plain)

	goenv := filepath.Join(t.TempDir(), "go.env")
	if err := os.WriteFile(goenv, []byte("GOFLAGS=-ldflags=-s\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, setting := range []map[string]string{
		{"GOFLAGS": "-ldflags=-s"},
		{"GOAMD64": "v3"},
		{"GOFIPS140": "latest"},
		{"GOEXPERIMENT": "arenas"},
		{"CGO_ENABLED": "1"},
		{"GOENV": goenv},
	} {
		for name, value := range setting {
			t.Run(name, func(t *testing.T) {
				b := build(t, ws, reg, setting)
				succeeded(t, b)
				if b.settings["SIGNIN_IMAGE"] != plain.settings["SIGNIN_IMAGE"] {
					t.Errorf("with %s=%s the build names %s, without it %s: want one digest", name, value, b.settings["SIGNIN_IMAGE"], plain.settings["SIGNIN_IMAGE"])
				}
			})
		}
	}
}

// Scenario: A change to the program changes the digest
func TestAChangeToTheProgramChangesTheDigest(t *testing.T) {
	reg := registry.New(t)
	base := serveBase(t, reg)
	ref := "gcr.io/" + baseRepo + "@" + base.digest
	ws := workspace(t)
	nameBase(t, ws, ref)
	before := build(t, ws, reg, nil)
	succeeded(t, before)
	changed := "package main\n\nfunc init() { println(\"a change to the sign-in program\") }\n"
	if err := os.WriteFile(filepath.Join(ws, "cmd", "signin", "changed.go"), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	after := build(t, ws, reg, nil)
	succeeded(t, after)
	if before.settings["SIGNIN_IMAGE"] == after.settings["SIGNIN_IMAGE"] {
		t.Errorf("both builds name %s, want different digests", before.settings["SIGNIN_IMAGE"])
	}
}

// signinPackages are the packages under internal/ that the sign-in program is made of. Every
// change to one of them redeploys the sign-in service, so a package that Plan or Apply also
// uses belongs here only when it is small and seldom changes.
var signinPackages = []string{"appmodules", "ghanswer", "signin"}

// Scenario: A change to the rest of Tackler keeps the digest
func TestAChangeToTheRestOfTacklerKeepsTheDigest(t *testing.T) {
	reg := registry.New(t)
	base := serveBase(t, reg)
	ws := workspace(t)
	nameBase(t, ws, "gcr.io/"+baseRepo+"@"+base.digest)
	before := build(t, ws, reg, nil)
	succeeded(t, before)

	changed := changePackages(t, filepath.Join(ws, "internal"), signinPackages)
	for _, name := range []string{"stage", "planid", "signinimage"} {
		if !slices.Contains(changed, name) {
			t.Fatalf("the test changed %q, want internal/%s among them", changed, name)
		}
	}
	after := build(t, ws, reg, nil)
	succeeded(t, after)
	if before.settings["SIGNIN_IMAGE"] != after.settings["SIGNIN_IMAGE"] {
		t.Errorf("a change outside the sign-in program gives a new image: it uses a package under internal/ other than %q (see go list -deps ./cmd/signin)", signinPackages)
	}
}

// changePackages adds a file that changes what is built to every package directly under dir but
// those in except, and returns the names of those it changed.
func changePackages(t *testing.T, dir string, except []string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var changed []string
	for _, e := range entries {
		sources, _ := filepath.Glob(filepath.Join(dir, e.Name(), "*.go"))
		if len(sources) == 0 || slices.Contains(except, e.Name()) {
			continue
		}
		// Every package here is named as its directory.
		source := "package " + e.Name() + "\n\nfunc init() { println(\"a change to " + e.Name() + "\") }\n"
		if err := os.WriteFile(filepath.Join(dir, e.Name(), "changed.go"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		changed = append(changed, e.Name())
	}
	return changed
}
