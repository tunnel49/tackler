## MODIFIED Requirements

### Requirement: The image is the pinned base with the sign-in program on top
The built image SHALL be a `linux/amd64` image made of the base image's layers, in order, and one
more layer holding only the sign-in program, which is the image's entry point and runs as user
`65532` (the distroless base's `nonroot`), set by the build whatever the base's configuration
names.

#### Scenario: What the image holds
- **WHEN** a valid build is made
- **THEN** the built image's layers are the base image's layers, in their order, followed by exactly one layer, which holds one file: the sign-in program, executable
- **AND** its configuration names `linux` and `amd64`, the program as its entry point, and a user that is not root

#### Scenario: The image runs as 65532 whatever the base says
- **WHEN** a valid build is made on a base whose configuration names no user, and again on one that names `root`
- **THEN** each built image's configuration names the user `65532`

#### Scenario: The image's history matches its layers
- **WHEN** a valid build is made on a base whose configuration's `history` has one entry for each of its layers
- **THEN** the built image's configuration's `history` has one entry for each of its layers: the base's entries, in their order, then one that names the build of the sign-in program and holds no time
