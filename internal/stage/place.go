package stage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PlaceFile is the name, in a stage's directory, of the file that names its state place (spec
// state-move, design.md Decision 1 of stage-state-move).
const PlaceFile = "state-place.json"

// Place is where a stage's state is kept: a bucket, by its tackler-role label (StateLabel for
// the state bucket), a prefix, and the stem of the accounts that read (<stem>-ro) and write
// (<stem>-rw) it; From is the place the state moves from, if any.
type Place struct {
	Bucket   string `json:"bucket"`
	Prefix   string `json:"prefix"`
	Accounts string `json:"accounts"`
	From     *Place `json:"from,omitempty"`
}

// StateLabel names the state bucket (STATE_BUCKET), which has no tackler-role label.
const StateLabel = "state"

// ReadPlace reads stage's place from the stage directory dir: the named place, or, with no
// file, the state bucket under the stage's name with its tackler-<name> accounts.
func ReadPlace(dir, stage string) (Place, error) {
	path := filepath.Join("tofu", stage, PlaceFile)
	data, err := os.ReadFile(filepath.Join(dir, PlaceFile))
	if errors.Is(err, os.ErrNotExist) {
		return defaultPlace(stage), nil
	}
	if err != nil {
		return Place{}, fmt.Errorf("can't read %s: %w", path, err)
	}
	var p Place
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return Place{}, fmt.Errorf("%s is not a state place: %w", path, err)
	}
	if d.More() {
		return Place{}, fmt.Errorf("%s is not a state place: more than one JSON value", path)
	}
	if err := p.check(); err != nil {
		return Place{}, fmt.Errorf("%s is not a state place: %w", path, err)
	}
	if p.From != nil {
		if p.From.From != nil {
			return Place{}, fmt.Errorf("%s is not a state place: its from has a from", path)
		}
		if err := p.From.check(); err != nil {
			return Place{}, fmt.Errorf("%s is not a state place: from: %w", path, err)
		}
	}
	return p, nil
}

func defaultPlace(stage string) Place {
	_, name, _ := strings.Cut(stage, "-")
	return Place{Bucket: StateLabel, Prefix: stage, Accounts: "tackler-" + name}
}

func (p Place) check() error {
	for _, f := range []struct{ name, value string }{{"bucket", p.Bucket}, {"prefix", p.Prefix}, {"accounts", p.Accounts}} {
		if f.value == "" {
			return fmt.Errorf("it names no %s", f.name)
		}
	}
	return nil
}
