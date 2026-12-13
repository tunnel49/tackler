## ADDED Requirements

### Requirement: The bootstrap set holds none of the organization baseline
No address in `bootstrap.targets` SHALL name an object of the organization baseline (spec
`organization-baseline`): it comes with stage 0's first ordinary Apply. A plan limited to the
bootstrap set SHALL need no alert address.

#### Scenario: The first run makes none of the baseline
- **WHEN** stage 0 is planned and applied with stand-in providers and the test inputs, limited to the addresses in `bootstrap.targets`
- **THEN** no folder `foundation`, organization policy, logs project, log bucket, organization sink, dataset, essential contact or grant to a configured group is created

#### Scenario: The first run needs no alert address
- **WHEN** stage 0 is planned with stand-in providers and the test inputs but without the alert address, limited to the addresses in `bootstrap.targets`
- **THEN** the plan succeeds
