// Package importdesc reads the descriptions of objects to import and checks them as text
// (specs state-maintenance and stage-import, change import-declared-state, design.md
// Decision 1). ci's maintenance rules (internal/citrack), Plan and Apply (internal/stage) use
// the same reading and checks.
//
// A description is a file tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json of a stage
// directory: a JSON object with exactly "to" (one literal resource address), "id" (the import
// ID), "provider" (the provider configuration address as the state writes it),
// "schema_version" and "attributes" (an instance's attributes as OpenTofu's state holds
// them).
//
// API:
//   - Read(root, stage) lists and reads a stage's imports/ directory (Plan and Apply).
//   - ReadAll(root) reads every file under an imports/ directory of root's tofu/ (ci's rules).
//   - CheckPath(p) checks a description's place and name.
//
// Messages name files, addresses and attribute names, never an attribute's value.
package importdesc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Description is one description: its file's path from the repository's top (slashes), and
// what it says.
type Description struct {
	Path          string
	To            string
	ID            string
	Provider      string
	SchemaVersion int
	// Attributes holds each attribute's JSON value, as the description writes it.
	Attributes map[string]json.RawMessage
}

// place matches a description's path: a stage directory's imports/, a date and a name.
var place = regexp.MustCompile(`^tofu/[0-9]+-[^/]+/imports/([0-9]{4}-[0-9]{2}-[0-9]{2})-[a-z0-9-]+\.json$`)

// CheckPath checks that p, a file's path from the repository's top with slashes, is a
// description's place and name: tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json, a real
// date, a name of lower-case letters, digits and dashes. The error names the file.
func CheckPath(p string) error {
	m := place.FindStringSubmatch(p)
	if m == nil {
		return fmt.Errorf("%s: a description is a file tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json of a stage directory, its name of lower-case letters, digits and dashes; an imports/ directory holds nothing else", p)
	}
	if _, err := time.Parse(time.DateOnly, m[1]); err != nil {
		return fmt.Errorf("%s: the description's date %s is not a real date", p, m[1])
	}
	return nil
}

// ReadAll reads every file under an imports/ directory of root's tofu/ (root the repository's
// top) as Read does, sorted by path: a file not in a description's place is a problem too.
func ReadAll(root string) (descs []Description, problems []error, err error) {
	top := filepath.Join(root, "tofu")
	err = filepath.WalkDir(top, func(fp string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && fp == top {
				return fs.SkipAll
			}
			return err
		}
		if d.IsDir() && d.Name() == ".terraform" {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(root, fp)
		if err != nil {
			return err
		}
		p := filepath.ToSlash(rel)
		if d.IsDir() || !slices.Contains(strings.Split(path.Dir(p), "/"), "imports") {
			return nil
		}
		desc, err := readFile(root, p)
		if err != nil {
			problems = append(problems, err)
			return nil
		}
		descs = append(descs, desc)
		return nil
	})
	return descs, problems, err
}

// Read lists and reads the descriptions in the imports/ directory of stage (a stage
// directory's path from root, the repository's top, with slashes, e.g. "tofu/1-resman"),
// sorted by path. A file that is not a description in its place and form is a problem, one
// error per file; err is a directory Read can't list.
func Read(root, stage string) (descs []Description, problems []error, err error) {
	dir := path.Join(stage, "imports")
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		p := path.Join(dir, e.Name())
		if e.IsDir() {
			problems = append(problems, fmt.Errorf("%s: an imports/ directory holds only descriptions, no directory", p))
			continue
		}
		desc, err := readFile(root, p)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		descs = append(descs, desc)
	}
	sort.Slice(descs, func(i, j int) bool { return descs[i].Path < descs[j].Path })
	return descs, problems, nil
}

// readFile reads the description at p (from root, with slashes), checking its place.
func readFile(root, p string) (Description, error) {
	if err := CheckPath(p); err != nil {
		return Description{}, err
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
	if err != nil {
		return Description{}, fmt.Errorf("can't read the description %s: %v", p, err)
	}
	var raw struct {
		To            string                     `json:"to"`
		ID            string                     `json:"id"`
		Provider      string                     `json:"provider"`
		SchemaVersion int                        `json:"schema_version"`
		Attributes    map[string]json.RawMessage `json:"attributes"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Description{}, fmt.Errorf("can't read the description %s: %v", p, err)
	}
	return Description{Path: p, To: raw.To, ID: raw.ID, Provider: raw.Provider, SchemaVersion: raw.SchemaVersion, Attributes: raw.Attributes}, nil
}
