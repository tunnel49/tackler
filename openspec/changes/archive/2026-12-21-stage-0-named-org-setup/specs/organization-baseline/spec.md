## MODIFIED Requirements

### Requirement: The logs project is stage 0's, in `foundation`, with billing
The logs project SHALL have the display name the configuration gives (`t49-prod-audit-logs-0`,
FAST's name), be in the folder `foundation`, be linked to the billing account the inputs name,
and carry exactly the labels `managed-by=tackler`, `tackler-stage=0-org-setup`,
`tackler-role=audit-logs`, `integrity-tier=control` and `data-class=confidential`.

#### Scenario: The logs project is planned in foundation
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** one project with display name `t49-prod-audit-logs-0` is planned in the folder `foundation`, linked to the billing account the inputs name
- **AND** it carries exactly the labels `managed-by=tackler`, `tackler-stage=0-org-setup`, `tackler-role=audit-logs`, `integrity-tier=control` and `data-class=confidential`
