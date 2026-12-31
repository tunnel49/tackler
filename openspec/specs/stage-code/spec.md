# stage-code Specification

## Purpose

Rules every stage's code under `tofu/<n>-<name>/` follows, so that planning it reads nothing
live, kept objects keep their names, and its access can be tested without Google Cloud.

## Requirements

### Requirement: Kept objects are named from inputs, never anew
Every object of stage 0 that `00-kept-from-main` keeps SHALL take its name or ID from the stage's
inputs or configuration, as main names it. The stage SHALL generate no random name but the logs
project's ID, the state keys' kept names and FAST's three state buckets' names, each made once
and kept in its state.

#### Scenario: Keys, ring, bucket and project come from the inputs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the key ring, the state keys the inputs name and the four App keys have the names the inputs give, each key labelled `tackler-role=state-<stage directory>` or `tackler-role=app-<role>`
- **AND** the bucket has the name the inputs give, with label `tackler-role=state`, and every planned object outside the organization baseline (spec `organization-baseline`) and the folder `units` is in the seed project the inputs name

#### Scenario: Accounts, pool, provider and secrets have main's names
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the only service accounts are FAST's `iac-org-ro`, `iac-org-rw`, `iac-pf-ro`, `iac-pf-rw`, `iac-github-ro`, `iac-github-rw`, `iac-weave-ro` and `iac-weave-rw` and the sign-in service's `tackler-web`, the pool is `github`, the provider `tackler`, the secrets `gandi-read` and `gandi-write`, and the custom roles include `tacklerKeyImporter`, `tacklerImportJobs` and `tacklerKeyLister`

#### Scenario: The baseline's objects have main's names
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** the folder is `foundation`, the logs project's display name `t49-prod-audit-logs-0` (FAST's), the log bucket and the organization sink `audit-logs`, and the dataset `billing_export`

#### Scenario: The logs project's ID is the only random name
- **WHEN** stage 0 is applied with stand-in providers and the test inputs
- **THEN** besides one kept name per stage's state key and one per FAST state bucket, the logs project's ID is the only name or ID stage 0 generated, and it matches `^t49-[a-z0-9]{6}$`
- **AND** every state key has the name the inputs give

#### Scenario: A key name that is not opaque is refused
- **WHEN** stage 0 is planned with the test inputs but the state key name of `1-resman` set to `resman-state`
- **THEN** the plan fails naming that input, and nothing is planned

#### Scenario: Objects are marked as stage 0's
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned object that takes labels carries `managed-by=tackler` and `tackler-stage=0-org-setup`, and none carries `tackler-root`

### Requirement: Permanent objects can't be destroyed by a plan
A plan of stage 0 that would destroy or replace a KMS key, the state bucket, one of FAST's three
state buckets, the folder `foundation`, the logs project or the seed project SHALL fail.

#### Scenario: Destroying a key or the bucket fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again with a state key name or the bucket name changed
- **THEN** that plan fails because the object can't be destroyed

#### Scenario: Replacing foundation or the logs project fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the folder `foundation`, and again asking to replace the logs project
- **THEN** each plan fails because the object can't be destroyed

#### Scenario: Replacing a FAST state bucket fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the bucket `iac-org-state`
- **THEN** that plan fails because the object can't be destroyed

#### Scenario: Replacing the seed project fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the seed project
- **THEN** that plan fails because the object can't be destroyed

### Requirement: A stage's access is tested without Google Cloud
Each stage's planned grants SHALL be tested with stand-in providers, as part of the behaviour
tests, with no Google, GitHub or Gandi credential and no call to them.

#### Scenario: The stage tests run without credentials
- **WHEN** the behaviour tests run with no Google credential in the environment
- **THEN** the tests of stage 0's planned access run and pass

### Requirement: Stage code grants access one member at a time
Every stage's code SHALL grant access only with resources that add one member to one role on
one object. It SHALL use no resource that sets an object's whole access policy, all members of
a role, a whole audit-log configuration or a whole access-control list. This can change only by
a change of its own that names the need.

