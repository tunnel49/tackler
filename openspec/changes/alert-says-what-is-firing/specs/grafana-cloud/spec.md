## ADDED Requirements

### Requirement: The receiver's call can have a body of our own
The program that sets up alerts SHALL take a template for the body of the receiver's call, in Grafana's template language, and SHALL give it to
the receiver unchanged. Without one, the receiver SHALL send Grafana's own body.

#### Scenario: The receiver is given a template for its body
- **WHEN** the program is run on an empty Grafana with a template that holds quotes and braces
- **THEN** it exits 0, and the receiver has exactly that template as its custom payload
- **AND** its address, key and extra headers are what they are without a template

#### Scenario: The receiver is given no template
- **WHEN** the program is run on an empty Grafana without a template
- **THEN** it exits 0, and the receiver has no custom payload

#### Scenario: A receiver that is there gets a template, and loses it again
- **WHEN** the program is run with a template on a Grafana whose receiver has none, and then again without one
- **THEN** the receiver has the template after the first of these runs and no custom payload after the second
