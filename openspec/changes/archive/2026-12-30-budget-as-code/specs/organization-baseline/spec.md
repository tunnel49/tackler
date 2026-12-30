## ADDED Requirements

### Requirement: A budget warns before the bill grows
Stage 0 SHALL keep one budget of $10 a month for the whole billing account, with every project and
service in it and also what credits pay for. Its mail SHALL go to the billing account's administrators
and users, and to the alert address the stage is given.

#### Scenario: The budget covers the whole billing account
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a budget of $10 a month is planned on the billing account the inputs name, not limited to a project or service, with credits not subtracted
- **AND** it warns when 50, 90 and 100% is spent, and when 100% is forecast
- **AND** its mail also goes to `alerts@example.com`
