package stage_test

// Unit tests of the key finder (design.md of plan-finds-keys-by-label, Decisions 4 and 5): the
// listing call, label matching and stage 0's two inputs.

import (
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

// Scenario "The key is found by its label, not its name" (stage-plan).
func TestFindKeysUsesTheKeyLabelledForTheStage(t *testing.T) {
	listing := `[
  {"name": "` + ring + `/cryptoKeys/key-1", "labels": {"managed-by": "tackler", "tackler-role": "app-repos"}},
  {"name": "` + ring + `/cryptoKeys/t49-k3y1rs", "labels": {"managed-by": "tackler", "tackler-role": "state-1-resman"}}
]`
	keys, err := stage.FindKeys([]byte(listing), ring, "1-resman")
	if err != nil {
		t.Fatal(err)
	}
	if want := ring + "/cryptoKeys/t49-k3y1rs"; keys.State != want {
		t.Errorf("state key %q, want %q", keys.State, want)
	}
	if len(keys.Inputs) != 0 {
		t.Errorf("inputs %q, want none", keys.Inputs)
	}
}

// entry is one key of a listing: its short name and its tackler-role label ("" for none).
func listingOf(keys ...[2]string) []byte {
	out := "["
	for i, k := range keys {
		if i > 0 {
			out += ","
		}
		labels := `{"managed-by": "tackler"}`
		if k[1] != "" {
			labels = `{"managed-by": "tackler", "tackler-role": "` + k[1] + `"}`
		}
		out += `{"name": "` + ring + `/cryptoKeys/` + k[0] + `", "labels": ` + labels + `}`
	}
	return []byte(out + "]")
}

// Scenario "The stage's key is missing or doubled" (stage-plan), first half.
func TestFindKeysStopsWhenNoKeyHasTheLabel(t *testing.T) {
	_, err := stage.FindKeys(listingOf([2]string{"key-0", "state-0-org-setup"}, [2]string{"key-1", ""}), ring, "1-resman")
	want := "no key labelled tackler-role=state-1-resman on key ring " + ring
	if err == nil || err.Error() != want {
		t.Errorf("error %v, want %q", err, want)
	}
}

// Scenario "The stage's key is missing or doubled" (stage-plan), second half: the short names,
// sorted.
func TestFindKeysStopsWhenTwoKeysHaveTheLabel(t *testing.T) {
	_, err := stage.FindKeys(listingOf([2]string{"key-1b", "state-1-resman"}, [2]string{"key-1", "state-1-resman"}), ring, "1-resman")
	want := "2 keys labelled tackler-role=state-1-resman on key ring " + ring + ": key-1, key-1b"
	if err == nil || err.Error() != want {
		t.Errorf("error %v, want %q", err, want)
	}
}

// Scenario "The key ring can't be listed" (stage-plan): output that isn't the expected JSON.
func TestFindKeysStopsWhenTheListingIsNotAJSONArrayOfKeys(t *testing.T) {
	for name, listing := range map[string]string{
		"text":               "key-1  state-1-resman\n",
		"object":             `{"name": "` + ring + `/cryptoKeys/key-1", "labels": {"tackler-role": "state-1-resman"}}`,
		"empty":              "",
		"not a ring's key":   `[{"name": "key-1", "labels": {"tackler-role": "state-1-resman"}}]`,
		"another ring's key": `[{"name": "` + ring + `-2/cryptoKeys/key-1", "labels": {"tackler-role": "state-1-resman"}}]`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := stage.FindKeys([]byte(listing), ring, "1-resman")
			want := "can't list the keys of " + ring + "; check that stage 0 lets this job's environment list them: the listing is not a JSON list of the ring's keys"
			if err == nil || err.Error() != want {
				t.Errorf("error %v, want %q", err, want)
			}
		})
	}
}

// Keys without a tackler-role label, or without any label, are ignored.
func TestFindKeysIgnoresKeysWithoutTheLabel(t *testing.T) {
	listing := `[{"name": "` + ring + `/cryptoKeys/other"}, {"name": "` + ring + `/cryptoKeys/x", "labels": null},
  {"name": "` + ring + `/cryptoKeys/key-1", "labels": {"tackler-role": "state-1-resman"}}]`
	keys, err := stage.FindKeys([]byte(listing), ring, "1-resman")
	if err != nil || keys.State != ring+"/cryptoKeys/key-1" {
		t.Errorf("keys %+v, error %v", keys, err)
	}
}

func validListing() []byte {
	return listingOf([2]string{"app-planning", "app-planning"}, [2]string{"key-2", "state-2-github"},
		[2]string{"key-0", "state-0-org-setup"}, [2]string{"app-readonly", "app-readonly"}, [2]string{"key-1", "state-1-resman"},
		[2]string{"app-repos", "app-repos"}, [2]string{"app-labels", "app-labels"}, [2]string{"other", ""})
}

