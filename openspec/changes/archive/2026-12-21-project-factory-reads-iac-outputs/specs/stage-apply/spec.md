## ADDED Requirements

### Requirement: Apply gives outputs_bucket as Plan does
Every `tofu` call of `stage apply` that plans SHALL get the input `outputs_bucket`, when the
stage declares it, as `stage-plan` gives it ("A stage that declares outputs_bucket gets
iac-outputs' name"). A caller's own value SHALL NOT reach OpenTofu.

#### Scenario: The project factory's Apply gets iac-outputs' name
- **WHEN** a valid apply is made in which `tofu/2-project-factory/` declares `outputs_bucket`, the seed project's bucket labelled `tackler-role=iac-outputs` is `t49-outabc`, and `TF_VAR_outputs_bucket=other` is in its environment
- **THEN** the stage is applied, every `tofu` call that plans gets `outputs_bucket` = `t49-outabc`
- **AND** `other` reaches no `tofu` call
