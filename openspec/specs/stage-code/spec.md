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
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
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
- **THEN** the APIs `iam.googleapis.com`, `iamcredentials.googleapis.com`, `sts.googleapis.com`, `cloudkms.googleapis.com`, `storage.googleapis.com`, `secretmanager.googleapis.com`, `cloudresourcemanager.googleapis.com`, `cloudbilling.googleapis.com`, `serviceusage.googleapis.com`, `orgpolicy.googleapis.com`, `logging.googleapis.com`, `essentialcontacts.googleapis.com`, `run.googleapis.com` and `artifactregistry.googleapis.com` are turned on in the seed project the inputs name, each as its own planned object

#### Scenario: An API stage 0 stops managing stays on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned API object is set to leave its API on when the object is removed from stage 0 or destroyed, and to leave on the APIs that depend on it

### Requirement: Stage 0 makes the `units` folder
Stage 0 SHALL make the folder `units` directly under the organization its inputs name, and
SHALL grant the roles `config/gcp/org.yaml` gives under `units_folder` on that folder. It SHALL
take no input naming the folder.

#### Scenario: The units folder is made under the organization
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a folder named `units` is planned directly under the organization the inputs name

#### Scenario: Stage 0 needs no units folder input
- **WHEN** stage 0 is planned with the test inputs, which name no `units` folder
- **THEN** the plan succeeds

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

### Requirement: Stage 0 makes the console's image repository, identity and secret
Stage 0 SHALL make, in the seed project and its region, the Docker repository `tackler`, the
service account `tackler-console` and the secret `console-github-client-secret`, replicated in the
region only, without any version: the secret's value never enters stage code or state.

#### Scenario: The console's objects are made
- **WHEN** stage 0 is planned with the test inputs
- **THEN** it plans the Docker repository `tackler` in `europe-north1` of the seed project, the service account `tackler-console` and the secret `console-github-client-secret` with one replica in `europe-north1`
- **AND** it plans no secret version, and no stage code holds a `google_secret_manager_secret_version`

### Requirement: Stage 0 runs the console on Cloud Run, from the image by digest
When given the console image's digest, stage 0 SHALL run the Cloud Run service `console` in the
region, from the image `<region>-docker.pkg.dev/<seed>/tackler/console@<digest>`, as
`tackler-console`, with 0 to 1 instances, a request timeout of at most a minute, public ingress
and the console's settings; without a digest it SHALL plan no service.

#### Scenario: The service runs the image by digest
- **WHEN** stage 0 is planned with the test inputs and `console_image` = `sha256:` followed by 64 hex digits
- **THEN** it plans the service `console` in `europe-north1` of the seed project, with that image by digest, the service account `tackler-console`, at least 0 and at most 1 instance, a timeout of at most 60 seconds, ingress from anywhere
- **AND** its settings name the console's address `https://console-<seed project number>.europe-north1.run.app`, the approver's GitHub ID from `config/gcp/org.yaml`, the organization from `repo`, and the secret `console-github-client-secret` of the seed project

#### Scenario: No digest, no service
- **WHEN** stage 0 is planned with the test inputs and no `console_image`
- **THEN** it plans no Cloud Run service and no grant on one

#### Scenario: A malformed digest is refused
- **WHEN** stage 0 is planned with `console_image` = `latest`
- **THEN** the plan fails with a message naming `console_image`
