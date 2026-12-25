package githubapi

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Project is one GitHub Project (v2) of an organization, as GitHub keeps it, reduced to what
// Tackler reads.
type Project struct {
	// NodeID is GitHub's global ID of the project, given by the fake; a value given to
	// SetProject is ignored.
	NodeID           string
	Number           int
	Title            string
	ShortDescription string
}

// ProjectField is one field of a project, reduced to what Tackler reads.
type ProjectField struct {
	// NodeID is GitHub's global ID of the field, given by the fake; a value given to
	// SetProjectField is ignored.
	NodeID string
	Name   string
	// DataType is GitHub's name of the field's type; empty is single_select. As GitHub does, the
	// fake leaves an issue_type field out of every GraphQL answer.
	DataType string
	Options  []ProjectOption
}

// ProjectOption is one option of a single-select field.
type ProjectOption struct {
	// ID is GitHub's ID of the option, given by the fake; a value given to SetProjectField is
	// ignored.
	ID          string
	Name        string
	Color       string // as GitHub writes it, in capitals
	Description string
}

// projectData is what a project holds besides its own settings.
type projectData struct {
	fields []*ProjectField
	views  []*ProjectView
	// repositories are the linked ones, in the order they were linked (projectrepositories.go).
	repositories []*repository
	// items are the items' values: item number -> field node ID -> option ID.
	items map[int]map[string]string
}

var projectPath = regexp.MustCompile(`^/orgs/([^/]+)/projectsV2/([0-9]+)(/fields|/views)?$`)

// projectDataLocked is what the project with node ID id holds, made when missing; s.mu must be
// held.
func (s *Server) projectDataLocked(id string) *projectData {
	if s.projectData == nil {
		s.projectData = map[string]*projectData{}
	}
	if s.projectData[id] == nil {
		s.projectData[id] = &projectData{items: map[int]map[string]string{}}
	}
	return s.projectData[id]
}

// SetProjectField puts f in org's project number (given to SetProject), replacing the field of
// the same name but keeping its node ID and the IDs of the options whose names stay, as a change
// made outside Tackler: no request is recorded.
func (s *Server) SetProjectField(org string, number int, f ProjectField) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.projectDataLocked(s.projects[strings.ToLower(org)][number].NodeID)
	var old *ProjectField
	for _, have := range data.fields {
		if have.Name == f.Name {
			old = have
		}
	}
	if old == nil {
		s.projectIDs++
		old = &ProjectField{NodeID: fmt.Sprintf("PVTSSF_fake%04d", s.projectIDs), Name: f.Name, DataType: f.DataType}
		data.fields = append(data.fields, old)
	}
	options := slices.Clone(f.Options)
	for i := range options {
		options[i].ID = ""
		for _, o := range old.Options {
			if o.Name == options[i].Name {
				options[i].ID = o.ID
			}
		}
	}
	s.setOptionsLocked(data, old, options)
}

// setOptionsLocked makes options the field's whole list, as GitHub does: an option without an ID
// is a new one, and an item whose option is gone loses its value; s.mu must be held.
func (s *Server) setOptionsLocked(data *projectData, f *ProjectField, options []ProjectOption) {
	kept := map[string]bool{}
	for i := range options {
		if options[i].ID == "" {
			s.projectIDs++
			options[i].ID = fmt.Sprintf("%08x", s.projectIDs)
		}
		kept[options[i].ID] = true
	}
	f.Options = options
	for _, values := range data.items {
		if !kept[values[f.NodeID]] {
			delete(values, f.NodeID)
		}
	}
}

// ProjectFieldNamed is the field name of org's project number now, and whether it exists.
func (s *Server) ProjectFieldNamed(org string, number int, name string) (ProjectField, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.projectDataLocked(s.projects[strings.ToLower(org)][number].NodeID).fields {
		if f.Name == name {
			got := *f
			got.Options = slices.Clone(f.Options)
			return got, true
		}
	}
	return ProjectField{}, false
}

// SetProjectItem gives item of org's project number the option named option in field.
func (s *Server) SetProjectItem(org string, number, item int, field, option string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.projectDataLocked(s.projects[strings.ToLower(org)][number].NodeID)
	for _, f := range data.fields {
		for _, o := range f.Options {
			if f.Name == field && o.Name == option {
				if data.items[item] == nil {
					data.items[item] = map[string]string{}
				}
				data.items[item][f.NodeID] = o.ID
			}
		}
	}
}

