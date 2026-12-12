# Spec Delta

## MODIFIED Requirements

### Requirement: The bootstrap program is tested without Google Cloud
The bootstrap program's behaviour SHALL be tested by running the built program against a fake
`gcloud` and a fake `tofu`, the latter served as a stand-in OpenTofu release from the test
itself, as part of the behaviour tests, with no Google credential, no call to Google Cloud and
no download from the internet.

#### Scenario: The bootstrap tests run without credentials
- **WHEN** the behaviour tests run with no Google credential in the environment and no network
- **THEN** the bootstrap program's tests of every job (the new-organization run, `access` and `cutover`) run against the fake `gcloud` and the fake `tofu` and pass

### Requirement: The program's argument names its job
Run with no argument, the bootstrap program SHALL set up a new organization (the
new-organization run). Run with the argument `access`, it SHALL do the access sweep. Run with
the argument `cutover`, it SHALL do the cut-over. With any other argument it SHALL exit non-zero
naming the three jobs, and SHALL call nothing.

#### Scenario: An unknown argument stops it before any call
- **WHEN** the bootstrap program runs with the argument `sweep`
- **THEN** it exits non-zero naming the new-organization run (no argument), `access` and `cutover`
- **AND** it calls neither `gcloud` nor `tofu` and downloads nothing

#### Scenario: The sweep runs only when asked for
- **WHEN** the bootstrap program runs with no argument against an organization set up from main
- **THEN** no grant to the three read-only identities or the `plan` environment is added or removed

#### Scenario: The cut-over runs only when asked for
- **WHEN** the bootstrap program runs with no argument or with `access` against an organization set up from main
- **THEN** no state in the state bucket is written
