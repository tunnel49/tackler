## MODIFIED Requirements

### Requirement: Apply gives the stage the settings Plan gives it
Every `tofu` call of `stage apply` that plans SHALL get the settings the stage declares, as
`stage-plan` gives them ("A stage gets the settings it declares"), from the same settings. When
the setting of a declared input is missing or empty, the command SHALL stop before calling
anything, naming every such setting. A caller's own value for any of these inputs SHALL NOT reach
OpenTofu.

#### Scenario: Stage 0's Apply gets its settings
- **WHEN** `stage apply 0-bootstrap` is made as a valid apply but for stage `0-bootstrap`, with `PLANNED_GENERATION=1700000000000001` and that state generation, `tofu/0-bootstrap/` declaring the nine inputs of `stage-plan`'s table other than `owner`, and the settings `SEED_PROJECT_NUMBER=123456789012`, `ORG_ID=111122223333`, `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`, `ALERT_EMAIL=alerts@example.com`, `GITHUB_REPOSITORY_ID=987654321`, `GITHUB_REPOSITORY_OWNER_ID=12345678` and `TF_VAR_org_id=999`
- **THEN** the stage is applied, and every `tofu` call that plans gets `seed_project` = `example-seed`, `seed_project_number` = `123456789012`, `state_bucket` = `example-state`, `kms_key_ring` = `projects/example-seed/locations/europe-north1/keyRings/example-ring`, `org_id` = `111122223333`, `billing_account` = `0A0A0A-1B1B1B-2C2C2C`, `alert_email` = `alerts@example.com`, `repo_id` = `987654321` and `owner_id` = `12345678`
- **AND** `999` reaches no `tofu` call

#### Scenario: Apply's declared setting is missing
- **WHEN** a valid apply is made in which `tofu/1-resman/` declares `billing_account` and `BILLING_ACCOUNT` is unset
- **THEN** it stops with a message that names `BILLING_ACCOUNT`
- **AND** it calls neither `gcloud` nor `tofu`, nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: Apply passes only the declared settings
- **WHEN** a valid apply is made in which `tofu/1-resman/` declares no input of `stage-plan`'s table, with `ORG_ID=111122223333` set
- **THEN** the stage is applied and no `tofu` call gets any input of the table
