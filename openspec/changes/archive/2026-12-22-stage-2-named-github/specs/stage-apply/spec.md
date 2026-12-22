## ADDED Requirements

### Requirement: Apply finds stage 2-github's key under its former label until it is relabelled
Apply SHALL find stage `2-github`'s state key as `stage-plan` does, under its former label
`tackler-role=state-2-workloads` until a key is labelled `tackler-role=state-2-github`.

#### Scenario: Apply gives stage 0 stage 2-github's key found under its former label
- **WHEN** a valid apply is made for stage `0-org-setup` and `key-2` is labelled `tackler-role=state-2-workloads`
- **THEN** the command exits 0, and OpenTofu gets `key-2` as `2-github` in `state_keys` for its new plan

## MODIFIED Requirements

### Requirement: Apply one stage with `stage apply <stage>`
The command `stage apply <stage>` SHALL apply the stage directory `tofu/<stage>/` of the current
directory from the sealed plan placed there, and exit 0 when the stage was applied. It SHALL take
exactly the two arguments `apply` and a stage, and no flags.

#### Scenario: Plans that agree are applied
- **WHEN** a valid apply is made
- **THEN** the command exits 0
- **AND** the stage was applied exactly once

#### Scenario: Wrong arguments to apply
- **WHEN** the command is run as `stage apply`, `stage apply 2-project-factory 2-github`, `stage apply -auto-approve` or `stage apply --stage=2-project-factory`
- **THEN** it exits 2 and prints a usage line `usage: stage apply <stage>` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_STEP_SUMMARY`

### Requirement: Apply uses only the stage's read-write access
The command SHALL read the stage's state and make, read and apply plans with only the read-write
access of `tackler-<name>-rw@<SEED_PROJECT>.iam.gserviceaccount.com`, obtained by the command
from the job's Google Cloud sign-in, and SHALL pass OpenTofu no other Google credential, and no
GitHub credential but the module credentials stage `2-github` gets. When that access
can't be obtained it SHALL stop before reading the state.

#### Scenario: The stage is applied with its read-write access
- **WHEN** a valid apply is made
- **THEN** the state of stage `2-project-factory` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com`
- **AND** no read-only account's access and no other stage's access is obtained

#### Scenario: The job's own credentials don't reach OpenTofu during Apply
- **WHEN** a valid apply is made with `GOOGLE_APPLICATION_CREDENTIALS=/tmp/job-creds.json`, `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.ambient`, `ACTIONS_ID_TOKEN_REQUEST_URL=https://token.example/request`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN=example-request-token`, `GITHUB_TOKEN=ghs_ambient`, `TF_VAR_token_repos=ghs_example` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` in its environment
- **THEN** the stage is applied
- **AND** none of `job-creds.json`, `ya29.ambient`, `token.example`, `example-request-token`, `ghs_ambient`, `ghs_example` and `example-pat` reaches OpenTofu, which gets `none` as the token of each of the modules `repos`, `labels` and `planning`

#### Scenario: The read-write token is masked and not shown
- **WHEN** a valid apply is made
- **THEN** stdout holds the line `::add-mask::ya29.token-rw`, written before OpenTofu is first run
- **AND** `ya29.token-rw` appears nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any `gcloud` or `tofu` call

#### Scenario: Only the approver's own first run can act as the stage
- **WHEN** a valid apply is made but the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` and `only the approver's own first attempt of Setup · Apply`
- **AND** the stage's state is not read and it calls no `tofu`

