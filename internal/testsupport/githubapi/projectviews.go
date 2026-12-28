package githubapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// ProjectView is one view of a project, reduced to what Tackler reads.
type ProjectView struct {
	// NodeID and Number are given by the fake; values given to SetProjectView are ignored.
	NodeID string
	Number int
	Name   string
	Layout string // table, board or roadmap
	Filter string
	// GroupBy and VerticalGroupBy are the names of the fields the view is grouped by, and a
	// board's columns come from; empty is none.
	GroupBy         string
	VerticalGroupBy string
	// VisibleFields are the names of the fields the view shows, in their order, separated by a
	// comma ("Title,Labels"). Empty is what GitHub gives a new view: Title and the project's
	// fields, in their order. GraphQL leaves an issue_type field out of what it tells.
	VisibleFields string
}

// titleNodeID and titleFieldID are those of the field Title that every project has.
const (
	titleNodeID  = "PVTF_faketitle"
	titleFieldID = 7000
)

// shownLocked is the names of the fields v shows, in their order; s.mu must be held.
func shownLocked(data *projectData, v *ProjectView) []string {
	if v.VisibleFields != "" {
		return strings.Split(v.VisibleFields, ",")
	}
	shown := []string{"Title"}
	for _, f := range data.fields {
		shown = append(shown, f.Name)
	}
	return shown
}

// projectOf is what org's project number holds; s.mu must be held.
func (s *Server) projectOf(org string, number int) *projectData {
	return s.projectDataLocked(s.projects[strings.ToLower(org)][number].NodeID)
}

// addViewLocked gives v an ID and the project's next view number, and adds it; s.mu must be held.
func (s *Server) addViewLocked(data *projectData, v ProjectView) *ProjectView {
	s.projectIDs++
	v.NodeID = fmt.Sprintf("PVTV_fake%04d", s.projectIDs)
	v.Number = 1
	for _, have := range data.views {
		v.Number = max(v.Number, have.Number+1)
	}
	data.views = append(data.views, &v)
	return &v
}

// SetProjectView puts v in org's project number (given to SetProject), replacing the view of the
// same name but keeping its node ID and number, as a change made outside Tackler: no request is
// recorded.
func (s *Server) SetProjectView(org string, number int, v ProjectView) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.projectOf(org, number)
	for _, have := range data.views {
		if have.Name == v.Name {
			v.NodeID, v.Number = have.NodeID, have.Number
			*have = v
			return
		}
	}
	s.addViewLocked(data, v)
}

// DeleteProjectView takes the view name out of org's project number, as a change made outside
// Tackler: no request is recorded.
func (s *Server) DeleteProjectView(org string, number int, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.projectOf(org, number)
	data.views = slices.DeleteFunc(data.views, func(v *ProjectView) bool { return v.Name == name })
}

// ProjectViews are the views of org's project number now, in order.
func (s *Server) ProjectViews(org string, number int) []ProjectView {
	s.mu.Lock()
	defer s.mu.Unlock()
	var views []ProjectView
	for _, v := range s.projectOf(org, number).views {
		views = append(views, *v)
	}
	return views
}

// createProjectView serves the POST that makes a view: its fields are named by their REST IDs.
func (s *Server) createProjectView(w http.ResponseWriter, org string, number int, sent []byte) {
	var body struct {
		Name            string `json:"name"`
		Layout          string `json:"layout"`
		Filter          string `json:"filter"`
		GroupBy         []int  `json:"group_by"`
		VerticalGroupBy []int  `json:"vertical_group_by"`
		VisibleFields   []int  `json:"visible_fields"`
	}
	if json.Unmarshal(sent, &body) != nil || body.Name == "" || !slices.Contains([]string{"table", "board", "roadmap"}, body.Layout) {
		unprocessable(w, "Invalid request: name and layout are required")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[strings.ToLower(org)][number]; !ok {
		notFound(w)
		return
	}
	data := s.projectOf(org, number)
	v := ProjectView{Name: body.Name, Layout: body.Layout, Filter: body.Filter}
	for _, by := range []struct {
		ids  []int
		name *string
	}{{body.GroupBy, &v.GroupBy}, {body.VerticalGroupBy, &v.VerticalGroupBy}} {
		if len(by.ids) == 0 {
			continue
		}
		i := by.ids[0] - firstFieldID
		if len(by.ids) > 1 || i < 0 || i >= len(data.fields) {
			unprocessable(w, "Validation Failed: a view is grouped by one of the project's fields")
			return
		}
		*by.name = data.fields[i].Name
	}
	if body.VisibleFields != nil {
		if body.Layout == "roadmap" || len(body.VisibleFields) == 0 {
			unprocessable(w, "Validation Failed: visible_fields can't be empty, nor be set for the layout roadmap")
			return
		}
		var names []string
		for _, id := range body.VisibleFields {
			i := id - firstFieldID
			if id != titleFieldID && (i < 0 || i >= len(data.fields)) || slices.Contains(names, nameOfFieldID(data, id)) {
				unprocessable(w, "Validation Failed: visible_fields names a field the project doesn't have, or one twice")
				return
			}
			names = append(names, nameOfFieldID(data, id))
		}
		v.VisibleFields = strings.Join(names, ",")
	}
	made := s.addViewLocked(data, v)
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": 9000 + made.Number, "number": made.Number, "node_id": made.NodeID, "name": made.Name,
		"layout": made.Layout, "filter": made.Filter, "group_by": body.GroupBy, "vertical_group_by": body.VerticalGroupBy,
	})
}

