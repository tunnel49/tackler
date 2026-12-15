# Proposal

## Why

When stage 2 leaves out modules because their Apps aren't ready, the steps that fix it are only on the Plan run's page, which nobody is told about. Section 2 of [tackler#9](https://github.com/tunnel49/tackler/issues/9), issue [tackler#148](https://github.com/tunnel49/tackler/issues/148): the steps reach the owner as a GitHub notification, in one issue labelled `tackler:manual` that the Plan run keeps current and closes when nothing is left. The steps also still point at the old App bootstrap page outside tackler, though every App is now created from the sign-in page's `/setup` ([tackler#147](https://github.com/tunnel49/tackler/issues/147)).

## What Changes

- `stage plan-run` hands on the modules stage 2 left out and why in `manual-steps.json` (a JSON list, `[]` when none) whenever it planned stage 2, and leaves no such file when it didn't reach stage 2 or stopped.
- New command `manual-issue`, run by the Plan workflow after `stage plan-run` with the job's own `GITHUB_TOKEN` (`issues: write`): opens one issue listing the steps when there is none, updates it when there is, closes it when nothing is left out, and leaves it alone when stage 2 wasn't reached. It only ever touches an issue that `github-actions[bot]` opened under its title, and gives it the `tackler:manual` label when the repository has it.
- The label `tackler:manual` is managed in `config/github/labels.yaml`.
- The reasons for a module left out point at the sign-in page: `<service>/setup?app=<App>` to create an App, and the string that page shows to import its key. The service's address is the sign-in App's callback (`config/github/apps/signin.json`) without its path.

## Capabilities

### New Capabilities

- `manual-steps-issue`: the issue that lists the steps only the owner can take, kept by the Plan run.

### Modified Capabilities

- `plan-run`: modifies "The Plan workflow only runs the command" (its credential scenario allows `issues: write`); adds "The Plan workflow keeps the steps issue" and "The run hands on stage 2's modules left out".
- `stage-plan`: modifies "The run page names each module left out and what to do" (links to the sign-in page, not the App bootstrap page).
- `github-labels`: modifies "Stage 2 plans the configured labels" and "Stage 2 is planned without GitHub" (the repository's labels now also create `tackler:manual`).
- `stage-apply`: modifies "Apply's run page names the modules left out and why" (its scenario's link follows the Plan run's reason).

## Impact

- `internal/stage` (readiness reasons, plan-run output), new `cmd/manual-issue` and its logic, `.github/workflows/plan.yaml`, `config/github/labels.yaml`.
- The fake GitHub API (`internal/testsupport/githubapi`) learns issues: list, create, edit.
- Tests in `tests/behaviour/stage`, a new `tests/behaviour/manual-issue`, `tests/behaviour/workflows`.
- docs/design.md, docs/bootstrap.md, CLAUDE.md.
- Out of scope: a manifest change GitHub needs the owner to accept (the sign-in page shows it, [tackler#157](https://github.com/tunnel49/tackler/pull/157)); `app-import`'s own messages that still say "bootstrap page".
