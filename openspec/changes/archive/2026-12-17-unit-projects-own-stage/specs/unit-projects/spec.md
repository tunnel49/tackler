## MODIFIED Requirements

### Requirement: A project's display name and labels say what it is
Each project SHALL have the display name `t49-<unit>-<name>` and exactly the labels
`managed-by=tackler`, `tackler-stage=2-project-factory`, `tackler-unit=<unit>`, `tackler-role=<name>`,
`integrity-tier=<its integrity tier>` and `data-class=<its data class>`.

#### Scenario: Display name and labels of a planned project
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** `t49-weave-example` carries exactly the labels `managed-by=tackler`, `tackler-stage=2-project-factory`, `tackler-unit=weave`, `tackler-role=example`, `integrity-tier=product` and `data-class=internal`
- **AND** no planned project carries `tackler-root`

#### Scenario: A changed class changes the labels in place
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `example`'s data class changed to `confidential`
- **THEN** the plan updates `t49-weave-example` in place, changing its label `data-class` to `confidential`, and proposes no other change
