// Package clitest builds a command of this module and runs it the way a behaviour test needs:
// in a fresh temporary working directory, with only fake programs on PATH, an environment the
// test gives (nothing inherited) and temporary GITHUB_OUTPUT and GITHUB_STEP_SUMMARY files.
package clitest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Timeout bounds one run of the command.
const Timeout = 2 * time.Minute

// Options describe one run.
type Options struct {
	// Command is the name of the command to build: ./cmd/<Command>.
	Command string
	// Package overrides the package built (a path relative to the module root, such as
	// "./internal/testsupport/clitest/testdata/echo"). Empty means ./cmd/<Command>.
	Package string
	// Args are the command's arguments.
	Args []string
	// Env is the command's whole environment besides what clitest sets: PATH (the fake bin
	// directory only), GITHUB_OUTPUT and GITHUB_STEP_SUMMARY (temporary files). An entry here
	// with one of those names replaces clitest's value, also with an empty value.
	Env map[string]string
	// Unset removes variables from the environment, including the ones clitest sets.
	Unset []string
	// Dirs are created in the working directory before the run (relative paths).
	Dirs []string
	// Files are written in the working directory before the run (relative path -> content).
	Files map[string]string
	// Output and Summary are the initial contents of GITHUB_OUTPUT and GITHUB_STEP_SUMMARY.
	Output, Summary string
	// Prepare, when set, is called with the working directory after Dirs and Files are
	// written and before the command starts, for what Files can't express: copying a
	// directory with its bytes, making a symbolic link, removing a file.
	Prepare func(t testing.TB, dir string)
}

// Result is what a run gave.
type Result struct {
	// Code is the exit code.
	Code           int
	Stdout, Stderr string
	// Output and Summary are the contents of the GITHUB_OUTPUT and GITHUB_STEP_SUMMARY files
	// after the run (empty if the command removed them).
	Output, Summary string
	// Calls are the fake programs' recorded calls, in order.
	Calls []fakecli.Call
	// Dir is the run's working directory (symlinks resolved).
	Dir string
}

// Path is the absolute path of rel inside the run's working directory.
func (r Result) Path(rel string) string { return filepath.Join(r.Dir, filepath.FromSlash(rel)) }

// Exists reports whether rel exists in the run's working directory.
func (r Result) Exists(rel string) bool {
	_, err := os.Stat(r.Path(rel))
	return err == nil
}

// Rel is dir relative to the run's working directory, with forward slashes
// ("." for the working directory itself).
func (r Result) Rel(dir string) string {
	rel, err := filepath.Rel(r.Dir, dir)
	if err != nil {
		return dir
	}
	return filepath.ToSlash(rel)
}

// Run builds the command (once per test binary) and runs it with fake's programs on PATH.
func Run(t testing.TB, fake *fakecli.Fake, opts Options) Result {
	t.Helper()
	pkg := opts.Package
	if pkg == "" {
		if opts.Command == "" {
			t.Fatal("clitest: Options.Command or Options.Package is required")
		}
		pkg = "./cmd/" + opts.Command
	}
	bin, err := Build(pkg)
	if err != nil {
		t.Fatalf("clitest: %v", err)
	}

	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("clitest: %v", err)
	}
	work := filepath.Join(dir, "work")
	results := filepath.Join(dir, "results")
	for _, d := range []string{work, results} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatalf("clitest: %v", err)
		}
	}
	for _, d := range opts.Dirs {
		if err := os.MkdirAll(filepath.Join(work, filepath.FromSlash(d)), 0o755); err != nil {
			t.Fatalf("clitest: %v", err)
		}
	}
	for name, content := range opts.Files {
		path := filepath.Join(work, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("clitest: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("clitest: %v", err)
		}
	}
	if opts.Prepare != nil {
		opts.Prepare(t, work)
	}
	output := filepath.Join(results, "github-output")
	summary := filepath.Join(results, "github-step-summary")
	if err := os.WriteFile(output, []byte(opts.Output), 0o644); err != nil {
		t.Fatalf("clitest: %v", err)
	}
	if err := os.WriteFile(summary, []byte(opts.Summary), 0o644); err != nil {
		t.Fatalf("clitest: %v", err)
	}

	env := map[string]string{
		"PATH":                fake.BinDir(),
		"GITHUB_OUTPUT":       output,
		"GITHUB_STEP_SUMMARY": summary,
	}
	for k, v := range opts.Env {
		env[k] = v
	}
	for _, k := range opts.Unset {
		delete(env, k)
	}
	environ := make([]string, 0, len(env))
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}

	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, opts.Args...)
	cmd.Dir = work
	cmd.Env = environ
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || ctx.Err() != nil {
			t.Fatalf("clitest: running %s: %v", pkg, err)
		}
		code = exit.ExitCode()
	}

	res := Result{
		Code:   code,
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		Calls:  fake.Calls(t),
		Dir:    work,
	}
	res.Output = readIfExists(t, output)
	res.Summary = readIfExists(t, summary)
	return res
}

func readIfExists(t testing.TB, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatalf("clitest: %v", err)
	}
	return string(data)
}

type built struct {
	path string
	err  error
}

var (
	buildMu sync.Mutex
	builds  = map[string]built{}
)

// Build compiles pkg (relative to the module root) once per test binary, with the test's own
// environment, and returns the binary's path. A failed build is remembered and returned again.
func Build(pkg string) (string, error) {
	buildMu.Lock()
	defer buildMu.Unlock()
	if b, ok := builds[pkg]; ok {
		return b.path, b.err
	}
	path, err := build(pkg)
	builds[pkg] = built{path, err}
	return path, err
}

func build(pkg string) (string, error) {
	root, err := fakecli.ModuleRoot()
	if err != nil {
		return "", err
	}
	out, err := os.MkdirTemp("", "clitest-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(out, filepath.Base(pkg))
	cmd := exec.Command("go", "build", "-o", path, pkg)
	cmd.Dir = root
	if msg, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building %s: %v\n%s", pkg, err, msg)
	}
	return path, nil
}
