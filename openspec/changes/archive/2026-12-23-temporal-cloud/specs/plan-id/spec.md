## MODIFIED Requirements

### Requirement: A sealed plan is of one of the stages
`plan-id open` SHALL refuse a sealed plan whose record names a stage other than `0-org-setup`,
`2-project-factory`, `2-github` and `3-weave`, as a malformed record, and SHALL tell Apply nothing.

#### Scenario: A sealed plan of stage 1 is refused
- **WHEN** a valid open is made of a sealed plan whose record names the stage `1-resman`, and again `3-nothing`
- **THEN** each time it is refused with a message that contains `malformed`, and `GITHUB_OUTPUT` holds no stage
