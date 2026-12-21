## Why

Stage 1 is folded into stage 0, stage 0's state is at FAST's place and runs as `iac-org-*`, and
what it hands on is in iac-outputs (tackler#175). The last difference from FAST's stage 0 is its
name: FAST calls it `0-org-setup`, Tackler still `0-bootstrap` (tackler#266).

## What Changes

- Stage 0's directory is `tofu/0-org-setup/` (stage tests in `tests/behaviour/stages/0-org-setup/`),
  and every command, workflow input and document names the stage `0-org-setup`.
- Stage 0 labels what it makes `tackler-stage=0-org-setup`, and its state key
  `tackler-role=state-0-org-setup`; its input `state_keys` is keyed `0-org-setup`.
- Until stage 0's Apply relabels its key, Plan and Apply find stage 0's key under its former
  label `tackler-role=state-0-bootstrap`; a key under each label stops them. tackler#176 drops
  this.
- Kept as they are, since they name live objects that tackler#176 removes: the state bucket's
  `0-bootstrap/` prefix (stage 0's `from` place, where the bootstrap program first puts the
  state, and the prefix of the `tackler-bootstrap-*` accounts' grants), `outputs/0-bootstrap.json`,
  the `tackler-bootstrap-*` accounts, and the cut-over access sweep.

## Capabilities

### New Capabilities
(none)

### Modified Capabilities
- `stage-plan`, `stage-apply`, `plan-run`, `plan-id`, `stage-untaint`, `stage-code`,
  `stage-access`, `organization-baseline`, `bootstrap-program`, `state-maintenance`: the stage is
  named `0-org-setup`. `stage-plan` and `stage-apply` also find stage 0's key under its former
  label until it is relabelled.

## Impact

- Live: stage 0's next Plan changes labels and descriptions in place only (`tackler-stage` on
  stage 0's objects, the state key's `tackler-role`, the descriptions naming the stage). No
  object is replaced, no grant changes, the state stays where it is.
- `tofu/0-org-setup/`, `internal/stage`, `internal/planid`, `internal/bootstrap`,
  `.github/workflows/plan.yaml` (untaint choice), tests, `CLAUDE.md`, `docs/`.
