# Spec Delta

## ADDED Requirements

### Requirement: Stage 2 gets the sign-in image's digest as a setting
The input `signin_image` SHALL get the setting `SIGNIN_IMAGE` as the inputs of the table in "A
stage gets the settings it declares" get theirs: only when the stage declares it, a missing or
empty value stops the plan before anything is called, and a caller's own value never reaches
OpenTofu.

#### Scenario: Stage 2 gets the sign-in image's digest
- **WHEN** `stage plan 2-workloads` is run with valid settings, `GITHUB_REPOSITORY_OWNER=tunnel49` and `SIGNIN_IMAGE=sha256:` followed by 64 `a`, with `tofu/2-workloads/` declaring `signin_image`
- **THEN** the command exits 0 and OpenTofu gets `signin_image` = `sha256:` followed by 64 `a`

#### Scenario: Stage 2 stops without the image's digest
- **WHEN** `stage plan 2-workloads` is run as in "Stage 2 gets the sign-in image's digest" but with `SIGNIN_IMAGE` unset, and again empty
- **THEN** it stops with a message that names `SIGNIN_IMAGE`, and calls neither `gcloud` nor `tofu`

#### Scenario: Only a stage that declares it gets the digest
- **WHEN** a valid run is made with `SIGNIN_IMAGE` unset and `TF_VAR_signin_image=sha256:` followed by 64 `b` in its environment, `tofu/1-resman/` not declaring `signin_image`
- **THEN** the command exits 0, and OpenTofu gets no `signin_image`
- **AND** the caller's value reaches no `tofu` call
