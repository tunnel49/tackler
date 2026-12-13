// Behaviour tests for `build-provider`, the Plan workflow's step that builds Tackler's GitHub
// provider into a packed filesystem mirror (openspec/changes/archive/2026-12-12-stage-2-labels/design.md,
// Decision 1; spec plan-run). They call providerbuild.Main in-process with a runner that starts
// only the real Go toolchain (the build fetches Go modules, as the workflow's step does before
// the Google sign-in), then real
// OpenTofu on a copy of tofu/2-workloads/ with the settings the command handed on through
// GITHUB_ENV, a mirror standing in for the registry for every other provider, and every proxy
// pointing at a closed port. No Google, GitHub or Gandi credential is given to either.
package buildprovider_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/providerbuild"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/cachekey"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// source is the provider's source address.
const source = providerbuild.Source

// deadProxy is a closed local port: any request tofu tries to send over the network fails.
const deadProxy = "http://127.0.0.1:9"

// tofuTimeout bounds one tofu command.
const tofuTimeout = 5 * time.Minute

// goEnv are the variables the Go toolchain needs from the test's own environment to build
// (caches, module proxy, the network proxy and its CA); nothing else is passed on.
var goEnv = []string{
	"HOME", "GOPATH", "GOCACHE", "GOMODCACHE", "GOPROXY", "GOSUMDB", "GONOSUMDB", "GOPRIVATE",
	"GOFLAGS", "GOTOOLCHAIN", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy",
	"NO_PROXY", "no_proxy", "SSL_CERT_FILE", "SSL_CERT_DIR",
}

// Scenario: Stage 2 is initialised with the built provider and nothing fetched
func TestStage2IsInitialisedWithTheBuiltProviderAndNothingFetched(t *testing.T) {
	tofuBin := needTofu(t)
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("go is not on PATH: the build needs the Go toolchain")
	}
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	buildInputs(t, root)

	// Build the provider as the Plan workflow's step does.
	runnerTemp, settings := build(t, goBin, root)

	// Initialise a copy of tofu/2-workloads/ (with config/, which its code reads) with only
	// those settings, and every proxy pointing at a closed port.
	tree := t.TempDir()
	for _, d := range []string{"tofu/2-workloads", "config"} {
		copyTree(t, filepath.Join(root, filepath.FromSlash(d)), filepath.Join(tree, filepath.FromSlash(d)))
	}
	stage := filepath.Join(tree, "tofu", "2-workloads")
	committedLock, err := os.ReadFile(filepath.Join(stage, ".terraform.lock.hcl"))
	if err != nil {
		t.Fatal(err)
	}
	// Every other provider comes from a mirror standing in for the registry.
	settings = withRegistryMirror(t, tofuBin, stage, settings)
	out, code := runTofu(t, tofuBin, stage, initEnv(settings), "init", "-backend=false", "-input=false", "-no-color")
	if code != 0 {
		t.Fatalf("tofu init failed (exit %d) with the build's settings %v:\n%s", code, settings, out)
	}

	// THEN the dependency lock names Tackler's provider.
	lock, err := os.ReadFile(filepath.Join(stage, ".terraform.lock.hcl"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(lock), `provider "`+source+`"`) {
		t.Errorf("the dependency lock does not name %s:\n%s", source, lock)
	}

	// AND .terraform/ holds the provider as a regular file with the build's content.
	installed, err := filepath.Glob(filepath.Join(stage, ".terraform", "providers", filepath.FromSlash(source), "*", "*", "terraform-provider-github*"))
	if err != nil || len(installed) != 1 {
		t.Fatalf("installed provider in .terraform/providers/%s: %v (err %v)", source, installed, err)
	}
	info, err := os.Lstat(installed[0])
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() {
		t.Errorf("%s is %v, not a regular file", rel(stage, installed[0]), info.Mode().Type())
	} else {
		got, err := os.ReadFile(installed[0])
		if err != nil {
			t.Fatal(err)
		}
		built := builtBinary(t, runnerTemp)
		if !bytes.Equal(got, built) {
			t.Errorf("%s (%d bytes) is not the build's binary (%d bytes)", rel(stage, installed[0]), len(got), len(built))
		}
	}

	// AND nothing in .terraform/ links outside tofu/2-workloads/.
	for _, l := range linksOutside(t, stage) {
		t.Errorf("%s links outside tofu/2-workloads/", l)
	}

	// AND every other provider is installed at the version the committed lock names, with the
	// lock's hashes for it unchanged.
	committed, after := lockBlocks(committedLock), lockBlocks(lock)
	others := 0
	for addr, block := range committed {
		if addr == source {
			continue
		}
		others++
		if after[addr] != block {
			t.Errorf("the lock's entry for %s changed:\ncommitted:\n%s\nafter init:\n%s", addr, block, after[addr])
		}
		version := lockVersion.FindStringSubmatch(block)
		if version == nil {
			t.Errorf("the committed lock names no version for %s", addr)
			continue
		}
		if _, err := os.Stat(filepath.Join(stage, ".terraform", "providers", filepath.FromSlash(addr), version[1])); err != nil {
			t.Errorf("%s %s is not installed: %v", addr, version[1], err)
		}
	}
	if others == 0 {
		t.Errorf("the committed lock names no provider but %s", source)
	}
}

