## Context

GitHub's REST API reads an organization's issue types with `GET /orgs/{org}/issue-types` and
creates one with `POST`, but updates one only with `PUT /orgs/{org}/issue-types/{id}`, which
replaces the whole type. Spec `object-writes` forbids any `PUT` to the GitHub API. GitHub's
GraphQL API has the mutation `updateIssueType`, whose input is `issueTypeId` and, all optional,
`name`, `description`, `color` and `isEnabled`. Both APIs take the type's node ID.

## Decisions

### Decision 1: Read and create over REST, update over GraphQL

Read with `GET /orgs/{org}/issue-types` and create with `POST` to it; update with the GraphQL
mutation `updateIssueType`, a `POST` to `/graphql`, holding `issueTypeId` and only the changed
fields. The resource's `id` is the type's node ID, which both APIs take. The REST answer's
colour is lowercase (`gray`); GraphQL's `IssueTypeColor` is uppercase (`GRAY`): the provider maps
one to the other.

Alternative: amend `object-writes` to allow this one `PUT`. Rejected: the `PUT` sends every
field, so a type changed outside Tackler in a field the configuration doesn't set would be
overwritten, which is what `object-writes` exists to prevent; GraphQL writes in part.

### Decision 2: Destroy writes nothing

As `github_repository_settings`: deleting a type removes it from every issue that has it, and
loom's `planning` flow never deletes one. A type is turned off with `enabled = false`; removing
it from the configuration only makes the state forget it. Deleting a type is a hand step.

### Decision 3: Import by name

A person names a type by its name, so the import id is the name as GitHub holds it (its case
included); the state's `id` becomes the node ID read from GitHub.

## Risks / Trade-offs

- [The fake GitHub API (`internal/testsupport/githubapi`) needs issue types and a GraphQL
  endpoint] → a minimal one that answers only `updateIssueType`, matched by its operation, not a
  GraphQL parser; anything else it refuses, so a request the provider shouldn't send fails the
  test.
- [Tackler's Apps lack the organization permission "Issue types: write"] → a separate Task; no
  App manifest changes here, and no stage declares a type until then.
