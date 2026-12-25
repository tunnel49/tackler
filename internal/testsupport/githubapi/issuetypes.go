package githubapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// IssueType is one issue type of an organization, as GitHub keeps it.
type IssueType struct {
	// NodeID is GitHub's global ID of the type, given by the fake; a value given to
	// SetIssueType is ignored.
	NodeID      string
	Name        string
	Color       string // gray, blue, green, yellow, orange, red, pink, purple; empty is none
	Description string
	Enabled     bool
}

// issueType is an issue type the fake keeps, with its REST id.
type issueType struct {
	id int64
	IssueType
}

var issueTypesPath = regexp.MustCompile(`^/orgs/([^/]+)/issue-types$`)

// orgTypesLocked are org's issue types; s.mu must be held.
func (s *Server) orgTypesLocked(org string) *[]*issueType {
	if s.issueTypes == nil {
		s.issueTypes = map[string]*[]*issueType{}
	}
	key := strings.ToLower(org)
	if s.issueTypes[key] == nil {
		s.issueTypes[key] = &[]*issueType{}
	}
	return s.issueTypes[key]
}

// newIssueTypeLocked adds t to org's types with a new id and node ID; s.mu must be held.
func (s *Server) newIssueTypeLocked(org string, t IssueType) *issueType {
	s.typesMade++
	t.NodeID = fmt.Sprintf("IT_kwfake%04d", s.typesMade)
	made := &issueType{id: int64(1000 + s.typesMade), IssueType: t}
	types := s.orgTypesLocked(org)
	*types = append(*types, made)
	return made
}

// findType is org's type named name (compared without case, as GitHub's names are), or nil.
func findType(types []*issueType, name string) *issueType {
	for _, t := range types {
		if strings.EqualFold(t.Name, name) {
			return t
		}
	}
	return nil
}

// SetIssueType puts t in org, which it makes hold issue types, replacing the type of the same
// name (compared without case) but keeping its IDs, as a change made outside Tackler: no
// request is recorded.
func (s *Server) SetIssueType(org string, t IssueType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old := findType(*s.orgTypesLocked(org), t.Name); old != nil {
		t.NodeID = old.NodeID
		old.IssueType = t
		return
	}
	s.newIssueTypeLocked(org, t)
}

// DeleteIssueType takes the type named name (compared without case) out of org and off the
// issues that have it, as a change made outside Tackler: no request is recorded.
func (s *Server) DeleteIssueType(org, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	types := s.orgTypesLocked(org)
	for i, t := range *types {
		if strings.EqualFold(t.Name, name) {
			*types = append((*types)[:i], (*types)[i+1:]...)
			for issue, id := range s.issueTypeOf {
				if id == t.NodeID {
					delete(s.issueTypeOf, issue)
				}
			}
			return
		}
	}
}

// IssueTypeNamed is org's type named name (compared without case) now, and whether it exists.
func (s *Server) IssueTypeNamed(org, name string) (IssueType, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := findType(*s.orgTypesLocked(org), name); t != nil {
		return t.IssueType, true
	}
	return IssueType{}, false
}

// TypeIssue gives issue number of repo ("<owner>/<name>") the type named name of the
// repository's owner, as a change made outside Tackler: no request is recorded. The issue keeps
// the type itself, so a rename keeps it and a deletion takes it off.
func (s *Server) TypeIssue(repo string, number int, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner, _, _ := strings.Cut(repo, "/")
	t := findType(*s.orgTypesLocked(owner), name)
	if t == nil {
		panic("githubapi: TypeIssue: " + owner + " has no issue type " + name)
	}
	if s.issueTypeOf == nil {
		s.issueTypeOf = map[string]string{}
	}
	s.issueTypeOf[fmt.Sprintf("%s#%d", strings.ToLower(repo), number)] = t.NodeID
}

