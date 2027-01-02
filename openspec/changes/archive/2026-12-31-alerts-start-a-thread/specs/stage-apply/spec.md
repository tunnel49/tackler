## ADDED Requirements

### Requirement: Apply gives Grafana's key for Claude to the stage that asks for it
When the stage's code declares the input `token_claude`, Apply SHALL read the newest version of the secret `claude-thread-key` in the seed
project with the job's own sign-in, mask it, and give it to OpenTofu as that input where OpenTofu reads or changes live objects. For any other
stage it SHALL read no such secret. A key that can't be read SHALL stop it, with the upstream reason, before a new plan.

In the scenarios the secret holds `example-claude-key` and a newline.

#### Scenario: The stage gets the key for Claude
- **WHEN** a valid apply is made and `tofu/2-project-factory/` declares `token_claude`
- **THEN** the stage is applied, and OpenTofu gets `example-claude-key` as `token_claude` when it makes the new plan and when it applies it
- **AND** stdout holds the line `::add-mask::example-claude-key`, and the key is nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any call

#### Scenario: The key for Claude is missing
- **WHEN** a valid apply is made, `tofu/2-project-factory/` declares `token_claude`, the key is described for that stage, and the secret has no version
- **THEN** it stops with a message that contains `claude-thread-key` and Google Cloud's own message, and OpenTofu makes no new plan
- **AND** the run page shows the steps to make the key
