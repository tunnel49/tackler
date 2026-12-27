package githubprovider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func opts(names ...string) []statusOptionModel {
	var out []statusOptionModel
	for _, n := range names {
		out = append(out, statusOptionModel{Name: types.StringValue(n), Color: types.StringValue("Blue"), Description: types.StringValue("")})
	}
	return out
}

func TestRenameProblem(t *testing.T) {
	known := opts("Signal", "Idea", "Chore")
	for _, c := range []struct {
		name string
		want []statusOptionModel
		fail []string // names the message holds; none is no problem
	}{
		{"rename at its place", opts("Observation", "Idea", "Chore"), nil},
		{"case only", opts("signal", "Idea", "Chore"), nil},
		{"added only", opts("Signal", "Idea", "Chore", "New"), nil},
		{"removed only", opts("Signal", "Chore"), nil},
		{"moved only", opts("Chore", "Signal", "Idea"), nil},
		{"two renames", opts("A", "B", "Chore"), nil},
		{"rename and add before", opts("Question", "Observation", "Idea", "Chore"), []string{"Signal", "Observation", "Question"}},
		{"rename and move", opts("Idea", "Chore", "Observation"), []string{"Signal", "Observation"}},
		{"rename and remove", opts("Observation", "Idea"), []string{"Signal", "Chore", "Observation"}},
	} {
		got := renameProblem(known, c.want)
		if (got != "") != (c.fail != nil) {
			t.Errorf("%s: problem %q, want a problem: %v", c.name, got, c.fail != nil)
		}
		for _, n := range c.fail {
			if !strings.Contains(got, n) {
				t.Errorf("%s: message %q lacks %s", c.name, got, n)
			}
		}
	}
}

func TestOptionsInputNamesStayingOptionsByTheirIDs(t *testing.T) {
	live := []issueFieldOption{{ID: 11, Name: "Signal"}, {ID: 12, Name: "Idea"}, {ID: 13, Name: "Chore"}}
	got, problem := optionsInput("Kind", "tunnel49", live, opts("Signal", "Idea", "Chore"), opts("Observation", "idea", "New"))
	if problem != "" {
		t.Fatal(problem)
	}
	if got[0]["id"] != int64(11) || got[1]["id"] != int64(12) || got[2]["id"] != int64(13) {
		t.Errorf("ids %v %v %v, want 11 and 13 (renamed at their places), 12 (case ignored)", got[0]["id"], got[1]["id"], got[2]["id"])
	}
	if got[2]["priority"] != 3 || got[0]["color"] != "blue" {
		t.Errorf("options %v, want priorities from 1 and lower-case colours", got)
	}
}

func TestOptionsInputRefusesAnOptionThePlanDidntShow(t *testing.T) {
	live := []issueFieldOption{{ID: 11, Name: "Signal"}, {ID: 14, Name: "Archive"}}
	if _, problem := optionsInput("Kind", "tunnel49", live, opts("Signal"), opts("Signal")); !strings.Contains(problem, "Archive") {
		t.Errorf("problem %q, want it to name Archive", problem)
	}
}
