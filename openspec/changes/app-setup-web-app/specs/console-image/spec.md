## Purpose

The console service's image: built from the checked-out code the same way at Plan and Apply, so
stage 0's plan names, by digest, exactly the code Apply deploys, and published only by an approved
Apply after its plans agree.

## ADDED Requirements

### Requirement: The image is built from the checkout, byte for byte the same
The console's image build SHALL build the console page (its WebAssembly and static files) and the
console service from the checkout, and give the same image digest for the same code whatever the
machine, time or path it is built in. The digest SHALL reach stage 0 as its setting for the
console's image, at Plan and at Apply.

#### Scenario: Two builds of one checkout agree
- **WHEN** the image is built twice from the same checkout, in different directories and at different times
- **THEN** both builds give the same digest

#### Scenario: A change to the console changes the digest
- **WHEN** the image is built from a checkout, and again after one line of the console's code changed
- **THEN** the digests differ

#### Scenario: Stage 0 is planned with the built digest
- **WHEN** the Plan workflow file is read
- **THEN** it builds the console's image before planning, and stage 0's plan gets the built digest as the console's image setting, which a caller's `TF_VAR_` can't replace

### Requirement: Only Apply publishes the image, after its plans agree
The Apply workflow SHALL push the console's image to the seed project's image repository only when
applying stage 0, after its new plan agreed with the sealed one, and before stage 0 is applied;
Plan SHALL push nothing.

#### Scenario: Plan publishes nothing
- **WHEN** a Plan run is made
- **THEN** no image is pushed and no request writes to the image repository

#### Scenario: Apply pushes the planned image
- **WHEN** `stage apply 0-bootstrap` runs and its new plan agrees with the sealed plan, which names image digest `sha256:aaa…`
- **THEN** the image with digest `sha256:aaa…` is pushed to the seed project's image repository before OpenTofu applies, acting as `tackler-bootstrap-rw`

#### Scenario: Plans that disagree push nothing
- **WHEN** `stage apply 0-bootstrap` runs and its new plan differs from the sealed plan
- **THEN** no image is pushed
