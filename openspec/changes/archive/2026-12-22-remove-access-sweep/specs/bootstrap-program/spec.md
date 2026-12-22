## ADDED Requirements

### Requirement: The bootstrap program changes objects only through stage code
The new-organization run SHALL make no changing `gcloud` call of its own: only OpenTofu changes
objects, through stage 0's code and the empty states it starts for the other stages. It SHALL
never replace a whole access policy or a whole object.

#### Scenario: The new-organization run changes objects only through stage 0's code
- **WHEN** the new-organization run runs without `PLAN=1` against a new organization
- **THEN** every `gcloud` call it makes only reads, and it makes no call that sets a whole access policy

### Requirement: The program takes no argument
The bootstrap program SHALL have one job, setting up a new organization, and SHALL take no
argument. With any argument it SHALL exit non-zero saying so, and SHALL call nothing.

#### Scenario: An argument stops it before any call
- **WHEN** the bootstrap program runs with the argument `access`
- **THEN** it exits non-zero, saying that it sets up a new organization and takes no argument
- **AND** it calls neither `gcloud` nor `tofu` and downloads nothing

## MODIFIED Requirements

### Requirement: The bootstrap program is tested without Google Cloud
The bootstrap program's behaviour SHALL be tested by running the built program against a fake
`gcloud` and a fake `tofu`, the latter served as a stand-in OpenTofu release from the test
itself, as part of the behaviour tests, with no Google credential, no call to Google Cloud and
no download from the internet.

#### Scenario: The bootstrap tests run without credentials
- **WHEN** the behaviour tests run with no Google credential in the environment and no network
- **THEN** the bootstrap program's tests run against the fake `gcloud` and the fake `tofu` and pass

## REMOVED Requirements

### Requirement: The bootstrap program leaves other access alone
**Reason**: the access sweep is gone (tackler#277).
**Migration**: none; the sweep was never run, and tackler#94 covers what main's grants leave behind.

### Requirement: The preview shows the changes and makes none
**Reason**: the access sweep is gone (tackler#277). The new-organization run has its own preview requirement.
**Migration**: none; the sweep was never run, and tackler#94 covers what main's grants leave behind.

### Requirement: The bootstrap program stops rather than guess
**Reason**: the access sweep is gone (tackler#277). The new-organization run has its own stops.
**Migration**: none; the sweep was never run, and tackler#94 covers what main's grants leave behind.

### Requirement: Each read-only identity ends with its stage access and no more
**Reason**: the access sweep is gone (tackler#277).
**Migration**: none; the sweep was never run, and tackler#94 covers what main's grants leave behind.

### Requirement: The plan environment ends able to act as the read-only identities and list the keys, and holding nothing else
**Reason**: the access sweep is gone (tackler#277).
**Migration**: none; the sweep was never run, and tackler#94 covers what main's grants leave behind.

### Requirement: The bootstrap program changes one grant at a time
**Reason**: its part about the sweep is gone (tackler#277); the rest is "The bootstrap program changes objects only through stage code".
**Migration**: none; the sweep was never run, and tackler#94 covers what main's grants leave behind.

### Requirement: The program's argument names its job
**Reason**: there is one job left (tackler#277); replaced by "The program takes no argument".
**Migration**: none; the sweep was never run, and tackler#94 covers what main's grants leave behind.