// ProjectItem is the name of the option item of org's project number has in field now, "" when
// it has none.
func (s *Server) ProjectItem(org string, number, item int, field string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.projectDataLocked(s.projects[strings.ToLower(org)][number].NodeID)
	for _, f := range data.fields {
		for _, o := range f.Options {
			if f.Name == field && o.ID == data.items[item][f.NodeID] {
				return o.Name
			}
		}
	}
	return ""
}

// firstFieldID is the REST ID of a project's first field given to SetProjectField.
const firstFieldID = 7001

// projectFieldsLocked is GitHub's REST answer for the project's fields: its title, which every
// project has, and the fields given to SetProjectField; s.mu must be held.
func (s *Server) projectFieldsLocked(id string) []map[string]any {
	text := func(v string) map[string]any { return map[string]any{"raw": v, "html": v} }
	answer := []map[string]any{{"id": 7000, "node_id": "PVTF_faketitle", "name": "Title", "data_type": "title"}}
	for i, f := range s.projectDataLocked(id).fields {
		options := []map[string]any{}
		for _, o := range f.Options {
			options = append(options, map[string]any{"id": o.ID, "name": text(o.Name), "color": o.Color, "description": text(o.Description)})
		}
		field := map[string]any{"id": firstFieldID + i, "node_id": f.NodeID, "name": f.Name, "data_type": f.DataType}
		if f.DataType == "" {
			field["data_type"], field["options"] = "single_select", options
		}
		answer = append(answer, field)
	}
	return answer
}

// updateProjectFieldLocked carries out updateProjectV2Field with input's singleSelectOptions,
// which replace the field's whole list; an ID the field doesn't have is refused; s.mu must be
// held.
func (s *Server) updateProjectFieldLocked(w http.ResponseWriter, input map[string]any) {
	id, _ := input["fieldId"].(string)
	for _, data := range s.projectData {
		for _, f := range data.fields {
			if f.NodeID != id {
				continue
			}
			sent, _ := input["singleSelectOptions"].([]any)
			var options []ProjectOption
			for _, v := range sent {
				m, _ := v.(map[string]any)
				var o ProjectOption
				var named, colored, described bool
				o.Name, named = m["name"].(string)
				o.Color, colored = m["color"].(string)
				o.Description, described = m["description"].(string)
				if !named || !colored || !described || o.Color != strings.ToUpper(o.Color) {
					graphQLError(w, "", "Variable $input of type UpdateProjectV2FieldInput! was provided invalid value for singleSelectOptions")
					return
				}
				o.ID, _ = m["id"].(string)
				if o.ID != "" && !slices.ContainsFunc(f.Options, func(have ProjectOption) bool { return have.ID == o.ID }) {
					graphQLError(w, "UNPROCESSABLE", "The single select option Id does not belong to the field")
					return
				}
				options = append(options, o)
			}
			if name, ok := input["name"].(string); ok && name != "" {
				f.Name = name
			}
			if len(options) > 0 { // GitHub ignores an empty input
				s.setOptionsLocked(data, f, options)
			}
			writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"updateProjectV2Field": map[string]any{
				"projectV2Field": map[string]any{"id": f.NodeID},
			}}})
			return
		}
	}
	graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+id+"'")
}

// createProjectFieldLocked carries out createProjectV2Field with input: a single-select field
// with the options sent, each with name, colour in capitals and description; a name the project
// has is refused; s.mu must be held.
func (s *Server) createProjectFieldLocked(w http.ResponseWriter, input map[string]any) {
	id, _ := input["projectId"].(string)
	name, _ := input["name"].(string)
	if input["dataType"] != "SINGLE_SELECT" || name == "" {
		graphQLError(w, "", "Variable $input of type CreateProjectV2FieldInput! was provided invalid value for dataType or name")
		return
	}
	var options []ProjectOption
	sent, _ := input["singleSelectOptions"].([]any)
	for _, v := range sent {
		m, _ := v.(map[string]any)
		var o ProjectOption
		var named, colored, described bool
		o.Name, named = m["name"].(string)
		o.Color, colored = m["color"].(string)
		o.Description, described = m["description"].(string)
		if !named || !colored || !described || o.Color != strings.ToUpper(o.Color) {
			graphQLError(w, "", "Variable $input of type CreateProjectV2FieldInput! was provided invalid value for singleSelectOptions")
			return
		}
		options = append(options, o)
	}
	for _, projects := range s.projects {
		for _, p := range projects {
			if p.NodeID != id {
				continue
			}
			data := s.projectDataLocked(id)
			if slices.ContainsFunc(data.fields, func(f *ProjectField) bool { return strings.EqualFold(f.Name, name) }) {
				graphQLError(w, "UNPROCESSABLE", "Name has already been taken")
				return
			}
			s.projectIDs++
			f := &ProjectField{NodeID: fmt.Sprintf("PVTSSF_fake%04d", s.projectIDs), Name: name}
			data.fields = append(data.fields, f)
			s.setOptionsLocked(data, f, options)
			writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"createProjectV2Field": map[string]any{
				"projectV2Field": map[string]any{"id": f.NodeID},
			}}})
			return
		}
	}
	graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+id+"'")
}

