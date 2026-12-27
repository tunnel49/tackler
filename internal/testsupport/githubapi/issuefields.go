package githubapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// IssueFieldOption is one option of a single-select issue field, as GitHub keeps it.
type IssueFieldOption struct {
	// ID is given by the fake; a value given to SetIssueField is ignored.
	ID          int64
	Name        string
	Description string
	Color       string // gray, blue, green, yellow, orange, red, pink, purple
}

// IssueField is one issue field of an organization, as GitHub keeps it. Options are in the order
// of their priority, which is their place counted from 1.
type IssueField struct {
	// ID and NodeID are given by the fake; values given to SetIssueField are ignored.
	ID          int64
	NodeID      string
	Name        string
	Description string
	DataType    string // single_select (the default), date, text, number
	// Visibility is "all" (the default), or anything else for a field only members see.
	Visibility string
	Options    []IssueFieldOption
}

// MembersOnly is a Visibility of a field only the organization's members see.
const MembersOnly = "organization_members_only"

var (
	issueFieldsPath = regexp.MustCompile(`^/orgs/([^/]+)/issue-fields$`)
	issueFieldPath  = regexp.MustCompile(`^/orgs/([^/]+)/issue-fields/([0-9]+)$`)
	issueFieldColor = map[string]bool{"gray": true, "blue": true, "green": true, "yellow": true, "orange": true, "red": true, "pink": true, "purple": true}
)

// issueFieldState is what the fake keeps of issue fields (issuefields.go).
type issueFieldState struct {
	// fields: lower-cased org -> its fields, in the order they were made.
	fields map[string]*[]*IssueField
	made   int // fields and options made, for their IDs
	// values: lower-cased "<owner>/<repo>#<number>" -> field ID -> option ID.
	values map[string]map[int64]int64
	// reversed: lower-cased orgs whose lists give the options in the reverse of their priority.
	reversed map[string]bool
}

func (s *Server) orgFieldsLocked(org string) *[]*IssueField {
	st := &s.issueFields
	if st.fields == nil {
		st.fields = map[string]*[]*IssueField{}
	}
	key := strings.ToLower(org)
	if st.fields[key] == nil {
		st.fields[key] = &[]*IssueField{}
	}
	return st.fields[key]
}

func findField(fields []*IssueField, name string) *IssueField {
	for _, f := range fields {
		if strings.EqualFold(f.Name, name) {
			return f
		}
	}
	return nil
}

// optionNamed is the option called name, ignoring case, or nil.
func (f *IssueField) optionNamed(name string) *IssueFieldOption {
	for i, o := range f.Options {
		if strings.EqualFold(o.Name, name) {
			return &f.Options[i]
		}
	}
	return nil
}

// SetIssueField puts f in org, which it makes hold issue fields, replacing the field of the same
// name (compared without case) but keeping its IDs and those of the options of the same name, as
// a change made outside Tackler: no request is recorded.
func (s *Server) SetIssueField(org string, f IssueField) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fields := s.orgFieldsLocked(org)
	if f.DataType == "" {
		f.DataType = "single_select"
	}
	if f.Visibility == "" {
		f.Visibility = "all"
	}
	old := findField(*fields, f.Name)
	if old == nil {
		s.issueFields.made++
		f.ID = int64(50000 + s.issueFields.made)
		f.NodeID = fmt.Sprintf("IFSS_kwfake%04d", s.issueFields.made)
		old = &IssueField{}
		*fields = append(*fields, old)
	} else {
		f.ID, f.NodeID = old.ID, old.NodeID
	}
	options := make([]IssueFieldOption, len(f.Options))
	for i, o := range f.Options {
		if had := old.optionNamed(o.Name); had != nil {
			o.ID = had.ID
		} else {
			s.issueFields.made++
			o.ID = int64(90000 + s.issueFields.made)
		}
		options[i] = o
	}
	f.Options = options
	s.dropGoneValuesLocked(old, &f)
	*old = f
}

// dropGoneValuesLocked takes the values of options that f lacks off the issues.
func (s *Server) dropGoneValuesLocked(old, f *IssueField) {
	for _, o := range old.Options {
		if !slices.ContainsFunc(f.Options, func(n IssueFieldOption) bool { return n.ID == o.ID }) {
			s.clearValueLocked(old.ID, o.ID)
		}
	}
}

func (s *Server) clearValueLocked(field, option int64) {
	for _, v := range s.issueFields.values {
		if v[field] == option {
			delete(v, field)
		}
	}
}

