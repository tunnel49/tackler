package stage_test

// Unit tests of stage 2's module table (design.md of apply-credentials-for-stage-2, Decision
// 4) and its write set (Decision 3).

import (
	"maps"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func TestTheModuleTable(t *testing.T) {
	var got []string
	for _, m := range stage.Credentialed {
		got = append(got, m.Module+" "+m.Input+" "+m.App+" "+m.ReadSecret+" "+m.WriteSecret)
	}
	want := []string{
		"labels TF_VAR_token_labels labels  ",
		"planning TF_VAR_token_planning planning  ",
		"repos TF_VAR_token_repos repos  ",
		"dns TF_VAR_token_gandi  gandi-read gandi-write",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("table:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestTheReadHalfReadsEveryPermission(t *testing.T) {
	for name, tc := range map[string]struct{ in, want map[string]string }{
		"repos":    {map[string]string{"administration": "write", "metadata": "read"}, map[string]string{"administration": "read", "metadata": "read"}},
		"labels":   {map[string]string{"issues": "write", "metadata": "read"}, map[string]string{"issues": "read", "metadata": "read"}},
		"planning": {map[string]string{"issue_types": "write", "organization_projects": "write", "metadata": "read"}, map[string]string{"issue_types": "read", "organization_projects": "read", "metadata": "read"}},
	} {
		in := maps.Clone(tc.in)
		if got := stage.ReadHalf(tc.in); !maps.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
		if !maps.Equal(in, tc.in) {
			t.Errorf("%s: the manifest's permissions were changed", name)
		}
	}
}

func TestTheWriteSetIsTheApprovedPlansCredentialedModules(t *testing.T) {
	for _, tc := range []struct{ plan, want string }{
		{`{"resource_changes":[
			{"module_address":"module.labels","change":{"actions":["update"]}},
			{"module_address":"module.dns","change":{"actions":["create"]}},
			{"module_address":"module.unit[\"weave\"]","change":{"actions":["update"]}},
			{"module_address":"module.org","change":{"actions":["update"]}},
			{"module_address":"module.repos","change":{"actions":["no-op"]}},
			{"module_address":"module.planning","change":{"actions":["read"]}}]}`, "dns,labels"},
		{`{"resource_changes":[{"module_address":"module.unit","change":{"actions":["update"]}}]}`, ""},
		{`{"output_changes":{"units":{"actions":["update"]}}}`, ""},
	} {
		got, err := stage.WriteSet([]byte(tc.plan))
		if err != nil || strings.Join(got, ",") != tc.want {
			t.Errorf("%q, %v; want %q for %s", got, err, tc.want, tc.plan)
		}
	}
	if _, err := stage.WriteSet([]byte("not json")); err == nil {
		t.Error("an unreadable plan gives a write set")
	}
}
