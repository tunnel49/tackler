## MODIFIED Requirements

### Requirement: The service keeps its CPU while it runs
The service's instance SHALL keep its CPU between requests, so its own timed work (the sweep that
revokes idle sessions' tokens) runs while the instance does. It SHALL still run at most one
instance and none when it takes no requests.

#### Scenario: CPU is kept between requests
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service's container has CPU idling off (`cpu_idle` false) and sets limits of `cpu` `1000m` and `memory` `512Mi` (without other resources, the provider sends no resources and Cloud Run idles the CPU)
- **AND** its revision template's minimum instance count is 0 or unset