#### Scenario: No stage uses an authoritative IAM or ACL resource
- **WHEN** the code under every `tofu/<n>-<name>/` directory, its modules included, is read
- **THEN** it declares no `google_*_iam_policy`, `google_*_iam_binding` or `google_*_iam_audit_config` resource, no `google_iam_policy` data source, and no `google_storage_bucket_acl`, `google_storage_object_acl` or `google_storage_default_object_acl` resource
- **AND** it declares at least one grant, each of type `google_*_iam_member`

### Requirement: Stage 0 turns on the seed project's APIs its objects use
Stage 0 SHALL turn on, in the seed project, each API its objects use, one API per object, and
a plan of stage 0 SHALL never turn an API off.

#### Scenario: The APIs stage 0 uses are turned on in the seed project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the APIs `iam.googleapis.com`, `iamcredentials.googleapis.com`, `sts.googleapis.com`, `cloudkms.googleapis.com`, `storage.googleapis.com`, `secretmanager.googleapis.com`, `cloudresourcemanager.googleapis.com`, `cloudbilling.googleapis.com`, `serviceusage.googleapis.com`, `orgpolicy.googleapis.com`, `logging.googleapis.com`, `essentialcontacts.googleapis.com`, `artifactregistry.googleapis.com`, `run.googleapis.com`, `billingbudgets.googleapis.com` and `monitoring.googleapis.com` are turned on in the seed project the inputs name, each as its own planned object

#### Scenario: An API stage 0 stops managing stays on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned API object is set to leave its API on when the object is removed from stage 0 or destroyed, and to leave on the APIs that depend on it

### Requirement: Stage 0 makes the `units` folder
Stage 0 SHALL make the folder `units` directly under the organization its inputs name, and
SHALL grant the roles `config/gcp/org-setup/folders/units/.config.yaml` gives under `stages` on that folder. It SHALL
take no input naming the folder.

#### Scenario: The units folder is made under the organization
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a folder named `units` is planned directly under the organization the inputs name

#### Scenario: Stage 0 needs no units folder input
- **WHEN** stage 0 is planned with the test inputs, which name no `units` folder
- **THEN** the plan succeeds

### Requirement: Each GitHub module holds only its own credential
In stage 2, every GitHub resource SHALL be in a module that is given exactly one GitHub provider
configuration, its own, whose token comes only from that module's token input. No GitHub
provider configuration SHALL be without a module's name (no default). The stage tests SHALL
fail on code that breaks this.

#### Scenario: The labels module holds only the labels credential
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** the module `labels` is given exactly one GitHub provider configuration, whose token is the input `token_labels` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: The repos module holds only the repos credential
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** the module `repos` is given exactly one GitHub provider configuration, whose token is the input `token_repos` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: The planning module holds only the planning credential
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** the module `planning` is given exactly one GitHub provider configuration, whose token is the input `token_planning` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: Stage 2 has no default GitHub provider configuration
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** every GitHub provider configuration has an alias, which names the module it is given to

#### Scenario: Code that would borrow a credential fails the check
- **WHEN** the stage tests check copies of `tofu/2-github/` with, in turn, a `github_label` resource in the stage's own code outside any module, a module with a `github_label` resource called without a provider configuration, a GitHub provider configuration without an alias, and the labels configuration's token set to the input `token_repos`
- **THEN** each time the check fails, naming the planted resource, module or configuration

#### Scenario: The projects' module holds no GitHub credential
- **WHEN** the code under `tofu/2-project-factory/` is read, its modules included
- **THEN** the module that makes the unit projects is given no GitHub provider configuration and declares no GitHub resource, and no GitHub module is given a Google provider configuration of its own

### Requirement: Module tokens are ephemeral inputs
Every token input of stage 2 SHALL be ephemeral and sensitive, so no token is kept in a saved
plan or in the state.