// nameOfFieldID is the name of the field with the REST ID id; the caller has checked that it exists.
func nameOfFieldID(data *projectData, id int) string {
	if id == titleFieldID {
		return "Title"
	}
	return data.fields[id-firstFieldID].Name
}

// readProjectViewsLocked answers the query of the views and fields of org's project number. As
// GitHub does, it leaves out an issue_type field, among the fields and as a view's grouping;
// s.mu must be held.
func (s *Server) readProjectViewsLocked(w http.ResponseWriter, org string, number int) {
	if _, ok := s.projects[strings.ToLower(org)][number]; !ok {
		graphQLError(w, "NOT_FOUND", fmt.Sprintf("Could not resolve to a ProjectV2 with the number %d.", number))
		return
	}
	data := s.projectOf(org, number)
	named := func(names ...string) map[string]any {
		nodes := []any{}
		for _, name := range names {
			if name == "Title" {
				nodes = append(nodes, map[string]any{"name": name})
			}
			for _, f := range data.fields {
				if f.DataType != "issue_type" && f.Name == name {
					nodes = append(nodes, map[string]any{"name": f.Name})
				}
			}
		}
		return map[string]any{"nodes": nodes}
	}
	views, fields := []any{}, []string{}
	for _, v := range data.views {
		var filter any
		if v.Filter != "" {
			filter = v.Filter
		}
		views = append(views, map[string]any{
			"id": v.NodeID, "number": v.Number, "name": v.Name, "layout": strings.ToUpper(v.Layout) + "_LAYOUT", "filter": filter,
			"groupByFields": named(v.GroupBy), "verticalGroupByFields": named(v.VerticalGroupBy),
			"configuration": map[string]any{"visibleFields": named(shownLocked(data, v)...)},
		})
	}
	fields = append(fields, "Title")
	for _, f := range data.fields {
		fields = append(fields, f.Name)
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"organization": map[string]any{"projectV2": map[string]any{
		"views": map[string]any{"nodes": views}, "fields": named(fields...),
	}}}})
}

// viewLocked is the view input names by its viewId, with the project that holds it, or nil once
// it has answered that there is none; s.mu must be held.
func (s *Server) viewLocked(w http.ResponseWriter, input map[string]any) (*projectData, *ProjectView) {
	id, _ := input["viewId"].(string)
	for _, data := range s.projectData {
		for _, v := range data.views {
			if v.NodeID == id {
				return data, v
			}
		}
	}
	graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+id+"'")
	return nil, nil
}

// updateProjectViewLocked carries out updateProjectV2View with input, changing only the name,
// filter and visible fields it holds; s.mu must be held.
func (s *Server) updateProjectViewLocked(w http.ResponseWriter, input map[string]any) {
	data, v := s.viewLocked(w, input)
	if v == nil {
		return
	}
	if configuration, ok := input["configuration"].(map[string]any); ok {
		ids, _ := configuration["visibleFieldIds"].([]any)
		var names []string
		if len(ids) == 0 {
			graphQLError(w, "UNPROCESSABLE", "visibleFieldIds can't be empty")
			return
		}
		for _, id := range ids {
			name := ""
			if id == titleNodeID {
				name = "Title"
			}
			for _, f := range data.fields {
				if f.NodeID == id {
					name = f.Name
				}
			}
			if name == "" || slices.Contains(names, name) || v.Layout == "roadmap" {
				graphQLError(w, "UNPROCESSABLE", fmt.Sprintf("The visible fields %v can't be set", ids))
				return
			}
			names = append(names, name)
		}
		v.VisibleFields = strings.Join(names, ",")
	}
	if name, ok := input["name"].(string); ok {
		v.Name = name
	}
	if filter, ok := input["filter"].(string); ok {
		v.Filter = filter
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"updateProjectV2View": map[string]any{
		"projectV2View": map[string]any{"id": v.NodeID},
	}}})
}

// deleteProjectViewLocked carries out deleteProjectV2View; s.mu must be held.
func (s *Server) deleteProjectViewLocked(w http.ResponseWriter, input map[string]any) {
	data, v := s.viewLocked(w, input)
	if v == nil {
		return
	}
	data.views = slices.DeleteFunc(data.views, func(have *ProjectView) bool { return have == v })
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"deleteProjectV2View": map[string]any{
		"projectV2View": map[string]any{"id": v.NodeID},
	}}})
}
