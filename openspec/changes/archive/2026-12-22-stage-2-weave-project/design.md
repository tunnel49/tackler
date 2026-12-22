## Context

`internal/stage` already knows the module `planning` (its App, its input `TF_VAR_token_planning`,
its read and write credentials); only the stage's code lacks it.

## Decisions

1. **Projects are listed by a key of Tackler's own, the number a value.** `weave` is the key in
   `projects.yaml` and in the resource's address, so a new title is an update and needs no
   `moved` block. Alternative: the number as the key, which says nothing to a reader of a plan.
2. **The number stays in `config/`.** It names one live object, as the approver's ID in
   `config/gcp/org-setup/cicd.yaml` does. Handing it on to loom's intake as an Actions variable
   (tackler#168) is a later Task.
3. **Import, though a create would also adopt.** `github_project`'s create takes the existing
   project and writes only what differs, but Plan would show "1 to add" for an object that
   exists. An import with a description says what happens, and Apply stops if the live project
   differs from what we think it is.
4. **Where the description comes from.** The project's node ID is in the public log of loom's
   planning run 50612702753 (2026-12-20), which also found the title and short description equal
   to loom's `config/planning.json`. Status options and views need node IDs that no log shows, so
   they wait.

## Risks

- The project was changed by hand since that run: Apply names the differing attribute and applies
  nothing; the description is then corrected.
