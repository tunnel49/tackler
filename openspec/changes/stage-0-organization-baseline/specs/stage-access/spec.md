## ADDED Requirements

### Requirement: Stage 0's read-write identity can manage the organization baseline
The repository's `config/gcp/org.yaml` SHALL give `tackler-bootstrap-rw` the roles that making
and changing the organization baseline (spec `organization-baseline`) needs, and no read-only
identity SHALL gain any access through the baseline.

#### Scenario: The bootstrap read-write identity holds the baseline's roles
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** `tackler-bootstrap-rw` holds on the organization `roles/resourcemanager.organizationAdmin`, `roles/resourcemanager.folderAdmin`, `roles/resourcemanager.projectCreator`, `roles/orgpolicy.policyAdmin`, `roles/logging.admin`, `roles/essentialcontacts.admin`, `roles/bigquery.admin` and `roles/serviceusage.serviceUsageAdmin`
- **AND** `roles/billing.admin` on the billing account the inputs name

#### Scenario: No read-only identity gains access through the baseline
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** no planned grant on the organization, the billing account, the folder `foundation` or the logs project names a read-only identity or the `plan` environment
