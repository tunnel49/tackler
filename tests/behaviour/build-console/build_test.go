// Behaviour tests for `build-console`, the Plan and Apply workflows' step that builds the
// console's OCI image from the checked-out code (openspec/specs/console-image). They call
// consoleimage.Main in-process with a runner that starts only the real Go toolchain, on a copy
// of the code the image is built from.
package buildconsole_test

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
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/consoleimage"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/cachekey"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// goEnv are the variables the Go toolchain needs from the test's own environment.
var goEnv = []string{
	"HOME", "GOPATH", "GOCACHE", "GOMODCACHE", "GOPROXY", "GOSUMDB", "GONOSUMDB", "GOPRIVATE",
	"GOFLAGS", "GOTOOLCHAIN", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy",
	"NO_PROXY", "no_proxy", "SSL_CERT_FILE", "SSL_CERT_DIR",
}

// goOnly runs the Go toolchain and nothing else.
type goOnly struct{ t *testing.T }

func (g goOnly) Run(c run.Command) (run.Result, error) {
	if c.Name != "go" {
		g.t.Errorf("build-console ran %s; only go is expected", c.Name)
	}
	return run.Exec{}.Run(c)
}

// workspace is a copy of what the image is built from: the module, the console's code and the
// sign-in App's files.
func workspace(t *testing.T) string {
	t.Helper()
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	cachekey.Files(t, filepath.Join(root, "go.mod"), filepath.Join(root, "go.sum"), filepath.Join(root, "cmd"),
		filepath.Join(root, "internal"), filepath.Join(root, "config", "github", "apps"))
	dst := t.TempDir()
	for _, p := range []string{"go.mod", "go.sum", "cmd/console", "internal", "config/github/apps"} {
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

// built is one run of build-console.
type built struct {
	res      inproc.Result
	settings map[string]string // what it handed on through GITHUB_ENV
}

// build runs build-console as the workflows' step does, from ws into a new runner temporary
// directory.
func build(t *testing.T, ws string, extra map[string]string) built {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("go is not on PATH")
	}
	githubEnv := filepath.Join(t.TempDir(), "github-env")
	if err := os.WriteFile(githubEnv, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"PATH": filepath.Dir(goBin), "GITHUB_WORKSPACE": ws, "RUNNER_TEMP": t.TempDir(), "GITHUB_ENV": githubEnv}
	for _, name := range goEnv {
		if v, ok := os.LookupEnv(name); ok {
			env[name] = v
		}
	}
	for k, v := range extra {
		env[k] = v
	}
	res := inproc.Invoke(t, inproc.Invocation{Env: env}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return consoleimage.Main(goOnly{t}, dir, nil, env, stdout, stderr)
	})
	data, _ := os.ReadFile(githubEnv)
	settings := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			settings[k] = v
		}
	}
	return built{res, settings}
}

// mustBuild is build that must succeed.
func mustBuild(t *testing.T, ws string) built {
	t.Helper()
	b := build(t, ws, nil)
	if b.res.Code != 0 {
		t.Fatalf("build-console exited %d\nstdout:\n%s\nstderr:\n%s", b.res.Code, b.res.Stdout, b.res.Stderr)
	}
	return b
}

// blobs are the image's blobs, by digest.
func blobs(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	entries, err := os.ReadDir(filepath.Join(dir, "blobs", "sha256"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, "blobs", "sha256", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out["sha256:"+e.Name()] = data
	}
	return out
}

// Scenario: The same code gives the same digest
func TestTheSameCodeGivesTheSameDigest(t *testing.T) {
	ws := workspace(t)
	first := mustBuild(t, ws)
	second := mustBuild(t, workspace(t))
	d1, d2 := first.settings["CONSOLE_IMAGE"], second.settings["CONSOLE_IMAGE"]
	if d1 == "" || d1 != d2 {
		t.Fatalf("digests %q and %q, want the same", d1, d2)
	}
	if first.settings["CONSOLE_IMAGE_DIR"] == second.settings["CONSOLE_IMAGE_DIR"] {
		t.Fatalf("both builds went to %s", first.settings["CONSOLE_IMAGE_DIR"])
	}
	b1, b2 := blobs(t, first.settings["CONSOLE_IMAGE_DIR"]), blobs(t, second.settings["CONSOLE_IMAGE_DIR"])
	if len(b1) != 3 || len(b1) != len(b2) {
		t.Fatalf("%d and %d blobs, want 3 each (config, layer, manifest)", len(b1), len(b2))
	}
	for d, data := range b1 {
		if !bytes.Equal(data, b2[d]) {
			t.Errorf("blob %s differs between the builds", d)
		}
	}
	if _, ok := b1[d1]; !ok {
		t.Errorf("the digest %s names no blob", d1)
	}
}

// image reads the built image: its config, and its one layer's entries by name.
func image(t *testing.T, dir, digest string) (map[string]any, map[string]*tar.Header, map[string][]byte) {
	t.Helper()
	all := blobs(t, dir)
	var m struct {
		Config struct{ Digest string }   `json:"config"`
		Layers []struct{ Digest string } `json:"layers"`
	}
	if err := json.Unmarshal(all[digest], &m); err != nil || len(m.Layers) != 1 {
		t.Fatalf("the manifest %s is not an image of one layer: %v", digest, err)
	}
	var config map[string]any
	if err := json.Unmarshal(all[m.Config.Digest], &config); err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(all[m.Layers[0].Digest]))
	if err != nil {
		t.Fatal(err)
	}
	headers, contents := map[string]*tar.Header{}, map[string][]byte{}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(tr)
		headers[h.Name], contents[h.Name] = h, data
	}
	return config, headers, contents
}