#### Scenario: Stage 2 is applied with its read-write access
- **WHEN** a valid stage 2 apply is made
- **THEN** the state of stage `2-github` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-github-rw@example-seed.iam.gserviceaccount.com` as Google credential

### Requirement: Plans that propose different changes stop Apply
When the approved plan and the new plan don't agree, the command SHALL apply neither, SHALL
change no live object, SHALL record the live objects it read in the stage's state (with the
access its new plan used, and nothing else but the untaint made before the new plan, spec
`stage-untaint`), and SHALL be refused for a difference, saying whether the state now records
the live objects. No other stop of Apply SHALL write to the state.

#### Scenario: The live objects need a change the approver did not see
- **WHEN** a valid apply is made but the new plan also updates `google_folder.weave`
- **THEN** it is refused for a difference

#### Scenario: The live objects no longer need a change the approver saw
- **WHEN** a valid apply is made but the new plan proposes no change at all, because `google_folder.units` already has the code's `display_name`
- **THEN** it is refused for a difference

#### Scenario: An attribute the code sets was changed outside Tackler
- **WHEN** a valid apply is made, and both plans change `google_folder.units`'s `display_name` to the same value, but the new plan also changes its `labels` back to the code's
- **THEN** it is refused for a difference

#### Scenario: Another action on the same object
- **WHEN** a valid apply is made but the new plan replaces `google_folder.units` instead of updating it
- **THEN** it is refused for a difference

#### Scenario: Another planned value
- **WHEN** a valid apply is made but the new plan changes `google_folder.units`'s `display_name` to another value than the approved plan
- **THEN** it is refused for a difference

#### Scenario: Another output change
- **WHEN** a valid apply is made but the new plan also changes the output `folders`
- **THEN** it is refused for a difference

#### Scenario: The state records the live objects
- **WHEN** a valid stage 2 apply is made, the approved plan also holding no change to `google_cloud_run_v2_service.tackler`, but the new plan also updates its `template`
- **THEN** it is refused for a difference, and the live objects were recorded in stage `2-github`'s state once, with the stage's read-write access and a read token for each module, after the new plan
- **AND** no write token is made, and the message contains `nothing live was changed`, `the state of stage 2-github now records the live objects` and `Setup · Plan`

#### Scenario: Recording the live objects fails
- **WHEN** a valid apply is made but the new plan also updates `google_folder.weave`, and recording the live objects fails, OpenTofu printing `Error: example failure` on standard error
- **THEN** the command exits 1 with one line on stderr that starts with `::error::` and contains `nothing was applied to stage 2-project-factory`, `the state may not have been updated` and `Error: example failure`
- **AND** nothing is applied

#### Scenario: Other stops record nothing
- **WHEN** a valid apply is made but the state object's generation is `1700000000000009`, again but OpenTofu's plan exits 1, and again but the new plan also imports `google_folder.audit`
- **THEN** each time it stops and the live objects are not recorded in the state

#### Scenario: The live objects are recorded after an untaint
- **WHEN** an untaint apply (spec `stage-untaint`) is made but the new plan also updates `module.labels.github_label.this["tackler/bug"]`
- **THEN** it is refused for a difference, and the live objects were recorded in the state after the untaint
- **AND** the message contains `google_cloud_run_v2_service.tackler was untainted` and `the state of stage 2-github now records the live objects`

### Requirement: Stage 2's settings are checked before anything is called
For stage `2-github` the command SHALL also check, before any external call and in the same
message as the other settings, `GITHUB_API_URL`, `GITHUB_REPOSITORY_OWNER`, each App's
manifest (naming the App `t49-tackler-<name>`) and client ID in `config/github/apps/`, and
`SIGNIN_IMAGE_LAYOUT`, which SHALL name an OCI image layout holding the image `SIGNIN_IMAGE`
names. Other stages SHALL need none of them.

#### Scenario: Stage 2's settings are missing or malformed
- **WHEN** a valid stage 2 apply is made with `KEYRING` and `GITHUB_REPOSITORY_OWNER` unset, and again with `GITHUB_API_URL=example-api`
- **THEN** it stops with one message that names both settings (the first time) or `GITHUB_API_URL` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: An App's manifest or client ID is missing
- **WHEN** a valid stage 2 apply is made without `config/github/apps/labels.client-id`, and again with `config/github/apps/readonly.json` holding something that is not a manifest
- **THEN** it stops with a message that names `config/github/apps/labels.client-id` (the first time) or `config/github/apps/readonly.json` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: The built image is missing
- **WHEN** a valid stage 2 apply is made with `SIGNIN_IMAGE_LAYOUT` unset, and again with it naming a layout that doesn't hold the image `SIGNIN_IMAGE` names
- **THEN** it stops with a message that names `SIGNIN_IMAGE_LAYOUT` (the first time) or both `SIGNIN_IMAGE_LAYOUT` and the digest `SIGNIN_IMAGE` gives (the second)
- **AND** it calls neither `gcloud` nor `tofu`, makes no request to the fake GitHub API and none to any registry

#### Scenario: Other stages need no GitHub settings
- **WHEN** a valid apply is made with `GITHUB_API_URL`, `GITHUB_REPOSITORY_OWNER` and `SIGNIN_IMAGE_LAYOUT` unset and no `config/github/apps/`
- **THEN** the command exits 0 and the stage was applied

### Requirement: Stage 2 is applied with a credential for each module
`stage apply 2-github` SHALL verify and apply the stage as for any stage, making the new plan
with read access for every module that has a GitHub credential (`repos`, `labels`,
`planning`) and applying with write access for the modules the approved plan changes and
read access for the others.

#### Scenario: Stage 2 is applied
- **WHEN** a valid stage 2 apply is made
- **THEN** the command exits 0 and stage `2-github` was applied exactly once
- **AND** `GITHUB_STEP_SUMMARY` ends with a section that starts with the line `## Stage 2-github: applied`

