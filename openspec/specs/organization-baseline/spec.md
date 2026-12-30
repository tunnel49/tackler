# organization-baseline Specification

## Purpose

What stage 0 manages in the organization beyond who may do what: the `foundation` folder, the
admin groups' roles, the organization policies, the logs project with its audit bucket, audit
sink and billing export dataset, and who gets Google's mail, under main's names and IDs.

In the scenarios, "the test inputs" are stage 0's test inputs (spec `stage-code`) with the alert
address `alerts@example.com`, and "the repository's configuration" is `config/gcp/org-setup/`, Fabric FAST's dataset files
(the organization policies in `organization/org-policies/`).

## Requirements

### Requirement: Stage 0 makes the folder `foundation`
Stage 0 SHALL make the folder `foundation` directly under the organization its inputs name. It
holds what every unit shares; the logs project is in it.

#### Scenario: The foundation folder is made under the organization
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a folder named `foundation` is planned directly under the organization the inputs name

### Requirement: The admin groups get their configured roles, as groups only
Stage 0 SHALL grant each group the configuration lists the roles listed for it on the
organization and on the billing account, each to the group as a group. An entry that names
a member type (such as `user:` or `serviceAccount:`) SHALL be refused, naming it, and nothing SHALL be
planned; an entry is a group's address alone (Google can't tell a bare person's address from a
group's at plan time).

#### Scenario: Configured group roles are granted to the group
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `admins@example.com` two roles on the organization and one on the billing account
- **THEN** exactly those three grants to `admins@example.com` are planned, each naming it as a group, the first two on the organization and the third on the billing account the inputs name

#### Scenario: Main's groups keep their roles
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** `gcp-organization-admins@tunnel49.net` holds on the organization `roles/resourcemanager.organizationAdmin`, `roles/orgpolicy.policyAdmin`, `roles/resourcemanager.folderAdmin`, `roles/resourcemanager.projectCreator`, `roles/billing.user` and `roles/iam.securityAdmin`
- **AND** `gcp-billing-admins@tunnel49.net` holds `roles/billing.viewer` on the organization and `roles/billing.admin` on the billing account

#### Scenario: A role for a person is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `user:alice@example.com` a role on the organization
- **THEN** the plan fails with a message that names `user:alice@example.com`
- **AND** nothing is planned

### Requirement: The configured organization policies are in force
Stage 0 SHALL enforce organization-wide each on/off rule the configuration lists, and for each
list rule it lists SHALL allow only the listed values. The configuration's policies are the files
`config/gcp/org-setup/organization/org-policies/<service>.yaml`, in Fabric FAST's form
(constraint → `rules`: `enforce: true`, or `allow` with `values`). A rule taken out of the configuration
SHALL show in the plan as that rule lifted.

#### Scenario: Main's rules are in force
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** `iam.disableServiceAccountKeyCreation`, `iam.disableServiceAccountKeyUpload`, `iam.automaticIamGrantsForDefaultServiceAccounts`, `compute.skipDefaultNetworkCreation`, `compute.requireOsLogin`, `compute.disableSerialPortAccess`, `storage.uniformBucketLevelAccess`, `storage.publicAccessPrevention` and `sql.restrictPublicIp` are each enforced on the organization the inputs name
- **AND** `gcp.resourceLocations` allows only `in:eu-locations` there

#### Scenario: A service account is used only in its own project
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** stage 0 plans no policy for `iam.disableCrossProjectServiceAccountUsage`, so Google's default, which enforces it, stays in force

#### Scenario: A rule taken out is lifted
- **WHEN** stage 0 is applied with stand-in providers, the test inputs and a configuration enforcing `compute.requireOsLogin` and `sql.restrictPublicIp`, then planned again with `sql.restrictPublicIp` taken out of the configuration
- **THEN** the plan removes the organization's policy for `sql.restrictPublicIp` and proposes no other change