// lockEntry is one provider's entry in a dependency lock: its address and its body.
var lockEntry = regexp.MustCompile(`(?ms)^provider "([^"]+)" \{\n(.*?)^\}`)

// lockVersion is the version line of a lock entry.
var lockVersion = regexp.MustCompile(`(?m)^\s*version\s*=\s*"([^"]+)"`)

// lockBlocks maps each provider a dependency lock names to its entry.
func lockBlocks(lock []byte) map[string]string {
	blocks := map[string]string{}
	for _, m := range lockEntry.FindAllSubmatch(lock, -1) {
		blocks[string(m[1])] = string(m[2])
	}
	return blocks
}

// callerMirror finds the filesystem mirror's path in a CLI configuration.
var callerMirror = regexp.MustCompile(`(?s)filesystem_mirror\s*\{\s*path\s*=\s*"([^"]*)"`)

// packedMirror is a packed copy of the filesystem mirror at src, as the registry serves
// packages: zips are linked as they are, and each unpacked package
// (<host>/<namespace>/<type>/<version>/<os>_<arch>/) is zipped. tofu links an unpacked package
// into .terraform/ instead of extracting it, which a downloaded package never is.
func packedMirror(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		parts := strings.Split(filepath.ToSlash(r), "/")
		switch {
		case !d.IsDir() && len(parts) == 4 && strings.HasSuffix(d.Name(), ".zip"):
			if err := os.MkdirAll(filepath.Join(dst, filepath.Dir(r)), 0o755); err != nil {
				return err
			}
			return os.Symlink(path, filepath.Join(dst, r))
		case d.IsDir() && len(parts) == 5:
			pkg := filepath.Join(dst, parts[0], parts[1], parts[2])
			if err := os.MkdirAll(pkg, 0o755); err != nil {
				return err
			}
			name := fmt.Sprintf("terraform-provider-%s_%s_%s.zip", parts[2], parts[3], parts[4])
			if err := zipDir(path, filepath.Join(pkg, name)); err != nil {
				return err
			}
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatalf("packing the mirror %s: %v", src, err)
	}
	return dst
}

// zipDir packs the files of dir (no subdirectories) into the zip at path, keeping their modes.
func zipDir(dir, path string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		h, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		h.Method = zip.Deflate
		out, err := w.CreateHeader(h)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		if _, err := out.Write(data); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	return f.Close()
}

