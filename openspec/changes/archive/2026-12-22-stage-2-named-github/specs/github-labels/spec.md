## MODIFIED Requirements

### Requirement: A label is renamed in place with a rename note
A label's new name in the configuration, made together with a rename note in stage 2's code
that maps the old entry to the new one, SHALL rename the label in place. The labels
configuration SHALL say that a rename needs its note in the same change, and what happens
without one.

#### Scenario: A rename with its note renames in place
- **WHEN** stage 2 is applied with the test inputs and the test labels, then planned again with `tackler:smoke` renamed to `tackler:proof` in the configuration and a rename note from the old entry to the new one
- **THEN** the plan updates the label in place, changing its name only, and deletes and creates no label

#### Scenario: The configuration says how to rename
- **WHEN** `config/github/labels.yaml` is read as text
- **THEN** it says that renaming a label needs a `moved` block in `tofu/2-github/` in the same change, and that without one the label is deleted and created again and comes off every issue
