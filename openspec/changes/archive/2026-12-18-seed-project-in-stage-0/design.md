## Context

The seed project holds stage 0's own state, keys and identities. It is made by hand before the
bootstrap run, wherever the operator makes it, and linked to a billing account by hand.

## Decisions

### Decision 1: Stage 0 sets the seed project's display name and labels, not its place or billing

`google_project.seed` ignores changes to `folder_id`, `org_id` and `billing_account`, and has
`auto_create_network` left as the import records it (`ignore_changes` too, since it is only
read at creation). Moving the project that holds stage 0's own state, or unlinking its
billing, could break every later run; that is a separate decision (the seed project into
`foundation`, docs/bootstrap.md). `prevent_destroy` and `deletion_policy = "PREVENT"` as for the
logs project.

### Decision 2: The live seed project is adopted by a committed import

The import block (`maintenance.tf`, dated) and the description (`imports/`) follow spec
`stage-import`; the description holds the live project's values as OpenTofu's import records
them. Plan seals the import; Apply checks the live project against the description first.

### Decision 3: The bootstrap run imports its own seed project

The bootstrap run plans stage 0 from a copy of the clone. In that copy it leaves out
`maintenance.tf` and `imports/` (they name the live organization's objects) and writes an
`import` block for `google_project.seed` with the seed project it runs in, removed with the
local-state override after the apply. The import is part of the plan it shows and applies.

### Decision 4: Stage tests leave the live imports out

A stage test plans from no live state, and `mock_provider` can't import (OpenTofu crashes on an
import in a test), so the stage test harness takes `import` blocks out of its copy of
`maintenance.tf`. The description is still checked by ci's rules and Plan's schema check.

### Decision 5: The labels as the live project has them

The live seed project already carries `tackler-role=seed`, `integrity-tier=control`,
`data-class=internal` and `managed-by=tackler` (set by hand); stage 0 keeps those values and adds
`tackler-stage=0-bootstrap`. An import records `labels` and `terraform_labels` empty and every
live label in `effective_labels` (provider 8.12.0), as the description holds them.