// Scenario "Stage 0 gets its key names from the ring" (stage-plan): HCL object literals, keys
// sorted, values the short names (design.md, Decision 5).
func TestFindKeysGivesStage0ItsKeyNames(t *testing.T) {
	keys, err := stage.FindKeys(validListing(), ring, "0-org-setup")
	if err != nil {
		t.Fatal(err)
	}
	if keys.State != ring+"/cryptoKeys/key-0" {
		t.Errorf("state key %q", keys.State)
	}
	want := []string{
		`TF_VAR_state_keys={"0-org-setup"="key-0","1-resman"="key-1","2-github"="key-2"}`,
		`TF_VAR_app_keys={"labels"="app-labels","planning"="app-planning","readonly"="app-readonly","repos"="app-repos"}`,
	}
	if strings.Join(keys.Inputs, "\n") != strings.Join(want, "\n") {
		t.Errorf("inputs\n%s\nwant\n%s", strings.Join(keys.Inputs, "\n"), strings.Join(want, "\n"))
	}
}

// Scenarios "A key stage 0 names is missing" and "A doubled key stops it" (stage-plan): stage
// 0's own key and every App key are needed, its own checked first; a later stage's key, when on
// the ring, must not be doubled.
func TestFindKeysStopsStage0WhenAKeyItNamesIsMissingOrDoubled(t *testing.T) {
	without := func(roles ...string) []byte {
		var keys [][2]string
		for _, k := range [][2]string{{"key-0", "state-0-org-setup"}, {"key-1", "state-1-resman"}, {"key-2", "state-2-github"},
			{"app-readonly", "app-readonly"}, {"app-repos", "app-repos"}, {"app-labels", "app-labels"}, {"app-planning", "app-planning"}} {
			if !slices.Contains(roles, k[1]) {
				keys = append(keys, k)
			}
		}
		return listingOf(keys...)
	}
	for name, c := range map[string]struct {
		listing []byte
		want    string
	}{
		"app key missing": {without("app-planning"), "no key labelled tackler-role=app-planning on key ring " + ring},
		"state key doubled": {append(without()[:len(without())-1], []byte(`,{"name": "`+ring+`/cryptoKeys/key-2b", "labels": {"tackler-role": "state-2-github"}}]`)...),
			"2 keys labelled tackler-role=state-2-github on key ring " + ring + ": key-2, key-2b"},
		"own key checked first": {without("state-0-org-setup", "state-1-resman"), "no key labelled tackler-role=state-0-org-setup on key ring " + ring},
		"own key under its former label": {append(without("state-0-org-setup")[:len(without("state-0-org-setup"))-1], []byte(`,{"name": "`+ring+`/cryptoKeys/key-0", "labels": {"tackler-role": "state-0-bootstrap"}}]`)...),
			"no key labelled tackler-role=state-0-org-setup on key ring " + ring},
		"app key doubled": {append(without()[:len(without())-1], []byte(`,{"name": "`+ring+`/cryptoKeys/app-labels-2", "labels": {"tackler-role": "app-labels"}}]`)...),
			"2 keys labelled tackler-role=app-labels on key ring " + ring + ": app-labels, app-labels-2"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := stage.FindKeys(c.listing, ring, "0-org-setup")
			if err == nil || err.Error() != c.want {
				t.Errorf("error %v, want %q", err, c.want)
			}
		})
	}
}

// Requirement "The stage's key is found on the key ring by its label": stage 2-github's key is found by
// tackler-role=state-2-github, not by the label from before the stage took its name.
func TestFindKeysIgnoresStage2sFormerLabel(t *testing.T) {
	_, err := stage.FindKeys(listingOf([2]string{"key-2", "state-2-workloads"}), ring, "2-github")
	if want := "no key labelled tackler-role=state-2-github on key ring " + ring; err == nil || err.Error() != want {
		t.Errorf("error %v, want %q", err, want)
	}
}

// Scenario "A later stage's missing key is left out" (stage-plan): state_keys holds the keys on
// the ring, stage 0's own first; a missing later stage's is not in it.
func TestFindKeysLeavesOutALaterStagesMissingKey(t *testing.T) {
	var keys [][2]string
	for _, k := range [][2]string{{"key-0", "state-0-org-setup"}, {"key-1", "state-1-resman"},
		{"app-readonly", "app-readonly"}, {"app-repos", "app-repos"}, {"app-labels", "app-labels"}, {"app-planning", "app-planning"}} {
		keys = append(keys, k)
	}
	got, err := stage.FindKeys(listingOf(keys...), ring, "0-org-setup")
	if err != nil {
		t.Fatal(err)
	}
	if want := `TF_VAR_state_keys={"0-org-setup"="key-0","1-resman"="key-1"}`; got.Inputs[0] != want {
		t.Errorf("state_keys input %q, want %q", got.Inputs[0], want)
	}
}

// Scenario "Other stages need and get no other key" (stage-plan).
func TestFindKeysNeedsNoOtherKeyForOtherStages(t *testing.T) {
	keys, err := stage.FindKeys(listingOf([2]string{"key-1", "state-1-resman"}), ring, "1-resman")
	if err != nil || keys.State != ring+"/cryptoKeys/key-1" || len(keys.Inputs) != 0 {
		t.Errorf("keys %+v, error %v", keys, err)
	}
}
