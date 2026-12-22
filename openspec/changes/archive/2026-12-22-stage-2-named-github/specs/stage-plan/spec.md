## ADDED Requirements

### Requirement: Stage 2-github's key is found under its former label until it is relabelled
Until a key of the key ring is labelled `tackler-role=state-2-github`, the command SHALL find stage
`2-github`'s state key as the one key under its former label `tackler-role=state-2-workloads`, as
the stage's state key and as `2-github` in stage `0-org-setup`'s `state_keys`. When a key is under
each of the two labels, it SHALL stop, naming both labels.

#### Scenario: Plan gives stage 0 stage 2-github's key found under its former label
- **WHEN** a valid run is made for stage `0-org-setup` and `key-2` is labelled `tackler-role=state-2-workloads`
- **THEN** the command exits 0, and OpenTofu gets `key-2` as `2-github` in `state_keys`

#### Scenario: Plan finds stage 2-github's key under its former label
- **WHEN** a Plan run plans stage `2-github` and `key-2` is labelled `tackler-role=state-2-workloads`
- **THEN** the command exits 0, and every OpenTofu step of the stage encrypts with `key-2`

#### Scenario: Two keys under stage 2-github's labels stop the run
- **WHEN** a valid run is made for stage `0-org-setup` and one key is labelled `tackler-role=state-2-github` and another `tackler-role=state-2-workloads`
- **THEN** it stops with a message that contains both labels
- **AND** it calls no `tofu`

## MODIFIED Requirements

### Requirement: The plan reads nothing but its own stage's state and the names of the keys
The command SHALL read, in Google Cloud, only its own stage's state object (its generation, and
the state OpenTofu reads through the stage's backend), the object an earlier stage hands on, the key
ring's keys with their labels, for `2-github` the App keys' version states, and what spec
`state-move` lets a stage read. It SHALL read nothing else: no key material, no other object of
the ring, no bucket setting, no other state.

#### Scenario: Only the stage's own state is read
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the only state read is `gs://example-state/2-project-factory/default.tfstate`, and OpenTofu is run only in `tofu/2-project-factory/`, with its backend in bucket `example-state` under prefix `2-project-factory`
- **AND** the only other object of the bucket read is `gs://example-state/outputs/0-bootstrap.json`
- **AND** the only Cloud KMS read is one listing of the keys of `projects/example-seed/locations/europe-north1/keyRings/example-ring`, and nothing that is run reads a key's versions, the bucket's settings or another stage's state

#### Scenario: Another stage's state is not read
- **WHEN** `stage plan 2-project-factory` is run with valid settings and `tofu/2-project-factory/` exists
- **THEN** the only state read is `gs://example-state/2-project-factory/default.tfstate`, and no state or prefix of stage `1-resman` is read (`gs://example-state/1-resman/…`)
- **AND** the only other object of the bucket read is `gs://example-state/outputs/0-bootstrap.json`, so `gs://example-state/outputs/2-project-factory.json` is not read

#### Scenario: Stage 2 reads only the App keys' versions
- **WHEN** `stage plan 2-github` is run with valid settings and `tofu/2-github/` exists
- **THEN** the only Cloud KMS reads are one listing of the key ring's keys and one listing of the versions of each of `app-readonly`, `app-repos`, `app-labels` and `app-planning`, made with the job's own sign-in
- **AND** no state key's versions are read, no key's material or public key is read, and nothing is signed

### Requirement: The plan uses only the stage's read-only access
The command SHALL plan stage `<n>-<name>`, reading its state included, with only the read-only
access of `tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`, obtained by the command
itself from the job's Google Cloud sign-in; the job need not be signed in as that account. When
that access can't be obtained, the command SHALL stop, naming the account, and make no plan.

#### Scenario: A stage is planned with its read-only access
- **WHEN** a valid run is made
- **THEN** the state of stage `2-project-factory` is read and its plan is made with only the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`

#### Scenario: The read-only access follows the stage
- **WHEN** `stage plan 2-github` is run with valid settings and `tofu/2-github/` exists
- **THEN** its state is read and its plan is made with only the read-only access of `tackler-github-ro@example-seed.iam.gserviceaccount.com`, and no other stage's access is obtained

#### Scenario: The job need not be signed in as the read-only account
- **WHEN** a valid run is made in a job signed in as an identity that may act as `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` but is not that account, such as the `plan` environment's
- **THEN** the stage is planned and the command exits 0

#### Scenario: The read-only access can't be obtained
- **WHEN** a valid run is made but the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`
- **AND** the stage's state is not read and it calls no `tofu`

### Requirement: Stage 0 is given the names of its keys
When the stage is `0-org-setup`, OpenTofu SHALL get stage 0's inputs `state_keys` and `app_keys`
from the key ring's listing: each stage's and each App's key name (the last part of its resource
name), found by its label. A later stage's missing state key SHALL be left out of `state_keys`
(stage 0 names it, spec `stage-code`); any other missing key, or a doubled key, SHALL stop the
command. Other stages SHALL get neither input.

