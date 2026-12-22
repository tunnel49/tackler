## ADDED Requirements

### Requirement: The old state bucket empties itself
The old state bucket SHALL delete each file 7 days after it was written, keeping it as an older
version, and SHALL delete an older version for good 30 days after it was replaced or deleted. No
bucket that holds a stage's state or what a stage hands on SHALL delete anything by itself.

#### Scenario: The old state bucket deletes its files after a kept copy
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the bucket the inputs name keeps versions and has exactly two lifecycle rules: one deletes current files 7 days old, one deletes older versions 30 days after they stopped being current

#### Scenario: FAST's state buckets delete nothing
- **WHEN** stage 0 is planned with the test inputs
- **THEN** none of `iac-org-state`, `iac-stage-state` and `iac-outputs` has a lifecycle rule
