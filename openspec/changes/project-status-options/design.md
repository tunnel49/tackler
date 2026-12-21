## Context

A project's Status is a single-select field. GitHub's REST API lists a project's fields with their
options (`GET /orgs/{org}/projectsV2/{number}/fields`) but can't change them. GraphQL's
`updateProjectV2Field` takes `fieldId` and `singleSelectOptions`, whose values overwrite the
existing options. Each option may carry its `id`; GitHub's schema says to include it "to preserve
the option's identity during updates, preventing item field values from being cleared". No mutation
adds, changes or removes one option.

## Decisions

### Decision 1: Write the whole list, with the IDs of the options that stay

`object-writes` forbids replacing a whole set of items where a call for a single item exists; none
does here, and the spec now names this write. Before every write the provider reads the live
options and gives each configured option the ID of the live option of the same name (ignoring case,
as loom's planning does). A configured option with no live match takes the ID of the option the
state holds at the same place in the list, when that one's name is gone from the configuration: the
plan shows that as a changed `name`, so it is a rename.

Alternative: leave the options to be set by hand and only report differences. Rejected as the
default because loom's planning already writes them this way; the owner decides (tackler#270).

### Decision 2: Never remove an option the plan didn't show

Removing an option clears the Status of every item that has it, and can't be undone. An option in
the state and not in the configuration is shown as removed by the plan, so it is removed. A live
option in neither (nothing imported yet, or added since the plan) fails the apply before the write,
naming it.

### Decision 3: A resource of its own, not an attribute of `github_project`

The options belong to a field with its own node ID, read and written with other calls than the
title. `id` is the field's node ID; the import id is the project's number, as `github_project`'s.
Option IDs stay out of the state: every write reads them again.

## Out of scope

Views, built-in workflows, repositories on the project, other fields, the stage wiring.

## Risks / Trade-offs

- [An option changed by someone between the read and the write is overwritten] → the two calls
  follow each other directly; GitHub offers no condition on the write.
- [The fake can't prove that GitHub keeps the items' values] → it clears them for an option sent
  without its ID, as GitHub's schema describes; to check on the first real run.