// DeleteProjectField takes the field name out of org's project number, as a change made outside
// Tackler: no request is recorded.
func (s *Server) DeleteProjectField(org string, number int, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.projectDataLocked(s.projects[strings.ToLower(org)][number].NodeID)
	data.fields = slices.DeleteFunc(data.fields, func(f *ProjectField) bool { return f.Name == name })
}

// SetProject puts p in org, replacing the project of the same number but keeping its node ID,
// as a change made outside Tackler: no request is recorded.
func (s *Server) SetProject(org string, p Project) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.projects == nil {
		s.projects = map[string]map[int]*Project{}
	}
	key := strings.ToLower(org)
	if s.projects[key] == nil {
		s.projects[key] = map[int]*Project{}
	}
	if old, ok := s.projects[key][p.Number]; ok {
		p.NodeID = old.NodeID
	} else {
		s.projectsMade++
		p.NodeID = fmt.Sprintf("PVT_kwfake%04d", s.projectsMade)
	}
	s.projects[key][p.Number] = &p
}

// ProjectNumbered is org's project number now, and whether it exists.
func (s *Server) ProjectNumbered(org string, number int) (Project, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.projects[strings.ToLower(org)][number]; ok {
		return *p, true
	}
	return Project{}, false
}

// DeleteProject takes project number out of org, as when the token can no longer see it: no
// request is recorded.
func (s *Server) DeleteProject(org string, number int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.projects[strings.ToLower(org)], number)
}

// serveProjects serves GET /orgs/{org}/projectsV2/{number} and its /fields, and POST of its
// /views, for a project given to SetProject, and reports whether the path was one.
func (s *Server) serveProjects(w http.ResponseWriter, r *http.Request, sent []byte) bool {
	m := projectPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	allowed := http.MethodGet
	if m[3] == "/views" {
		allowed = http.MethodPost
	}
	if r.Method != allowed {
		w.Header().Set("Allow", allowed)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return true
	}
	number, _ := strconv.Atoi(m[2])
	if m[3] == "/views" {
		s.createProjectView(w, m[1], number, sent)
		return true
	}
	s.mu.Lock()
	p, ok := s.projects[strings.ToLower(m[1])][number]
	var answer any
	switch {
	case ok && m[3] != "":
		answer = s.projectFieldsLocked(p.NodeID)
	case ok:
		answer = map[string]any{
			"id": 5000 + number, "node_id": p.NodeID, "number": p.Number, "title": p.Title,
			"short_description": p.ShortDescription, "public": false, "closed_at": nil,
		}
	}
	s.mu.Unlock()
	if !ok {
		notFound(w)
		return true
	}
	writeJSON(w, http.StatusOK, answer)
	return true
}

// updateProjectLocked carries out updateProjectV2 with input, changing only the fields it holds; s.mu
// must be held.
func (s *Server) updateProjectLocked(w http.ResponseWriter, input map[string]any) {
	id, _ := input["projectId"].(string)
	for _, projects := range s.projects {
		for _, p := range projects {
			if p.NodeID != id {
				continue
			}
			if v, ok := input["title"].(string); ok {
				p.Title = v
			}
			if v, ok := input["shortDescription"].(string); ok {
				p.ShortDescription = v
			}
			writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"updateProjectV2": map[string]any{
				"projectV2": map[string]any{"id": p.NodeID},
			}}})
			return
		}
	}
	graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+id+"'")
}
