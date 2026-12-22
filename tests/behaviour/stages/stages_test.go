// The stage tests' harness (openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decisions 1 and 7): it
// runs a stage's code under `tofu test` with stand-in providers (mock_provider), in a temporary
// copy of the repository's stage and configuration, and reads the stage's code as text.
//
// "Stage <n> is planned with the test inputs" means: copy tofu/<stage>/ (without .terraform/)
// and config/ into a temporary tree, replace config/gcp/org-setup/ when the scenario names its
// own (leaving out the repository's organization policies), the policy files with the scenario's own, config/gcp/project-factory/ when it names its own units and config/github/labels.yaml when it
// names its own labels (for stage 2, the copy's config/github/apps/signin.json names the stage 2
// test inputs' callback, withTestCallback), add the scenario's .tftest.hcl from tests/behaviour/stages/<stage>/ to the copy's tests/ (with each
// directory there, a helper module a run names as `./tests/<dir>`), run `tofu init
// -backend=false` and `tofu test` on that one file, and read the exit status and output. Nothing here calls
// Google Cloud or GitHub: tofu runs without any GOOGLE_*, CLOUDSDK_*, TF_VAR_* or token
// variable, and `tofu test` with every proxy variable pointing at a closed port, so a request
// that tried to leave would fail.
//
// A scenario that changes the configuration between two runs (applied, then planned again with
// other labels) stays under `tofu test`: a helper module (set-labels/) rewrites the copy's
// configuration between runs, and the scenario's planRun names the run whose plan, printed by
// `tofu test -verbose`, it checks (an assertion can't see a plan's actions). A scenario that
// changes the stage's code between two runs (a rename note added after the first apply) can't:
// `tofu test` reads the code once. It runs on a liveStage instead (newLiveStage below), plain
// tofu on a copy of the stage, where plant puts a file of tests/behaviour/stages/<stage>/ into
// the copy between commands.
package stages_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/githubprovider"
	"github.com/tunnel49/tackler/internal/providerbuild"
	"github.com/tunnel49/tackler/internal/testsupport/cachekey"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/reattach"
)

// root is the repository, from tests/behaviour/stages.
var root = filepath.Join("..", "..", "..")

// tofuTimeout bounds one tofu command.
const tofuTimeout = 5 * time.Minute

// deadProxy is a closed local port: any HTTP request `tofu test` tries fails at once.
const deadProxy = "http://127.0.0.1:9"

// testEncryption is TF_ENCRYPTION for the tests (design.md, Decision 10): the stage's names,
// with a PBKDF2 key provider and a fixed passphrase instead of the state key in Cloud KMS.
const testEncryption = `key_provider "pbkdf2" "stage" {
  passphrase = "tackler-behaviour-tests-only-not-a-secret"
}
method "aes_gcm" "stage" {
  keys = key_provider.pbkdf2.stage
}
state {
  method   = method.aes_gcm.stage
  enforced = true
}
plan {
  method   = method.aes_gcm.stage
  enforced = true
}`

// scenario is one spec scenario run with `tofu test`.
type scenario struct {
	// name is the spec scenario; the .tftest.hcl file names it on a `# Scenario:` line.
	name string
	// stage is the stage directory under tofu/, such as "0-org-setup".
	stage string
	// file is the .tftest.hcl under tests/behaviour/stages/<stage>/.
	file string
	// config is the directory under tests/behaviour/stages/<stage>/ (<name>.org-setup) that
	// replaces config/gcp/org-setup/, and with it the organization policies: the repository's
	// config/gcp/org-setup/organization/org-policies/ is left out; "" keeps the repository's.
	config string
	// policies is a policy file (FAST's form) under tests/behaviour/stages/<stage>/ that becomes
	// the only file in config/gcp/org-setup/organization/org-policies/; "" keeps what config left.
	policies string
	// units is the directory under tests/behaviour/stages/<stage>/ (<name>.project-factory) that
	// replaces config/gcp/project-factory/; "" keeps the repository's.
	units string
	// labels is the labels file under tests/behaviour/stages/<stage>/ that replaces
	// config/github/labels.yaml; "" keeps the repository's.
	labels string
	// repos is the repositories file under tests/behaviour/stages/<stage>/ that replaces
	// config/github/repos.yaml; "" keeps the repository's.
	repos string
	// projects is the projects file under tests/behaviour/stages/<stage>/ that replaces
	// config/github/projects.yaml; "" keeps the repository's.
	projects string
	// failingRun, when set, is the run that must fail; "" means `tofu test` must pass.
	failingRun string
	// planRun, when set (with failingRun ""), is a run whose plan want and wantRE check:
	// `tofu test` runs with -verbose, which prints each run's plan after the run's line.
	planRun string
	// want are texts the failing run's output (or planRun's plan) must hold (whitespace runs
	// compared as one space, since OpenTofu wraps messages), and wantRE regular expressions it
	// must match (on the output with whitespace runs made one space).
	want   []string
	wantRE []string
	// check, when set, also checks planRun's plan (for an apply run, the state it left), as
	// `tofu test -verbose` printed it.
	check func(t *testing.T, plan string)
}

