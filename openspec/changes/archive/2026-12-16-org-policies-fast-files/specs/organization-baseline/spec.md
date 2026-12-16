## MODIFIED Requirements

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
