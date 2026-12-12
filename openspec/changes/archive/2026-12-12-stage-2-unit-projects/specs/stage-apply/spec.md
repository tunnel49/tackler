## MODIFIED Requirements

### Requirement: Write access only for the modules the approved plan changes, after the plans agree
Write access SHALL be given only to modules the approved plan (the sealed plan the approver read)
changes, and only after the plans agree. No argument, setting or inherited value SHALL widen it.
The Gandi write token SHALL be read only when `dns` gets write access.

#### Scenario: Nothing set when Apply starts widens write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.labels.github_label.bug`, with `MODULES=repos,labels,planning,dns`, `PLANNED_MODULES=repos,dns`, `TF_VAR_token_repos=ghs_example` and `TF_VAR_token_gandi=example-gandi` in its environment
- **THEN** the stage is applied, and the only write token made is one for `labels`
- **AND** no token of `tunnel49-tackler-repos` or `tunnel49-tackler-planning` is made, `gandi-write` is not read, and OpenTofu applied with read tokens for `repos` and `planning` and `example-gandi-read` as the Gandi token

#### Scenario: A plan that changes no credentialed module gives no write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.unit["weave"].module.project["example"].google_project.this`, and again in which both change only the output `units`
- **THEN** each time the stage is applied, no write token is made and `gandi-write` is not read

#### Scenario: A plan that changes projects and labels gives write access to labels only
- **WHEN** a valid stage 2 apply is made in which both plans create `module.unit["weave"].module.project["example"].google_project.this` and update `module.labels.github_label.this["tackler/tackler:smoke"]`
- **THEN** the stage is applied, and the only write token made is one for `labels`
- **AND** `gandi-write` is not read

#### Scenario: Plans that differ give no write access
- **WHEN** a valid stage 2 apply is made but the new plan also updates `module.repos.github_repository.loom`
- **THEN** it is refused for a difference
- **AND** no write token is made and `gandi-write` is not read
