## MODIFIED Requirements

### Requirement: Plans that propose different changes stop Apply
When the approved plan and the new plan don't agree, the command SHALL apply neither, SHALL
write nothing to the stage's objects, and nothing to its state but the untaint made before the
new plan (spec `stage-untaint`), and SHALL be refused for a difference.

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
