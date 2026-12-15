## MODIFIED Requirements

### Requirement: Apply's run page names the modules left out and why
When the sealed plan left out modules, `stage apply 2-workloads` SHALL say on its run page, before
OpenTofu applies, which modules were left out and the reason the Plan run gave for each, and the
write access section SHALL name them in neither of its lines.

#### Scenario: The run page names the modules left out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning` because `config/github/apps/planning.client-id` was missing
- **THEN** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-workloads: applied`, a section that starts with `## Stage 2-workloads: modules left out` and holds a line that starts with `` - `planning` `` and contains `config/github/apps/planning.client-id` and the sealed reason's link to the sign-in page, `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`
- **AND** the section `## Stage 2-workloads: write access` holds the lines `Write access: labels` and `Read access only: repos`

#### Scenario: No section when nothing was left out
- **WHEN** a valid stage 2 apply is made
- **THEN** `GITHUB_STEP_SUMMARY` holds no line that starts with `## Stage 2-workloads: modules left out`
