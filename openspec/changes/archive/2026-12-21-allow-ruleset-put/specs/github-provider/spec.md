## MODIFIED Requirements

### Requirement: A label is read first and only differences are written
A plan that reads the live objects SHALL compare each managed label with GitHub, and applying it
SHALL write only the attributes that differ, one label per request. Nothing SHALL be written
when the label already matches. No request SHALL use `PUT` or address a repository's whole set
of labels other than to create one label, except that a repository ruleset is updated with
`PUT` naming that one ruleset by its ID, GitHub's only call to change a ruleset.

#### Scenario: A matching label is left as it is
- **WHEN** a label configuration is applied, then planned again reading the live objects
- **THEN** the plan proposes no change and no write is made

#### Scenario: A label changed outside Tackler is set back
- **WHEN** a label configuration is applied, `tackler:smoke` is recoloured to `ff0000` in the fake GitHub API, and the label configuration is planned reading the live objects and applied
- **THEN** the plan proposes to update `github_label.smoke` in place, changing `color` only
- **AND** exactly one write was made, to `tackler:smoke` only, holding the colour `0e8a16` and no other attribute, and the label's colour is `0e8a16` again

#### Scenario: A label deleted outside Tackler is created again
- **WHEN** a label configuration is applied, `tackler:smoke` is deleted in the fake GitHub API, and the label configuration is planned reading the live objects
- **THEN** the plan proposes to create `github_label.smoke`

#### Scenario: No write replaces a whole object
- **WHEN** any scenario of this spec runs
- **THEN** the fake GitHub API receives no `PUT` request during it but to one ruleset by its ID, and no write that names more than one label