// cacheDir is the plugin cache shared by every test of one `go test` run, and inits are the
// stages initialized once per run (stage -> its initialized copy): every scenario's tree gets
// a copy of that .terraform/ and lock file instead of its own `tofu init`, so no init rewrites
// the cache while another scenario's `tofu test` reads it.
var (
	cacheOnce sync.Once
	cacheDir  string
	cacheErr  error

	initMu sync.Mutex
	inits  = map[string]*stageInit{}

	providerOnce sync.Once
	providerDir  string // the CLI configuration for Tackler's provider, and its empty mirror
	providerErr  error
)

// providerSource is Tackler's own provider's source address.
const providerSource = providerbuild.Source

type stageInit struct {
	once sync.Once
	dir  string // the initialized copy of the stage
	fail string // why `tofu init` failed, "" when it didn't
}

func TestMain(m *testing.M) {
	code := m.Run()
	for _, in := range inits {
		if in.dir != "" {
			os.RemoveAll(filepath.Dir(filepath.Dir(in.dir)))
		}
	}
	if cacheDir != "" {
		os.RemoveAll(cacheDir)
	}
	if providerDir != "" {
		os.RemoveAll(providerDir)
	}
	os.Exit(code)
}

func pluginCache(t *testing.T) string {
	t.Helper()
	cacheOnce.Do(func() {
		cacheDir, cacheErr = os.MkdirTemp("", "tackler-stage-tests-plugins-")
	})
	if cacheErr != nil {
		t.Fatalf("plugin cache: %v", cacheErr)
	}
	return cacheDir
}

// providerConfig is the CLI configuration for a stage that uses Tackler's provider, written
// once per `go test` run: Plan's shape (cliConfig) with an empty mirror for tunnel49.local/*/*,
// so tofu installs nothing for Tackler's provider: the test process serves it (withProvider).
func providerConfig(t *testing.T) string {
	t.Helper()
	providerOnce.Do(func() {
		if providerDir, providerErr = os.MkdirTemp("", "tackler-stage-tests-provider-"); providerErr != nil {
			return
		}
		mirror := filepath.Join(providerDir, "mirror")
		if providerErr = os.MkdirAll(mirror, 0o755); providerErr != nil {
			return
		}
		config, err := cliConfig(mirror, os.Getenv("TF_CLI_CONFIG_FILE"))
		if err != nil {
			providerErr = err
			return
		}
		providerErr = os.WriteFile(filepath.Join(providerDir, "tofu.tfrc"), []byte(config), 0o644)
	})
	if providerErr != nil {
		t.Fatalf("the CLI configuration for Tackler's provider: %v", providerErr)
	}
	return filepath.Join(providerDir, "tofu.tfrc")
}

// withProvider is env with Tackler's provider served in the test process until the test ends
// (internal/testsupport/reattach) and attached through TF_REATTACH_PROVIDERS, plus the CLI
// configuration that installs nothing for it. The provider reads its settings
// (GITHUB_API_URL) from *env as it is when tofu configures it, as the provider process tofu
// starts would from its environment.
func withProvider(t *testing.T, env *[]string) {
	t.Helper()
	getenv := func(name string) string {
		v := ""
		for _, kv := range *env {
			if k, val, ok := strings.Cut(kv, "="); ok && k == name {
				v = val
			}
		}
		return v
	}
	served := reattach.Serve(t, providerSource, githubprovider.Reading(getenv))
	*env = append(*env, "TF_CLI_CONFIG_FILE="+providerConfig(t), reattach.Env+"="+served)
}