// DeleteIssueField takes the field named name (compared without case) out of org and its values
// off the issues, as a change made outside Tackler: no request is recorded.
func (s *Server) DeleteIssueField(org, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fields := s.orgFieldsLocked(org)
	for i, f := range *fields {
		if strings.EqualFold(f.Name, name) {
			*fields = append((*fields)[:i], (*fields)[i+1:]...)
			for _, v := range s.issueFields.values {
				delete(v, f.ID)
			}
			return
		}
	}
}

// IssueFieldNamed is org's issue field named name (compared without case) now, and whether it exists.
func (s *Server) IssueFieldNamed(org, name string) (IssueField, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if f := findField(*s.orgFieldsLocked(org), name); f != nil {
		c := *f
		c.Options = slices.Clone(f.Options)
		return c, true
	}
	return IssueField{}, false
}

// IssueFieldOptionsReversed makes the lists of org's fields give each field's options in the
// reverse of the order of their priority, as GitHub's answer need not be in it.
func (s *Server) IssueFieldOptionsReversed(org string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.issueFields.reversed == nil {
		s.issueFields.reversed = map[string]bool{}
	}
	s.issueFields.reversed[strings.ToLower(org)] = true
}

func issueValueKey(repo string, number int) string {
	return fmt.Sprintf("%s#%d", strings.ToLower(repo), number)
}

// SetIssueFieldValue gives issue number of repo ("<owner>/<name>") the option named value of the
// single-select field named field of the repository's owner, as a change made outside Tackler: no
// request is recorded. The issue keeps the option itself, so a rename keeps it and a removal
// takes it off.
func (s *Server) SetIssueFieldValue(repo string, number int, field, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner, _, _ := strings.Cut(repo, "/")
	f := findField(*s.orgFieldsLocked(owner), field)
	if f == nil {
		panic("githubapi: SetIssueFieldValue: " + owner + " has no issue field " + field)
	}
	o := f.optionNamed(value)
	if o == nil {
		panic("githubapi: SetIssueFieldValue: " + field + " has no option " + value)
	}
	if s.issueFields.values == nil {
		s.issueFields.values = map[string]map[int64]int64{}
	}
	key := issueValueKey(repo, number)
	if s.issueFields.values[key] == nil {
		s.issueFields.values[key] = map[int64]int64{}
	}
	s.issueFields.values[key][f.ID] = o.ID
}

// IssueFieldValue is the name of the option issue number of repo has now in the field named field
// of the repository's owner; "" when it has none.
func (s *Server) IssueFieldValue(repo string, number int, field string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner, _, _ := strings.Cut(repo, "/")
	f := findField(*s.orgFieldsLocked(owner), field)
	if f == nil {
		return ""
	}
	id, ok := s.issueFields.values[issueValueKey(repo, number)][f.ID]
	if !ok {
		return ""
	}
	for _, o := range f.Options {
		if o.ID == id {
			return o.Name
		}
	}
	return ""
}

func (s *Server) issueFieldJSON(org string, f *IssueField) map[string]any {
	out := map[string]any{
		"id": f.ID, "node_id": f.NodeID, "name": f.Name, "description": f.Description,
		"data_type": f.DataType, "visibility": f.Visibility,
		"created_at": "2026-12-01T00:00:00Z", "updated_at": "2026-12-01T00:00:00Z",
	}
	if f.DataType == "single_select" {
		options := []map[string]any{}
		for i, o := range f.Options {
			options = append(options, map[string]any{"id": o.ID, "name": o.Name, "description": o.Description, "color": o.Color, "priority": i + 1})
		}
		if s.issueFields.reversed[strings.ToLower(org)] {
			slices.Reverse(options)
		}
		out["options"] = options
	}
	return out
}

