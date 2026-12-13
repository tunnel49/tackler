## ADDED Requirements

### Requirement: Stage 0 gets the console image once its image repository exists
A stage that declares `console_image` SHALL get the setting `CONSOLE_IMAGE` (the built image's
digest) as that input when its state holds the image repository
`google_artifact_registry_repository.console`, and an empty value before; a missing or malformed
`CONSOLE_IMAGE` SHALL stop the plan before any call, and a caller's own value SHALL NOT reach
OpenTofu.

#### Scenario: Stage 0 gets the image once the repository exists
- **WHEN** `stage plan 0-bootstrap` is run with the stage 0 settings and `CONSOLE_IMAGE` = `sha256:` followed by 64 hex digits, `tofu/0-bootstrap/` declaring `console_image`, and the stage's state holding `google_artifact_registry_repository.console`
- **THEN** the command exits 0, and OpenTofu's plan gets `console_image` = that digest

#### Scenario: Before the repository exists, stage 0 gets no image
- **WHEN** the same run is made with a state that doesn't hold `google_artifact_registry_repository.console`
- **THEN** the command exits 0, and OpenTofu's plan gets `console_image` empty

#### Scenario: The image digest is missing or malformed
- **WHEN** the same run is made with `CONSOLE_IMAGE` unset, and again with `CONSOLE_IMAGE=latest`
- **THEN** it stops with a message that names `CONSOLE_IMAGE`, and calls neither `gcloud` nor `tofu`

#### Scenario: A caller's image doesn't reach OpenTofu
- **WHEN** the same run is made with `TF_VAR_console_image=sha256:` followed by 64 `f`, and again with `tofu/1-resman/` planned, which declares no `console_image`
- **THEN** that value reaches no `tofu` call, and the stage that doesn't declare it needs no `CONSOLE_IMAGE`
