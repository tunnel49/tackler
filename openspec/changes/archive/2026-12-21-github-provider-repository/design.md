## Context

A label that disappears is cheap to create again, and the provider does so. A repository is
not: deleting one loses its issues, pull requests and history for good, and a repository
GitHub answers 404 for may be deleted, renamed outside Tackler, or merely hidden from the token
(GitHub answers the same to all three).

## Decisions

### Decision 1: Tackler forgets a repository, never deletes or re-creates it

Taking a `github_repository` out of the configuration sends no write; only the state forgets
it. A repository in the state that answers 404 fails the read, naming it, and stays in the
state, rather than being taken as gone and planned as a create.

Alternative: delete on destroy and re-create on 404, as for labels. A delete can't be undone,
and a create after a 404 would, for a hidden or renamed repository, make an empty one beside
the real one or fail on its name.

Consequence: deleting a repository is done by hand, then the state's entry is dropped with a
`removed` block. A repository renamed outside Tackler is brought back by fixing the name in
the configuration and the state (a `removed` block, then an import).