// callerMirror finds the filesystem mirror in a CLI configuration: its path and its include list.
var callerMirror = regexp.MustCompile(`(?s)filesystem_mirror\s*\{\s*path\s*=\s*("[^"]*")\s*include\s*=\s*\[([^\]]*)\]`)

// cliConfig is the CLI configuration for a stage that uses Tackler's provider: Tackler's
// provider from mirror and everything else direct, as Plan does, except that when the caller
// gives a CLI configuration (callerConfig, the caller's TF_CLI_CONFIG_FILE) with a filesystem
// mirror, the providers that mirror includes come from it too: locally the registry is blocked
// and hashicorp/* is served from such a mirror. CI gives none, and goes direct.
func cliConfig(mirror, callerConfig string) (string, error) {
	if callerConfig == "" {
		return providerbuild.CLIConfig(mirror), nil
	}
	data, err := os.ReadFile(callerConfig)
	if err != nil {
		return "", err
	}
	m := callerMirror.FindSubmatch(data)
	if m == nil {
		return providerbuild.CLIConfig(mirror), nil
	}
	include := strings.TrimSpace(string(m[2]))
	return fmt.Sprintf(`provider_installation {
  filesystem_mirror {
    path    = %q
    include = ["tunnel49.local/*/*"]
  }
  filesystem_mirror {
    path    = %s
    include = [%s]
  }
  direct {
    exclude = ["tunnel49.local/*/*", %s]
  }
}
`, mirror, m[1], include, include), nil
}

// usesTacklersProvider reports whether the stage's code requires Tackler's own provider.
func usesTacklersProvider(t *testing.T, stage string) bool {
	t.Helper()
	for _, f := range readStage(t, stage) {
		if strings.Contains(strings.Join(f.lines, "\n"), `"`+providerSource+`"`) {
			return true
		}
	}
	return false
}

// stageDir is tofu/<stage> in the repository; the test fails when the stage doesn't exist.
func stageDir(t *testing.T, stage string) string {
	t.Helper()
	dir := filepath.Join(root, "tofu", stage)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		t.Fatalf("tofu/%s/ doesn't exist: the stage's code isn't written yet", stage)
	}
	return dir
}

// tofuEnv is tofu's environment: this process's, without credentials, inputs or settings that
// would change what tofu does, plus the plugin cache and the test encryption.
func tofuEnv(t *testing.T, test bool) []string {
	t.Helper()
	var env []string
	// Every variable handed on, and the scenario's files (read while the tree is built), are
	// part of Go's test cache key (internal/testsupport/cachekey).
	for _, kv := range cachekey.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if droppedVar(name) {
			continue
		}
		if test && proxyVar(name) {
			continue
		}
		env = append(env, kv)
	}
	env = append(env,
		"TF_PLUGIN_CACHE_DIR="+pluginCache(t),
		"TF_ENCRYPTION="+testEncryption,
		"TF_IN_AUTOMATION=1",
		"TF_INPUT=0",
		"CHECKPOINT_DISABLE=1",
	)
	if test {
		env = append(env,
			"HTTPS_PROXY="+deadProxy, "https_proxy="+deadProxy,
			"HTTP_PROXY="+deadProxy, "http_proxy="+deadProxy,
			"ALL_PROXY="+deadProxy, "all_proxy="+deadProxy,
		)
	}
	return env
}

// droppedVar reports whether tofu must not see the variable: Google, GitHub and Gandi
// credentials and settings, inputs and tofu settings a developer may have set.
func droppedVar(name string) bool {
	for _, p := range []string{"GOOGLE_", "CLOUDSDK_", "TF_VAR_", "TF_CLI_ARGS", "TF_DATA_DIR", "TF_WORKSPACE", "TF_ENCRYPTION", "TF_PLUGIN_CACHE_DIR", "GANDI_", "GITHUB_TOKEN", "GH_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func proxyVar(name string) bool {
	switch strings.ToLower(name) {
	case "https_proxy", "http_proxy", "all_proxy", "no_proxy":
		return true
	}
	return false
}

// tofu runs tofu in dir and returns its combined output and exit code.
func tofu(t *testing.T, dir string, env []string, args ...string) (string, int) {
	t.Helper()
	bin, err := exec.LookPath("tofu")
	if err != nil {
		t.Fatalf("tofu is not on PATH: the stage tests need OpenTofu (CI installs it)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), tofuTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = env
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err = cmd.Run()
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

// copyTree copies src to dst, leaving out .terraform/ and state files.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	if err := copyDir(src, dst, false); err != nil {
		t.Fatalf("copy %s: %v", src, err)
	}
}

// copyDir copies src to dst. Unless all, it leaves out .terraform/ and state files; with all,
// it copies symbolic links as links (.terraform/providers/ links into the plugin cache).
func copyDir(src, dst string, all bool) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if !all && d.IsDir() && d.Name() == ".terraform" {
			return filepath.SkipDir
		}
		if !all && strings.Contains(d.Name(), ".tfstate") {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if all && d.Type()&fs.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm()|0o600)
	})
}

