## Context

A link lists the project in the repository's Projects tab. It doesn't put the repository's issues
on the project: loom's intake does that (loom ADR 0013), and it stays there. GitHub has links in
GraphQL only (its schema, 2026-12): `ProjectV2.repositories` reads them,
`linkProjectV2ToRepository` and `unlinkProjectV2FromRepository` change one, by node IDs.

## Decisions

### Decision 1: One resource is one link

Not a list on the project: each write then concerns one repository, links made by hand or by
loom's `repo-setup` are left alone during the move, and no call replaces a whole list.

### Decision 2: An existing link is adopted, an absent one unlinked, without an error

A link has no settings that could differ, so taking one that is already there loses nothing,
unlike a view of the same name. Destroy unlinks: nothing hangs on a link, and linking again
restores it whole.

### Decision 3: A link is known by the repository's node ID

The state keeps the repository's name as configured and finds the link by the node ID, so a
repository renamed on GitHub is still the same link.

### Decision 4: A link not shown is gone only if its repository can be seen

GitHub leaves a repository the token can't see out of the project's list. The provider then reads
the repository itself, and fails when it can't be seen, as for a label.

## Risks / Trade-offs

- [GitHub doesn't document which App permission the two mutations need; loom links with an App
  that also has Administration, and `t49-tackler-tracking` has Projects and Metadata only] →
  listed in `docs/owner-review.md`, to settle before the stage wiring's first Apply. A refusal
  changes nothing and gives GitHub's message.