// sentOption is an option as a POST or PATCH holds it.
type sentOption struct {
	ID          *int64 `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	Priority    *int   `json:"priority"`
}

// optionsFrom makes the options a request sent, ordered by priority (or as sent, without), keeping
// the IDs of those it names; old holds the options that exist. It answers a message when the list
// is invalid.
func (s *Server) optionsFrom(sent []sentOption, old []IssueFieldOption) ([]IssueFieldOption, string) {
	order := make([]int, len(sent))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		pa, pb := a+1, b+1
		if sent[a].Priority != nil {
			pa = *sent[a].Priority
		}
		if sent[b].Priority != nil {
			pb = *sent[b].Priority
		}
		return pa - pb
	})
	var out []IssueFieldOption
	for _, i := range order {
		o := sent[i]
		if o.Name == "" {
			return nil, "Invalid request: an option needs a name"
		}
		if !issueFieldColor[o.Color] {
			return nil, "Invalid request: the color " + strconv.Quote(o.Color) + " of the option " + o.Name + " is not valid"
		}
		if slices.ContainsFunc(out, func(p IssueFieldOption) bool { return strings.EqualFold(p.Name, o.Name) }) {
			return nil, "Invalid request: the option " + o.Name + " is there twice"
		}
		made := IssueFieldOption{Name: o.Name, Description: o.Description, Color: o.Color}
		if o.ID != nil {
			if !slices.ContainsFunc(old, func(p IssueFieldOption) bool { return p.ID == *o.ID }) {
				return nil, "Invalid request: the option " + strconv.FormatInt(*o.ID, 10) + " is not one of the field's"
			}
			made.ID = *o.ID
		} else {
			s.issueFields.made++
			made.ID = int64(90000 + s.issueFields.made)
		}
		out = append(out, made)
	}
	return out, ""
}

// serveIssueFields serves GET and POST /orgs/{org}/issue-fields and PATCH
// /orgs/{org}/issue-fields/{id} for an organization given to SetIssueField, and reports whether
// the path was one of them. A PATCH changes only what it holds; its options replace the list: one
// sent with its id stays, one without is new, and one left out is deleted with its values.
func (s *Server) serveIssueFields(w http.ResponseWriter, r *http.Request, sent []byte) bool {
	list := issueFieldsPath.FindStringSubmatch(r.URL.Path)
	one := issueFieldPath.FindStringSubmatch(r.URL.Path)
	if list == nil && one == nil {
		return false
	}
	org := ""
	if list != nil {
		org = list[1]
	} else {
		org = one[1]
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.issueFields.fields[strings.ToLower(org)] == nil {
		notFound(w)
		return true
	}
	fields := s.orgFieldsLocked(org)
	switch {
	case list != nil && r.Method == http.MethodGet:
		out := []map[string]any{}
		for _, f := range *fields {
			out = append(out, s.issueFieldJSON(org, f))
		}
		writeJSON(w, http.StatusOK, out)
	case list != nil && r.Method == http.MethodPost:
		var body struct {
			Name        string       `json:"name"`
			Description string       `json:"description"`
			DataType    string       `json:"data_type"`
			Visibility  string       `json:"visibility"`
			Options     []sentOption `json:"options"`
		}
		if json.Unmarshal(sent, &body) != nil || body.Name == "" || body.DataType != "single_select" {
			unprocessable(w, "Invalid request: name and data_type single_select are required")
			return true
		}
		if findField(*fields, body.Name) != nil {
			unprocessable(w, "Validation Failed: the name "+body.Name+" is already taken")
			return true
		}
		options, problem := s.optionsFrom(body.Options, nil)
		if problem != "" {
			unprocessable(w, problem)
			return true
		}
		f := IssueField{Name: body.Name, Description: body.Description, DataType: "single_select", Visibility: MembersOnly, Options: options}
		if body.Visibility == "all" {
			f.Visibility = "all"
		}
		s.issueFields.made++
		f.ID, f.NodeID = int64(50000+s.issueFields.made), fmt.Sprintf("IFSS_kwfake%04d", s.issueFields.made)
		made := &f
		*fields = append(*fields, made)
		writeJSON(w, http.StatusCreated, s.issueFieldJSON(org, made))
	case one != nil && r.Method == http.MethodPatch:
		id, _ := strconv.ParseInt(one[2], 10, 64)
		var f *IssueField
		for _, c := range *fields {
			if c.ID == id {
				f = c
			}
		}
		if f == nil {
			notFound(w)
			return true
		}
		var body struct {
			Name        *string       `json:"name"`
			Description *string       `json:"description"`
			DataType    *string       `json:"data_type"`
			Visibility  *string       `json:"visibility"`
			Options     *[]sentOption `json:"options"`
		}
		if json.Unmarshal(sent, &body) != nil || body.DataType != nil {
			unprocessable(w, "Invalid request: the data type can't be changed")
			return true
		}
		if body.Name != nil {
			if other := findField(*fields, *body.Name); *body.Name == "" || other != nil && other != f {
				unprocessable(w, "Validation Failed: the name "+*body.Name+" is not valid or is already taken")
				return true
			}
		}
		var options []IssueFieldOption
		if body.Options != nil {
			var problem string
			if options, problem = s.optionsFrom(*body.Options, f.Options); problem != "" {
				unprocessable(w, problem)
				return true
			}
		}
		if body.Name != nil {
			f.Name = *body.Name
		}
		if body.Description != nil {
			f.Description = *body.Description
		}
		if body.Visibility != nil {
			f.Visibility = MembersOnly
			if *body.Visibility == "all" {
				f.Visibility = "all"
			}
		}
		if body.Options != nil {
			s.dropGoneValuesLocked(f, &IssueField{Options: options})
			f.Options = options
		}
		writeJSON(w, http.StatusOK, s.issueFieldJSON(org, f))
	default:
		w.Header().Set("Allow", "GET, POST, PATCH")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
	return true
}
