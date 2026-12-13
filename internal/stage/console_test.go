package stage_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func TestPlannedConsoleImage(t *testing.T) {
	const ref = "europe-north1-docker.pkg.dev/p/tackler/console@sha256:aa"
	service := func(actions, after string) string {
		return `{"resource_changes":[{"address":"google_folder.units","change":{"actions":["create"],"after":{}}},` +
			`{"address":"google_cloud_run_v2_service.console[0]","change":{"actions":` + actions + `,"after":` + after + `}}]}`
	}
	withImage := `{"template":[{"containers":[{"image":"` + ref + `"}]}]}`
	for name, c := range map[string]struct {
		plan, want string
		fails      bool
	}{
		"create":         {plan: service(`["create"]`, withImage), want: ref},
		"update":         {plan: service(`["update"]`, withImage), want: ref},
		"replace":        {plan: service(`["delete","create"]`, withImage), want: ref},
		"no-op":          {plan: service(`["no-op"]`, withImage)},
		"delete":         {plan: service(`["delete"]`, `null`)},
		"no service":     {plan: `{"resource_changes":[]}`},
		"no changes":     {plan: `{}`},
		"no image":       {plan: service(`["create"]`, `{"template":[{"containers":[]}]}`), fails: true},
		"two containers": {plan: service(`["create"]`, `{"template":[{"containers":[{"image":"a"},{"image":"b"}]}]}`), fails: true},
		"not JSON":       {plan: `plan`, fails: true},
	} {
		got, err := stage.PlannedConsoleImage([]byte(c.plan))
		if (err != nil) != c.fails || got != c.want {
			t.Errorf("%s: PlannedConsoleImage = %q, %v; want %q, failing %t", name, got, err, c.want, c.fails)
		}
	}
}
