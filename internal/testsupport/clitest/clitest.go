// Package clitest runs Tackler's commands in tests the way the workflows run them: as built
// binaries, with gcloud, tofu and gh replaced on PATH by the fake in internal/testsupport/fakecli.
// Tests see only the command's exposed surface: arguments, environment, output, exit code,
// the files it writes and the commands it ran.
package clitest

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// Rule scripts one answer of the fake: the first command whose line starts with Prefix.
type Rule struct {
	Prefix string `json:"prefix"`
	// Contains, if set, must also appear in the line: for a flag a real command refuses.
	Contains string `json:"contains,omitempty"`
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	Code     int    `json:"code,omitempty"`
	Once     bool   `json:"once,omitempty"`
	// Creates, if set, is a file the command writes in its working directory.
	Creates string `json:"creates,omitempty"`
}

// Call is one command the fake was asked to run.
type Call struct {
	Line  string            `json:"line"`
	Dir   string            `json:"dir"`
	Stdin string            `json:"stdin"`
	Env   map[string]string `json:"env"`
	Files map[string]string `json:"files"`
}

// Result is what a command run left.
type Result struct {
	Code   int
	Output string // stdout and stderr
}

var (
	mu    sync.Mutex
	built = map[string]string{}
)

// moduleRoot is the repository root, found from this file.
func moduleRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// Build builds a package of this module (e.g. "./cmd/root") once per test binary and returns
// the executable.
func Build(t *testing.T, pkg string) string {
	t.Helper()
	mu.Lock()
	defer mu.Unlock()
	if bin, ok := built[pkg]; ok {
		return bin
	}
	dir, err := os.MkdirTemp("", "clitest")
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, filepath.Base(pkg))
	cmd := exec.Command("go", "build", "-o", bin, pkg)
	cmd.Dir = moduleRoot()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build %s: %v\n%s", pkg, err, out)
	}
	built[pkg] = bin
	return bin
}

// Fake is one test's fake gcloud, tofu and gh.
type Fake struct {
	t   *testing.T
	dir string // FAKE_DIR
	bin string // directory put first on PATH
}

// NewFake installs the fake for one test. describeMissing makes unmatched describe commands
// fail like gcloud's NOT_FOUND.
func NewFake(t *testing.T, describeMissing bool, rules ...Rule) *Fake {
	t.Helper()
	cli := Build(t, "./internal/testsupport/fakecli")
	f := &Fake{t: t, dir: t.TempDir(), bin: t.TempDir()}
	for _, name := range []string{"gcloud", "tofu", "gh"} {
		if err := os.Symlink(cli, filepath.Join(f.bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := json.Marshal(map[string]any{"rules": rules, "describe_missing": describeMissing})
	if err := os.WriteFile(filepath.Join(f.dir, "rules.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

// Run runs a built command in dir with env (on top of a minimal environment) and the fake.
func (f *Fake) Run(bin, dir string, env map[string]string, args ...string) Result {
	f.t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + f.bin + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "FAKE_DIR=" + f.dir}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return Result{ee.ExitCode(), string(out)}
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return Result{0, string(out)}
}

// Calls are the commands run so far, in order.
func (f *Fake) Calls() []Call {
	f.t.Helper()
	file, err := os.Open(filepath.Join(f.dir, "calls.jsonl"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		f.t.Fatal(err)
	}
	defer file.Close()
	var calls []Call
	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var c Call
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			f.t.Fatal(err)
		}
		calls = append(calls, c)
	}
	return calls
}

// Lines are the command lines run so far.
func (f *Fake) Lines() []string {
	var out []string
	for _, c := range f.Calls() {
		out = append(out, c.Line)
	}
	return out
}

// Has reports whether a command line was run.
func (f *Fake) Has(line string) bool {
	for _, l := range f.Lines() {
		if l == line {
			return true
		}
	}
	return false
}

// HasPrefix reports whether any command line starting with p was run.
func (f *Fake) HasPrefix(p string) bool {
	for _, l := range f.Lines() {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}
