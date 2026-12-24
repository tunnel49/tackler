## Why

The Weave board, the organization's GitHub Project, is to show what kind each pull request is: a decision, a design,
code or something else. That takes a field of its own on the project. The project's settings are kept as code here, and
the provider can't make a field: it only sets the options of the Status field that every project has.

Task: [tackler#396](https://github.com/tunnel49/tackler/issues/396), part of
[loom#622](https://github.com/tunnel49/loom/issues/622).

## What Changes

- New resource `github_project_field`: one single-select field of an existing GitHub Project, given by the project's
  number (`project`), the field's `name` and its `options`, which have the same form as those of
  `github_project_status_options`.
- Applying it makes the field, or takes over the one that already has that name. Taking it out of the configuration
  leaves the field on GitHub, since deleting it would clear its value on every item.

## Limits to hold to

- **Making a field** is one GraphQL mutation, `createProjectV2Field`, with the input `projectId` (the project's node
  ID), `dataType: SINGLE_SELECT`, `name` and `singleSelectOptions`, each with `name`, `color` in capitals and
  `description`. All three are required. The answer is
  `projectV2Field { ... on ProjectV2SingleSelectField { id } }`.
- **Changing it** is `updateProjectV2Field`, which also takes a new `name`. An option sent without the `id` GitHub has
  for it is a new one, and items lose the old value. `github_project_status_options` already matches options to their
  IDs and refuses to drop one the plan didn't show. The new resource uses the same code.
- **No import.** A field that is already there is taken over by applying.
- **Only single-select fields.** No other type is needed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-provider`: adds "A project field is made as configured", "Items keep their value when a project field
  changes", "A project field is read first and written only when it differs", "Taking a project field out of the
  configuration changes nothing on GitHub" and "GitHub's refusals of a project field say what to check"; replaces "The
  provider is Tackler's own and offers its nine resources only" by the same without a number.
- `object-writes`: "A Status field's options are written as one list that keeps their IDs" holds for every
  single-select field.

## Impact

- `internal/githubprovider`, `internal/testsupport/githubapi` (which can't make a field yet),
  `tests/behaviour/github-provider/`, `docs/design.md` (the provider's resources and the fake).
- The tests in `tests/behaviour/github-provider/` run `tofu` and skip themselves where it is missing. They run in ci.
- No stage uses the resource yet, so there is nothing to apply. The field itself comes with
  [tackler#397](https://github.com/tunnel49/tackler/issues/397). The planning App may already write to projects.
- The change `app-installation-repositories` replaces the same requirement on the provider's resources. Whichever is
  built second is brought up to date first.