#### Scenario: Stage 0 gets its key names from the ring
- **WHEN** `stage plan 0-org-setup` is run with valid settings and `tofu/0-org-setup/` exists
- **THEN** OpenTofu gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf", "2-github" = "key-2"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`, and its encryption uses `…/cryptoKeys/key-0`

#### Scenario: A key stage 0 names is missing
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds no key labelled `tackler-role=app-planning`, and again none labelled `tackler-role=state-0-org-setup`
- **THEN** it stops with a message that contains `tackler-role=app-planning` (the first time) or `tackler-role=state-0-org-setup` (the second)
- **AND** the read-only access of `tackler-org-setup-ro@example-seed.iam.gserviceaccount.com` is not obtained and it calls no `tofu`

#### Scenario: A later stage's missing key is left out
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds no key labelled `tackler-role=state-2-github`
- **THEN** the command exits 0, and OpenTofu gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf"}` and the four App keys

#### Scenario: A doubled key stops it
- **WHEN** `stage plan 0-org-setup` is run with valid settings but the key ring holds two keys labelled `tackler-role=state-2-github`, `key-2` and `key-2b`
- **THEN** it stops with a message that contains `2 keys labelled tackler-role=state-2-github`, `key-2` and `key-2b`, and it calls no `tofu`

#### Scenario: A caller's key inputs are replaced
- **WHEN** `stage plan 0-org-setup` is run with valid settings and `TF_VAR_state_keys` and `TF_VAR_app_keys` set to other maps in its environment
- **THEN** OpenTofu gets the inputs found on the ring, not the caller's

#### Scenario: Other stages need and get no other key
- **WHEN** a valid run is made in which the key ring holds only `key-pf`, labelled `tackler-role=state-2-project-factory`, and `TF_VAR_state_keys` and `TF_VAR_app_keys` are set in its environment
- **THEN** the command exits 0, and OpenTofu gets neither input

### Requirement: A stage gets the settings it declares
For each input of this table the stage declares, OpenTofu SHALL get its setting's value:

| Input | Setting |
|---|---|
| `seed_project` | `SEED_PROJECT` |
| `seed_project_number` | `SEED_PROJECT_NUMBER` |
| `state_bucket` | `STATE_BUCKET` |
| `kms_key_ring` | `KEYRING` |
| `org_id` | `ORG_ID` |
| `billing_account` | `BILLING_ACCOUNT` |
| `alert_email` | `ALERT_EMAIL` |
| `repo_id` | `GITHUB_REPOSITORY_ID` |
| `owner_id` | `GITHUB_REPOSITORY_OWNER_ID` |
| `owner` | `GITHUB_REPOSITORY_OWNER` |

#### Scenario: Stage 0 gets its settings
- **WHEN** `stage plan 0-org-setup` is run with "the stage 0 settings": a valid run's plus `SEED_PROJECT_NUMBER=123456789012`, `ORG_ID=111122223333`, `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`, `ALERT_EMAIL=alerts@example.com`, `GITHUB_REPOSITORY_ID=987654321` and `GITHUB_REPOSITORY_OWNER_ID=12345678`, with `tofu/0-org-setup/` declaring every input of the table but `owner`
- **THEN** the command exits 0, and OpenTofu gets `seed_project` = `example-seed`, `seed_project_number` = `123456789012`, `state_bucket` = `example-state`, `kms_key_ring` = `projects/example-seed/locations/europe-north1/keyRings/example-ring`, `org_id` = `111122223333`, `billing_account` = `0A0A0A-1B1B1B-2C2C2C`, `alert_email` = `alerts@example.com`, `repo_id` = `987654321` and `owner_id` = `12345678`, besides `state_keys` and `app_keys`

#### Scenario: Stage 2 gets the owner's login
- **WHEN** `stage plan 2-github` is run with valid settings and `GITHUB_REPOSITORY_OWNER=tunnel49`, with `tofu/2-github/` declaring `owner`, and again with `GITHUB_REPOSITORY_OWNER` unset
- **THEN** the first time the command exits 0 and OpenTofu gets `owner` = `tunnel49`
- **AND** the second time it stops with a message that names `GITHUB_REPOSITORY_OWNER`, and calls neither `gcloud` nor `tofu`

#### Scenario: Stage 0 stops without the alert address
- **WHEN** `stage plan 0-org-setup` is run with the stage 0 settings but `ALERT_EMAIL` unset
- **THEN** it stops with a message that names `ALERT_EMAIL`, and calls neither `gcloud` nor `tofu`

### Requirement: Stage 2 leaves out a module whose App isn't ready
When planning `2-github`, the command SHALL leave out of the plan each module with a GitHub
credential (`repos`, `labels`, `planning`) whose App, or the read-only App, isn't ready, and plan
the rest. An App `<role>` is ready when `config/github/apps/<role>.json` is its manifest,
`<role>.client-id` beside it holds a client ID, and the one key labelled `tackler-role=app-<role>`
has an enabled version. Nothing in a module left out is planned.

