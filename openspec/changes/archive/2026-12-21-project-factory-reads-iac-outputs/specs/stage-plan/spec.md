## MODIFIED Requirements

### Requirement: Stage 2 is not planned before stage 0 has handed on
When stage 0's handed-on object `tfvars/0-org-setup.auto.tfvars.json` does not exist in the seed
project's bucket labelled `tackler-role=iac-outputs`, `stage plan 2-project-factory` SHALL stop,
saying that stage 0 has handed nothing on yet and must be applied first, and SHALL NOT run
`tofu plan`. When the object can't be read for any other reason, it SHALL stop, naming the object
and the error. It SHALL read the object with the stage's read-only access.

#### Scenario: Stage 0 has handed nothing on to stage 2 yet
- **WHEN** `stage plan 2-project-factory` is run with valid settings, `tofu/2-project-factory/` exists, the seed project's bucket labelled `tackler-role=iac-outputs` is `t49-outabc`, but `gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json` does not exist
- **THEN** it stops with a message that contains `stage 0 has handed nothing on yet` and `apply stage 0 first`
- **AND** it runs no `tofu plan`

#### Scenario: Stage 0's handed-on object is read with stage 2's read-only access
- **WHEN** `stage plan 2-project-factory` is run with valid settings, `tofu/2-project-factory/` exists, the bucket labelled `tackler-role=iac-outputs` is `t49-outabc` and `tofu plan` exits 2
- **THEN** `gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json` is read with the access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`, not the job's own sign-in

#### Scenario: Stage 0's handed-on object can't be read by stage 2
- **WHEN** `stage plan 2-project-factory` is run with valid settings and `tofu/2-project-factory/` exists, the bucket labelled `tackler-role=iac-outputs` is `t49-outabc`, but reading `gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json` fails for a reason other than it being missing (for example access is denied)
- **THEN** it stops with a message that contains `gs://t49-outabc/tfvars/0-org-setup.auto.tfvars.json` and the error
- **AND** it runs no `tofu plan`

## ADDED Requirements

### Requirement: A stage that declares outputs_bucket gets iac-outputs' name
When a stage declares the input `outputs_bucket`, OpenTofu SHALL get the name of the one bucket
of the seed project labelled `tackler-role=iac-outputs`. With no such bucket, or more than one,
the command SHALL stop before `tofu`, saying how many it found. A caller's own
`TF_VAR_outputs_bucket` SHALL NOT reach OpenTofu.

#### Scenario: The project factory gets iac-outputs' name
- **WHEN** `stage plan 2-project-factory` is run with valid settings, `tofu/2-project-factory/` declaring `outputs_bucket`, the seed project's bucket labelled `tackler-role=iac-outputs` being `t49-outabc`, and `TF_VAR_outputs_bucket=other` in its environment
- **THEN** the command exits 0 and OpenTofu gets `outputs_bucket` = `t49-outabc`
- **AND** `other` reaches no `tofu` call

#### Scenario: No bucket is labelled iac-outputs
- **WHEN** `stage plan 2-project-factory` is run with valid settings and `tofu/2-project-factory/` declaring `outputs_bucket`, but no bucket of the seed project is labelled `tackler-role=iac-outputs`
- **THEN** it stops with a message that contains `0 buckets labelled tackler-role=iac-outputs`
- **AND** it runs no `tofu` call
