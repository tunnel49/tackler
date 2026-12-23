# signin-image Specification

## Purpose

Build the sign-in service's container image from the checked-out code, so that Plan and Apply,
each building it, name the same image by digest, and only Apply's push ever writes it anywhere.

Conventions used in the scenarios below. "A valid build" is the image build run on a checkout
of the repository, with `RUNNER_TEMP` naming an empty writable directory and `GITHUB_ENV` a
writable file; the base image the repository names (by digest) is served by a stand-in
registry, which records every request. "The built image" is the image the build leaves in an
OCI image layout and names by its manifest's digest. "Stops" means: exit code 1, one line on
stderr that starts with `::error::` and names the cause, and nothing written to `GITHUB_ENV`.

## Requirements

### Requirement: The same commit builds the same image
The build SHALL make the image from the checked-out code alone, so that two builds of the same
commit, in any directory, at any time and whatever Go settings the caller's environment holds,
give byte-identical images with the same digest.

#### Scenario: Two builds of one commit give one digest
- **WHEN** a valid build is made, and again in another directory with another `RUNNER_TEMP`, at a later time, with an untracked file added to the checkout
- **THEN** both builds name the same digest, and their manifests, configurations and layers are byte-identical

#### Scenario: The caller's Go settings don't change the digest
- **WHEN** a valid build is made, and again with each of `GOFLAGS=-ldflags=-s`, `GOAMD64=v3`, `GOFIPS140=latest`, `GOEXPERIMENT` naming an experiment, `CGO_ENABLED=1` and `GOENV` naming a file that sets `GOFLAGS` in its environment
- **THEN** every build names the same digest

#### Scenario: A change to the program changes the digest
- **WHEN** a valid build is made, and again after a change to the sign-in program's source
- **THEN** the two builds name different digests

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

### Requirement: The base image is named by digest and checked
The repository SHALL name the base image by registry, repository and digest. The build SHALL
fetch it only by that digest, check every manifest, configuration and layer it fetches against
its digest, and stop when the base is named any other way, a fetched part doesn't match, or the
registry fails, with the registry's own message.

#### Scenario: The base is fetched by its digest only
- **WHEN** a valid build is made
- **THEN** every request to the stand-in registry names the base by digest or a blob by digest, and none names a tag

#### Scenario: A base named by tag is refused
- **WHEN** a valid build is made with the repository naming the base image by a tag instead of a digest
- **THEN** it stops with a message that names the base image and says it must be named by digest
- **AND** it makes no request to the stand-in registry

#### Scenario: A part that doesn't match its digest
- **WHEN** a valid build is made but the stand-in registry serves, in turn, a manifest, a configuration and a layer whose bytes don't match the digest asked for
- **THEN** each time it stops with a message that names the digest asked for, and no image is built

#### Scenario: The base registry fails
- **WHEN** a valid build is made but the stand-in registry answers the base's manifest with an error and a message of its own
- **THEN** it stops with a message that holds the registry's message

### Requirement: The build hands the image on and writes to no registry
The build SHALL leave the built image as an OCI image layout under `RUNNER_TEMP` and hand on to
the job's later steps, through `GITHUB_ENV`, its digest as `SIGNIN_IMAGE` and the layout's
location as `SIGNIN_IMAGE_LAYOUT`. It SHALL make no request but reads to any registry, and use
no credential.

#### Scenario: The image is handed on
- **WHEN** a valid build is made
- **THEN** `GITHUB_ENV` holds `SIGNIN_IMAGE=sha256:<64 hexadecimal digits>` and `SIGNIN_IMAGE_LAYOUT=` a directory under `RUNNER_TEMP`
- **AND** that directory is an OCI image layout whose index names exactly one image, of the digest `SIGNIN_IMAGE` gives, holding every blob that image refers to

#### Scenario: The build only reads
- **WHEN** a valid build is made with `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.ambient` in its environment
- **THEN** every request to the stand-in registry is a `GET` or a `HEAD`
- **AND** no request carries `ya29.ambient`

### Requirement: Only a change to the sign-in program changes the image
The built image SHALL keep its digest when a commit changes only parts of Tackler that the sign-in
service doesn't need, such as Plan, Apply, the image build itself or the GitHub provider.

#### Scenario: A change to the rest of Tackler keeps the digest
- **WHEN** a valid build is made, and again after a change to the code of Plan, of Apply and of every other part of Tackler that the sign-in service doesn't need
- **THEN** both builds name the same digest
