# organization-baseline Specification

## Purpose

What stage 0 manages in the organization beyond who may do what: the `foundation` folder, the
admin groups' roles, the organization policies, the logs project with its audit bucket, audit
sink and billing export dataset, and who gets Google's mail, under main's names and IDs.

In the scenarios, "the test inputs" are stage 0's test inputs (spec `stage-code`) with the alert
address `alerts@example.com`, and "the repository's configuration" is the org-setup dataset `config/gcp/org-setup/`.

## Requirements

### Requirement: Stage 0 makes the folder `foundation`
Stage 0 SHALL make the folder `foundation` directly under the organization its inputs name. It
holds what every unit shares; the logs project is in it.

#### Scenario: The foundation folder is made under the organization
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a folder named `foundation` is planned directly under the organization the inputs name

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

### Requirement: The logs project's ID is random and kept for its life
The logs project's ID SHALL be `t49-` followed by six random lowercase letters or digits, made
when it is first applied and kept in stage 0's state for the project's life: IDs are global,
never change and stay taken after deletion, so its purpose goes in its display name and labels.

#### Scenario: The logs project gets a random ID
- **WHEN** stage 0 is applied with stand-in providers and the test inputs
- **THEN** the logs project's ID matches `^t49-[a-z0-9]{6}$`

#### Scenario: The logs project's ID is kept
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again with the logs project's display name changed in the configuration
- **THEN** the plan changes the logs project in place, keeps its ID and destroys and creates nothing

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

### Requirement: The logs project's APIs are turned on and never off
Stage 0 SHALL turn on `logging.googleapis.com` and `bigquery.googleapis.com` in the logs project,
one API per object, and a plan SHALL never turn either off.

#### Scenario: The logs project's APIs are on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `logging.googleapis.com` and `bigquery.googleapis.com` are turned on in the logs project, each as its own planned object
- **AND** each is set to leave its API on when the object is removed from stage 0 or destroyed, and to leave on the APIs that depend on it

### Requirement: Audit logs are kept in the bucket `audit-logs`
Stage 0 SHALL make the log bucket `audit-logs` in the logs project, in the stage's location,
keeping logs for the number of days that `log_buckets.audit-logs.retention` gives in
`config/gcp/org-setup/projects/core/log-0.yaml`.

#### Scenario: The audit bucket keeps logs for the configured days
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** a log bucket `audit-logs` is planned in the logs project, in `europe-north1`, keeping logs for 365 days

### Requirement: Every project's audit logs go to the audit bucket
Stage 0 SHALL make the organization sink `audit-logs`, which sends the audit logs of every project
in the organization, present and future, and no other logs, to the bucket `audit-logs`. The
sink's own identity SHALL be able to write to that bucket and SHALL get nothing else.

#### Scenario: The organization sink takes every project's audit logs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a sink `audit-logs` is planned on the organization the inputs name, covering the organization and everything under it, taking only logs whose name is under `cloudaudit.googleapis.com`, with the bucket `audit-logs` of the logs project as its destination

#### Scenario: The sink's identity may only write logs to the logs project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** exactly one planned grant names the sink's identity: `roles/logging.bucketWriter` on the logs project

#### Scenario: Data-access logging is not turned on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned object changes the audit-log configuration of the organization, a folder or a project

### Requirement: The billing export has its dataset
Stage 0 SHALL make the BigQuery dataset `billing_export` in the logs project, in the EU. Turning
the export on is left to a person, as Google offers no other way.

#### Scenario: The billing export dataset is in the logs project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a dataset `billing_export` is planned in the logs project, in location `EU`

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

### Requirement: The alert address is needed and never shown
A plan of all of stage 0 SHALL fail, naming the alert address input, when the address is not
given. The plan SHALL treat the address as sensitive, so a plan's text doesn't show it.

#### Scenario: A plan without the alert address fails
- **WHEN** stage 0 is planned with the test inputs but without the alert address
- **THEN** the plan fails with a message that names the alert address input, and nothing is planned

#### Scenario: The plan doesn't show the address
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the planned contact's address is marked sensitive in the plan

### Requirement: The baseline's grants name no Tackler identity
Every grant the organization baseline adds SHALL name a configured group or the audit sink's
identity, and none of Tackler's six identities or GitHub environments.

#### Scenario: Only groups and the sink get the baseline's grants
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** every planned grant other than those of `stage-access` names a group of the configuration or the sink's identity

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