#### Scenario: The new plan reads every module with read access
- **WHEN** a valid stage 2 apply is made
- **THEN** OpenTofu made the new plan with a read token for `repos`, one for `labels` and one for `planning`, each reaching OpenTofu as that module's token

#### Scenario: Changed modules are applied with write access
- **WHEN** a valid stage 2 apply is made
- **THEN** OpenTofu applied with a write token for `labels` as the `labels` module's token
- **AND** with the same read tokens for `repos` and `planning` as the new plan was made with

### Requirement: A credential that can't be obtained stops Apply with the upstream reason
When a credential a module needs can't be obtained, the command SHALL stop before applying, with a message that names the module and holds GitHub's or Google's reason, and shows no credential or secret.

#### Scenario: A read credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the read token for `planning` with status 422 and the body `example-refusal`
- **THEN** it stops with a message that contains `can't get read access for module planning` and `example-refusal`
- **AND** the new plan is not made and nothing is applied

#### Scenario: A write credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the write token for `labels`
- **THEN** the command exits 1 with one line on stderr that starts with `::error::` and contains `can't get write access for module labels` and `nothing was applied to stage 2-github`
- **AND** nothing is applied, `GITHUB_STEP_SUMMARY` gains no section, and each token the fake GitHub API made was revoked

#### Scenario: An App's login can't be signed
- **WHEN** a valid stage 2 apply is made but the key ring holds no key labelled `tackler-role=app-labels`, and again but it holds two, and again but Cloud KMS refuses to sign with it
- **THEN** each time the command exits 1 with a message that contains `can't get write access for module labels`, and nothing is applied

### Requirement: The run page names the modules given write access
For stage `2-github`, once the plans agree and every credential is obtained, and before
OpenTofu applies, the command SHALL append a section to the run page naming the modules given
write access and those given read access only.

#### Scenario: The run page lists write access
- **WHEN** a valid stage 2 apply is made
- **THEN** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-github: applied`, a section that starts with the line `## Stage 2-github: write access` and holds the lines `Write access: labels` and `Read access only: planning, repos`

#### Scenario: The write access section stays when the apply fails
- **WHEN** a valid stage 2 apply is made but OpenTofu's apply exits 1
- **THEN** `GITHUB_STEP_SUMMARY` holds the section `## Stage 2-github: write access` with the line `Write access: labels`

