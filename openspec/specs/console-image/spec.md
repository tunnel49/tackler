# console-image Specification

## Purpose

The console's container image: built reproducibly from the checked-out commit, so that Plan can
name it by digest without pushing it and Apply can build the same bytes again and push exactly
what was approved.

## Requirements

### Requirement: The console image is built reproducibly from the checkout
`build-console` SHALL build, from the checked-out code, an OCI image of the console for
linux/amd64: a static binary, a pinned CA bundle, the sign-in App's manifest and, once committed,
its client ID. The same commit SHALL give the same image digest, wherever and whenever it is
built.

#### Scenario: The same code gives the same digest
- **WHEN** the image is built twice from the same checkout, into different directories, at different times
- **THEN** both builds give the same digest, and the same bytes for every blob

#### Scenario: Other code gives another digest
- **WHEN** the image is built, then built again after the sign-in App's client ID file is added
- **THEN** the digests differ

#### Scenario: The image holds what the console needs
- **WHEN** the image is built
- **THEN** its one layer holds the console binary as entry point, the CA bundle, `signin.json` and, when committed, `signin.client-id`, every entry with fixed times and owner, and the image runs as a user other than root

#### Scenario: A changed CA bundle stops the build
- **WHEN** the committed CA bundle doesn't match its committed SHA-256
- **THEN** the build stops with a message naming the bundle, and builds nothing

### Requirement: The build hands the digest on to the job's later steps
`build-console` SHALL hand `CONSOLE_IMAGE` (the digest) and `CONSOLE_IMAGE_DIR` (where the image
is) on to the job's later steps through `GITHUB_ENV`, and print the digest.

#### Scenario: The digest is handed on
- **WHEN** `build-console` runs with `GITHUB_WORKSPACE`, `RUNNER_TEMP` and `GITHUB_ENV` set
- **THEN** `GITHUB_ENV` gains `CONSOLE_IMAGE=sha256:<64 hex digits>` and `CONSOLE_IMAGE_DIR=<a directory under RUNNER_TEMP>`, and the log names the digest

#### Scenario: A failed build stops the step
- **WHEN** the Go build fails
- **THEN** `build-console` stops with the compiler's own message and hands nothing on

### Requirement: The image is pushed by digest to the repository the plan names
Pushing SHALL send the image built in the job to the image reference the approved plan names,
only when its digest is the one in that reference, each blob once and the manifest by its digest,
never by a tag, with the given access token; the registry's error SHALL be in the stop.

#### Scenario: The image is pushed
- **WHEN** the image is pushed to an empty registry
- **THEN** the registry holds the image's config, layer and manifest under that digest, and no tag

#### Scenario: Blobs already there are not sent again
- **WHEN** the image is pushed to a registry that already holds its layer
- **THEN** the layer is not uploaded again, and the manifest is

#### Scenario: Another digest is not pushed
- **WHEN** the reference to push names another digest than the built image's
- **THEN** nothing is sent to the registry, and the stop names both digests

#### Scenario: The registry refuses
- **WHEN** the registry answers an upload with 403 and a message
- **THEN** the push stops with the status and the registry's message
