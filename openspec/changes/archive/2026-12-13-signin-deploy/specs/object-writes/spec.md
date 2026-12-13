# Spec Delta

## ADDED Requirements

### Requirement: Only the image push writes whole objects to a registry
The only `PUT` requests Tackler's Go commands send SHALL be the sign-in image's push: a blob or a
manifest by digest, to a container registry. These write content-addressed objects that no call
writes in part, and replace nothing. No `PUT` SHALL reach the GitHub API.

#### Scenario: The image push is the only PUT
- **WHEN** the code of the Go commands and their logic is read, and again a copy of it with one planted `PUT` outside the image push
- **THEN** the only `PUT` requests it holds are the image push's, of a blob or a manifest by digest, and none is to the GitHub API
- **AND** the check fails on the copy, naming the planted file

#### Scenario: A manifest is pushed by digest, never by tag
- **WHEN** the image is pushed as in `stage-apply`'s "The image is pushed before the stage is applied"
- **THEN** every `PUT` of a manifest names it by its digest, so no tag is moved and no other image is replaced
