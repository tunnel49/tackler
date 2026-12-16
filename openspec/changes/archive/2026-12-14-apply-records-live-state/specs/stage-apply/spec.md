## MODIFIED Requirements

### Requirement: Plans that propose different changes stop Apply
When the approved plan and the new plan don't agree, the command SHALL apply neither, SHALL
change no live object, SHALL record the live objects it read in the stage's state (with the
access its new plan used, and nothing else but the untaint made before the new plan, spec
`stage-untaint`), and SHALL be refused for a difference, saying whether the state now records
the live objects. No other stop of Apply SHALL write to the state.

#### Scenario: The live objects need a change the approver did not see
- **WHEN** a valid apply is made but the new plan also updates `google_folder.weave`
- **THEN** it is refused for a difference

#### Scenario: The live objects no longer need a change the approver saw
- **WHEN** a valid apply is made but the new plan proposes no change at all, because `google_folder.units` already has the code's `display_name`
- **THEN** it is refused for a difference

#### Scenario: An attribute the code sets was changed outside Tackler
- **WHEN** a valid apply is made, and both plans change `google_folder.units`'s `display_name` to the same value, but the new plan also changes its `labels` back to the code's
- **THEN** it is refused for a difference

#### Scenario: Another action on the same object
- **WHEN** a valid apply is made but the new plan replaces `google_folder.units` instead of updating it
- **THEN** it is refused for a difference

#### Scenario: Another planned value
- **WHEN** a valid apply is made but the new plan changes `google_folder.units`'s `display_name` to another value than the approved plan
- **THEN** it is refused for a difference

#### Scenario: Another output change
- **WHEN** a valid apply is made but the new plan also changes the output `folders`
- **THEN** it is refused for a difference

#### Scenario: The state records the live objects
- **WHEN** a valid stage 2 apply is made, the approved plan also holding no change to `google_cloud_run_v2_service.tackler`, but the new plan also updates its `template`
- **THEN** it is refused for a difference, and the live objects were recorded in stage `2-workloads`'s state once, with the stage's read-write access and a read token for each module, after the new plan
- **AND** no write token is made, and the message contains `nothing live was changed`, `the state of stage 2-workloads now records the live objects` and `Setup · Plan`

#### Scenario: Recording the live objects fails
- **WHEN** a valid apply is made but the new plan also updates `google_folder.weave`, and recording the live objects fails, OpenTofu printing `Error: example failure` on standard error
- **THEN** the command exits 1 with one line on stderr that starts with `::error::` and contains `nothing was applied to stage 1-resman`, `the state may not have been updated` and `Error: example failure`
- **AND** nothing is applied

#### Scenario: Other stops record nothing
- **WHEN** a valid apply is made but the state object's generation is `1700000000000009`, again but OpenTofu's plan exits 1, and again but the new plan also imports `google_folder.audit`
- **THEN** each time it stops and the live objects are not recorded in the state

#### Scenario: The live objects are recorded after an untaint
- **WHEN** an untaint apply (spec `stage-untaint`) is made but the new plan also updates `module.labels.github_label.this["tackler/bug"]`
- **THEN** it is refused for a difference, and the live objects were recorded in the state after the untaint
- **AND** the message contains `google_cloud_run_v2_service.tackler was untainted` and `the state of stage 2-workloads now records the live objects`

### Requirement: A difference is shown by name, never by value
On a difference, the run page and the log SHALL each list each object and output that differs,
with its action in each plan and the names of the attributes that differ, and the message SHALL
say what to do next. No value from either plan, and no text of the new plan, SHALL appear in
stdout, stderr or the run page.

#### Scenario: The run page lists the differences
- **WHEN** a valid apply is made but the new plan replaces `google_folder.units` instead of updating it, and also updates `google_folder.weave` by changing its `labels`
- **THEN** `GITHUB_STEP_SUMMARY` gains a section that starts with the line `## Stage 1-resman: not applied`
- **AND** that section names `google_folder.units` with `update` as the approved plan's action and `replace` as the new plan's, and names `google_folder.weave` with no action in the approved plan, `update` in the new plan, and the attribute `labels`

#### Scenario: The log lists the differences
- **WHEN** a valid apply is made but the new plan replaces `google_folder.units` instead of updating it, and also updates `google_folder.weave` by changing its `labels`
- **THEN** stderr holds, before its `::error::` line, a line that names `google_folder.units` with `update` before `replace`, and a line that names `google_folder.weave` with `update` and `labels`

#### Scenario: No value is shown
- **WHEN** a valid apply is made but the plans change `google_folder.units`'s `display_name` to `value-approved` and to `value-live`, its `labels` hold `label-live` only in the new plan, the new plan changes the output `folders` to `output-live`, and the new plan's text that OpenTofu prints holds `plan-text-live`
- **THEN** it is refused for a difference and the section names the attributes `display_name` and `labels` and the output `folders`
- **AND** none of `value-approved`, `value-live`, `label-live`, `output-live` and `plan-text-live` appears in stdout, stderr or `GITHUB_STEP_SUMMARY`

#### Scenario: The message says what to do next
- **WHEN** a valid apply is refused for a difference
- **THEN** the message contains `Setup · Plan` and `Setup · Apply`, and neither it nor the run page says to start Setup · Apply again with the same plan ID
- **AND** none of stdout, stderr and `GITHUB_STEP_SUMMARY` contains `undo them`, `keep them` or `Changes made outside Tackler`