// IssueTypeOf is the name of the type issue number of repo has now; "" when it has none.
func (s *Server) IssueTypeOf(repo string, number int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.issueTypeOf[fmt.Sprintf("%s#%d", strings.ToLower(repo), number)]
	for _, types := range s.issueTypes {
		for _, t := range *types {
			if t.NodeID == id {
				return t.Name
			}
		}
	}
	return ""
}

// issueTypeJSON is t as GitHub's REST API answers it.
func issueTypeJSON(t *issueType) map[string]any {
	var color, description any
	if t.Color != "" {
		color = t.Color
	}
	if t.Description != "" {
		description = t.Description
	}
	return map[string]any{
		"id": t.id, "node_id": t.NodeID, "name": t.Name, "color": color,
		"description": description, "is_enabled": t.Enabled,
		"created_at": "2026-12-01T00:00:00Z", "updated_at": "2026-12-01T00:00:00Z",
	}
}

// serveIssueTypes serves GET and POST /orgs/{org}/issue-types for an organization given to
// SetIssueType, and reports whether the path was one of them.
func (s *Server) serveIssueTypes(w http.ResponseWriter, r *http.Request, sent []byte) bool {
	m := issueTypesPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.issueTypes[strings.ToLower(m[1])] == nil {
		notFound(w)
		return true
	}
	types := s.orgTypesLocked(m[1])
	switch r.Method {
	case http.MethodGet:
		list := []map[string]any{}
		for _, t := range *types {
			list = append(list, issueTypeJSON(t))
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var body struct {
			Name        string  `json:"name"`
			IsEnabled   *bool   `json:"is_enabled"`
			Description *string `json:"description"`
			Color       *string `json:"color"`
		}
		if json.Unmarshal(sent, &body) != nil || body.Name == "" || body.IsEnabled == nil {
			unprocessable(w, "Invalid request: name and is_enabled are required")
			return true
		}
		if findType(*types, body.Name) != nil {
			unprocessable(w, "Validation Failed: name already exists")
			return true
		}
		t := IssueType{Name: body.Name, Enabled: *body.IsEnabled}
		if body.Description != nil {
			t.Description = *body.Description
		}
		if body.Color != nil {
			t.Color = *body.Color
		}
		writeJSON(w, http.StatusOK, issueTypeJSON(s.newIssueTypeLocked(m[1], t)))
	default:
		w.Header().Set("Allow", "GET, POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
	return true
}

// unprocessable answers 422 with message, as GitHub answers a request it can't take.
func unprocessable(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": message, "status": "422"})
}

// isGraphQLQuery reports whether a request to path with body sent is a GraphQL query, which
// reads, unlike a mutation.
func isGraphQLQuery(path string, sent []byte) bool {
	var body struct {
		Query string `json:"query"`
	}
	return path == "/graphql" && json.Unmarshal(sent, &body) == nil && strings.HasPrefix(body.Query, "query")
}

// IsRead reports whether r only reads: a GET, or a GraphQL query.
func (r Request) IsRead() bool {
	return r.Method == http.MethodGet || isGraphQLQuery(r.Path, []byte(r.Body))
}

// serveGraphQL serves POST /graphql for the queries of a project's views and fields and of its
// linked repositories and of a repository's issue policy, and for the mutations the fake knows, updateRepository, updateIssueType, updateProjectV2,
// updateProjectV2Field, updateProjectV2View, deleteProjectV2View, linkProjectV2ToRepository and
// unlinkProjectV2FromRepository (matched in the query's text, not parsed as
// GraphQL): each update changes only the fields its input holds. Any other query, and an ID that names nothing, is answered as GitHub
// answers one it can't take: 200 with errors. It reports whether the path was /graphql.
func (s *Server) serveGraphQL(w http.ResponseWriter, r *http.Request, sent []byte) bool {
	if r.URL.Path != "/graphql" {
		return false
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return true
	}
	var body struct {
		Query     string `json:"query"`
		Variables struct {
			Input  map[string]any `json:"input"`
			Owner  string         `json:"owner"`
			Name   string         `json:"name"`
			Number int            `json:"number"`
			After  string         `json:"after"`
		} `json:"variables"`
	}
	if json.Unmarshal(sent, &body) != nil {
		graphQLError(w, "", "the body is not JSON")
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case isGraphQLQuery(r.URL.Path, sent) && strings.Contains(body.Query, "views("):
		s.readProjectViewsLocked(w, body.Variables.Owner, body.Variables.Number)
	case isGraphQLQuery(r.URL.Path, sent) && strings.Contains(body.Query, "repositories("):
		s.readProjectRepositoriesLocked(w, body.Variables.Owner, body.Variables.Number, body.Variables.After)
	case isGraphQLQuery(r.URL.Path, sent) && strings.Contains(body.Query, "issueCreationPolicy"):
		s.readRepositoryLocked(w, body.Variables.Owner, body.Variables.Name)
	case strings.Contains(body.Query, "updateRepository("):
		s.updateRepositoryLocked(w, body.Variables.Input)
	case strings.Contains(body.Query, "linkProjectV2ToRepository"):
		s.changeProjectRepositoryLocked(w, "linkProjectV2ToRepository", body.Variables.Input, linkLocked)
	case strings.Contains(body.Query, "unlinkProjectV2FromRepository"):
		s.changeProjectRepositoryLocked(w, "unlinkProjectV2FromRepository", body.Variables.Input, unlinkLocked)
	case strings.Contains(body.Query, "updateProjectV2View"):
		s.updateProjectViewLocked(w, body.Variables.Input)
	case strings.Contains(body.Query, "deleteProjectV2View"):
		s.deleteProjectViewLocked(w, body.Variables.Input)
	case strings.Contains(body.Query, "updateIssueType"):
		s.updateIssueTypeLocked(w, body.Variables.Input)
	case strings.Contains(body.Query, "createProjectV2Field"):
		s.createProjectFieldLocked(w, body.Variables.Input)
	case strings.Contains(body.Query, "updateProjectV2Field"):
		s.updateProjectFieldLocked(w, body.Variables.Input)
	case strings.Contains(body.Query, "updateProjectV2"):
		s.updateProjectLocked(w, body.Variables.Input)
	default:
		graphQLError(w, "", "the fake GitHub API answers only the queries of a project's views and linked repositories and of a repository's issue policy, and the mutations updateRepository, updateIssueType, updateProjectV2, createProjectV2Field, updateProjectV2Field, updateProjectV2View, deleteProjectV2View, linkProjectV2ToRepository and unlinkProjectV2FromRepository")
	}
	return true
}

// updateIssueTypeLocked carries out updateIssueType with input, changing only the fields it
// holds; s.mu must be held.
func (s *Server) updateIssueTypeLocked(w http.ResponseWriter, input map[string]any) {
	id, _ := input["issueTypeId"].(string)
	for _, types := range s.issueTypes {
		for _, t := range *types {
			if t.NodeID != id {
				continue
			}
			if name, ok := input["name"].(string); ok {
				if other := findType(*types, name); other != nil && other != t {
					graphQLError(w, "UNPROCESSABLE", "Name has already been taken")
					return
				}
				t.Name = name
			}
			if v, ok := input["description"].(string); ok {
				t.Description = v
			}
			if v, ok := input["color"].(string); ok {
				t.Color = strings.ToLower(v)
			}
			if v, ok := input["isEnabled"].(bool); ok {
				t.Enabled = v
			}
			writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"updateIssueType": map[string]any{
				"issueType": map[string]any{"id": t.NodeID, "name": t.Name},
			}}})
			return
		}
	}
	graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+id+"'")
}

// graphQLError answers 200 with one GraphQL error of kind (left out when empty) and message.
func graphQLError(w http.ResponseWriter, kind, message string) {
	e := map[string]any{"message": message}
	if kind != "" {
		e["type"] = kind
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": nil, "errors": []any{e}})
}
