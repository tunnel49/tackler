## MODIFIED Requirements

### Requirement: A unit stage 0 has not handed on gets no projects, by name
Stage 2 SHALL learn each unit's folder only from what stage 0 hands on in
`tfvars/0-org-setup.auto.tfvars.json` (`units`). A unit the configuration lists that is not handed on
SHALL get no projects, and the plan SHALL still succeed and say, naming the unit, that stage 0
has not handed it on yet.

#### Scenario: A unit stage 0 has not handed on is named
- **WHEN** stage 2 is planned with the test inputs and the test projects but a stand-in `tfvars/0-org-setup.auto.tfvars.json` that hands on `weave` only
- **THEN** the plan succeeds and plans `t49-weave-example` and no project in `lab`
- **AND** the plan's output names `lab` and says that stage 0 has not handed it on yet

#### Scenario: No warning when stage 0 has handed on every unit
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** the plan's output says of no unit that it has not been handed on
