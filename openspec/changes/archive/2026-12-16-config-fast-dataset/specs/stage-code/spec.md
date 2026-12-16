## MODIFIED Requirements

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

## ADDED Requirements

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
