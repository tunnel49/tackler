// Package inproc calls a command's entry point in-process the way a behaviour test needs: in a
// fresh temporary working directory, with an environment the test gives (nothing inherited)
// and temporary GITHUB_OUTPUT and GITHUB_STEP_SUMMARY files outside that directory.
package inproc

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Invocation describes one call of an entry point.
type Invocation struct {
	// Env is the whole environment besides GITHUB_OUTPUT and GITHUB_STEP_SUMMARY (temporary
	// files outside the working directory); an entry here replaces those, also when empty.
	Env map[string]string
	// Unset removes variables from the environment, including the ones Invoke sets.
	Unset []string
	// Dirs are made before the call (relative to the working directory, or absolute).
	Dirs []string
	// Files are written in the working directory before the call (relative path -> content).
	Files map[string]string
	// Output and Summary are the initial contents of GITHUB_OUTPUT and GITHUB_STEP_SUMMARY.
	Output, Summary string
	// Prepare, when set, is called with the working directory after Dirs and Files are made,
	// for what Files can't express.
	Prepare func(t testing.TB, dir string)
	// Fake, when set, is the fake whose recorded calls go into Result.Calls.
	Fake *fakecli.Fake
}

// Result is what a call left.
type Result struct {
	Code            int
	Stdout, Stderr  string
	Output, Summary string // GITHUB_OUTPUT's and GITHUB_STEP_SUMMARY's contents afterwards
	// Calls are the Invocation's Fake's recorded calls, in order (nil without a Fake).
	Calls []fakecli.Call
	// Dir is the working directory (symlinks resolved).
	Dir string
}

// Path is the absolute path of rel inside the working directory.
func (r Result) Path(rel string) string { return filepath.Join(r.Dir, filepath.FromSlash(rel)) }

// Exists reports whether rel exists in the working directory.
func (r Result) Exists(rel string) bool {
	_, err := os.Stat(r.Path(rel))
	return err == nil
}

// Rel is dir relative to the working directory, with forward slashes ("." for the working
// directory itself).
func (r Result) Rel(dir string) string {
	rel, err := filepath.Rel(r.Dir, dir)
	if err != nil {
		return dir
	}
	return filepath.ToSlash(rel)
}

// Entry is a command's entry point, bound to everything but its working directory,
// environment and streams.
type Entry func(dir string, env []string, stdout, stderr io.Writer) int

// Invoke makes a fresh working directory and calls main in it.
func Invoke(t testing.TB, inv Invocation, main Entry) Result {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("inproc: %v", err)
	}
	work, results := filepath.Join(root, "work"), filepath.Join(root, "results")
	for _, d := range append([]string{work, results}, inv.Dirs...) {
		if !filepath.IsAbs(d) {
			d = filepath.Join(work, filepath.FromSlash(d))
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("inproc: %v", err)
		}
	}
	for name, content := range inv.Files {
		path := filepath.Join(work, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("inproc: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("inproc: %v", err)
		}
	}
	if inv.Prepare != nil {
		inv.Prepare(t, work)
	}
	output, summary := filepath.Join(results, "github-output"), filepath.Join(results, "github-step-summary")
	for path, content := range map[string]string{output: inv.Output, summary: inv.Summary} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("inproc: %v", err)
		}
	}
	env := map[string]string{"GITHUB_OUTPUT": output, "GITHUB_STEP_SUMMARY": summary}
	for k, v := range inv.Env {
		env[k] = v
	}
	for _, k := range inv.Unset {
		delete(env, k)
	}
	environ := make([]string, 0, len(env))
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}
	var stdout, stderr bytes.Buffer
	code := main(work, environ, &stdout, &stderr)
	res := Result{Code: code, Stdout: stdout.String(), Stderr: stderr.String(),
		Output: readIfExists(t, output), Summary: readIfExists(t, summary), Dir: work}
	if inv.Fake != nil {
		res.Calls = inv.Fake.Calls(t)
	}
	return res
}

func readIfExists(t testing.TB, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatalf("inproc: %v", err)
	}
	return string(data)
}
