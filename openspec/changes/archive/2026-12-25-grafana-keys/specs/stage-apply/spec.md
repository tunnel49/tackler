## ADDED Requirements

### Requirement: Apply gives Tackler's Grafana key to the stage that asks for it
When the stage's code declares the input `token_grafana`, Apply SHALL read the newest version of the secret `grafana-admin-key` in the seed
project with the job's own sign-in, mask it, and give it to OpenTofu as that input where OpenTofu reads or changes live objects. For any other
stage it SHALL read no such secret. A key that can't be read SHALL stop it, with the upstream reason, before a new plan.

In the scenarios the secret holds `example-grafana-key` and a newline.

#### Scenario: The stage gets the Grafana key
- **WHEN** a valid apply is made and `tofu/2-project-factory/` declares `token_grafana`
- **THEN** the stage is applied, and OpenTofu gets `example-grafana-key` as `token_grafana` when it makes the new plan and when it applies it
- **AND** stdout holds the line `::add-mask::example-grafana-key`, and the key is nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any call

#### Scenario: A stage that asks for both of Tackler's own keys
- **WHEN** a valid apply is made and `tofu/2-project-factory/` declares `token_temporal` and `token_grafana`
- **THEN** the stage is applied, and OpenTofu gets each key as its own input

#### Scenario: A stage that doesn't ask gets no Grafana key
- **WHEN** a valid apply is made and `tofu/2-project-factory/` doesn't declare `token_grafana`
- **THEN** the stage is applied, `grafana-admin-key` is not read, and OpenTofu gets `none` as `token_grafana`

#### Scenario: The Grafana key can't be read
- **WHEN** a valid apply is made, `tofu/2-project-factory/` declares `token_grafana`, and the secret has no version, and again with a version that is empty
- **THEN** it stops with a message that contains `grafana-admin-key`, and the first time also Google Cloud's own message
- **AND** OpenTofu makes no new plan
