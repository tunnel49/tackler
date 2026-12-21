## Context

GitHub's REST API reads an organization's project (v2) with
`GET /orgs/{org}/projectsV2/{number}`, which answers with its node ID, number, title and short
description, but has no call that changes a project's title or description. GitHub's GraphQL
API has the mutation `updateProjectV2`, whose input is `projectId` (the node ID) and, all
optional, `title`, `shortDescription`, `readme`, `public` and `closed`.

## Decisions

### Decision 1: Read over REST, update over GraphQL

Read with `GET /orgs/{org}/projectsV2/{number}`; write with the GraphQL mutation
`updateProjectV2`, a `POST` to `/graphql`, holding `projectId` and only the changed fields among
`title` and `shortDescription`. It reuses the provider's GraphQL path from `github-issue-types`
(errors in a 200 answer given with GitHub's message, `FORBIDDEN` as a refused permission).

Alternative: read over GraphQL too (`organization.projectV2(number:)`). Rejected: REST reads
answer a missing project with 404, which the provider already turns into a named failure, and
keep GraphQL to the one write REST lacks.

### Decision 2: The resource never creates or deletes a project

As `github_repository_settings`: creating the resource sets the configured fields on the
existing project, which must exist; destroying it writes nothing. The project's number binds
loom's intake, and its items, views and history live on it, so a new project would lose them
and a deleted one would break intake. Creating a project is out of scope; it is a hand step, as
is deleting one.

### Decision 3: `id` is the node ID; import by number

The number names the project in the configuration and in URLs, and a rename doesn't change it,
so the import id is the number (a decimal integer; anything else fails before a request). The
state's `id` becomes the node ID read from GitHub, which `updateProjectV2` takes.

## Out of scope

Later Tasks: the Status field's options, views, built-in workflows, which repositories' issues
are on the project, the `readme`, `public` and `closed` settings, the stage wiring, and handing
the number on as an Actions variable.

## Risks / Trade-offs

- [The fake GitHub API (`internal/testsupport/githubapi`) needs projects] → it serves the REST
  read by number and answers `updateProjectV2` on its GraphQL endpoint, matched by operation as
  `updateIssueType` is; anything else it refuses, so a request the provider shouldn't send
  fails the test.
- [Tackler's Apps lack the organization permission "Projects: write"] → a separate Task; no App
  manifest changes here, and no stage declares the project until then.
