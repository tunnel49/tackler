// Package cachekey makes what a test hands to an external program part of Go's test cache key.
// `go test` caches a passing result keyed by the files the test process opened (inside the
// module: by size and modification time; a directory by its listing) and the environment
// variables it read with os.Getenv or os.LookupEnv. A program the test starts (tofu, go) reads
// its own files and environment, which the cache never sees; so a harness reads, in-process,
// every input it hands such a program, and changing any of them runs the test again.
//
// What stays invisible: files outside the module (the tofu binary, a provider mirror, a CLI
// configuration file kept elsewhere: only the variable naming it is seen), and content changes
// that keep a file's size and modification time.
package cachekey

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Environ is os.Environ, read variable by variable with os.Getenv so that every variable handed
// on is part of the cache key.
func Environ() []string {
	env := os.Environ()
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		os.Getenv(name)
	}
	return env
}

// Getenv reads each variable with os.Getenv, for a variable a program reads that the test
// doesn't otherwise look at.
func Getenv(names ...string) {
	for _, name := range names {
		os.Getenv(name)
	}
}

// Files opens and reads every regular file under each path (a file or a directory, walked;
// .git/ and .terraform/ left out), and each directory's listing, so that a change to any of
// them, or a file added or removed, is part of the cache key. A path that doesn't exist is
// recorded as missing.
func Files(t testing.TB, paths ...string) {
	t.Helper()
	for _, p := range paths {
		err := filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if os.IsNotExist(err) && path == p {
				return nil
			}
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != p && (d.Name() == ".git" || d.Name() == ".terraform") {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			_, err = os.ReadFile(path)
			return err
		})
		if err != nil {
			t.Fatalf("cachekey: %v", err)
		}
	}
}
