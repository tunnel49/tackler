package stage

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// bootstrap is the stage that is given the names of every key (its inputs state_keys and
// app_keys).
const bootstrap = "0-org-setup"

// formerBootstrapLabel is stage 0's key's label from before stage 0 took FAST's name
// 0-org-setup: stage 0's key is found by it until stage 0's Apply relabels the key
// (tackler#176 drops it).
const formerBootstrapLabel = "state-0-bootstrap"

// Keys are the keys a stage needs, found on the key ring by their labels: the stage's state key
// (its full resource name) and, for stage 0-org-setup only, the OpenTofu inputs naming every key
// (TF_VAR_state_keys and TF_VAR_app_keys, as NAME=value).
type Keys struct {
	State  string
	Inputs []string
}

// ringEntry is one key of the key ring's listing: each key's full name and labels.
type ringEntry struct {
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels"`
}

// FindKeys finds stage's keys in listing, the output of the key ring's listing (ListArgs): for
// each label the stage needs, the one key labelled tackler-role=<label>. Stage 0-org-setup
// needs its own key and every App's key, and gets every other stage's key that is on the ring
// (a later stage's key that isn't is left out: stage 0 names it), its own first, then the other
// stages', then the Apps'.
func FindKeys(listing []byte, keyring, stage string) (Keys, error) {
	var entries []ringEntry
	if json.Unmarshal(listing, &entries) != nil || entries == nil {
		return Keys{}, cantList(keyring, "the listing is not a JSON list of the ring's keys")
	}
	byRole := map[string][]string{} // tackler-role -> short names
	for _, e := range entries {
		short, ok := strings.CutPrefix(e.Name, keyring+"/cryptoKeys/")
		if !ok || short == "" || strings.Contains(short, "/") {
			return Keys{}, cantList(keyring, "the listing is not a JSON list of the ring's keys")
		}
		if role, ok := e.Labels["tackler-role"]; ok {
			byRole[role] = append(byRole[role], short)
		}
	}
	one := func(role string) (string, error) {
		found := byRole[role]
		switch len(found) {
		case 0:
			return "", fmt.Errorf("no key labelled tackler-role=%s on key ring %s", role, keyring)
		case 1:
			return found[0], nil
		}
		found = slices.Sorted(slices.Values(found))
		return "", fmt.Errorf("%d keys labelled tackler-role=%s on key ring %s: %s", len(found), role, keyring, strings.Join(found, ", "))
	}
	own, err := ownKey(byRole, stage, one)
	if err != nil {
		return Keys{}, err
	}
	k := Keys{State: keyring + "/cryptoKeys/" + own}
	if stage != bootstrap {
		return k, nil
	}
	stateKeys, appKeys := map[string]string{bootstrap: own}, map[string]string{}
	for _, s := range keyStages[1:] {
		// A later stage's key that isn't on the ring yet is left out: stage 0 names it.
		if len(byRole["state-"+s]) == 0 {
			continue
		}
		if stateKeys[s], err = one("state-" + s); err != nil {
			return Keys{}, err
		}
	}
	for _, r := range appRoles {
		if appKeys[r], err = one("app-" + r); err != nil {
			return Keys{}, err
		}
	}
	k.Inputs = []string{"TF_VAR_state_keys=" + hclMap(stateKeys), "TF_VAR_app_keys=" + hclMap(appKeys)}
	return k, nil
}

// ownKey is the short name of stage's state key: the one key labelled state-<stage>, or for
// stage 0 with no such key, the one under its former label. A key under each label stops it.
func ownKey(byRole map[string][]string, stage string, one func(string) (string, error)) (string, error) {
	label := "state-" + stage
	if stage != bootstrap || len(byRole[formerBootstrapLabel]) == 0 {
		return one(label)
	}
	if len(byRole[label]) > 0 {
		return "", fmt.Errorf("keys labelled both tackler-role=%s and tackler-role=%s on the key ring: stage 0's key must have one of them", label, formerBootstrapLabel)
	}
	return one(formerBootstrapLabel)
}

// ListArgs are gcloud's arguments that list the keys of keyring with their labels.
func ListArgs(keyring string) []string {
	parts := strings.Split(keyring, "/")
	return []string{"kms", "keys", "list", "--keyring=" + parts[5], "--location=" + parts[3], "--project=" + parts[1],
		"--format=json(name,labels)"}
}

// listKeys lists the keys of keyring with gcloud (the job's own sign-in) and finds stage's keys,
// and gives the short names of the keys by their tackler-role label.
func listKeys(keyring, stage string, gcloud func(...string) (run.Result, error)) (Keys, map[string][]string, error) {
	res, err := gcloud(ListArgs(keyring)...)
	if f := res.Failed(err); f != nil {
		return Keys{}, nil, cantList(keyring, f.Error())
	}
	k, err := FindKeys([]byte(res.Stdout), keyring, stage)
	if err != nil {
		return Keys{}, nil, err
	}
	var entries []ringEntry
	_ = json.Unmarshal([]byte(res.Stdout), &entries) // FindKeys has read it
	byRole := map[string][]string{}
	for _, e := range entries {
		if role, ok := e.Labels["tackler-role"]; ok {
			byRole[role] = append(byRole[role], strings.TrimPrefix(e.Name, keyring+"/cryptoKeys/"))
		}
	}
	return k, byRole, nil
}

// hclMap is m as an HCL object literal of strings, its keys sorted.
func hclMap(m map[string]string) string {
	var parts []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		parts = append(parts, fmt.Sprintf("%q=%q", k, m[k]))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// cantList is the stop for a key ring whose keys can't be listed, and why.
func cantList(keyring, why string) error {
	return fmt.Errorf("can't list the keys of %s; check that stage 0 lets this job's environment list them: %s", keyring, why)
}
