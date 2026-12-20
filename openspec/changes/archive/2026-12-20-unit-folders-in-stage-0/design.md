## Context

The unit folder `weave` is in stage 1's state. Stage 1's state is encrypted with stage 1's key
and read by stage 1's identities only.

## Decisions

### Decision 1: The folder changes state by import and `removed`, not by moving the entry

Stage 0 adopts the folder with an `import` block and a description, the path that adopted the
seed project (tackler#208), and stage 1 forgets it with a `removed` block. Moving the state
entry itself would need a run that reads stage 1's state and writes stage 0's, so new access
across two stages' keys for one folder. The description's values come from the live folder
(`gcloud resource-manager folders list`), with the provider's own defaults for the fields only
it keeps (`deletion_protection = true`, `deletion_policy = "DELETE"`). Apply checks the live
folder against the description before importing.

### Decision 2: Stage 1 relays stage 0's hand-on in this step

`outputs/1-resman.json` keeps its name and content, now written from `outputs/0-bootstrap.json`,
so the project factory stage and Plan's checks of what it reads stay as they are. Stage 0's
Apply comes first (Plan stops at the first stage with changes), so stage 1 reads the unit
folders from stage 0 only once they are there. The next step moves the project factory to
stage 0's hand-on and removes stage 1.

### Decision 3: The folder resource stays as stage 1 had it

Same display name, parent and `prevent_destroy`, no `deletion_policy`: the import plans no
change to the folder.