// prepare builds the temporary tree for a scenario and returns the stage's directory in it.
func prepare(t *testing.T, sc scenario) string {
	t.Helper()
	src := stageDir(t, sc.stage)
	testFile := filepath.Join(sc.stage, sc.file)
	body, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("test file tests/behaviour/stages/%s: %v", testFile, err)
	}
	if !namesScenario(string(body), sc.name) {
		t.Fatalf("tests/behaviour/stages/%s has no line `# Scenario: %s`", testFile, sc.name)
	}

	tree := t.TempDir()
	dir := buildTree(t, src, tree, sc.stage)
	orgSetup := filepath.Join(tree, "config", "gcp", "org-setup")
	if sc.config != "" {
		if err := os.RemoveAll(orgSetup); err != nil {
			t.Fatal(err)
		}
		if err := copyDir(filepath.Join(sc.stage, sc.config), orgSetup, false); err != nil {
			t.Fatalf("test configuration: %v", err)
		}
	} else if _, err := os.Stat(orgSetup); err != nil {
		t.Fatalf("config/gcp/org-setup/ doesn't exist in the repository: the scenario runs with it")
	}
	policyDir := filepath.Join(orgSetup, "organization", "org-policies")
	if sc.config != "" || sc.policies != "" {
		if err := os.RemoveAll(policyDir); err != nil {
			t.Fatal(err)
		}
	}
	if sc.policies != "" {
		data, err := os.ReadFile(filepath.Join(sc.stage, sc.policies))
		if err != nil {
			t.Fatalf("test policies: %v", err)
		}
		if err := os.MkdirAll(policyDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(policyDir, "test.yaml"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if sc.units != "" {
		pf := filepath.Join(tree, "config", "gcp", "project-factory")
		if err := os.RemoveAll(pf); err != nil {
			t.Fatal(err)
		}
		if err := copyDir(filepath.Join(sc.stage, sc.units), pf, false); err != nil {
			t.Fatalf("test units: %v", err)
		}
	}
	if sc.labels != "" {
		data, err := os.ReadFile(filepath.Join(sc.stage, sc.labels))
		if err != nil {
			t.Fatalf("test labels: %v", err)
		}
		if err := os.WriteFile(filepath.Join(tree, "config", "github", "labels.yaml"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if sc.repos != "" {
		data, err := os.ReadFile(filepath.Join(sc.stage, sc.repos))
		if err != nil {
			t.Fatalf("test repositories: %v", err)
		}
		if err := os.WriteFile(filepath.Join(tree, "config", "github", "repos.yaml"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if sc.projects != "" {
		data, err := os.ReadFile(filepath.Join(sc.stage, sc.projects))
		if err != nil {
			t.Fatalf("test projects: %v", err)
		}
		if err := os.WriteFile(filepath.Join(tree, "config", "github", "projects.yaml"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "tests"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyHelperModules(sc.stage, filepath.Join(dir, "tests")); err != nil {
		t.Fatalf("helper modules of tests/behaviour/stages/%s/: %v", sc.stage, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tests", sc.file), body, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// copyHelperModules copies each directory of tests/behaviour/stages/<stage>/ (a helper module a
// scenario file's run names with `module { source = "./tests/<dir>" }`) into tests, the stage
// copy's tests/, where `tofu init` and `tofu test` find it.
func copyHelperModules(stage, tests string) error {
	entries, err := os.ReadDir(stage)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			if err := copyDir(filepath.Join(stage, e.Name()), filepath.Join(tests, e.Name()), false); err != nil {
				return err
			}
		}
	}
	return nil
}

// buildTree copies the stage (src) to <tree>/tofu/<stage> and the repository's config/ to
// <tree>/config, and returns the stage's copy. Reading them here, in the test process, makes
// them part of Go's test cache key (the copy reads every file; cachekey.Files names it).
func buildTree(t *testing.T, src, tree, stage string) string {
	t.Helper()
	cachekey.Files(t, src, filepath.Join(root, "config"), stage)
	dir := filepath.Join(tree, "tofu", stage)
	copyTree(t, src, dir)
	if _, err := os.Stat(filepath.Join(root, "config")); err == nil {
		copyTree(t, filepath.Join(root, "config"), filepath.Join(tree, "config"))
	}
	if stage == "2-workloads" {
		withTestCallback(t, filepath.Join(tree, "config", "github", "apps", "signin.json"))
	}
	withoutLiveImports(t, dir)
	return dir
}

// withoutLiveImports takes the import blocks out of the copy's maintenance.tf: they adopt the
// live organization's objects, while a stage test plans from no live state, and mock_provider
// can't import. (maintenance.tf holds only blocks and comments, spec state-maintenance, so an
// import block runs from its "import {" line to the next line that is "}".)
func withoutLiveImports(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "maintenance.tf")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	in := false
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case !in && strings.HasPrefix(strings.TrimSpace(line), "import {"):
			in = true
		case in:
			in = strings.TrimSpace(line) != "}"
		default:
			kept = append(kept, line)
		}
	}
	if err := os.WriteFile(path, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// testCallback is the sign-in service's callback for the stage 2 test inputs (seed project
// number 123456789012, location europe-north1).
const testCallback = "https://tackler-123456789012.europe-north1.run.app/callback"

// withTestCallback makes the sign-in App's manifest copy at path name testCallback as its only
// callback, as the repository's names the real seed project's service: stage 2's plan fails when
// the manifest's callback isn't the service's own address
// (openspec/changes/archive/2026-12-13-signin-deploy-review-fixes/design.md, Decision 2).
func withTestCallback(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the sign-in App's manifest: %v", err)
	}
	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("the sign-in App's manifest: %v", err)
	}
	manifest["callback_urls"] = []string{testCallback}
	data, err = json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// initStage runs `tofu init -backend=false` once per `go test` run on a copy of the stage
// that holds every test file of tests/behaviour/stages/<stage>/ (so the providers they name
// are installed too), and returns that copy.
func initStage(t *testing.T, stage string) string {
	t.Helper()
	initMu.Lock()
	in, ok := inits[stage]
	if !ok {
		in = &stageInit{}
		inits[stage] = in
	}
	initMu.Unlock()
	in.once.Do(func() {
		in.fail = "tofu init did not finish"
		tree, err := os.MkdirTemp("", "tackler-stage-tests-init-")
		if err != nil {
			in.fail = err.Error()
			return
		}
		in.dir = buildTree(t, stageDir(t, stage), tree, stage)
		tests, _ := filepath.Glob(filepath.Join(stage, "*.tftest.hcl"))
		if err := os.MkdirAll(filepath.Join(in.dir, "tests"), 0o755); err != nil {
			in.fail = err.Error()
			return
		}
		if err := copyHelperModules(stage, filepath.Join(in.dir, "tests")); err != nil {
			in.fail = err.Error()
			return
		}
		for _, f := range tests {
			data, err := os.ReadFile(f)
			if err == nil {
				err = os.WriteFile(filepath.Join(in.dir, "tests", filepath.Base(f)), data, 0o644)
			}
			if err != nil {
				in.fail = err.Error()
				return
			}
		}
		env := tofuEnv(t, false)
		if usesTacklersProvider(t, stage) {
			withProvider(t, &env)
		}
		out, code := tofu(t, in.dir, env, "init", "-backend=false", "-input=false", "-no-color")
		in.fail = ""
		if code != 0 {
			in.fail = fmt.Sprintf("tofu init -backend=false failed (exit %d):\n%s", code, out)
		}
	})
	if in.fail != "" {
		t.Fatalf("tofu/%s/: %s", stage, in.fail)
	}
	return in.dir
}

// namesScenario reports whether the file has a `# Scenario: <name>` (or `// Scenario:`) line.
func namesScenario(body, name string) bool {
	for _, l := range strings.Split(body, "\n") {
		l = strings.TrimSpace(l)
		for _, p := range []string{"# Scenario: ", "// Scenario: "} {
			if strings.TrimSpace(strings.TrimPrefix(l, p)) == name && strings.HasPrefix(l, p) {
				return true
			}
		}
	}
	return false
}

// runScenario plans (or applies, under the stand-in provider) the stage with the scenario's
// test file and checks the outcome the scenario expects.
func runScenario(t *testing.T, sc scenario) {
	t.Helper()
	dir := prepare(t, sc)
	initialized := initStage(t, sc.stage)
	if err := copyDir(filepath.Join(initialized, ".terraform"), filepath.Join(dir, ".terraform"), true); err != nil {
		t.Fatalf("copy the initialized .terraform/: %v", err)
	}
	lock, err := os.ReadFile(filepath.Join(initialized, ".terraform.lock.hcl"))
	if err != nil {
		t.Fatalf("tofu init wrote no lock file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".terraform.lock.hcl"), lock, 0o644); err != nil {
		t.Fatal(err)
	}

	args := []string{"test", "-no-color", "-filter=tests/" + sc.file}
	if sc.planRun != "" {
		args = append(args, "-verbose")
	}
	env := tofuEnv(t, true)
	if usesTacklersProvider(t, sc.stage) {
		withProvider(t, &env)
	}
	out, code := tofu(t, dir, env, args...)
	if sc.failingRun == "" {
		if code != 0 {
			t.Fatalf("Scenario %q: tofu test failed (exit %d), want it to pass:\n%s", sc.name, code, out)
		}
		if sc.planRun != "" {
			checkPlan(t, sc, out)
		}
		return
	}
	if code == 0 {
		t.Fatalf("Scenario %q: tofu test passed, want run %q to fail:\n%s", sc.name, sc.failingRun, out)
	}
	failed := regexp.MustCompile(`run "` + regexp.QuoteMeta(sc.failingRun) + `"\.\.\. fail`).FindStringIndex(out)
	if failed == nil {
		t.Fatalf("Scenario %q: run %q did not fail:\n%s", sc.name, sc.failingRun, out)
	}
	// The run's own errors: after its line, before the errors of `tofu test` cleaning up what
	// an earlier run applied (which a stage with prevent_destroy also prints).
	section := out[failed[0]:]
	if i := strings.Index(section, "OpenTofu encountered an error destroying"); i >= 0 {
		section = section[:i]
	}
	flat := strings.Join(strings.Fields(section), " ")
	for _, w := range sc.want {
		if !strings.Contains(flat, strings.Join(strings.Fields(w), " ")) {
			t.Errorf("Scenario %q: run %q does not say %q:\n%s", sc.name, sc.failingRun, w, out)
		}
	}
	for _, re := range sc.wantRE {
		if !regexp.MustCompile(re).MatchString(flat) {
			t.Errorf("Scenario %q: run %q says nothing matching %s:\n%s", sc.name, sc.failingRun, re, out)
		}
	}
}

// checkPlan checks that the plan `tofu test -verbose` printed for sc.planRun (after the run's
// line, before the next run's) holds sc.want and matches sc.wantRE.
func checkPlan(t *testing.T, sc scenario, out string) {
	t.Helper()
	start := regexp.MustCompile(`run "` + regexp.QuoteMeta(sc.planRun) + `"\.\.\. pass`).FindStringIndex(out)
	if start == nil {
		t.Fatalf("Scenario %q: run %q did not pass:\n%s", sc.name, sc.planRun, out)
	}
	section := out[start[1]:]
	if next := regexp.MustCompile(`(?m)^\s*run "`).FindStringIndex(section); next != nil {
		section = section[:next[0]]
	}
	flat := strings.Join(strings.Fields(section), " ")
	for _, w := range sc.want {
		if !strings.Contains(flat, strings.Join(strings.Fields(w), " ")) {
			t.Errorf("Scenario %q: run %q's plan does not say %q:\n%s", sc.name, sc.planRun, w, section)
		}
	}
	for _, re := range sc.wantRE {
		if !regexp.MustCompile(re).MatchString(flat) {
			t.Errorf("Scenario %q: run %q's plan says nothing matching %s:\n%s", sc.name, sc.planRun, re, section)
		}
	}
	if sc.check != nil {
		sc.check(t, section)
	}
}

// codeFile is one .tf file of a stage, as text.
type codeFile struct {
	path  string   // relative to the repository, with forward slashes
	lines []string // the lines, with comments blanked out (line numbers kept)
}

// readStage reads every .tf file of tofu/<stage>/ (modules included; .terraform/ and tests/
// left out) with comments blanked out: `#` and `//` lines and `/* */` blocks.
func readStage(t *testing.T, stage string) []codeFile {
	t.Helper()
	dir := stageDir(t, stage)
	var files []codeFile
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".terraform" || (d.Name() == "tests" && filepath.Dir(path) == dir)) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".tf") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		files = append(files, codeFile{path: filepath.ToSlash(rel), lines: uncommented(string(data))})
		return nil
	})
	if err != nil {
		t.Fatalf("read tofu/%s/: %v", stage, err)
	}
	if len(files) == 0 {
		t.Fatalf("tofu/%s/ has no .tf file", stage)
	}
	return files
}

// uncommented blanks out comment lines and /* */ blocks, keeping line numbers.
func uncommented(text string) []string {
	lines := strings.Split(text, "\n")
	inBlock := false
	for i, l := range lines {
		trimmed := strings.TrimSpace(l)
		if inBlock {
			if j := strings.Index(l, "*/"); j >= 0 {
				inBlock = false
				lines[i] = l[j+2:]
			} else {
				lines[i] = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			lines[i] = ""
			continue
		}
		if strings.HasPrefix(trimmed, "/*") {
			if j := strings.Index(l, "*/"); j >= 0 {
				lines[i] = l[j+2:]
			} else {
				inBlock = true
				lines[i] = ""
			}
		}
	}
	return lines
}

// block is a top-level `data` or `resource` block's header.
type block struct {
	file, kind, typ, name string
	line                  int
}

var blockRE = regexp.MustCompile(`^\s*(data|resource)\s+"([^"]+)"\s+"([^"]+)"`)

func blocks(files []codeFile) []block {
	var out []block
	for _, f := range files {
		for i, l := range f.lines {
			if m := blockRE.FindStringSubmatch(l); m != nil {
				out = append(out, block{file: f.path, kind: m[1], typ: m[2], name: m[3], line: i + 1})
			}
		}
	}
	return out
}

// liveStage is a copy of a stage run with plain tofu, not `tofu test`, for a scenario that
// changes the stage's code between two runs: `tofu test` reads the code once, and a `moved`
// note present from the first run is refused while its old entry is still configured ("Moved
// object still exists"). Tackler's real provider, served in the test process, stands in for
// GitHub with the fake GitHub API (GITHUB_API_URL), on a local backend (backend_override.tf,
// written into the copy) with the test encryption, without credentials and with every proxy
// pointing at a closed port (the fake is on the loopback address, which no proxy serves).
type liveStage struct {
	t    *testing.T
	tree string // the temporary tree: tofu/<stage>/ and config/
	dir  string // the stage's copy in it
	env  []string
}

// backendOverride makes the stage copy's state a local file: an override file replaces the
// stage's gcs backend without touching its code.
const backendOverride = `terraform {
  backend "local" {}
}
`

// newLiveStage copies the stage and config/ into a temporary tree and runs `tofu init` there
// with the fake GitHub API (none when api is nil) and, for a stage that configures no Google
// provider itself (all but 0-org-setup), a stand-in Google whose state bucket serves handedOn as
// every object (2-project-factory reads tfvars/0-org-setup.auto.tfvars.json; "" for a stage that reads none).
func newLiveStage(t *testing.T, stage string, api *githubapi.Server, handedOn string) *liveStage {
	t.Helper()
	initialized := initStage(t, stage) // fills the plugin cache once, so this init only reads it
	tree := t.TempDir()
	s := &liveStage{t: t, tree: tree, dir: buildTree(t, stageDir(t, stage), tree, stage)}
	// The lock that the shared init wrote, so this init only reads the plugin cache.
	lock, err := os.ReadFile(filepath.Join(initialized, ".terraform.lock.hcl"))
	if err != nil {
		t.Fatalf("tofu init wrote no lock file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, ".terraform.lock.hcl"), lock, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "backend_override.tf"), []byte(backendOverride), 0o644); err != nil {
		t.Fatal(err)
	}
	if stage != "0-org-setup" {
		gcs := standInStorage(t, handedOn)
		if err := os.WriteFile(filepath.Join(s.dir, "stand_in_google.tf"), []byte(fmt.Sprintf(standInGoogle, gcs)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s.env = tofuEnv(t, true)
	if api != nil {
		s.env = append(s.env, "GITHUB_API_URL="+api.URL())
	}
	if usesTacklersProvider(t, stage) {
		withProvider(t, &s.env)
	}
	s.must("init", "-input=false")
	return s
}

// standInGoogle is the Google provider configuration of a liveStage: a placeholder token and
// Cloud Storage at the stand-in (%s, its URL), on the loopback address no proxy serves.
const standInGoogle = `provider "google" {
  access_token            = "none"
  storage_custom_endpoint = "%s/storage/v1/"
}
`

// standInStorage serves Cloud Storage's object reads with content as every object's content
// and returns its URL.
func standInStorage(t *testing.T, content string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bucket, object, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/storage/v1/b/"), "/o/")
		if r.Method != http.MethodGet || !ok {
			http.Error(w, "not served by the stand-in", http.StatusNotFound)
			return
		}
		if r.URL.Query().Get("alt") == "media" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, content)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"kind":        "storage#object",
			"bucket":      bucket,
			"name":        object,
			"contentType": "application/json",
			"size":        fmt.Sprint(len(content)),
			"generation":  "1",
			"mediaLink":   "http://" + r.Host + "/download/storage/v1/b/" + bucket + "/o/" + url.PathEscape(object) + "?alt=media",
		})
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// plant copies tests/behaviour/stages/<stage>/<name> into the tree at path (relative to the
// tree, such as config/github/labels.yaml or tofu/2-workloads/maintenance.tf), replacing what is
// there: a scenario's own configuration, or a scenario's own `.tf` file added to the stage
// copy, as a rename note.
func (s *liveStage) plant(stage, name, path string) {
	s.t.Helper()
	data, err := os.ReadFile(filepath.Join(stage, name))
	if err != nil {
		s.t.Fatalf("tests/behaviour/stages/%s/%s: %v", stage, name, err)
	}
	if err := os.WriteFile(filepath.Join(s.tree, filepath.FromSlash(path)), data, 0o644); err != nil {
		s.t.Fatal(err)
	}
}

// plantDir replaces the directory at path (relative to the tree) with a copy of
// tests/behaviour/stages/<stage>/<name>.
func (s *liveStage) plantDir(stage, name, path string) {
	s.t.Helper()
	target := filepath.Join(s.tree, filepath.FromSlash(path))
	if err := os.RemoveAll(target); err != nil {
		s.t.Fatal(err)
	}
	if err := copyDir(filepath.Join(stage, name), target, false); err != nil {
		s.t.Fatalf("tests/behaviour/stages/%s/%s: %v", stage, name, err)
	}
}

// must runs tofu in the stage copy and fails the test unless it exits 0.
func (s *liveStage) must(args ...string) string {
	s.t.Helper()
	out, code := tofu(s.t, s.dir, s.env, append(args, "-no-color")...)
	if code != 0 {
		s.t.Fatalf("tofu %s exited %d, want 0:\n%s", strings.Join(args, " "), code, out)
	}
	return out
}

// planChange is one resource change of `tofu show -json <plan>`.
type planChange struct {
	Address         string `json:"address"`
	PreviousAddress string `json:"previous_address"`
	Change          struct {
		Actions []string       `json:"actions"`
		Before  map[string]any `json:"before"`
		After   map[string]any `json:"after"`
		// Importing is set when the change imports the object.
		Importing json.RawMessage `json:"importing"`
	} `json:"change"`
}

// changes are the resource changes of the saved plan file plan in the stage copy.
func (s *liveStage) changes(plan string) []planChange {
	s.t.Helper()
	out := s.must("show", "-json", plan)
	var doc struct {
		ResourceChanges []planChange `json:"resource_changes"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		s.t.Fatalf("tofu show -json %s is not a plan document: %v\n%s", plan, err, out)
	}
	return doc.ResourceChanges
}
