package signin

// The status of each of Tackler's Apps on the signed-in page (openspec change
// app-status-table), from the installed Apps alone.

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"strings"

	"github.com/tunnel49/tackler/internal/appmodules"
)

// link is a next step on the page.
type link struct{ Text, Href string }

// mark is one check's cell: a class for its colour and its text.
type mark struct{ Class, Text string }

var (
	yes  = mark{"yes", "✓"}
	no   = mark{"no", "✗"}
	warn = mark{"warn", "⚠"} // passed with a warning: the App works but needs attention
	na   = mark{"na", "–"}   // not checked yet: needs an App that is created, or installed
	nap  = mark{"na", "n/a"} // doesn't apply to the App
)

// unknown is the cell of a check whose answer couldn't be had, holding the upstream message.
func unknown(err error) mark { return mark{"unknown", "? " + err.Error()} }

// appStatus is one row of Tackler's Apps: its name, one mark per check (Created, Key imported,
// Installed, Permissions), the first failed check's next steps, and the
// stage 2 modules Plan leaves out while the App isn't ready.
type appStatus struct {
	Name   string
	Checks []mark
	Links  []link
	Blocks string
}

// ready says whether no check failed or went unanswered.
func (a appStatus) ready() bool {
	for _, m := range a.Checks {
		if m == no || m.Class == "unknown" {
			return false
		}
	}
	return true
}

// statuses are the rows of the sign-in App and the other Apps, from the installed Apps list,
// for an App not installed whether GitHub knows it (known), and for every other App GitHub knows
// whether its key is imported (imported, given the App's key label).
func (s *Service) statuses(list []installation, known, imported func(string) (bool, error)) []appStatus {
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
		in, isInstalled := installed[name]
		row := appStatus{Name: name}
		// step adds a failed check's next steps, unless an earlier check's came first.
		step := func(links ...link) {
			if row.Links == nil {
				row.Links = links
			}
		}
		setup := link{"create it", "/setup?app=" + url.QueryEscape(name)}
		install := link{"install it", "https://github.com/apps/" + name + "/installations/new"}

		created := yes
		if !isInstalled {
			switch exists, err := known(name); {
			case err != nil:
				created = unknown(err)
				step(setup, install)
			case !exists:
				created = no
				step(setup)
			}
		}

		key := na
		if name == s.appName {
			key = nap
		} else if created == yes {
			importIt := link{"import its key", s.importAt}
			switch ok, err := imported(s.appKeys[name]); {
			case err != nil:
				key = unknown(fmt.Errorf("Cloud KMS can't tell whether its key is imported: %w", err))
				step(importIt)
			case !ok:
				key = no
				step(importIt, link{"delete it to create it again", fmt.Sprintf("https://github.com/organizations/%s/settings/apps/%s/advanced", url.PathEscape(s.org), name)})
			default:
				key = yes
			}
		}

		inst, perms := no, na
		if isInstalled {
			inst = yes
			settings := link{"its installation", fmt.Sprintf("https://github.com/organizations/%s/settings/installations/%d", url.PathEscape(s.org), in.ID)}
			if name != s.appName && in.RepositorySelection != "all" {
				inst = warn
				step(settings)
			}
			perms = yes
			if !samePermissions(m["default_permissions"], in.Permissions) {
				perms = no
				step(settings)
			}
		} else if created == yes {
			step(install)
		}
		row.Checks = []mark{created, key, inst, perms}
		rows = append(rows, row)
	}
	for i, row := range rows {
		if !row.ready() && row.Name != s.appName {
			rows[i].Blocks = strings.Join(appmodules.BlockedBy(strings.TrimPrefix(s.appKeys[row.Name], "app-")), ", ")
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
