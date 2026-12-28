## ADDED Requirements

### Requirement: A project view shows the configured fields
A `github_project_view` with `visible_fields` SHALL show exactly the fields named there, in that order, from when it is
made. Another list SHALL change the view in place, writing nothing else about it. Without `visible_fields` the provider
SHALL neither set nor compare the fields a view shows. When a named field isn't on the project, it SHALL write nothing and
say so. An empty list, a field named twice, or a list on a `roadmap` SHALL fail the plan.

#### Scenario: A view is made with its visible fields
- **GIVEN** "a columns configuration": a view configuration whose `by_type` has the `visible_fields` `Title`, `Labels`, `Type` and `Status`, with project 2 also holding the fields `Title` and `Labels` in the fake GitHub API
- **WHEN** a columns configuration is planned and the plan applied
- **THEN** the view `By type` shows `Title`, `Labels`, `Type` and `Status`, in that order, and `Board` shows the fields GitHub gives a new view
- **AND** exactly two writes were made, one for each view

#### Scenario: Matching visible fields are left as they are
- **WHEN** a columns configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change

#### Scenario: New visible fields change the view in place
- **WHEN** a columns configuration is applied, the `visible_fields` of `By type` are changed to `Title`, `Status` and `Labels`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.by_type` in place, changing `visible_fields` only
- **AND** exactly one write was made, which holds the visible fields and no other setting, and the view shows `Title`, `Status` and `Labels`, in that order, and keeps its number

#### Scenario: A view that exists gets its first visible fields
- **WHEN** a view configuration is applied, `Board` is given the `visible_fields` `Title` and `Labels`, and it is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.board` in place, and the view shows `Title` and `Labels`

#### Scenario: Visible fields changed outside Tackler are set back
- **WHEN** a columns configuration is applied, `By type` is made to show `Title`, `Type`, `Status` and `Labels`, in that order, in the fake GitHub API, and the configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_project_view.by_type` in place, changing `visible_fields` only
- **AND** the view shows `Title`, `Labels`, `Type` and `Status`, in that order, again

#### Scenario: Visible fields nobody configured are left alone
- **WHEN** a view configuration is applied, `By type` is made to show only `Title` in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes no change

#### Scenario: Visible fields taken out of the configuration stay
- **WHEN** a columns configuration is applied, and `visible_fields` is taken out of it and the configuration applied
- **THEN** the view `By type` still shows `Title`, `Labels`, `Type` and `Status`, in that order, and keeps its number

#### Scenario: A visible field the project doesn't have changes nothing
- **WHEN** a view configuration is applied, `By type` is given the `visible_fields` `Title` and `Lables`, and it is planned and the plan applied
- **THEN** the apply fails with a message that names `Lables` and the fields the project has
- **AND** no write was made

#### Scenario: A list of visible fields that can't be set fails the plan
- **WHEN** a view configuration whose `by_type` has an empty `visible_fields`, in turn one that names `Title` twice, and in turn one with `Title` on a view with the layout `roadmap`, is planned
- **THEN** each plan fails with a message that names `visible_fields`
- **AND** the fake GitHub API received no request

### Requirement: Visible fields that GitHub can't name stay as recorded
When GitHub doesn't name a recorded visible field among the project's fields, reading the view SHALL keep that field at its
recorded place, as long as the fields it does name are the others, in their recorded order.

#### Scenario: A visible field GitHub can't name is no difference
- **WHEN** a columns configuration is applied, and planned again reading the live objects while GraphQL leaves `Type` out of the view's fields
- **THEN** the plan proposes no change

#### Scenario: A named field that is hidden is seen
- **WHEN** a columns configuration is applied, `Labels` is hidden from `By type` in the fake GitHub API, and the configuration is planned reading the live objects
- **THEN** the plan proposes to update `github_project_view.by_type` in place, changing `visible_fields` only