#### Scenario: Every App is ready
- **WHEN** `stage plan 2-github` is run with valid settings, `tofu/2-github/` exists, `config/github/apps/` holds main's manifests and client IDs, and each App key has an enabled version
- **THEN** no module is left out: OpenTofu plans the whole stage

#### Scenario: A module's App isn't ready
- **WHEN** a run as in "Every App is ready" is made, but `config/github/apps/planning.client-id` is missing, and again but the key labelled `tackler-role=app-planning` has no enabled version (only a version pending import, disabled or destroyed), and again but no key carries that label
- **THEN** each time the command exits 0, module `planning` is left out of the plan (design.md of `missing-app-blocks-only-its-modules`, Decision 1), and modules `repos` and `labels` and everything outside the modules are planned

#### Scenario: The read-only App isn't ready
- **WHEN** a run as in "Every App is ready" is made, but the key labelled `tackler-role=app-readonly` has no enabled version
- **THEN** the command exits 0 and modules `repos`, `labels` and `planning` are all left out, and everything outside them is planned

#### Scenario: A module left out reports no changes
- **WHEN** a run as in "A module's App isn't ready" (no client ID) is made in which the stage's state holds objects of `module.planning` that its code would change, and `tofu show -json` lists changes only at `module.labels`
- **THEN** `GITHUB_OUTPUT` holds `changes=true` and `modules=labels`

#### Scenario: Other stages check no App
- **WHEN** a valid run is made with no `config/github/apps/` and a key ring whose App keys have no enabled version
- **THEN** the command exits 0, no module is left out and no key's versions are read

### Requirement: The run page names each module left out and what to do
When stage 2 leaves out a module, the command SHALL append after the stage's section a section
naming each module left out, its App, what is missing, and where to fix it: the sign-in page's
`/setup?app=<App>` (`/setup` when the App's manifest can't be read), and `Setup · Import an App
key` when the App's key is what is missing. When no module is left out, it SHALL append no such
section.

#### Scenario: A module left out for its client ID
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/planning.client-id` missing
- **THEN** `GITHUB_STEP_SUMMARY` gains, after the section `## Stage 2-github`, a section that starts with `## Stage 2-github: modules left out` and holds a line that starts with `` - `planning` `` and contains `t49-tackler-tracking`, `config/github/apps/planning.client-id` and `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`
- **AND** no line in it names `repos` or `labels`, and no line contains `tunnel49.github.io`

#### Scenario: A module left out for its key
- **WHEN** a run as in "A module's App isn't ready" is made with the key labelled `tackler-role=app-planning` holding no enabled version
- **THEN** the line for `planning` contains `tackler-role=app-planning`, `no enabled version`, `Setup · Import an App key` and `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`

#### Scenario: A module left out for its manifest
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/planning.json` missing
- **THEN** the line for `planning` contains `config/github/apps/planning.json` and `https://tackler-737222645890.europe-north1.run.app/setup`, and no `?app=`

#### Scenario: Modules left out for the read-only App
- **WHEN** a run as in "The read-only App isn't ready" is made
- **THEN** the section holds a line for each of `labels`, `planning` and `repos`, in that order, each containing `t49-tackler-plan` and `tackler-role=app-readonly`

#### Scenario: No section when nothing is left out
- **WHEN** a run as in "Every App is ready" is made
- **THEN** `GITHUB_STEP_SUMMARY` holds no line that starts with `## Stage 2-github: modules left out`

### Requirement: Stage 2 gets the sign-in image's digest as a setting
The input `signin_image` SHALL get the setting `SIGNIN_IMAGE` as the inputs of the table in "A
stage gets the settings it declares" get theirs: only when the stage declares it, a missing or
empty value stops the plan before anything is called, and a caller's own value never reaches
OpenTofu.

#### Scenario: Stage 2 gets the sign-in image's digest
- **WHEN** `stage plan 2-github` is run with valid settings, `GITHUB_REPOSITORY_OWNER=tunnel49` and `SIGNIN_IMAGE=sha256:` followed by 64 `a`, with `tofu/2-github/` declaring `signin_image`
- **THEN** the command exits 0 and OpenTofu gets `signin_image` = `sha256:` followed by 64 `a`

#### Scenario: Stage 2 stops without the image's digest
- **WHEN** `stage plan 2-github` is run as in "Stage 2 gets the sign-in image's digest" but with `SIGNIN_IMAGE` unset, and again empty
- **THEN** it stops with a message that names `SIGNIN_IMAGE`, and calls neither `gcloud` nor `tofu`

#### Scenario: Only a stage that declares it gets the digest
- **WHEN** a valid run is made with `SIGNIN_IMAGE` unset and `TF_VAR_signin_image=sha256:` followed by 64 `b` in its environment, `tofu/2-project-factory/` not declaring `signin_image`
- **THEN** the command exits 0, and OpenTofu gets no `signin_image`
- **AND** the caller's value reaches no `tofu` call
