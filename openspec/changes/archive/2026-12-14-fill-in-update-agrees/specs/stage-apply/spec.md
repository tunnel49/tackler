## ADDED Requirements

### Requirement: An update that only fills in computed values is no change
When the plans are compared, an update that changes nothing but values known only after apply
(values the provider fills in, which the state lacks because the object was never read back)
SHALL count as no change.

#### Scenario: An update that only fills in values known after apply agrees with no change
- **WHEN** a valid apply is made, and the approved plan's only change is an update of `google_folder.units` whose changed attributes (`create_time`, `state`) are all known only after apply, and the new plan, having read the live folder, proposes no change at all
- **THEN** the stage is applied, from the new plan

#### Scenario: An update that fills in values and changes one the code sets still counts
- **WHEN** a valid apply is made, and the approved plan updates `google_folder.units`'s `display_name` and fills in its `create_time`, known only after apply, and the new plan proposes no change at all
- **THEN** it is refused for a difference
