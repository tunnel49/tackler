package stage_test

// Unit tests of stage 2's write set (design.md of apply-credentials-for-stage-2, Decision 3).

import (
	"maps"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func TestTheReadHalfReadsEveryPermissionButContents(t *testing.T) {
	for name, tc := range map[string]struct{ in, want map[string]string }{
		"repos":    {map[string]string{"administration": "write", "contents": "read", "metadata": "read"}, map[string]string{"administration": "read", "metadata": "read"}},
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
			{"module_address":"module.labels","change":{"actions":["create"]}},
			{"module_address":"module.unit[\"weave\"]","change":{"actions":["update"]}},
			{"module_address":"module.org","change":{"actions":["update"]}},
			{"module_address":"module.repos","change":{"actions":["no-op"]}},
			{"module_address":"module.planning","change":{"actions":["read"]}}]}`, "labels"},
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
