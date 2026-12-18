## MODIFIED Requirements

### Requirement: Stage 0 makes FAST's three state buckets
Beside the state bucket, stage 0 SHALL make FAST's three buckets in the seed project,
`iac-org-state`, `iac-stage-state` and `iac-outputs`, each with an opaque random name, labelled
with FAST's name and set up as the state bucket. Access on them is granted only as the
`stage-access` requirement "FAST's IaC accounts reach their state places" says.

#### Scenario: The three buckets are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** three more buckets are planned in the seed project the inputs name, labelled `tackler-role=iac-org-state`, `tackler-role=iac-stage-state` and `tackler-role=iac-outputs`, each in location `EUROPE-NORTH1` with versioning on, uniform bucket-level access on and public access prevention enforced

#### Scenario: Their names are opaque
- **WHEN** stage 0 is applied with stand-in providers and the test inputs
- **THEN** each of the three buckets' names matches `^t49-[a-z0-9]{6}$`, and the three differ

## ADDED Requirements

### Requirement: Stage 0 makes FAST's read-only storage role and the project factory's managed folder
Stage 0 SHALL make FAST's custom role `storageViewer` in the seed project, with FAST v61.0.0's
permissions, and the managed folder `2-project-factory/` in the bucket `iac-stage-state`.

#### Scenario: The role and the managed folder are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a custom role `storageViewer` is planned in the seed project the inputs name
- **AND** a managed folder `2-project-factory/` is planned in the bucket labelled `tackler-role=iac-stage-state`, and no other managed folder
