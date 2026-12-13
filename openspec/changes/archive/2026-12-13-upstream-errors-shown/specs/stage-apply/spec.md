## REMOVED Requirements

### Requirement: A credential that can't be obtained stops Apply before anything is written
**Reason**: It required hiding GitHub's and Google's reason, which left failures unexplained.
**Migration**: Replaced by "A credential that can't be obtained stops Apply with the upstream reason".

## ADDED Requirements

### Requirement: A credential that can't be obtained stops Apply with the upstream reason
When a credential a module needs can't be obtained, the command SHALL stop before applying, with a message that names the module and holds GitHub's or Google's reason, and shows no credential or secret.

#### Scenario: A read credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the read token for `planning` with status 422 and the body `example-refusal`, and again but `gandi-read` can't be read
- **THEN** it stops with a message that contains `can't get read access for module planning` and `example-refusal` (the first time) or `can't get read access for module dns` and gcloud's error (the second)
- **AND** the new plan is not made and nothing is applied

#### Scenario: A write credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the write token for `labels`, and again but `gandi-write` can't be read
- **THEN** the command exits 1 with one line on stderr that starts with `::error::` and contains `can't get write access for module labels` (or `dns`) and `nothing was applied to stage 2-workloads`
- **AND** nothing is applied, `GITHUB_STEP_SUMMARY` gains no section, and each token the fake GitHub API made was revoked

#### Scenario: An App's login can't be signed
- **WHEN** a valid stage 2 apply is made but the key ring holds no key labelled `tackler-role=app-labels`, and again but it holds two, and again but Cloud KMS refuses to sign with it
- **THEN** each time the command exits 1 with a message that contains `can't get write access for module labels`, and nothing is applied
