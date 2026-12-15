package signin

// The status of each of Tackler's Apps on the signed-in page (openspec change
// app-status-table), from the installed Apps alone.

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
)

// link is a next step on the page.
type link struct{ Text, Href string }

// appStatus is one row of Tackler's Apps: its name, its status and its next steps.
type appStatus struct {
	Name, Status string
	Links        []link
}

// statuses are the rows of the sign-in App and the other Apps, from the installed Apps list
// and, for an App not installed, whether GitHub knows it (known).
func (s *Service) statuses(list []installation, known func(string) (bool, error)) []appStatus {
	var signin map[string]any
	json.Unmarshal([]byte(s.manifest), &signin)
	manifests := append([]map[string]any{signin}, s.apps...)
	installed := map[string]installation{}
	for _, in := range list {
		installed[in.AppSlug] = in
	}
	var rows []appStatus
	for _, m := range manifests {
		name, _ := m["name"].(string)
		if in, ok := installed[name]; ok {
			settings := link{"its installation", fmt.Sprintf("https://github.com/organizations/%s/settings/installations/%d", url.PathEscape(s.org), in.ID)}
			switch {
			case name != s.appName && in.RepositorySelection != "all":
				rows = append(rows, appStatus{Name: name, Status: "on selected repositories only", Links: []link{settings}})
			case !samePermissions(m["default_permissions"], in.Permissions):
				rows = append(rows, appStatus{Name: name, Status: "permissions differ from its manifest", Links: []link{settings}})
			default:
				rows = append(rows, appStatus{Name: name, Status: "ready"})
			}
			continue
		}
		setup := link{"create it", "/setup?app=" + name}
		if name == s.appName {
			setup.Href = "/setup"
		}
		install := link{"install it", "https://github.com/apps/" + name + "/installations/new"}
		switch exists, err := known(name); {
		case err != nil:
			rows = append(rows, appStatus{Name: name, Status: err.Error(), Links: []link{setup, install}})
		case exists:
			rows = append(rows, appStatus{Name: name, Status: "not installed", Links: []link{install}})
		default:
			rows = append(rows, appStatus{Name: name, Status: "not created", Links: []link{setup}})
		}
	}
	return rows
}

// samePermissions says whether an installation's permissions are a manifest's default_permissions,
// metadata: read aside (GitHub gives every App that).
func samePermissions(manifest any, installed map[string]string) bool {
	want := map[string]string{}
	if m, ok := manifest.(map[string]any); ok {
		for k, v := range m {
			want[k], _ = v.(string)
		}
	}
	got := maps.Clone(installed)
	if got == nil {
		got = map[string]string{}
	}
	for _, p := range []map[string]string{want, got} {
		if p["metadata"] == "read" {
			delete(p, "metadata")
		}
	}
	return maps.Equal(want, got)
}
