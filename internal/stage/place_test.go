package stage_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// ReadPlace's reading of tofu/<stage>/state-place.json (design.md Decision 1 of
// stage-state-move; spec state-move, "A stage names its state place").
func TestReadPlace(t *testing.T) {
	cases := map[string]struct {
		file string // "" is no file
		want stage.Place
		bad  string // a part of the error, or "" for none
	}{
		"no file": {bad: "names no state place"},
		"a place moving from the old one": {
			file: `{"bucket": "iac-stage-state", "prefix": "2-project-factory", "accounts": "iac-pf",
			 "from": {"bucket": "state", "prefix": "2-project-factory", "accounts": "tackler-project-factory"}}`,
			want: stage.Place{Bucket: "iac-stage-state", Prefix: "2-project-factory", Accounts: "iac-pf",
				From: &stage.Place{Bucket: "state", Prefix: "2-project-factory", Accounts: "tackler-project-factory"}},
		},
		"no prefix":           {file: `{"bucket": "b", "accounts": "a"}`, bad: "names no prefix"},
		"an unknown field":    {file: `{"bucket": "b", "prefix": "p", "accounts": "a", "key": "k"}`, bad: "unknown field"},
		"from with no bucket": {file: `{"bucket": "b", "prefix": "p", "accounts": "a", "from": {"prefix": "p", "accounts": "a"}}`, bad: "from: it names no bucket"},
		"a from with a from":  {file: `{"bucket": "b", "prefix": "p", "accounts": "a", "from": {"bucket": "b", "prefix": "q", "accounts": "a", "from": {"bucket": "b", "prefix": "r", "accounts": "a"}}}`, bad: "its from has a from"},
		"two values":          {file: `{"bucket": "b", "prefix": "p", "accounts": "a"} {}`, bad: "more than one JSON value"},
		"not JSON":            {file: `bucket = "b"`, bad: "is not a state place"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if c.file != "" {
				if err := os.WriteFile(filepath.Join(dir, stage.PlaceFile), []byte(c.file), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := stage.ReadPlace(dir, "2-project-factory")
			if c.bad != "" {
				if err == nil || !strings.Contains(err.Error(), c.bad) || !strings.Contains(err.Error(), "tofu/2-project-factory/state-place.json") {
					t.Fatalf("error = %v, want one naming the file and %q", err, c.bad)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Bucket != c.want.Bucket || got.Prefix != c.want.Prefix || got.Accounts != c.want.Accounts || (got.From == nil) != (c.want.From == nil) ||
				got.From != nil && *got.From != *c.want.From {
				t.Errorf("place = %+v (from %+v), want %+v (from %+v)", got, got.From, c.want, c.want.From)
			}
		})
	}
}

// Every stage of this repository names its place, so no Plan or Apply stops for a missing one
// (spec state-move, "A stage names its state place").
func TestEveryStageOfTheRepositoryNamesItsPlace(t *testing.T) {
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	dirs, err := filepath.Glob(filepath.Join(root, "tofu", "[0-9]-*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no stage found: %v", err)
	}
	for _, dir := range dirs {
		if _, err := stage.ReadPlace(dir, filepath.Base(dir)); err != nil {
			t.Error(err)
		}
	}
}
