## REMOVED Requirements

### Requirement: Stage 1 hands the unit folders on to stage 2
**Reason**: Stage 1 is gone from the code (tackler#175); stage 0 hands the unit folders on in
`outputs/0-bootstrap.json`, which the project factory reads (tackler#230).
**Migration**: None. `outputs/1-resman.json` stays in the bucket, read by nothing, until
tackler#176 removes it.

### Requirement: Stage 1 grants nothing
**Reason**: Stage 1 is gone from the code (tackler#175).
**Migration**: None.

### Requirement: Stage 1 makes no folder and lets its folders go
**Reason**: Stage 1 is gone from the code (tackler#175); it let the unit folders go before
(tackler#225), and stage 0 holds them.
**Migration**: None.