### Requirement: A Cloud Run service without limits is reported
Stage 0 SHALL have Google check every Cloud Run service in the organization, when it is made or
changed, for a maximum of one instance and at most ten calls at a time. Google SHALL report a
service that lacks either in the audit logs, and SHALL refuse nothing because of it.

#### Scenario: A service without limits is reported
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a rule for Cloud Run services that are made or changed is planned on the organization the inputs name, which allows only a service whose maximum of instances is 1 and whose calls at a time are 1 to 10
- **AND** its policy is planned as a dry run, and not enforced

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
The logs project SHALL have the display name the configuration gives (`t49-prod-audit-logs-0`,
FAST's name), be in the folder `foundation`, be linked to the billing account the inputs name,
and carry exactly the labels `managed-by=tackler`, `tackler-stage=0-org-setup`,
`tackler-role=audit-logs`, `integrity-tier=control` and `data-class=confidential`.

#### Scenario: The logs project is planned in foundation
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** one project with display name `t49-prod-audit-logs-0` is planned in the folder `foundation`, linked to the billing account the inputs name
- **AND** it carries exactly the labels `managed-by=tackler`, `tackler-stage=0-org-setup`, `tackler-role=audit-logs`, `integrity-tier=control` and `data-class=confidential`

### Requirement: The logs project's APIs are turned on and never off
Stage 0 SHALL turn on `logging.googleapis.com` and `bigquery.googleapis.com` in the logs project,
one API per object, and a plan SHALL never turn either off.

#### Scenario: The logs project's APIs are on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `logging.googleapis.com` and `bigquery.googleapis.com` are turned on in the logs project, each as its own planned object
- **AND** each is set to leave its API on when the object is removed from stage 0 or destroyed, and to leave on the APIs that depend on it

### Requirement: Audit logs are kept in the bucket `audit-logs`
Stage 0 SHALL make the log bucket `audit-logs` in the logs project, in the stage's location,
keeping logs for the number of days the configuration gives.

#### Scenario: The audit bucket keeps logs for the configured days
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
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
For each contact the configuration lists, stage 0 SHALL subscribe it to the listed kinds of
Google's mail for the organization. The only contact name SHALL be `alerts`, standing for the
address the stage is given as a setting; any other entry SHALL be refused, naming it.

#### Scenario: The alert address gets main's kinds of mail
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** one contact `alerts@example.com` is planned for the organization the inputs name, subscribed to `SECURITY`, `BILLING`, `TECHNICAL`, `LEGAL`, `SUSPENSION` and `PRODUCT_UPDATES`

#### Scenario: An address in the configuration is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration listing the contact `alice@example.com`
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

### Requirement: A budget warns before the bill grows
Stage 0 SHALL keep one budget of $10 a month for the whole billing account, with every project and
service in it and also what credits pay for. Its mail SHALL go to the billing account's administrators
and users, and to the alert address the stage is given.

#### Scenario: The budget covers the whole billing account
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a budget of $10 a month is planned on the billing account the inputs name, not limited to a project or service, with credits not subtracted
- **AND** it warns when 50, 90 and 100% is spent, and when 100% is forecast
- **AND** its mail also goes to `alerts@example.com`

### Requirement: The baseline's grants name no Tackler identity
Every grant the organization baseline adds SHALL name a configured group or the audit sink's
identity, and none of Tackler's six identities or GitHub environments.

#### Scenario: Only groups and the sink get the baseline's grants
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** every planned grant other than those of `stage-access` names a group of the configuration or the sink's identity

### Requirement: Calls to a service leave no stored request log
Stage 0 SHALL keep the seed project from storing the log line Google writes for each call to a
Cloud Run service, since callers decide how many there are and each is paid for. Every other log
SHALL be stored as before, also what a service writes itself.

#### Scenario: The seed project stores no request logs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a log exclusion is planned in the seed project the inputs name, turned on, that takes the log `run.googleapis.com/requests` and no other
