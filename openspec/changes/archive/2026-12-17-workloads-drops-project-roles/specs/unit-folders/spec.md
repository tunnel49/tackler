## ADDED Requirements

### Requirement: Stage 1 grants nothing
Stage 1 SHALL grant no identity any role: the unit projects' stage, `2-project-factory`, gets
its roles on the unit folders from the folder `units` (stage 0's configuration).

#### Scenario: Stage 1 grants no role
- **WHEN** the code under `tofu/1-resman/` is read
- **THEN** it declares no grant resource, so no plan of stage 1 grants a role

## REMOVED Requirements

### Requirement: Stage 2's read-write identity works inside each unit folder
**Reason**: The unit projects moved to stage `2-project-factory`, whose read-write identity holds main's four unit roles on the folder `units`, inherited by every unit folder (tackler#171).
**Migration**: None: no unit project exists; stage 1's Apply removes the grants.

### Requirement: No read-only identity gets anything from stage 1
**Reason**: Covered by "Stage 1 grants nothing".
**Migration**: None.