#### Scenario: No write access is said too
- **WHEN** a valid stage 2 apply is made in which both plans change only the output `units`
- **THEN** that section holds the lines `Write access: none` and `Read access only: labels, planning, repos`

### Requirement: Apply adopts only the sealed imports
Apply SHALL NOT be how an existing object gets into a stage's state unless that object was
sealed with its description (spec `stage-import`). When the approved plan imports any object, or
the new plan imports an object not sealed, the command SHALL stop before comparing the plans,
before any write access is obtained and before anything is applied, naming the stage and every
such object and saying that an import needs a description and a new Plan.

#### Scenario: The new plan adopts an object
- **WHEN** a valid apply is made but the new plan also imports `google_folder.audit` (`importing` with id `folders/456`), with no other change to it, and no import was sealed
- **THEN** it stops with a message that contains `nothing was applied to stage 2-project-factory`, `would adopt google_folder.audit` and `needs a description`
- **AND** nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: The approved plan adopts an object
- **WHEN** a valid apply is made but both the approved plan and the new plan also import `google_folder.audit` with id `folders/456`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-project-factory` and `would adopt google_folder.audit`
- **AND** nothing is applied

#### Scenario: Stage 2 gets no write access for a plan that adopts
- **WHEN** a valid stage 2 apply is made but the new plan also imports `module.repos.github_repository.repo["loom"]`, which was not sealed
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github` and `would adopt module.repos.github_repository.repo["loom"]`
- **AND** no write token is made, nothing is applied, and each token the fake GitHub API made was revoked

### Requirement: Settings, the key ring among them, and the approved plan are checked before anything is called
Before calling any external command the command SHALL check `SEED_PROJECT`, `STATE_BUCKET`,
`KEYRING`, `PLANNED_GENERATION` and `GITHUB_STEP_SUMMARY`, the stage, and that the stage holds a
saved plan, and SHALL stop naming every problem it finds. It SHALL read no state key setting.
A valid apply has `KEYRING` and no `STATE_KEY_<N>_<NAME>` (design.md of `missing-app-blocks-only-its-modules`, Decision 1).

#### Scenario: Apply settings are missing
- **WHEN** a valid apply is made with both `KEYRING` and `PLANNED_GENERATION` unset
- **THEN** it stops with one message that names both settings
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: An apply setting is malformed
- **WHEN** a valid apply is made with `PLANNED_GENERATION=latest`, or with `KEYRING=example-ring`, or with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names the malformed setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Main's state key settings have no effect on Apply
- **WHEN** a valid apply is made with `STATE_KEY_0_BOOTSTRAP`, `STATE_KEY_1_RESMAN` and `STATE_KEY_2_GITHUB` set to `projects/x/locations/y/keyRings/z/cryptoKeys/other`
- **THEN** the command exits 0 and the stage was applied, with the same external calls as without them
- **AND** no `gcloud` or `tofu` call sees any of them

#### Scenario: Unknown stage to apply
- **WHEN** the command is run as `stage apply 3-nothing` where `tofu/3-nothing/` does not exist, or as `stage apply resman`, with valid settings
- **THEN** it stops with a message `unknown stage <stage>` that names the stage
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: No approved plan in the stage
- **WHEN** a valid apply is made but `tofu/2-project-factory/plan.tfplan` does not exist
- **THEN** it stops with a message that contains `no approved plan for stage 2-project-factory` and `plan-id open`
- **AND** it calls neither `gcloud` nor `tofu`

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
- **THEN** the stage is applied, and every `tofu` call that plans gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf", "2-github" = "key-2"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`

### Requirement: Apply leaves out exactly the modules the approved plan left out
`stage apply 2-github` SHALL leave out of its new plan and its apply exactly the modules the
sealed plan records as left out, whatever their Apps' state now, and SHALL obtain no credential
for them. Every other module with a GitHub credential SHALL get its credential as before, and
one that can't SHALL stop Apply with the upstream reason.

