package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// Names are the new objects' names, picked at random once per seed project and kept in the
// work directory's names.json (design.md Decision 5 of bootstrap-runs-stage-0).
type Names struct {
	KeyRing   string            `json:"key_ring"`
	StateKeys map[string]string `json:"state_keys"` // by stage directory
	AppKeys   map[string]string `json:"app_keys"`   // by App role
	Bucket    string            `json:"bucket"`
}

// StateKeyStages and AppKeyRoles are stage 0's state_keys and app_keys keys.
var (
	StateKeyStages = []string{"0-org-setup", "1-resman", "2-project-factory", "2-github", "3-weave"}
	AppKeyRoles    = []string{"readonly", "repos", "labels", "planning"}
)

// All are the names: the ring, the state keys and the App keys (each by sorted key), the bucket.
func (n Names) All() []string {
	out := []string{n.KeyRing}
	for _, m := range []map[string]string{n.StateKeys, n.AppKeys} {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			out = append(out, m[k])
		}
	}
	return append(out, n.Bucket)
}

const nameChars = "abcdefghijklmnopqrstuvwxyz0123456789"

// PickNames draws the ten names from r (main's form: t49-<6>, the bucket
// t49-tackler-state-<6>), drawing again any that repeats another or is the seed project's.
func PickNames(r io.Reader, project string) (Names, error) {
	used := map[string]bool{project: true}
	draw := func(prefix string) (string, error) {
		for {
			suffix, err := randomSuffix(r)
			if err != nil {
				return "", err
			}
			if !used[suffix] && !used["t49-"+suffix] {
				used[suffix] = true
				used["t49-"+suffix] = true
				return prefix + suffix, nil
			}
		}
	}
	n := Names{StateKeys: map[string]string{}, AppKeys: map[string]string{}}
	var err error
	if n.KeyRing, err = draw("t49-"); err != nil {
		return n, err
	}
	for _, s := range StateKeyStages {
		if n.StateKeys[s], err = draw("t49-"); err != nil {
			return n, err
		}
	}
	for _, a := range AppKeyRoles {
		if n.AppKeys[a], err = draw("t49-"); err != nil {
			return n, err
		}
	}
	n.Bucket, err = draw("t49-tackler-state-")
	return n, err
}

// randomSuffix is six lowercase letters or digits from r, uniformly (bytes past the last whole
// multiple of 36 are drawn again).
func randomSuffix(r io.Reader) (string, error) {
	out := make([]byte, 0, 6)
	b := make([]byte, 1)
	for len(out) < 6 {
		if _, err := io.ReadFull(r, b); err != nil {
			return "", fmt.Errorf("drawing a name: %v", err)
		}
		if int(b[0]) >= 252 {
			continue
		}
		out = append(out, nameChars[int(b[0])%36])
	}
	return string(out), nil
}

// NamesIn reads the names kept in work, or picks them and keeps them there.
func NamesIn(work string, r io.Reader, project string) (Names, error) {
	path := filepath.Join(work, "names.json")
	data, err := os.ReadFile(path)
	if err == nil {
		var n Names
		if err := json.Unmarshal(data, &n); err != nil {
			return n, fmt.Errorf("%s: %v", path, err)
		}
		return n, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Names{}, err
	}
	n, err := PickNames(r, project)
	if err != nil {
		return n, err
	}
	data, err = json.MarshalIndent(n, "", "  ")
	if err != nil {
		return n, err
	}
	return n, os.WriteFile(path, append(data, '\n'), 0o600)
}