// Scenario: The image holds what the console needs
func TestTheImageHoldsWhatTheConsoleNeeds(t *testing.T) {
	ws := workspace(t)
	if err := os.WriteFile(filepath.Join(ws, "config", "github", "apps", "signin.client-id"), []byte("Iv23liSignInExample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := mustBuild(t, ws)
	config, headers, contents := image(t, b.settings["CONSOLE_IMAGE_DIR"], b.settings["CONSOLE_IMAGE"])
	ca, _ := os.ReadFile(filepath.Join(ws, "internal", "consoleimage", "ca-certificates.crt"))
	manifest, _ := os.ReadFile(filepath.Join(ws, "config", "github", "apps", "signin.json"))
	for name, want := range map[string][]byte{
		"etc/ssl/certs/ca-certificates.crt": ca, "config/signin.json": manifest, "config/signin.client-id": []byte("Iv23liSignInExample\n"),
	} {
		if !bytes.Equal(contents[name], want) {
			t.Errorf("the layer's %s is not the committed file", name)
		}
	}
	if h := headers["console"]; h == nil || h.Mode&0o111 == 0 || !bytes.HasPrefix(contents["console"], []byte("\x7fELF")) {
		t.Errorf("the layer has no executable console binary")
	}
	for name, h := range headers {
		if !h.ModTime.Equal(time.Unix(0, 0)) || h.Uid != 0 || h.Gid != 0 {
			t.Errorf("%s has time %s and owner %d:%d, want fixed ones", name, h.ModTime, h.Uid, h.Gid)
		}
	}
	c, _ := config["config"].(map[string]any)
	if ep, _ := json.Marshal(c["Entrypoint"]); string(ep) != `["/console"]` {
		t.Errorf("entry point %s, want /console", ep)
	}
	if user, _ := c["User"].(string); user == "" || user == "0" || strings.HasPrefix(user, "root") || strings.HasPrefix(user, "0:") {
		t.Errorf("the image runs as %q, want a user other than root", user)
	}
	if config["os"] != "linux" || config["architecture"] != "amd64" {
		t.Errorf("the image is for %v/%v, want linux/amd64", config["os"], config["architecture"])
	}
}

// Scenario: Other code gives another digest
func TestOtherCodeGivesAnotherDigest(t *testing.T) {
	ws := workspace(t)
	before := mustBuild(t, ws).settings["CONSOLE_IMAGE"]
	if err := os.WriteFile(filepath.Join(ws, "config", "github", "apps", "signin.client-id"), []byte("Iv23liSignInExample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if after := mustBuild(t, ws).settings["CONSOLE_IMAGE"]; after == before {
		t.Errorf("adding the client ID left the digest at %s", before)
	}
}

// Scenario: A changed CA bundle stops the build
func TestAChangedCABundleStopsTheBuild(t *testing.T) {
	ws := workspace(t)
	f, err := os.OpenFile(filepath.Join(ws, "internal", "consoleimage", "ca-certificates.crt"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("# planted\n")
	f.Close()
	b := build(t, ws, nil)
	if b.res.Code == 0 || !strings.Contains(b.res.Stderr, "internal/consoleimage/ca-certificates.crt") {
		t.Errorf("exit %d, stderr %q; want a stop naming the bundle", b.res.Code, b.res.Stderr)
	}
	if len(b.settings) != 0 {
		t.Errorf("handed on %v", b.settings)
	}
}

// Scenario: The digest is handed on
func TestTheDigestIsHandedOn(t *testing.T) {
	b := mustBuild(t, workspace(t))
	if !regexp.MustCompile(`^sha256:[0-9a-f]{64}$`).MatchString(b.settings["CONSOLE_IMAGE"]) {
		t.Errorf("CONSOLE_IMAGE = %q, want sha256:<64 hex>", b.settings["CONSOLE_IMAGE"])
	}
	dir := b.settings["CONSOLE_IMAGE_DIR"]
	if st, err := os.Stat(filepath.Join(dir, "index.json")); err != nil || st.IsDir() {
		t.Errorf("CONSOLE_IMAGE_DIR %q holds no OCI layout: %v", dir, err)
	}
	if !strings.Contains(b.res.Stdout, b.settings["CONSOLE_IMAGE"]) {
		t.Errorf("the log doesn't name the digest:\n%s", b.res.Stdout)
	}
}

// Scenario: A failed build stops the step
func TestAFailedBuildStopsTheStep(t *testing.T) {
	ws := workspace(t)
	if err := os.WriteFile(filepath.Join(ws, "cmd", "console", "broken.go"), []byte("package main\n\nfunc broken() { undefinedThing() }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := build(t, ws, nil)
	if b.res.Code == 0 || !strings.Contains(b.res.Stderr, "undefined: undefinedThing") || !strings.HasPrefix(b.res.Stderr, "::error::") {
		t.Errorf("exit %d, stderr %q; want an ::error:: with the compiler's message", b.res.Code, b.res.Stderr)
	}
	if len(b.settings) != 0 {
		t.Errorf("handed on %v", b.settings)
	}
}
