## Why

Pull requests here follow the title and description conventions of tunnel49/loom's
`docs/conventions.md` only when the author remembers to, so their descriptions differ from
loom's (tackler#318). The title and description become the commit on `main`. loom's check of
both is reusable, and temple and loom-e2e already run it.

## What Changes

- Every pull request gets the check `pr-title / pr-title`: loom's check of the title, the
  description's headings and footers, and the linked issue.
- A new pull request on GitHub starts from a template with the headings that check asks for.

Making the check required for merging is not part of this (tackler#261).

## Capabilities

### New Capabilities
- `pull-request-description`: how a pull request's title and description are checked, and the
  layout a new one starts from.

### Modified Capabilities
(none)

## Impact

- New `.github/workflows/pr-title.yaml` and `.github/pull_request_template.md`.
- `CLAUDE.md` (layout, the rule on pull requests) and `docs/design.md`.
- No command, stage or configuration changes.
