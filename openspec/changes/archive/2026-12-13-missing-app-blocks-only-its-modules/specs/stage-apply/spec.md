## ADDED Requirements

### Requirement: Apply leaves out exactly the modules the approved plan left out
`stage apply 2-workloads` SHALL leave out of its new plan and its apply exactly the modules the
sealed plan records as left out, whatever their Apps' state now, and SHALL obtain no credential
for them. Every other module with a GitHub credential SHALL get its credential as before, and
one that can't SHALL stop Apply with the upstream reason.

#### Scenario: A module left out at Plan is left out at Apply
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`
- **THEN** the stage is applied, the new plan and the apply both leave out module `planning` (design.md, Decision 1), and modules `repos` and `labels` are planned and applied
- **AND** no token of `t49-tackler-tracking` and no read token for `planning` is made, and OpenTofu gets `none` as the `planning` module's token

#### Scenario: A module whose App became ready since Plan stays left out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`, every App now being ready and installed
- **THEN** module `planning` is still left out, and no token for it is made

#### Scenario: A module that was planned still needs its credential
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`, but the fake GitHub API refuses the read token for `repos` with status 422 and the body `example-refusal`
- **THEN** it stops with a message that contains `can't get read access for module repos` and `example-refusal`
- **AND** the new plan is not made and nothing is applied

#### Scenario: A sealed plan that left nothing out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out no module
- **THEN** the new plan and the apply leave out no module, as in "Stage 2 is applied"

### Requirement: Apply's run page names the modules left out and why
When the sealed plan left out modules, `stage apply 2-workloads` SHALL say on its run page, before
OpenTofu applies, which modules were left out and the reason the Plan run gave for each, and the
write access section SHALL name them in neither of its lines.

#### Scenario: The run page names the modules left out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning` because `config/github/apps/planning.client-id` was missing
- **THEN** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-workloads: applied`, a section that starts with `## Stage 2-workloads: modules left out` and holds a line that starts with `` - `planning` `` and contains `config/github/apps/planning.client-id` and `https://tunnel49.github.io/loom/tackler/apps/`
- **AND** the section `## Stage 2-workloads: write access` holds the lines `Write access: labels` and `Read access only: repos`

#### Scenario: No section when nothing was left out
- **WHEN** a valid stage 2 apply is made
- **THEN** `GITHUB_STEP_SUMMARY` holds no line that starts with `## Stage 2-workloads: modules left out`