#### Scenario: A module left out at Plan is left out at Apply
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`
- **THEN** the stage is applied, the new plan and the apply both leave out module `planning` (design.md of `missing-app-blocks-only-its-modules`, Decision 1), and modules `repos` and `labels` are planned and applied
- **AND** no token of `t49-tackler-tracking` and no read token for `planning` is made, and OpenTofu gets `none` as the `planning` module's token

#### Scenario: A module whose App became ready since Plan stays left out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`, every App now being ready and installed
- **THEN** module `planning` is still left out, and no token for it is made

#### Scenario: A module that was planned still needs its credential
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`, but the fake GitHub API refuses the read token for `repos` with status 422 and the body `example-refusal`
- **THEN** it stops with a message that contains `can't get read access for module repos` and `example-refusal`
- **AND** the new plan is not made and nothing is applied

#### Scenario: A sealed plan that left nothing out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out no module
- **THEN** the new plan and the apply leave out no module, as in "Stage 2 is applied"

### Requirement: Apply's run page names the modules left out and why
When the sealed plan left out modules, `stage apply 2-github` SHALL say on its run page, before
OpenTofu applies, which modules were left out and the reason the Plan run gave for each, and the
write access section SHALL name them in neither of its lines.

#### Scenario: The run page names the modules left out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning` because `config/github/apps/planning.client-id` was missing
- **THEN** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-github: applied`, a section that starts with `## Stage 2-github: modules left out` and holds a line that starts with `` - `planning` `` and contains `config/github/apps/planning.client-id` and the sealed reason's link to the sign-in page, `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`
- **AND** the section `## Stage 2-github: write access` holds the lines `Write access: labels` and `Read access only: repos`

#### Scenario: No section when nothing was left out
- **WHEN** a valid stage 2 apply is made
- **THEN** `GITHUB_STEP_SUMMARY` holds no line that starts with `## Stage 2-github: modules left out`

### Requirement: Apply pushes the image the agreed plan deploys, before applying
When the plans agree and the new plan creates or updates a Cloud Run service, `stage apply` SHALL,
before OpenTofu applies, push the built image to the seed project's repository the plan names,
with the stage's read-write access only. It SHALL stop, applying and pushing nothing, when the
plan deploys any other image, deploys an image that is known only after apply, or creates or
updates a Cloud Run resource of a type other than `google_cloud_run_v2_service`.

#### Scenario: The image is pushed before the stage is applied
- **WHEN** a valid stage 2 apply is made in which both plans create the sign-in service with image `<registry>/example-seed/tackler/signin@<digest>`, `<registry>` being a stand-in Artifact Registry and `<digest>` the digest `SIGNIN_IMAGE` gives, and `SIGNIN_IMAGE_LAYOUT` names the built image's layout
- **THEN** the stage is applied, and before OpenTofu applies, the stand-in registry holds, in repository `example-seed/tackler/signin`, the manifest `<digest>` and every blob it refers to, byte-identical to the layout's
- **AND** every request to the stand-in registry carries the read-write access `ya29.token-rw` as its credential, and none names a tag

#### Scenario: What the repository holds is not uploaded again
- **WHEN** the image is pushed as in "The image is pushed before the stage is applied", but the stand-in registry already holds the base image's layers
- **THEN** no layer the registry already holds is uploaded, and the stage is applied

#### Scenario: Plans that differ push nothing
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but the new plan proposes a change the approved plan doesn't
- **THEN** it is refused for a difference, as for stage `2-github`, and no request writes to the stand-in registry

