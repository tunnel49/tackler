# stage-code Specification

## Purpose

Rules every stage's code under `tofu/<n>-<name>/` follows, so that planning it reads nothing
live, kept objects keep their names, and its access can be tested without Google Cloud.

## Requirements

### Requirement: Kept objects are named from inputs, never anew
Every object of stage 0 that `00-kept-from-main` keeps SHALL take its name or ID from the stage's
inputs or configuration, as main names it; the stage SHALL generate no random name but the logs
project's ID, made once and kept in its state (spec `organization-baseline`), for the reason
unit projects have. Stage 2's random project IDs (spec `unit-projects`) are intended too.

#### Scenario: Keys, ring, bucket and project come from the inputs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the key ring, the three state keys and the four App keys have the names the inputs give, each key labelled `tackler-role=state-<stage directory>` or `tackler-role=app-<role>`
- **AND** the bucket has the name the inputs give, with label `tackler-role=state`, and every planned object outside the organization baseline (spec `organization-baseline`) and the folder `units` is in the seed project the inputs name

#### Scenario: Accounts, pool, provider and secrets have main's names
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the accounts are `tackler-<bootstrap|resman|workloads>-<ro|rw>`, the pool `github`, the provider `tackler`, the secrets `gandi-read` and `gandi-write`, and the custom roles `tacklerKeyImporter`, `tacklerImportJobs` and `tacklerKeyLister`

#### Scenario: The baseline's objects have main's names
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** the folder is `foundation`, the logs project's display name `t49-logs`, the log bucket and the organization sink `audit-logs`, and the dataset `billing_export`

#### Scenario: The logs project's ID is the only random name
- **WHEN** stage 0 is applied with stand-in providers and the test inputs
- **THEN** the logs project's ID is the only name or ID stage 0 generated, and it matches `^t49-[a-z0-9]{6}$`

#### Scenario: A key name that is not opaque is refused
- **WHEN** stage 0 is planned with the test inputs but the state key name of `1-resman` set to `resman-state`
- **THEN** the plan fails naming that input, and nothing is planned

#### Scenario: Objects are marked as stage 0's
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned object that takes labels carries `managed-by=tackler` and `tackler-stage=0-bootstrap`, and none carries `tackler-root`

### Requirement: Permanent objects can't be destroyed by a plan
A plan of stage 0 that would destroy or replace a KMS key, the state bucket, the folder
`foundation` or the logs project SHALL fail.

#### Scenario: Destroying a key or the bucket fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again with a state key name or the bucket name changed
- **THEN** that plan fails because the object can't be destroyed

#### Scenario: Replacing foundation or the logs project fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the folder `foundation`, and again asking to replace the logs project
- **THEN** each plan fails because the object can't be destroyed

### Requirement: A stage's access is tested without Google Cloud
Each stage's planned grants SHALL be tested with stand-in providers, as part of the behaviour
tests, with no Google, GitHub or Gandi credential and no call to them.

#### Scenario: The stage tests run without credentials
- **WHEN** the behaviour tests run with no Google credential in the environment
- **THEN** the tests of stage 0's and stage 1's planned access run and pass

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
- **THEN** the APIs `iam.googleapis.com`, `iamcredentials.googleapis.com`, `sts.googleapis.com`, `cloudkms.googleapis.com`, `storage.googleapis.com`, `secretmanager.googleapis.com`, `cloudresourcemanager.googleapis.com`, `cloudbilling.googleapis.com`, `serviceusage.googleapis.com`, `orgpolicy.googleapis.com`, `logging.googleapis.com`, `essentialcontacts.googleapis.com`, `artifactregistry.googleapis.com` and `run.googleapis.com` are turned on in the seed project the inputs name, each as its own planned object

#### Scenario: An API stage 0 stops managing stays on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned API object is set to leave its API on when the object is removed from stage 0 or destroyed, and to leave on the APIs that depend on it

