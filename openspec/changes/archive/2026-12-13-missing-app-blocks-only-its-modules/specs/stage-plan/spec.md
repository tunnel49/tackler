## ADDED Requirements

### Requirement: Stage 2 leaves out a module whose App isn't ready
When planning `2-workloads`, the command SHALL leave out of the plan each module with a GitHub
credential (`repos`, `labels`, `planning`) whose App, or the read-only App, isn't ready, and plan
the rest. An App `<role>` is ready when `config/github/apps/<role>.json` is its manifest,
`<role>.client-id` beside it holds a client ID, and the one key labelled `tackler-role=app-<role>`
has an enabled version. Nothing in a module left out is planned.

#### Scenario: Every App is ready
- **WHEN** `stage plan 2-workloads` is run with valid settings, `tofu/2-workloads/` exists, `config/github/apps/` holds main's manifests and client IDs, and each App key has an enabled version
- **THEN** no module is left out: OpenTofu plans the whole stage

#### Scenario: A module's App isn't ready
- **WHEN** a run as in "Every App is ready" is made, but `config/github/apps/planning.client-id` is missing, and again but the key labelled `tackler-role=app-planning` has no enabled version (only a version pending import, disabled or destroyed), and again but no key carries that label
- **THEN** each time the command exits 0, module `planning` is left out of the plan (design.md, Decision 1), and modules `repos` and `labels` and everything outside the modules are planned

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
naming each module left out, its App, what is missing, and where to fix it: the App bootstrap
page https://tunnel49.github.io/loom/tackler/apps/, and `Setup · Import an App key` when the
App's key is what is missing. When no module is left out, it SHALL append no such section.

#### Scenario: A module left out for its client ID
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/planning.client-id` missing
- **THEN** `GITHUB_STEP_SUMMARY` gains, after the section `## Stage 2-workloads`, a section that starts with `## Stage 2-workloads: modules left out` and holds a line that starts with `` - `planning` `` and contains `t49-tackler-tracking`, `config/github/apps/planning.client-id` and `https://tunnel49.github.io/loom/tackler/apps/`
- **AND** no line in it names `repos` or `labels`

#### Scenario: A module left out for its key
- **WHEN** a run as in "A module's App isn't ready" is made with the key labelled `tackler-role=app-planning` holding no enabled version
- **THEN** the line for `planning` contains `tackler-role=app-planning`, `no enabled version`, `Setup · Import an App key` and `https://tunnel49.github.io/loom/tackler/apps/`

#### Scenario: Modules left out for the read-only App
- **WHEN** a run as in "The read-only App isn't ready" is made
- **THEN** the section holds a line for each of `labels`, `planning` and `repos`, in that order, each containing `t49-tackler-plan` and `tackler-role=app-readonly`

#### Scenario: No section when nothing is left out
- **WHEN** a run as in "Every App is ready" is made
- **THEN** `GITHUB_STEP_SUMMARY` holds no line that starts with `## Stage 2-workloads: modules left out`

### Requirement: App readiness that can't be read stops the plan
When the command can't tell whether an App key has an enabled version, it SHALL stop, naming the
key and holding Google's reason, rather than leave a module out or plan it.

#### Scenario: An App key's versions can't be listed
- **WHEN** a run as in "Every App is ready" is made, but listing the versions of the key labelled `tackler-role=app-labels` fails, `gcloud` printing `PERMISSION_DENIED: example-denial` on stderr
- **THEN** it stops with a message that contains `tackler-role=app-labels` and `PERMISSION_DENIED: example-denial`
- **AND** it calls no `tofu plan`

## MODIFIED Requirements

### Requirement: The plan reads nothing but its own stage's state and the names of the keys
The command SHALL read, in Google Cloud, only its own stage's state object (its generation, and
the state OpenTofu reads through the stage's backend), the object the previous stage hands on
(`outputs/0-bootstrap.json` for `1-resman`, `outputs/1-resman.json` for `2-workloads`), the key
ring's keys with their labels, and for `2-workloads` the App keys' version states. It SHALL read
nothing else: no key material, no other object of the ring, no bucket setting, no other state.

#### Scenario: Only the stage's own state is read
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the only state read is `gs://example-state/1-resman/default.tfstate`, and OpenTofu is run only in `tofu/1-resman/`, with its backend in bucket `example-state` under prefix `1-resman`
- **AND** the only other object of the bucket read is `gs://example-state/outputs/0-bootstrap.json`
- **AND** the only Cloud KMS read is one listing of the keys of `projects/example-seed/locations/europe-north1/keyRings/example-ring`, and nothing that is run reads a key's versions, the bucket's settings or another stage's state

#### Scenario: Another stage's state is not read
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** the only state read is `gs://example-state/2-workloads/default.tfstate`, and no state or prefix of stage `1-resman` is read (`gs://example-state/1-resman/…`)
- **AND** the only other object of the bucket read is `gs://example-state/outputs/1-resman.json`, so `gs://example-state/outputs/0-bootstrap.json` is not read

#### Scenario: Stage 2 reads only the App keys' versions
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** the only Cloud KMS reads are one listing of the key ring's keys and one listing of the versions of each of `app-readonly`, `app-repos`, `app-labels` and `app-planning`, made with the job's own sign-in
- **AND** no state key's versions are read, no key's material or public key is read, and nothing is signed