#### Scenario: The plan deploys another image
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but both plans name an image of another digest, and again an image in a repository outside `example-seed`, an image whose path holds a `..` segment, and one whose path holds an empty segment
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github` and names the image the plan deploys and the digest `SIGNIN_IMAGE` gives (the first time) or the image (the others)
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The plan makes another Cloud Run resource
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but both plans also create a `google_cloud_run_v2_job`, and again a `google_cloud_run_service`, and again a `google_cloud_run_v2_worker_pool`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github` and names the resource's address
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The plan's image is known only after apply
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but in both plans the service's image is known only after apply
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github`, names the service's address and says its image is not known
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The push fails
- **WHEN** the image is pushed as in "The image is pushed before the stage is applied", but the stand-in registry refuses an upload with an error and a message of its own
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github` and the registry's message, and the stage is not applied
- **AND** `ya29.token-rw` appears nowhere in stdout, stderr or `GITHUB_STEP_SUMMARY`

#### Scenario: A plan that deploys no image pushes nothing
- **WHEN** a valid stage 2 apply is made (both plans change a label only), and again a valid apply of stage `2-project-factory`
- **THEN** the stage is applied, and no request is made to any registry

### Requirement: Apply gives stage 2 the sign-in image's digest as Plan does
Every `tofu` call of `stage apply` that plans SHALL get `signin_image` from `SIGNIN_IMAGE` as
`stage-plan` gives it ("Stage 2 gets the sign-in image's digest as a setting"); a missing value
SHALL stop it before anything is called.

#### Scenario: Stage 2's Apply gets the image's digest
- **WHEN** a valid stage 2 apply is made with `tofu/2-github/` declaring `signin_image`, `SIGNIN_IMAGE=sha256:` followed by 64 `a` and `TF_VAR_signin_image=sha256:` followed by 64 `b`
- **THEN** every `tofu` call that plans gets `signin_image` = `sha256:` followed by 64 `a`, and 64 `b` reaches no `tofu` call

#### Scenario: Stage 2's Apply stops without the image's digest
- **WHEN** a valid stage 2 apply is made with `tofu/2-github/` declaring `signin_image` and `SIGNIN_IMAGE` unset
- **THEN** it stops with a message that names `SIGNIN_IMAGE`, and calls neither `gcloud` nor `tofu`

### Requirement: Stage 0's Apply starts a later stage's missing state
After stage `0-org-setup` is applied, Apply SHALL start the empty state of each later stage
whose directory exists and that has no state: as that stage's read-write account, encrypted
with that stage's key (found on the key ring by its label), holding no resource. A state that
exists SHALL be left alone. The run page SHALL name each state started. Apply of any other stage SHALL start no
state.

#### Scenario: A later stage's missing state is started
- **WHEN** `stage apply 0-org-setup` applies stage 0 and stage `2-github` has no state
- **THEN** the command exits 0, and OpenTofu, as `tackler-github-rw@example-seed.iam.gserviceaccount.com` with `key-2`, starts a state at the prefix `2-github` of `example-state` from a configuration with no resource
- **AND** the run page says the empty state of stage `2-github` was started

#### Scenario: An existing state is left alone
- **WHEN** `stage apply 0-org-setup` applies stage 0 and every later stage has its state
- **THEN** the command exits 0, no state is started, and OpenTofu runs nowhere but in `tofu/0-org-setup/`

#### Scenario: Only stage 0's Apply starts a state
- **WHEN** a valid apply is made and stage `2-github` has no state
- **THEN** the command exits 0, and no state is started

### Requirement: A failed start is tried again, then stops the run
An attempt to start a state that fails SHALL be tried again after a wait, a few times; a start
that still fails SHALL stop the run with the upstream message, saying that stage 0 was applied.

#### Scenario: A failed start is tried again
- **WHEN** `stage apply 0-org-setup` applies stage 0, stage `2-github` has no state, and its first attempt fails because `tackler-github-rw` can't be acted as yet
- **THEN** the command exits 0 and the state of `2-github` is started by a later attempt

#### Scenario: A start that keeps failing stops the run
- **WHEN** `stage apply 0-org-setup` applies stage 0, stage `2-github` has no state, and every attempt to start it fails with `Error: Failed to get existing workspaces: googleapi: Error 403: denied`
- **THEN** the command exits 1, with a message that says stage 0 was applied, names stage `2-github` and contains `Error 403: denied`