// withRegistryMirror returns the build's settings with a CLI configuration that also installs
// every registry provider from a mirror standing in for the registry: the filesystem mirror the
// caller's TF_CLI_CONFIG_FILE names when there is one (locally the registry is blocked), packed,
// otherwise one packed from a copy of the stage initialised while the network is open (CI). Tackler's
// provider still comes only from the build's mirror.
func withRegistryMirror(t *testing.T, tofuBin, stage string, settings map[string]string) map[string]string {
	t.Helper()
	built, err := os.ReadFile(settings["TF_CLI_CONFIG_FILE"])
	if err != nil {
		t.Fatalf("the build's CLI configuration: %v", err)
	}
	mirror := ""
	if caller := os.Getenv("TF_CLI_CONFIG_FILE"); caller != "" {
		data, err := os.ReadFile(caller)
		if err != nil {
			t.Fatal(err)
		}
		if m := callerMirror.FindSubmatch(data); m != nil {
			mirror = packedMirror(t, string(m[1]))
		}
	}
	if mirror == "" {
		// CI: install the stage's providers once, from the registry while the network is open,
		// into a copy of the stage, and pack what was installed. (`tofu providers mirror` would
		// also fetch Tackler's provider from its origin, which has none.)
		scratch := filepath.Join(t.TempDir(), "stage")
		copyTree(t, stage, scratch)
		env := append(cachekey.Environ(), "TF_CLI_CONFIG_FILE="+settings["TF_CLI_CONFIG_FILE"])
		if out, code := runTofu(t, tofuBin, scratch, env, "init", "-backend=false", "-input=false", "-no-color"); code != 0 {
			t.Fatalf("tofu init for the registry's stand-in (exit %d):\n%s", code, out)
		}
		mirror = packedMirror(t, filepath.Join(scratch, ".terraform", "providers"))
	}
	const registry = `"registry.opentofu.org/*/*"`
	direct := `direct {
    exclude = ["tunnel49.local/*/*"]
  }`
	if !strings.Contains(string(built), direct) {
		t.Fatalf("the build's CLI configuration has no %s:\n%s", direct, built)
	}
	config := strings.Replace(string(built), direct, fmt.Sprintf(`filesystem_mirror {
    path    = %q
    include = [%s]
  }
  direct {
    exclude = ["tunnel49.local/*/*", %s]
  }`, mirror, registry, registry), 1)
	path := filepath.Join(t.TempDir(), "tofu.tfrc")
	if err := os.WriteFile(path, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for name, value := range settings {
		out[name] = value
	}
	out["TF_CLI_CONFIG_FILE"] = path
	return out
}

// goOnly starts the real Go toolchain and refuses any other program: the build runs nothing
// else.
type goOnly struct{ t *testing.T }

func (g goOnly) Run(c run.Command) (run.Result, error) {
	if c.Name != "go" {
		g.t.Errorf("build-provider ran %s %v; it runs only go", c.Name, c.Args)
		return run.Result{Code: 127}, nil
	}
	return run.Exec{}.Run(c)
}

// buildInputs reads, in the test process, the repository's files the build and tofu init use
// (go build and tofu read them in their own processes), so a change to any of them is part of
// Go's test cache key (internal/testsupport/cachekey).
func buildInputs(t *testing.T, root string) {
	t.Helper()
	cachekey.Files(t, filepath.Join(root, "go.mod"), filepath.Join(root, "go.sum"),
		filepath.Join(root, "cmd"), filepath.Join(root, "internal"),
		filepath.Join(root, "tofu", "2-workloads"), filepath.Join(root, "config"))
	cachekey.Getenv("TF_CLI_CONFIG_FILE", "CI")
}

// build runs build-provider as the workflows' step does: from the checked-out code at
// workspace (GITHUB_WORKSPACE), into a new runner temporary directory, handing the settings on
// to the later steps through GITHUB_ENV. It returns that directory and the settings.
func build(t *testing.T, goBin, workspace string) (string, map[string]string) {
	t.Helper()
	runnerTemp := t.TempDir()
	githubEnv := filepath.Join(t.TempDir(), "github-env")
	if err := os.WriteFile(githubEnv, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	path := []string{filepath.Dir(goBin)}
	if gitBin, err := exec.LookPath("git"); err == nil {
		path = append(path, filepath.Dir(gitBin))
	}
	env := map[string]string{
		"PATH":               strings.Join(path, string(os.PathListSeparator)),
		"GITHUB_WORKSPACE":   workspace,
		"RUNNER_TEMP":        runnerTemp,
		"GITHUB_ENV":         githubEnv,
		"GITHUB_ACTIONS":     "true",
		"TF_IN_AUTOMATION":   "1",
		"CHECKPOINT_DISABLE": "1",
	}
	for _, name := range goEnv {
		if v, ok := os.LookupEnv(name); ok {
			env[name] = v
		}
	}
	res := inproc.Invoke(t, inproc.Invocation{Env: env}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return providerbuild.Main(goOnly{t}, dir, nil, env, stdout, stderr)
	})
	if res.Code != 0 {
		t.Fatalf("build-provider exited %d\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	settings := readGitHubEnv(t, githubEnv)
	if len(settings) == 0 {
		t.Fatalf("build-provider handed no setting on through GITHUB_ENV\nstdout:\n%s", res.Stdout)
	}
	return runnerTemp, settings
}

// Scenario: Stage 2 is initialised with the built provider and nothing fetched
// (Plan's tofu init records the build's hash and Apply builds again from the same commit, so
// two builds must be identical, whatever the workspace holds beside the code.)
func TestTwoBuildsOfTheSameCommitAreIdentical(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal("go is not on PATH: the build needs the Go toolchain")
	}
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	buildInputs(t, root)
	// A copy of the checkout, with its history, so the test can leave a file in it.
	workspace := filepath.Join(t.TempDir(), "workspace")
	if out, err := exec.Command("cp", "-a", root, workspace).CombinedOutput(); err != nil {
		t.Fatalf("copy the checkout: %v\n%s", err, out)
	}

	first, _ := build(t, goBin, workspace)
	// An earlier step left a file in the workspace (as Plan's run writes sealed-plan/).
	if err := os.MkdirAll(filepath.Join(workspace, "sealed-plan"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "sealed-plan", "plan.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	second, _ := build(t, goBin, workspace)

	if a, b := builtBinary(t, first), builtBinary(t, second); !bytes.Equal(a, b) {
		t.Errorf("two builds of the same commit differ: %d and %d bytes", len(a), len(b))
	}
	if a, b := builtZip(t, first), builtZip(t, second); !bytes.Equal(a, b) {
		t.Errorf("the two builds' packed mirrors differ: %d and %d bytes", len(a), len(b))
	}
}

// needTofu returns tofu's path; without it the test fails in CI and is skipped elsewhere.
func needTofu(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("tofu")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("tofu is not on PATH: ci must install OpenTofu before the tests")
		}
		t.Skip("tofu is not on PATH")
	}
	return bin
}

// readGitHubEnv reads the NAME=value lines a step appended to GITHUB_ENV.
func readGitHubEnv(t *testing.T, path string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	settings := map[string]string{}
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		name, value, ok := strings.Cut(l, "=")
		if !ok {
			t.Fatalf("GITHUB_ENV line %q is not NAME=value", l)
		}
		settings[name] = value
	}
	return settings
}

// initEnv is tofu's environment for the initialisation: PATH, HOME and the build's settings,
// every proxy on a closed port, no plugin cache and no CLI configuration but the build's.
func initEnv(settings map[string]string) []string {
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
		"TF_IN_AUTOMATION=1",
		"TF_INPUT=0",
		"CHECKPOINT_DISABLE=1",
		"HTTPS_PROXY=" + deadProxy, "https_proxy=" + deadProxy,
		"HTTP_PROXY=" + deadProxy, "http_proxy=" + deadProxy,
		"ALL_PROXY=" + deadProxy, "all_proxy=" + deadProxy,
	}
	for name, value := range settings {
		env = append(env, name+"="+value)
	}
	return env
}

