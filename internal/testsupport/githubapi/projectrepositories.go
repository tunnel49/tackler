package githubapi

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// linkedPage is the most repositories one GraphQL answer holds, as GitHub's.
const linkedPage = 100

// LinkProjectRepository links repo ("<owner>/<name>"), which it makes exist, to org's project
// number (given to SetProject), as a change made outside Tackler: no request is recorded.
func (s *Server) LinkProjectRepository(org string, number int, repo string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	linkLocked(s.projectOf(org, number), s.repoLocked(repo))
}

// UnlinkProjectRepository unlinks repo from org's project number, as a change made outside
// Tackler: no request is recorded.
func (s *Server) UnlinkProjectRepository(org string, number int, repo string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	unlinkLocked(s.projectOf(org, number), s.repoLocked(repo))
}

// ProjectRepositories are the repositories linked to org's project number now, hidden or not, as
// sorted lower-cased "<owner>/<name>"s.
func (s *Server) ProjectRepositories(org string, number int) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var linked []string
	data := s.projectOf(org, number)
	for name, r := range s.repos {
		if slices.Contains(data.repositories, r) {
			linked = append(linked, name)
		}
	}
	slices.Sort(linked)
	return linked
}

// RepositoryNodeID is repo's node ID, "" when it doesn't exist.
func (s *Server) RepositoryNodeID(repo string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.repos[strings.ToLower(repo)]; ok {
		return r.nodeID
	}
	return ""
}

// linkLocked links r once, however often it is asked, after the ones already linked.
func linkLocked(data *projectData, r *repository) {
	if !slices.Contains(data.repositories, r) {
		data.repositories = append(data.repositories, r)
	}
}

func unlinkLocked(data *projectData, r *repository) {
	data.repositories = slices.DeleteFunc(data.repositories, func(have *repository) bool { return have == r })
}

// readProjectRepositoriesLocked answers the query of the repositories linked to org's project
// number, a page at a time after the cursor after. As GitHub does, it leaves out a hidden
// repository; s.mu must be held.
func (s *Server) readProjectRepositoriesLocked(w http.ResponseWriter, org string, number int, after string) {
	p, ok := s.projects[strings.ToLower(org)][number]
	if !ok {
		graphQLError(w, "NOT_FOUND", fmt.Sprintf("Could not resolve to a ProjectV2 with the number %d.", number))
		return
	}
	var ids []string
	for _, r := range s.projectOf(org, number).repositories {
		if !r.hidden {
			ids = append(ids, r.nodeID)
		}
	}
	// A cursor is the node ID of a page's last repository.
	ids = ids[slices.Index(ids, after)+1:]
	more := len(ids) > linkedPage
	ids = ids[:min(len(ids), linkedPage)]
	nodes, end := []any{}, any(nil)
	for _, id := range ids {
		nodes, end = append(nodes, map[string]any{"id": id}), id
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"organization": map[string]any{"projectV2": map[string]any{
		"id":           p.NodeID,
		"repositories": map[string]any{"nodes": nodes, "pageInfo": map[string]any{"hasNextPage": more, "endCursor": end}},
	}}}})
}

// changeProjectRepositoryLocked carries out mutation, linkProjectV2ToRepository or
// unlinkProjectV2FromRepository, by change on the project and repository input names; s.mu must
// be held.
func (s *Server) changeProjectRepositoryLocked(w http.ResponseWriter, mutation string, input map[string]any, change func(*projectData, *repository)) {
	projectID, _ := input["projectId"].(string)
	repositoryID, _ := input["repositoryId"].(string)
	known := false
	for _, projects := range s.projects {
		for _, p := range projects {
			known = known || p.NodeID == projectID
		}
	}
	if !known {
		graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+projectID+"'")
		return
	}
	for _, r := range s.repos {
		if r.nodeID == repositoryID && !r.hidden {
			change(s.projectDataLocked(projectID), r)
			writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{mutation: map[string]any{
				"repository": map[string]any{"id": r.nodeID},
			}}})
			return
		}
	}
	graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+repositoryID+"'")
}
