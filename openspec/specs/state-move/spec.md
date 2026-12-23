# state-move Specification

## Purpose

Move a stage's state to a new place (bucket, prefix and the accounts that use it) through the
stage's own sealed Plan and Apply: Plan seals the move with the stage's plan, Apply copies the
state unchanged, then plans and applies at the new place. Nothing is moved by hand, and the old
state is left for the contract step.

## Requirements

### Requirement: A stage names its state place
A stage SHALL name its state place in `tofu/<stage>/state-place.json`: a seed project bucket by
its `tackler-role` label, a prefix, its accounts, and, while its state moves, the place it moves
from. Plan and Apply MAY read the names and labels of the seed project's buckets, and SHALL stop
before any call when the file is missing or can't be read as a place.

#### Scenario: A malformed place stops the plan before any call
- **WHEN** `stage plan 2-project-factory` runs with a `tofu/2-project-factory/state-place.json` that names no prefix
- **THEN** it stops naming `tofu/2-project-factory/state-place.json`, and calls no program

#### Scenario: A stage that names no place stops the plan before any call
- **WHEN** `stage plan 2-project-factory` runs with no `tofu/2-project-factory/state-place.json`
- **THEN** it stops naming `tofu/2-project-factory/state-place.json`, and calls no program

#### Scenario: A stage that names no place stops the apply before any call
- **WHEN** `stage apply 2-project-factory` runs with no `tofu/2-project-factory/state-place.json`
- **THEN** it stops naming `tofu/2-project-factory/state-place.json`, and calls no program

### Requirement: Plan seals a move of the state
When a stage's named place holds no state and the place it moves from does, Plan SHALL plan the
stage from the old place as the old place's read-only account, and SHALL seal the move with the
plan: the old state object, its generation, and the new state object. The move alone SHALL make
the stage one to apply. Its run page section SHALL say the state moves, from which object to
which. When the named place holds a state, Plan SHALL plan from it and seal no move.

#### Scenario: Plan seals a move
- **WHEN** the Plan run plans `2-project-factory`, which names the place `iac-stage-state` (bucket `t49-stgabc`), prefix `2-project-factory`, accounts `iac-pf`, moving from the place `example-state` (bucket `example-state`), prefix `2-project-factory`, accounts `tackler-project-factory`; the new place holds no state, the old one holds generation `1700000000000002`, and the plan proposes no change
- **THEN** it plans as `tackler-project-factory-ro` from `gs://example-state/2-project-factory/default.tfstate`
- **AND** it seals the stage for Apply with the move from that object at generation `1700000000000002` to `gs://t49-stgabc/2-project-factory/default.tfstate`
- **AND** the run page section says the state moves from the one to the other

#### Scenario: A move already done is not sealed again
- **WHEN** the Plan run plans that stage and the new place already holds its state
- **THEN** it plans as `iac-pf-ro` from `gs://t49-stgabc/2-project-factory/default.tfstate`, seals no move, and reports no change

### Requirement: Apply moves the state before it plans
Apply of a sealed move SHALL, after its other checks and before its new plan, copy the old state
object unchanged to the new place, then make its new plan and apply as the new place's accounts
from the copy. The old state SHALL be left as it was.

#### Scenario: Apply moves the state, then applies
- **WHEN** a valid apply of that sealed move runs and the old state's generation is still `1700000000000002`
- **THEN** `gs://t49-stgabc/2-project-factory/default.tfstate` holds exactly the bytes of the old state object, and the old object is unchanged
- **AND** the new plan is made from the new place, and the stage is applied, as `iac-pf-rw`

### Requirement: A move that can't be done safely applies nothing
Apply SHALL stop before copying when the old state's generation differs from the sealed one, and
SHALL stop when the copy fails, a state already at the new place included, with the upstream
message (spec `upstream-errors`). Either stop SHALL apply nothing and leave the old state as it was.

#### Scenario: The state changed between Plan and Apply
- **WHEN** a valid apply of that sealed move runs and the old state's generation is `1700000000000009`
- **THEN** it stops naming the stage's state as changed since Plan, copies nothing and applies nothing

#### Scenario: A failed copy applies nothing
- **WHEN** a valid apply of that sealed move runs and writing the new state object fails with `HTTPError 412: At least one of the pre-conditions you specified did not hold.`
- **THEN** it stops with that message in the log, applies nothing, and the old state object is unchanged
