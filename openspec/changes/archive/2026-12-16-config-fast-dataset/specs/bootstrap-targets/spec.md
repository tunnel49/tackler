## MODIFIED Requirements

### Requirement: The bootstrap set lets Apply run stage 0
Planning and applying stage 0 limited to the bootstrap set SHALL create everything Apply of
stage 0 needs to apply the rest of stage 0: approved Apply runs acting as the read-write
identities and listing the key ring, each read-write identity's access to its own state, and
every role the org-setup dataset (`config/gcp/org-setup/`) gives `tackler-bootstrap-rw`
(in the seed project, organization and billing account files).

#### Scenario: Approved Apply runs act as the read-write identities and find the keys
- **WHEN** stage 0 is planned and applied with stand-in providers and the test inputs, limited to the addresses in `bootstrap.targets`
- **THEN** approved runs of the `apply` environment may act as `tackler-bootstrap-rw`, `tackler-resman-rw` and `tackler-workloads-rw` and may list the key ring
- **AND** each read-write identity may read, write and delete the objects under its own stage's prefix and encrypt and decrypt with its own stage's state key

#### Scenario: The bootstrap read-write identity gets its configured roles
- **WHEN** stage 0 is planned and applied with stand-in providers, the test inputs and a configuration whose seed project, organization and billing account files each give `$iam_principals:service_accounts/iac-0/tackler-bootstrap-rw` one role, limited to the addresses in `bootstrap.targets`
- **THEN** `tackler-bootstrap-rw` holds each of those three roles on the object the test inputs name

