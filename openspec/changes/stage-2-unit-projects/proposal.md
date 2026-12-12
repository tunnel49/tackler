## Why

Stage 2 (`2-workloads`) is where everyday changes happen, and its Google part makes each unit's
projects inside the unit's folder. The rebuild's stage 2 has the GitHub labels part only (request
9); stage 1 already makes the unit folders, hands their IDs on as `outputs/1-resman.json` and gives
`tackler-workloads-rw` its roles there (change request 8). No project exists yet: main's `weave`
unit lists none, and none is added here. This change fixes the rules a first project will follow.

## What Changes

- `config/gcp/units.yaml` may list projects under a unit: a name, the APIs to turn on and the two
  classes `integrity_tier` (`control`, `product`, `sandbox`) and `data_class` (`public`,
  `internal`, `confidential`, `restricted`), as on main. `weave` keeps listing none.
- For each listed project, stage 2 makes one project in the unit's folder, linked to the billing
  account stage 2 is told (the `BILLING_ACCOUNT` setting, declared by the stage).
- A project's ID is `t49-` and six random characters, made once and kept in stage 2's state for
  the project's life (main's naming). This random ID is intended: stage-code's "no random name"
  rule covers stage 0's kept objects. Its display name is `t49-<unit>-<name>`.
- Each project carries `managed-by=tackler`, `tackler-stage=2-workloads`, `tackler-unit`,
  `tackler-role`, `integrity-tier` and `data-class` (main's `tackler-root` is gone, as in stage 0).
- A project with a missing or unknown class, or a name that doesn't fit Google's limits, is
  refused when the stage is checked, naming the entry, and nothing is planned.
- Listed APIs are turned on and never turned off.
- A plan that would delete or replace a project fails, naming it; a rename with its `moved` block
  changes the display name and labels only.
- Stage 2 learns the unit folders only from `outputs/1-resman.json` in the state bucket. **New
  compared with main**: a unit stage 1 has not handed on gets no projects and the plan names it
  (main skipped it silently); and `stage plan 2-workloads` stops before OpenTofu when that object
  is missing or can't be read, as stage 1 does for stage 0's object.
- Planning reads only stage 2's state and the handed-on object: no project, folder or billing
  account. `tackler-workloads-ro` already reads `outputs/` (stage-access), so stage 0 is not
  changed.
- The labels part plans and applies as before. A plan that changes only projects gives no GitHub
  module write access; one that changes projects and labels gives write access to `labels` only.

## Capabilities

### New Capabilities

- `unit-projects`: stage 2's projects in the unit folders: the configuration, IDs, names, labels,
  classes, APIs, billing, no deletes, and what happens to a unit stage 1 hasn't handed on.

### Modified Capabilities

- `stage-plan`: modifies "The plan reads nothing but its own stage's state and the names of the
  keys" (stage 2 also reads `outputs/1-resman.json`); adds "Stage 2 is not planned before stage 1
  has handed on".
- `stage-code`: replaces "A stage reads nothing live while it is planned" with "A stage reads
  only its inputs and handed-on values while it is planned" (same rule; its scenario "Stage 2 has
  no data source" becomes "Stage 2 reads only what stage 1 handed on"); modifies "Kept objects are named from inputs, never anew" (the
  rule is stage 0's; stage 2's random project ID is intended) and "Each GitHub module holds only
  its own credential" (the projects' module holds no GitHub credential).
- `stage-apply`: modifies "Write access only for the modules the approved plan changes, after the
  plans agree" (a plan changing projects and labels gives write access to `labels` only).
- `github-labels`: modifies "Stage 2 is planned without GitHub" (Google stands in too, since stage
  2 now reads the handed-on object).

## Impact

- `tofu/2-workloads/`: the `hashicorp/google` provider (8.12.0, as stages 0 and 1), the inputs
  `state_bucket` and `billing_account`, a module for a unit's projects; lock file.
- `config/gcp/units.yaml` (comment on how to list a project; no project added).
- `internal/stage` (stage 2's handed-on check in `stage plan`), its tests and the fakes' answers.
- `tests/behaviour/stages/` (stage 2 scenarios; the harness's CLI configuration must also serve
  `hashicorp/google` locally), and the labels tests, which now need a stand-in Google provider.
- Redoing stage 2's state loses the random IDs; from the first real project on, that needs the
  adopt mode (tackler issue 48).
- `docs/design.md`, `docs/owner-review.md`, `CLAUDE.md`.
