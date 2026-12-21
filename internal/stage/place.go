package stage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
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

// where is a place with its bucket's name.
type where struct{ bucket, prefix, accounts string }

func (w where) object() string { return "gs://" + w.bucket + "/" + w.prefix + "/default.tfstate" }

func (w where) account(mode, seed string) string {
	return w.accounts + "-" + mode + "@" + seed + ".iam.gserviceaccount.com"
}

// resolvePlaces finds the buckets of p and of the place it moves from (nil if none), by their
// tackler-role labels in the seed project, listed once with the job's own sign-in, and only
// when a place names a labelled bucket (design.md Decision 2 of stage-state-move); with labels,
// it also finds the bucket each of them names, in the same listing, and returns every name by
// its label.
func resolvePlaces(p Place, seed, stateBucket string, gcloud func(...string) (run.Result, error), labels ...string) (where, *where, map[string]string, error) {
	wanted := []string{p.Bucket}
	if p.From != nil {
		wanted = append(wanted, p.From.Bucket)
	}
	wanted = append(wanted, labels...)
	names := map[string]string{StateLabel: stateBucket}
	if slices.ContainsFunc(wanted, func(l string) bool { return l != StateLabel }) {
		res, err := gcloud("storage", "buckets", "list", "--project="+seed, "--format=json(name,labels)")
		if f := res.Failed(err); f != nil {
			return where{}, nil, nil, fmt.Errorf("can't list the buckets of %s to find the state place: %w", seed, f)
		}
		var listed []struct {
			Name   string            `json:"name"`
			Labels map[string]string `json:"labels"`
		}
		if err := json.Unmarshal([]byte(res.Stdout), &listed); err != nil {
			return where{}, nil, nil, fmt.Errorf("can't read the buckets of %s: %w", seed, err)
		}
		for _, l := range wanted {
			if _, done := names[l]; done {
				continue
			}
			var found []string
			for _, b := range listed {
				if b.Labels["tackler-role"] == l {
					found = append(found, b.Name)
				}
			}
			if len(found) != 1 {
				return where{}, nil, nil, fmt.Errorf("the seed project %s has %d buckets labelled tackler-role=%s, want exactly one", seed, len(found), l)
			}
			names[l] = found[0]
		}
	}
	at := where{names[p.Bucket], p.Prefix, p.Accounts}
	if p.From == nil {
		return at, nil, names, nil
	}
	return at, &where{names[p.From.Bucket], p.From.Prefix, p.From.Accounts}, names, nil
}

// actAsReader mints a token acting as account, masked in the log, and returns it with the
// argument that makes gcloud act as account, or why it can't.
func actAsReader(account string, gcloud func(...string) (run.Result, error), stdout io.Writer) (string, string, string) {
	as := "--impersonate-service-account=" + account
	tok, err := gcloud("auth", "print-access-token", as)
	token := strings.TrimSpace(tok.Stdout)
	if f := tok.Failed(err); f != nil || token == "" {
		return "", "", fmt.Sprintf("can't act as %s; check that the job is signed in and that stage 0-org-setup lets it impersonate %s: %v", account, account, orEmpty(f, "gcloud printed no token"))
	}
	fmt.Fprintln(stdout, "::add-mask::"+token)
	return token, as, ""
}
