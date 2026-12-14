## Why

State maintenance (bringing an object into a stage's state, moving an address, forgetting an
object) has no home today: `tofu/2-workloads/moved.tf` holds only commented-out examples, and
nothing says where `import`, `moved` and `removed` blocks go, what they must say, or how a pull
request that only maintains the state is checked. The owner settled it in tackler#134: such
blocks are committed code in `maintenance.tf` files beside the code they target, dated, and a
pull request that only adds them runs a separate, lighter ci track.

## What Changes

- Every `import`, `moved` and `removed` block lives in a `maintenance.tf` in a stage directory
  (`tofu/<n>-<name>/`) or a module directory under it, and nowhere else; a `maintenance.tf` holds
  nothing but those blocks, comments and blank lines.
- Each block has, directly above it, a comment that starts `# YYYY-MM-DD: <why>` with a real date.
- `import` blocks only in a stage's own directory (OpenTofu refuses them in a module).
- Each `removed` block says `lifecycle { destroy = false }`: Tackler forgets, never destroys,
  through a `removed` block, and the plan shows no warning for it.
- These rules are checked on every pull request and push by the stage text checks the behaviour
  tests already run, and by ci's maintenance track.
- ci (job `ci`, the required check) decides its track for each run. A pull request whose changed
  files are all `maintenance.tf` files under `tofu/` is a maintenance pull request: ci checks
  that it only adds lines (no line removed or changed, no file deleted or renamed, no line added
  inside a block already there), that every `maintenance.tf` meets the rules and that OpenTofu
  can read it, lists the blocks it adds on the run page, and passes without the unit tests, the
  behaviour tests, the OpenSpec validation and actionlint. Any other pull request, and every
  push, runs everything as today. A normal pull request may add blocks (a migration tied to its
  code change) and remove any block.
- The decision is made by a new Go command, run in-process in its tests with git faked; the
  commits it compares reach it only through the environment. git's and OpenTofu's own error
  messages reach the log.
- Migration: `tofu/2-workloads/moved.tf` (comments only, no live block) becomes
  `tofu/2-workloads/maintenance.tf`, its guidance kept and pointed at the new rules.

Not in this change:

- How an `import` of an object not yet in the state is planned and approved. Plan still refuses
  it (spec `stage-plan`, "A stage that would adopt an object is not planned"); a later change
  decides, after the owner, and replaces the adopt mode of tackler#48.
- Untaint, which has no block: change `sealed-untaint` (tackler PR #133).
- Cleaning out blocks once applied (deferred by the owner). Until then a pull request that only
  removes blocks from `maintenance.tf` files fails ci's maintenance track; blocks are removed in a
  normal pull request.

## Capabilities

### New Capabilities

- `state-maintenance`: where `import`, `moved` and `removed` blocks live and what each must say
  (requirements "Maintenance blocks live only in maintenance.tf files", "A maintenance.tf holds
  only maintenance blocks", "Each maintenance block is dated with its reason", "Import blocks
  only in a stage's own directory", "A removed block forgets, never destroys"), and ci's
  maintenance track ("ci takes the maintenance track only for a pull request that changes only
  maintenance.tf files", "A maintenance pull request only adds blocks", "A maintenance pull
  request passes without the build and acceptance tests", "A maintenance pull request's run page
  lists the blocks it adds", "ci's track decision shows git's and OpenTofu's own errors").

### Modified Capabilities

None. No existing requirement says where these blocks go or that ci always runs everything:
the `moved` blocks of specs `github-labels` and `unit-projects` are "in stage 2's code"
(`tofu/2-workloads/`), which `tofu/2-workloads/maintenance.tf` is, and Plan's refusal of an
adoption (spec `stage-plan`) holds wherever an `import` block is.

## Impact

- `.github/workflows/ci.yaml`: a step that decides the track (the base commit made available to
  it), and a condition on the heavy steps.
- A new command under `cmd/` with its logic in `internal/`, stdlib only, behaviour tests under
  `tests/behaviour/`, and a workflow text test in `tests/behaviour/workflows/`.
- `tests/behaviour/stages/`: the rules checked on the repository's `tofu/`.
- `tofu/2-workloads/moved.tf` renamed to `maintenance.tf`; `config/github/labels.yaml`'s rename
  note names `maintenance.tf`.
- Docs: CLAUDE.md, docs/design.md, docs/bootstrap.md ("Maintain the state"), docs/owner-review.md.
