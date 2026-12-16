## MODIFIED Requirements

### Requirement: The admin groups get their configured roles, as groups only
Stage 0 SHALL grant each group listed under `iam_by_principals` in the organization's and the
billing account's files of `config/gcp/org-setup/` its listed roles there, to the group as a
group. A group SHALL be written `group:<address>`, as FAST writes it. Any other entry that is
not one of Tackler's identities, and a group in any other file, SHALL be refused, naming it, and
nothing SHALL be planned.

#### Scenario: Configured group roles are granted to the group
- **WHEN** stage 0 is planned with the test inputs and a configuration whose organization file gives `group:admins@example.com` two roles and whose billing account file gives it one
- **THEN** exactly those three grants to `admins@example.com` are planned, each naming it as a group, the first two on the organization and the third on the billing account the inputs name

#### Scenario: Main's groups keep their roles
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `gcp-organization-admins@tunnel49.net` holds on the organization `roles/resourcemanager.organizationAdmin`, `roles/orgpolicy.policyAdmin`, `roles/resourcemanager.folderAdmin`, `roles/resourcemanager.projectCreator`, `roles/billing.user` and `roles/iam.securityAdmin`
- **AND** `gcp-billing-admins@tunnel49.net` holds `roles/billing.viewer` on the organization and `roles/billing.admin` on the billing account

#### Scenario: A role for a person is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration whose organization file gives `user:alice@example.com` a role
- **THEN** the plan fails with a message that names `user:alice@example.com`
- **AND** nothing is planned

#### Scenario: An entry without a member type is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration whose organization file gives `admins@example.com` a role
- **THEN** the plan fails with a message that names `admins@example.com`
- **AND** nothing is planned

#### Scenario: A group outside the organization and the billing account is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration whose seed project file gives `group:admins@example.com` a role, and again with the `units` folder's file giving it one
- **THEN** each time the plan fails with a message that names `group:admins@example.com` and the file
- **AND** nothing is planned

### Requirement: The configured organization policies are in force
Stage 0 SHALL enforce organization-wide each on/off rule the files
`config/gcp/org-setup/organization/org-policies/<service>.yaml` list (a constraint with the one
rule `enforce: true`), and for each list rule they list (a constraint with the one rule
`allow: { values: [...] }`) SHALL allow only the listed values. A rule taken out of those files
SHALL show in the plan as that rule lifted. Which file of the directory holds a constraint
SHALL not change what is planned.

#### Scenario: Main's rules are in force
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `iam.disableServiceAccountKeyCreation`, `iam.disableServiceAccountKeyUpload`, `iam.automaticIamGrantsForDefaultServiceAccounts`, `compute.skipDefaultNetworkCreation`, `compute.requireOsLogin`, `compute.disableSerialPortAccess`, `storage.uniformBucketLevelAccess`, `storage.publicAccessPrevention` and `sql.restrictPublicIp` are each enforced on the organization the inputs name
- **AND** `gcp.resourceLocations` allows only `in:eu-locations` there

#### Scenario: A service account is used only in its own project
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** stage 0 plans no policy for `iam.disableCrossProjectServiceAccountUsage`, so Google's default, which enforces it, stays in force

#### Scenario: A rule taken out is lifted
- **WHEN** stage 0 is applied with stand-in providers, the test inputs and a configuration whose `compute.yaml` enforces `compute.requireOsLogin` and whose `sql.yaml` enforces `sql.restrictPublicIp`, then planned again with `sql.yaml` removed
- **THEN** the plan removes the organization's policy for `sql.restrictPublicIp` and proposes no other change

### Requirement: The logs project is stage 0's, in `foundation`, with billing
The logs project SHALL have the display name that `descriptive_name` gives in
`config/gcp/org-setup/projects/core/log-0.yaml` (`t49-logs`), be in the folder `foundation`, be
linked to the billing account the inputs name, and carry exactly the labels
`managed-by=tackler`, `tackler-stage=0-bootstrap`, `tackler-role=audit-logs`,
`integrity-tier=control` and `data-class=confidential`.

#### Scenario: The logs project is planned in foundation
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** one project with display name `t49-logs` is planned in the folder `foundation`, linked to the billing account the inputs name
- **AND** it carries exactly the labels `managed-by=tackler`, `tackler-stage=0-bootstrap`, `tackler-role=audit-logs`, `integrity-tier=control` and `data-class=confidential`

### Requirement: Audit logs are kept in the bucket `audit-logs`
Stage 0 SHALL make the log bucket `audit-logs` in the logs project, in the stage's location,
keeping logs for the number of days that `log_buckets.audit-logs.retention` gives in
`config/gcp/org-setup/projects/core/log-0.yaml`.

#### Scenario: The audit bucket keeps logs for the configured days
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** a log bucket `audit-logs` is planned in the logs project, in `europe-north1`, keeping logs for 365 days

### Requirement: Google's mail goes to the configured contacts
For each contact that `contacts` lists in `config/gcp/org-setup/organization/.config.yaml`,
stage 0 SHALL subscribe it to the listed kinds of Google's mail for the organization. The only
contact SHALL be `$email_addresses:alerts`, FAST's reference to an address kept elsewhere,
standing for the address the stage is given as a setting; any other entry SHALL be refused,
naming it.

#### Scenario: The alert address gets main's kinds of mail
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** one contact `alerts@example.com` is planned for the organization the inputs name, subscribed to `SECURITY`, `BILLING`, `TECHNICAL`, `LEGAL`, `SUSPENSION` and `PRODUCT_UPDATES`

#### Scenario: An address in the configuration is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration whose organization file lists the contact `alice@example.com`
- **THEN** the plan fails with a message that names `alice@example.com`
- **AND** nothing is planned

## ADDED Requirements

### Requirement: Only on/off and allow-list rules are configured
A constraint in `config/gcp/org-setup/organization/org-policies/` whose rules are not exactly
one `enforce: true` or exactly one `allow` with `values` (FAST's other shapes: `deny`,
`allow: { all: true }`, a `condition`, `parameters`, several rules, `enforce: false`), and a
constraint listed in two files, SHALL be refused, naming the constraint and its file, and
nothing SHALL be planned, so no rule in the configuration is silently left out.

#### Scenario: A deny rule is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration whose `iam.yaml` gives `iam.workloadIdentityPoolProviders` the rule `deny: { all: true }`
- **THEN** the plan fails with a message that names `iam.workloadIdentityPoolProviders` and `iam.yaml`
- **AND** nothing is planned

#### Scenario: A conditional rule is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration whose `compute.yaml` enforces `compute.requireOsLogin` with a `condition`
- **THEN** the plan fails with a message that names `compute.requireOsLogin` and `compute.yaml`
- **AND** nothing is planned

#### Scenario: A constraint in two files is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration that enforces `sql.restrictPublicIp` in both `sql.yaml` and `compute.yaml`
- **THEN** the plan fails with a message that names `sql.restrictPublicIp` and both files
- **AND** nothing is planned
