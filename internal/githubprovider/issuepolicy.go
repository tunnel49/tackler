package githubprovider

import (
	"context"
	"strings"
)

// Who may open issues on a repository is only in GitHub's GraphQL API, where its values are those
// of pull_request_creation_policy in capitals (design.md of issue-creation-policy).

const readIssuePolicy = `query IssuePolicy($owner: String!, $name: String!) {
  repository(owner: $owner, name: $name) { id issueCreationPolicy }
}`

// updateRepository is the GraphQL mutation that changes the fields its input holds.
const updateRepository = `mutation UpdateRepository($input: UpdateRepositoryInput!) {
  updateRepository(input: $input) { repository { id } }
}`

// issuePolicy is the node ID of the owner's repository and who may open issues on it, "" when
// GitHub doesn't show it to the token; a problem when GitHub can't say.
func (c *client) issuePolicy(ctx context.Context, repository string) (id, policy, problem string) {
	var data struct {
		Repository struct {
			ID                  string `json:"id"`
			IssueCreationPolicy string `json:"issueCreationPolicy"`
		} `json:"repository"`
	}
	problem = c.graphQL(ctx, "read who may open issues on "+c.owner+"/"+repository, readIssuePolicy, map[string]any{"owner": c.owner, "name": repository}, &data)
	return data.Repository.ID, strings.ToLower(data.Repository.IssueCreationPolicy), problem
}

// setIssuePolicy sets who may open issues on the owner's repository, and nothing else.
func (c *client) setIssuePolicy(ctx context.Context, repository, policy string) string {
	id, _, problem := c.issuePolicy(ctx, repository)
	if problem != "" {
		return problem
	}
	return c.graphQL(ctx, "change who may open issues on "+c.owner+"/"+repository, updateRepository,
		map[string]any{"input": map[string]any{"repositoryId": id, "issueCreationPolicy": strings.ToUpper(policy)}}, nil)
}
