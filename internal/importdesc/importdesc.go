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
//   - Read(root, stage) lists and reads a stage's imports/ directory.
//
// Messages name files, addresses and attribute names, never an attribute's value.
package importdesc

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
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
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			problems = append(problems, err)
			continue
		}
		var raw struct {
			To            string                     `json:"to"`
			ID            string                     `json:"id"`
			Provider      string                     `json:"provider"`
			SchemaVersion int                        `json:"schema_version"`
			Attributes    map[string]json.RawMessage `json:"attributes"`
		}
		if err := json.Unmarshal(data, &raw); err != nil {
			problems = append(problems, err)
			continue
		}
		descs = append(descs, Description{Path: p, To: raw.To, ID: raw.ID, Provider: raw.Provider, SchemaVersion: raw.SchemaVersion, Attributes: raw.Attributes})
	}
	sort.Slice(descs, func(i, j int) bool { return descs[i].Path < descs[j].Path })
	return descs, problems, nil
}
