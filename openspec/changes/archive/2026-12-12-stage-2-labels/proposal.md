## Why

Issue labels are the one GitHub object main has finished, and its first Apply was meant to be
one harmless label on tackler itself, proving the whole path (change request 9). The first half
(`github-provider-labels`) brought Tackler's own provider with `github_label`; spec-first still
has no stage 2 code, so the module credentials `stage apply` already makes (request 4b) have
nothing to reach, and Plan has no way to install the provider.

## What Changes

- New: `config/github/labels.yaml` lists, per repository, each label's name, colour and
  description (request point 1). Main's one entry stays: `tackler:smoke` on tackler.
- New: stage `tofu/2-workloads/` with only the labels part: the `labels` module makes the
  configured labels match, creates missing ones, corrects changed ones, and deletes only a label
  it manages that left the configuration (points 1 and 2). It reads nothing stage 1 hands on,
  has no data source, and keeps its state as stages 0 and 1 do (bucket, prefix, enforced
  encryption). It has no Google, Gandi or unit part yet.
- Renames (point 3): labels are keyed by repository and name, as on main; a rename needs a
  rename note (a `moved` block) in the same change, which renames the label in place. As on
  main this is documentation only: the configuration file says so. A9 (refuse a plan that
  deletes a label unless meant) is **not** built.
- One credential per module (point 5): the `labels` module is given only the labels provider
  configuration, whose token is only the `labels` module's token input; there is no default
  GitHub provider configuration. The stage tests fail on a GitHub resource that names no
  module's configuration, or a configuration that takes another module's token.
- Points 6 and 7 are already in `stage-plan` and `stage-apply`; this change gives them their
  first real module: Tackler's provider plans stage 2 from the configuration and the state with
  the placeholder token `none` and no request to GitHub.
- Point 8: labels carry nothing but their configured name, colour and description. Stage 2 has
  no Google provider yet, so main's stage-level `default_labels` have nothing to mark.
- New: Plan installs Tackler's provider built from the checked-out commit, before the Google
  sign-in, from a local directory and never a registry; the sealed plan already carries the
  installed binary to Apply.
- Stage 2 gets the GitHub owner as a new declared setting, `owner` from
  `GITHUB_REPOSITORY_OWNER`, which the runner sets (the owner Apply already makes App tokens on).
- `stage-apply`'s stage 2 scenarios name the label `module.labels.github_label.bug` instead of
  `github_issue_label` (main's and the provider's name).
- Existing labels (Loom's) are not adopted: that waits for the adopt mode (tackler#48). Main's
  `imports.tf` is not brought over.
- The App manifest `config/github/apps/labels.json` already exists on this branch (request 4b);
  nothing to add.

## Capabilities

### New Capabilities

- `github-labels`: stage 2's issue labels: the labels configuration, how stage 2 plans it
  (create, correct, delete only what left it, rename with a note), and planning it without
  GitHub.

### Modified Capabilities

- `stage-code`: modifies "A stage reads nothing live while it is planned" (stage 2 has no data
  source); adds "Each GitHub module holds only its own credential" and "Module tokens are
  ephemeral inputs".
- `stage-plan`: modifies "A stage gets the settings it declares" (`owner` from
  `GITHUB_REPOSITORY_OWNER`).
- `plan-run`: modifies "The Plan workflow passes the bootstrap's settings" (the owner's login is
  the runner's too); adds "Plan installs Tackler's provider from the checked-out code".
- `stage-apply`: modifies "Write access only for the modules the approved plan changes, after
  the plans agree" (the label's address is `module.labels.github_label.bug`). The same rename in
  the spec's conventions paragraph ("a valid stage 2 apply"), which a delta can't carry, is made
  by hand at archive.

## Impact

- New `tofu/2-workloads/` (versions, variables, providers, the labels module, the rename note's
  place), `config/github/labels.yaml`, its lock file.
- `internal/stage`: the `owner` input in the settings table. The tests that name
  `github_issue_label` (`internal/stage/apply2_test.go`, `tests/behaviour/stage/credentials_test.go`)
  take the new name.
- A build of the provider for Plan (a command or step; main's `cmd/build-provider`) and
  `.github/workflows/plan.yaml`.
- `tests/behaviour/stages/`: stage 2 scenarios; the harness builds Tackler's provider into a
  mirror so `tofu init` and `mock_provider` can use it; the stage lists in the state and
  "without credentials" checks gain `2-workloads`.
- `docs/design.md`, `docs/owner-review.md`, `CLAUDE.md`.
