## MODIFIED Requirements

### Requirement: Kept objects are named from inputs, never anew
Every object of stage 0 that `00-kept-from-main` keeps SHALL take its name or ID from the stage's
inputs or configuration, as main names it; the stage SHALL generate no random name but the logs
project's ID, made once and kept in its state (spec `organization-baseline`), for the reason
unit projects have, and the state keys' kept names (next requirement). Stage 2's random project
IDs (spec `unit-projects`) are intended too.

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
- **THEN** besides one kept name per stage's state key, the logs project's ID is the only name or ID stage 0 generated, and it matches `^t49-[a-z0-9]{6}$`
- **AND** every state key has the name the inputs give

#### Scenario: A key name that is not opaque is refused
- **WHEN** stage 0 is planned with the test inputs but the state key name of `1-resman` set to `resman-state`
- **THEN** the plan fails naming that input, and nothing is planned

#### Scenario: Objects are marked as stage 0's
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned object that takes labels carries `managed-by=tackler` and `tackler-stage=0-bootstrap`, and none carries `tackler-root`

## ADDED Requirements

### Requirement: A state key the inputs don't name gets a kept random name
Stage 0 SHALL keep in its state one name for each stage's state key, `t49-` and six lowercase
letters or digits, made once. A state key the inputs don't name (a stage added after the
bootstrap run, whose key isn't on the key ring yet) SHALL take that name; a key the inputs name
keeps the inputs' name. `state_keys` SHALL name stage 0's own key and no stage that doesn't exist.

#### Scenario: A state key the inputs don't name is named anew
- **WHEN** stage 0 is applied with stand-in providers and the test inputs but no state key name for `2-workloads`, then planned again the same way
- **THEN** the state key of `2-workloads` is named `t49-` and six lowercase letters or digits, labelled `tackler-role=state-2-workloads`
- **AND** a second plan keeps that name

#### Scenario: Stage 0's own key must be named
- **WHEN** stage 0 is planned with the test inputs but no state key name for `0-bootstrap`, and again with a name for a stage `3-nothing` that doesn't exist
- **THEN** the plan fails naming `state_keys`, and nothing is planned

