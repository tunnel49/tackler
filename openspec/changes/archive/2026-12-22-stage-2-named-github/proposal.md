## Why

Stage 2 keeps its state at FAST's place and runs as `iac-github-*` (tackler#293). The last
difference is its name: FAST's pattern gives `2-github` (docs/fast.md), and its state place already
has that name, but the directory and everything that names the stage still say `2-workloads`
(tackler#297).

## What Changes

- Stage 2's directory is `tofu/2-github/` (stage tests in `tests/behaviour/stages/2-github/`), and
  every command, workflow input, message and document names the stage `2-github`.
- The sign-in service is labelled `tackler-stage=2-github`, and the stage's state key
  `tackler-role=state-2-github`; stage 0's input `state_keys` is keyed `2-github`.
- Until stage 0's Apply relabels that key, Plan and Apply find it under its former label
  `tackler-role=state-2-workloads`, for stage 0's `state_keys` too: without that, stage 0 would
  take the key for missing and name a new one. A key under each label stops them. tackler#176
  drops this.
- `state-place.json` no longer names the place the state moved from: the move is applied.
- Kept as they are, since they name live objects that tackler#176 removes: the old state bucket's
  `2-workloads/` prefix and the `tackler-workloads-*` accounts with their grants on it. The state
  key's address in stage 0 (`google_kms_crypto_key.state["workloads"]`) stays too: only its label
  changes.

## Capabilities

### New Capabilities
(none)

### Modified Capabilities
- `stage-plan`, `stage-apply`, `plan-run`, `plan-id`, `stage-untaint`, `stage-import`,
  `stage-code`, `stage-access`, `state-maintenance`, `bootstrap-program`, `github-labels`,
  `signin-service`: the stage is named `2-github`. `stage-plan` and `stage-apply` also find its key
  under its former label until it is relabelled.

## Impact

- Live, in two Applies: stage 0 changes its state key's label in place, then stage 2 the sign-in
  service's label (and its image, tackler#186). No object is replaced, no grant changes, and
  no state moves.
- `tofu/2-github/`, `tofu/0-org-setup/`, `internal/stage`, `internal/planid`, `internal/bootstrap`,
  `internal/manualissue`, `internal/providerbuild`, `.github/workflows/plan.yaml` (untaint choice),
  tests, `CLAUDE.md`, `docs/`.
