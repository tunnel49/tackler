## ADDED Requirements

### Requirement: Apply gives Tackler's Temporal key to the stage that asks for it
When the stage's code declares the input `token_temporal`, Apply SHALL read the newest version of the
secret `temporal-admin-key` in the seed project with the job's own sign-in, mask it, and give it to
OpenTofu as that input where OpenTofu reads or changes live objects. For any other stage it SHALL read
no such secret. A key that can't be read SHALL stop it, with the upstream reason, before a new plan.

In the scenarios the secret holds `example-temporal-key` and a newline.

#### Scenario: The stage gets the Temporal key
- **WHEN** a valid apply is made and `tofu/2-project-factory/` declares `token_temporal`
- **THEN** the stage is applied, and OpenTofu gets `example-temporal-key` as `token_temporal` when it makes the new plan and when it applies it
- **AND** stdout holds the line `::add-mask::example-temporal-key`, and the key is nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any call

#### Scenario: A stage that doesn't ask gets no Temporal key
- **WHEN** a valid apply is made and `tofu/2-project-factory/` doesn't declare `token_temporal`
- **THEN** the stage is applied, no secret is read, and OpenTofu gets `none` as `token_temporal`

#### Scenario: The Temporal key can't be read
- **WHEN** a valid apply is made, `tofu/2-project-factory/` declares `token_temporal`, and the secret has no version, and again with a version that is empty
- **THEN** it stops with a message that contains `temporal-admin-key`, and the first time also Google Cloud's own message
- **AND** OpenTofu makes no new plan

## MODIFIED Requirements

### Requirement: Apply finds the stage's key on the key ring by its label
The command SHALL list the keys of `KEYRING` with the job's own sign-in, before it obtains the
stage's read-write access, and use the one key labelled `tackler-role=state-<stage>`; for stage
`0-org-setup` OpenTofu SHALL get `state_keys` and `app_keys` as `stage-plan` gives them. A
missing or doubled key, or a listing that fails, SHALL stop it before the read-write access.

#### Scenario: Apply finds the key by its label
- **WHEN** a valid apply is made in which the key labelled `tackler-role=state-2-project-factory` is named `t49-k3y1rs`
- **THEN** the stage was applied and every `tofu` call's encryption uses `projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/t49-k3y1rs`
- **AND** the key ring was listed without acting as any other account, before the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` was obtained

#### Scenario: Apply's key is missing or the ring can't be listed
- **WHEN** a valid apply is made but the key ring holds no key labelled `tackler-role=state-2-project-factory`, and again but listing the keys of the key ring fails
- **THEN** it stops with a message that contains `tackler-role=state-2-project-factory` (the first time) or `can't list the keys of projects/example-seed/locations/europe-north1/keyRings/example-ring` (the second)
- **AND** the read-write access is not obtained, the state is not read, nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: Stage 0's Apply gets the names of its keys
- **WHEN** `stage apply 0-org-setup` is made as a valid apply but for stage `0-org-setup`, with `PLANNED_GENERATION=1700000000000001` and that state generation
- **THEN** the stage is applied, and every `tofu` call that plans gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf", "2-github" = "key-2", "3-weave" = "key-weave"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`