// runTofu runs tofu in dir with exactly env and returns its combined output and exit code.
func runTofu(t *testing.T, bin, dir string, env []string, args ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), tofuTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = env
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("tofu %s timed out after %s:\n%s", strings.Join(args, " "), tofuTimeout, out.String())
	}
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out.String(), 0
	case errors.As(err, &exit):
		return out.String(), exit.ExitCode()
	default:
		t.Fatalf("tofu %s: %v", strings.Join(args, " "), err)
		return "", -1
	}
}

// builtZip is the content of the build's packed mirror: the one zip under the runner's
// temporary directory.
func builtZip(t *testing.T, runnerTemp string) []byte {
	t.Helper()
	data, err := os.ReadFile(zipUnder(t, runnerTemp))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// zipUnder is the path of the one zip under the runner's temporary directory.
func zipUnder(t *testing.T, runnerTemp string) string {
	t.Helper()
	var zips []string
	err := filepath.WalkDir(runnerTemp, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".zip") {
			zips = append(zips, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(zips) != 1 {
		t.Fatalf("want one packed mirror zip under RUNNER_TEMP (design.md Decision 1), found %v", zips)
	}
	return zips[0]
}

// builtBinary is the provider binary in the build's packed mirror: the one
// terraform-provider-github* entry of the one zip under the runner's temporary directory.
func builtBinary(t *testing.T, runnerTemp string) []byte {
	t.Helper()
	path := zipUnder(t, runnerTemp)
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, f := range r.File {
		if !strings.HasPrefix(f.Name, "terraform-provider-github") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	t.Fatalf("%s holds no terraform-provider-github binary", path)
	return nil
}

// linksOutside lists the symbolic links under dir/.terraform/ whose target is outside dir.
func linksOutside(t *testing.T, dir string) []string {
	t.Helper()
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	err = filepath.WalkDir(filepath.Join(dir, ".terraform"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.Type()&fs.ModeSymlink == 0 {
			return err
		}
		target, err := filepath.EvalSymlinks(path)
		if err != nil {
			out = append(out, fmt.Sprintf("%s (unresolved: %v)", rel(dir, path), err))
			return nil
		}
		if target != realDir && !strings.HasPrefix(target, realDir+string(filepath.Separator)) {
			out = append(out, fmt.Sprintf("%s -> %s", rel(dir, path), target))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// copyTree copies src to dst, leaving out .terraform/ and state files.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".terraform" {
			return filepath.SkipDir
		}
		if strings.Contains(d.Name(), ".tfstate") {
			return nil
		}
		target := filepath.Join(dst, r)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy %s: %v", src, err)
	}
}

func rel(dir, path string) string {
	r, err := filepath.Rel(dir, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(r)
}