#### Scenario: The labels token is ephemeral
- **WHEN** the code under `tofu/2-github/` is read
- **THEN** the input `token_labels` is declared with `ephemeral = true` and `sensitive = true`, and so is every other input whose name starts with `token_`

### Requirement: Stage 0 makes the sign-in App's secret, never a version
Stage 0 SHALL make the Secret Manager secret `github-app-signin` in the seed project, kept in the stage's location, and SHALL declare no secret version of any secret, so that no secret's value is ever in its plan or state.

#### Scenario: The sign-in secret is planned without a value
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a secret `github-app-signin` is planned in the seed project the inputs name, replicated only in the location the inputs name
- **AND** no secret version is planned

#### Scenario: Stage code declares no secret version
- **WHEN** the code of stage 0 is read
- **THEN** it declares no Secret Manager secret version resource and no input that holds a secret's value

### Requirement: A state key the inputs don't name gets a kept random name
Stage 0 SHALL keep in its state one name for each stage's state key, `t49-` and six lowercase
letters or digits, made once. A state key the inputs don't name (a stage added after the
bootstrap run, whose key isn't on the key ring yet) SHALL take that name; a key the inputs name
keeps the inputs' name. `state_keys` SHALL name stage 0's own key and no stage that doesn't exist.

#### Scenario: A state key the inputs don't name is named anew
- **WHEN** stage 0 is applied with stand-in providers and the test inputs but no state key name for `2-github`, then planned again the same way
- **THEN** the state key of `2-github` is named `t49-` and six lowercase letters or digits, labelled `tackler-role=state-2-github`
- **AND** a second plan keeps that name

#### Scenario: Stage 0's own key must be named
- **WHEN** stage 0 is planned with the test inputs but no state key name for `0-org-setup`, and again with a name for a stage `3-nothing` that doesn't exist
- **THEN** the plan fails naming `state_keys`, and nothing is planned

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

### Requirement: Stage 0 makes FAST's IaC service accounts
Beside the `tackler-*` accounts, stage 0 SHALL make FAST's IaC service accounts in the seed
project, a read-only and a read-write one per stage: `iac-org-ro` and `iac-org-rw` (stage 0),
`iac-pf-ro` and `iac-pf-rw` (stage `2-project-factory`), `iac-github-ro` and
`iac-github-rw` (the GitHub and sign-in stage) and `iac-weave-ro` and `iac-weave-rw` (stage `3-weave`), each with FAST's display name.

#### Scenario: Every stage's accounts are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** eight more service accounts are planned in the seed project the inputs name: `iac-org-ro`, `iac-org-rw`, `iac-pf-ro`, `iac-pf-rw`, `iac-github-ro`, `iac-github-rw`, `iac-weave-ro` and `iac-weave-rw`
- **AND** their display names are `IaC service account for <org setup|project factory|GitHub|weave> (<read-only|read-write>).`

### Requirement: Stage 0 makes the later stages' managed folders
Stage 0 SHALL make a managed folder per later stage in the bucket `iac-stage-state`,
`2-project-factory/`, `2-github/` (the GitHub and sign-in stage's name in FAST's pattern) and `3-weave/`, and
no custom storage role.

#### Scenario: The managed folders are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the managed folders `2-project-factory/`, `2-github/` and `3-weave/` are planned in the bucket labelled `tackler-role=iac-stage-state`, and no other managed folder
- **AND** no custom role `storageViewer` is planned