### Requirement: Stage 0 makes the `units` folder
Stage 0 SHALL make the folder `units` directly under the organization its inputs name, and
SHALL grant on that folder the roles that `iam_by_principals` gives in
`config/gcp/org-setup/folders/units/.config.yaml`. That file's `name` SHALL be `units`; any
other name SHALL be refused, naming the file, and nothing SHALL be planned (a rename is not
this file's to make). It SHALL take no input naming the folder.

#### Scenario: The units folder is made under the organization
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a folder named `units` is planned directly under the organization the inputs name

#### Scenario: Stage 0 needs no units folder input
- **WHEN** stage 0 is planned with the test inputs, which name no `units` folder
- **THEN** the plan succeeds

#### Scenario: Another name for the units folder is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration whose `folders/units/.config.yaml` gives `name: Teams`
- **THEN** the plan fails with a message that names `folders/units/.config.yaml` and `Teams`
- **AND** nothing is planned

### Requirement: Stage 0 hands on the `units` folder's ID
When applied, stage 0 SHALL write the ID of the folder `units` it makes to the state bucket its
inputs name, as the JSON object `outputs/0-bootstrap.json` with the folder's numeric ID under
`units_folder`, and SHALL hand on nothing else and nothing secret.

#### Scenario: The units folder's ID is handed on
- **WHEN** stage 0 is planned with the test inputs and a stand-in `units` folder whose ID is `111111111111`
- **THEN** one object `outputs/0-bootstrap.json` is planned in the state bucket the inputs name, with content type `application/json`
- **AND** its content is exactly `{"units_folder":"111111111111"}`

#### Scenario: Stage 0 hands on nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no other planned object in the state bucket is under `outputs/`

### Requirement: Each GitHub module holds only its own credential
In stage 2, every GitHub resource SHALL be in a module that is given exactly one GitHub provider
configuration, its own, whose token comes only from that module's token input. No GitHub
provider configuration SHALL be without a module's name (no default). The stage tests SHALL
fail on code that breaks this.

#### Scenario: The labels module holds only the labels credential
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** the module `labels` is given exactly one GitHub provider configuration, whose token is the input `token_labels` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: The repos module holds only the repos credential
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** the module `repos` is given exactly one GitHub provider configuration, whose token is the input `token_repos` and whose owner is the input `owner`
- **AND** the module declares no provider configuration of its own, and no other module is given that configuration

#### Scenario: Stage 2 has no default GitHub provider configuration
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** every GitHub provider configuration has an alias, which names the module it is given to

#### Scenario: Code that would borrow a credential fails the check
- **WHEN** the stage tests check copies of `tofu/2-workloads/` with, in turn, a `github_label` resource in the stage's own code outside any module, a module with a `github_label` resource called without a provider configuration, a GitHub provider configuration without an alias, and the labels configuration's token set to the input `token_repos`
- **THEN** each time the check fails, naming the planted resource, module or configuration

#### Scenario: The projects' module holds no GitHub credential
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** the module that makes the unit projects is given no GitHub provider configuration and declares no GitHub resource, and no GitHub module is given a Google provider configuration of its own

### Requirement: Module tokens are ephemeral inputs
Every token input of stage 2 SHALL be ephemeral and sensitive, so no token is kept in a saved
plan or in the state.

#### Scenario: The labels token is ephemeral
- **WHEN** the code under `tofu/2-workloads/` is read
- **THEN** the input `token_labels` is declared with `ephemeral = true` and `sensitive = true`, and so is every other input whose name starts with `token_`

### Requirement: A stage reads only its inputs and handed-on values while it is planned
No stage's code SHALL read Google Cloud, GitHub or Gandi while it is planned. What a stage needs
to know about existing objects SHALL come from its inputs or from values an earlier stage hands
on in the state bucket.

#### Scenario: Stage 0 has no data source
- **WHEN** the code under `tofu/0-bootstrap/` is read
- **THEN** it declares no data source of the Google, GitHub or Gandi providers

#### Scenario: Stage 1 reads only what stage 0 handed on
- **WHEN** the code under `tofu/1-resman/` is read
- **THEN** its only data source of the Google, GitHub or Gandi providers reads the object `outputs/0-bootstrap.json` of the state bucket its inputs name

#### Scenario: Stage 2 reads only what stage 1 handed on
- **WHEN** the code under `tofu/2-workloads/` is read, its modules included
- **THEN** its only data source of the Google, GitHub or Gandi providers or of Tackler's own provider reads the object `outputs/1-resman.json` of the state bucket its inputs name

#### Scenario: The seed project's number comes from an input
- **WHEN** stage 0 is planned with the test inputs, whose seed project number is `123456789012`
- **THEN** every planned grant to the `plan` environment or to approved runs names the identity pool under `projects/123456789012/`

#### Scenario: A missing input stops the plan
- **WHEN** stage 0 is planned with the test inputs but without the seed project number
- **THEN** the plan fails naming the missing input, and nothing is planned

### Requirement: Stage 0 makes the sign-in App's secret, never a version
Stage 0 SHALL make the Secret Manager secret `github-app-signin` in the seed project, kept in the stage's location, and SHALL declare no secret version of any secret, so that no secret's value is ever in its plan or state.

#### Scenario: The sign-in secret is planned without a value
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a secret `github-app-signin` is planned in the seed project the inputs name, replicated only in the location the inputs name
- **AND** no secret version is planned

#### Scenario: Stage code declares no secret version
- **WHEN** the code of stage 0 is read
- **THEN** it declares no Secret Manager secret version resource and no input that holds a secret's value

### Requirement: The configuration is FAST's dataset and nothing else
Tackler's Google Cloud configuration SHALL be two datasets in FAST's layout,
`config/gcp/org-setup/` and `config/gcp/project-factory/`. A stage's plan SHALL fail, naming the
file and key, and plan nothing, when the part of a dataset it reads holds a file it doesn't
read, a file that isn't a YAML mapping (a file of comments only is an empty one), or a key it
doesn't apply; stage 0's SHALL also fail so for a file in `config/gcp/` outside the two
datasets.

#### Scenario: The old configuration file is refused
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration plus a file `config/gcp/org.yaml`
- **THEN** the plan fails with a message that names `config/gcp/org.yaml`
- **AND** nothing is planned

#### Scenario: A FAST key Tackler doesn't apply is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration whose `projects/core/log-0.yaml` also holds `services`
- **THEN** the plan fails with a message that names `projects/core/log-0.yaml` and `services`
- **AND** nothing is planned

#### Scenario: A FAST file Tackler doesn't read is refused
- **WHEN** stage 0 is planned with the test inputs and a configuration that also holds `projects/core/billing-0.yaml`
- **THEN** the plan fails with a message that names `projects/core/billing-0.yaml`
- **AND** nothing is planned

#### Scenario: A dataset file that isn't a YAML mapping is refused
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration but `organization/org-policies/iam.yaml` not valid YAML, and again holding a list; stage 1 likewise with `folders/weave/.config.yaml`; and stage 2 likewise with the test projects' `projects/weave/example.yaml`
- **THEN** each time the plan fails with a message that names that file
- **AND** nothing is planned

#### Scenario: A project key Tackler doesn't apply is refused
- **WHEN** stage 2 is planned with the stage 2 test inputs and a project file `projects/weave/example.yaml` that also holds `iam`
- **THEN** the plan fails with a message that names `projects/weave/example.yaml` and `iam`
- **AND** nothing is planned

#### Scenario: A file stage 2 doesn't read is refused
- **WHEN** stage 2 is planned with the stage 2 test inputs and the test projects plus the files `projects/stray.yaml`, `projects/weave/other.yml` and `projects/weave/sub/deep.yaml`
- **THEN** the plan fails with a message that names each of the three files
- **AND** nothing is planned

#### Scenario: The repository's configuration is read whole
- **WHEN** stage 0, stage 1 and stage 2 are each planned with their test inputs and the repository's `config/gcp/`
- **THEN** each plan succeeds

### Requirement: Moving the configuration changes no planned object
Each stage SHALL plan, from the repository's configuration in the dataset layout, the same
objects at the same addresses with the same values as it planned from `config/gcp/org.yaml` and
`config/gcp/units.yaml` before the move, so its plan against the live state shows no change.

#### Scenario: Stage 0 plans what it planned before the move
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/`
- **THEN** its planned objects, by address and values, are exactly those of stage 0's plan with the same inputs recorded before the move

#### Scenario: The bootstrap set is the same
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/`, limited to the addresses in `bootstrap.targets`
- **THEN** its planned objects are exactly those of the limited plan recorded before the move

#### Scenario: Stage 1 plans what it planned before the move
- **WHEN** stage 1 is planned with its test inputs and the repository's `config/gcp/`
- **THEN** its planned objects, by address and values, are exactly those recorded before the move

#### Scenario: Stage 2 plans what it planned before the move
- **WHEN** stage 2 is planned with its test inputs and the repository's `config/gcp/`
- **THEN** its planned objects, by address and values, are exactly those recorded before the move
