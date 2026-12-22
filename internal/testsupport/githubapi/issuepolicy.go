package githubapi

import (
	"fmt"
	"net/http"
	"strings"
)

// HideIssuePolicy makes repo ("<owner>/<name>"), which it makes exist, answer without who may open
// issues; the setting is kept, and RepoSettings still shows it.
func (s *Server) HideIssuePolicy(repo string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repoLocked(repo).issuePolicyHidden = true
}

// readRepositoryLocked answers the query of a repository's ID and issue policy; s.mu must be held.
func (s *Server) readRepositoryLocked(w http.ResponseWriter, owner, name string) {
	r, ok := s.visibleLocked(owner + "/" + name)
	if !ok {
		graphQLError(w, "NOT_FOUND", fmt.Sprintf("Could not resolve to a Repository with the name '%s/%s'.", owner, name))
		return
	}
	policy := any("ALL")
	if r.settings.IssueCreationPolicy != "" {
		policy = strings.ToUpper(r.settings.IssueCreationPolicy)
	}
	if r.issuePolicyHidden {
		policy = nil
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{
		"id": r.nodeID, "issueCreationPolicy": policy,
	}}})
}

// updateRepositoryLocked carries out updateRepository with input, which may hold only the
// repository's ID and its issue policy; s.mu must be held.
func (s *Server) updateRepositoryLocked(w http.ResponseWriter, input map[string]any) {
	id, _ := input["repositoryId"].(string)
	policy, _ := input["issueCreationPolicy"].(string)
	if len(input) != 2 || policy != "ALL" && policy != "COLLABORATORS_ONLY" {
		graphQLError(w, "", fmt.Sprintf("Variable $input of type UpdateRepositoryInput! was provided invalid value: %v", input))
		return
	}
	for _, r := range s.repos {
		if r.nodeID == id && !r.hidden {
			r.settings.IssueCreationPolicy = strings.ToLower(policy)
			writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"updateRepository": map[string]any{
				"repository": map[string]any{"id": r.nodeID},
			}}})
			return
		}
	}
	graphQLError(w, "NOT_FOUND", "Could not resolve to a node with the global id of '"+id+"'")
}