### Requirement: Stage 0 holds the seed project and gives it FAST's display name
Stage 0 SHALL hold the seed project the inputs name, with the display name the configuration
gives (`t49-prod-iac-core-0`, FAST's) and exactly the labels `managed-by=tackler`,
`tackler-stage=0-org-setup`, `tackler-role=seed`, `integrity-tier=control` and
`data-class=internal`. A plan SHALL never move the seed project or change its billing.

#### Scenario: The seed project is planned with FAST's display name
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** one project with ID `t49-seedaa` and display name `t49-prod-iac-core-0` is planned
- **AND** it carries exactly the labels `managed-by=tackler`, `tackler-stage=0-org-setup`, `tackler-role=seed`, `integrity-tier=control` and `data-class=internal`

#### Scenario: The seed project stays where it is
- **WHEN** stage 0 is planned with the test inputs against a state holding only the seed project, as an import records it: in folder `123456789012`, linked to billing account `AAAAAA-BBBBBB-DDDDDD`, with display name `t49-seed` and the configured labels
- **THEN** the plan updates the seed project in place, changing only its display name, and destroys nothing

### Requirement: A stage reads only its inputs and what stage 0 hands on while it is planned
No stage's code SHALL read Google Cloud, GitHub or Gandi while it is planned. What a stage needs
to know about existing objects SHALL come from its inputs or from values stage 0 hands on in
`iac-outputs`.

#### Scenario: Stage 0 has no data source
- **WHEN** the code under `tofu/0-org-setup/` is read
- **THEN** it declares no data source of the Google, GitHub or Gandi providers

#### Scenario: Stage 2 reads only what stage 0 hands on
- **WHEN** the code under `tofu/2-project-factory/` is read, its modules included
- **THEN** its only data source of the Google, GitHub or Gandi providers or of Tackler's own provider reads the object `tfvars/0-org-setup.auto.tfvars.json` of the bucket its input `outputs_bucket` names

#### Scenario: The seed project's number comes from an input
- **WHEN** stage 0 is planned with the test inputs, whose seed project number is `123456789012`
- **THEN** every planned grant to the `plan` environment or to approved runs names the identity pool under `projects/123456789012/`

#### Scenario: A missing input stops the plan
- **WHEN** stage 0 is planned with the test inputs but without the seed project number
- **THEN** the plan fails naming the missing input, and nothing is planned

### Requirement: Stage 0 hands on the folders' IDs in iac-outputs
When applied, stage 0 SHALL write the ID of the folder `units` it makes and the IDs of the unit
folders it makes to FAST's bucket `iac-outputs`, as the JSON object
`tfvars/0-org-setup.auto.tfvars.json`: the `units` folder's numeric ID under `units_folder`,
each unit folder's numeric ID under `units` by the unit's name. It SHALL hand on nothing else
and nothing secret.

#### Scenario: The handed-on values are written to iac-outputs
- **WHEN** stage 0 is planned with the test inputs, the repository's `config/gcp/project-factory/`, a stand-in `units` folder whose ID is `111111111111` and a stand-in unit folder `weave` whose ID is `222222222222`
- **THEN** one object `tfvars/0-org-setup.auto.tfvars.json` is planned in the bucket `iac-outputs`, with content type `application/json`
- **AND** its content is exactly `{"units":{"weave":"222222222222"},"units_folder":"111111111111"}`

#### Scenario: Stage 0 hands on nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no other object is planned in any bucket

### Requirement: The old state bucket empties itself
The old state bucket SHALL delete each file 7 days after it was written, keeping it as an older
version, and SHALL delete an older version for good 30 days after it was replaced or deleted. No
bucket that holds a stage's state or what a stage hands on SHALL delete anything by itself.

#### Scenario: The old state bucket deletes its files after a kept copy
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the bucket the inputs name keeps versions and has exactly two lifecycle rules: one deletes current files 7 days old, one deletes older versions 30 days after they stopped being current

#### Scenario: FAST's state buckets delete nothing
- **WHEN** stage 0 is planned with the test inputs
- **THEN** none of `iac-org-state`, `iac-stage-state` and `iac-outputs` has a lifecycle rule

### Requirement: Stage 0 makes the secrets for Tackler's own keys, never a version
Stage 0 SHALL make the Secret Manager secrets `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key` in the seed project, kept in
the stage's location, and no version of them: the keys are added by hand.

#### Scenario: The secrets for Tackler's own keys are planned without a value
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the secrets `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key` are planned in the seed project the inputs name, replicated only in the location the inputs name
- **AND** no secret version is planned
