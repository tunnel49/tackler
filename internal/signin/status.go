package signin

// The status of each of Tackler's Apps on the signed-in page (openspec change
// app-status-table), from the installed Apps alone.

import (
	"fmt"
	"net/url"
)

// link is a next step on the page.
type link struct{ Text, Href string }

// appStatus is one row of Tackler's Apps: its name, its status and its next steps.
type appStatus struct {
	Name, Status string
	Links        []link
}

// statuses are the rows of the sign-in App and the other Apps, from the installed Apps list.
func (s *Service) statuses(list []installation) []appStatus {
	names := []string{s.appName}
	for _, m := range s.apps {
		names = append(names, m["name"].(string))
	}
	installed := map[string]installation{}
	for _, in := range list {
		installed[in.AppSlug] = in
	}
	var rows []appStatus
	for _, name := range names {
		if in, ok := installed[name]; ok {
			settings := link{"its installation", fmt.Sprintf("https://github.com/organizations/%s/settings/installations/%d", url.PathEscape(s.org), in.ID)}
			switch {
			case name != s.appName && in.RepositorySelection != "all":
				rows = append(rows, appStatus{Name: name, Status: "on selected repositories only", Links: []link{settings}})
			default:
				rows = append(rows, appStatus{Name: name, Status: "ready"})
			}
			continue
		}
		setup := "/setup?app=" + name
		if name == s.appName {
			setup = "/setup"
		}
		rows = append(rows, appStatus{Name: name, Status: "not installed", Links: []link{
			{"create it", setup},
			{"install it", "https://github.com/apps/" + name + "/installations/new"},
		}})
	}
	return rows
}
