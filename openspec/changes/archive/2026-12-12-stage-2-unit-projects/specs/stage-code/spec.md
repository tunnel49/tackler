## REMOVED Requirements

### Requirement: A stage reads nothing live while it is planned
**Reason**: Its scenario "Stage 2 has no data source" no longer holds: stage 2 now reads the
object stage 1 hands on, as stage 1 reads stage 0's. Replaced, with the same rule and that
scenario changed, by "A stage reads only its inputs and handed-on values while it is planned".
**Migration**: None; the rule is unchanged for stages 0 and 1.

## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Kept objects are named from inputs, never anew
Every object of stage 0 that `00-kept-from-main` keeps SHALL take its name or ID from the stage's
inputs or configuration, as main names it; the stage SHALL generate no random name. This rule is
stage 0's: stage 2's random project IDs, made once and kept in its state (spec `unit-projects`),
are intended.

#### Scenario: Keys, ring, bucket and project come from the inputs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the key ring, the three state keys and the four App keys have the names the inputs give, each key labelled `tackler-role=state-<stage directory>` or `tackler-role=app-<role>`
- **AND** the bucket has the name the inputs give, with label `tackler-role=state`, and every planned object is in the seed project the inputs name

#### Scenario: Accounts, pool, provider and secrets have main's names
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the accounts are `tackler-<bootstrap|resman|workloads>-<ro|rw>`, the pool `github`, the provider `tackler`, the secrets `gandi-read` and `gandi-write`, and the custom roles `tacklerKeyImporter`, `tacklerImportJobs` and `tacklerKeyLister`

#### Scenario: A key name that is not opaque is refused
- **WHEN** stage 0 is planned with the test inputs but the state key name of `1-resman` set to `resman-state`
- **THEN** the plan fails naming that input, and nothing is planned

#### Scenario: Objects are marked as stage 0's
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned object that takes labels carries `managed-by=tackler` and `tackler-stage=0-bootstrap`, and none carries `tackler-root`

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
