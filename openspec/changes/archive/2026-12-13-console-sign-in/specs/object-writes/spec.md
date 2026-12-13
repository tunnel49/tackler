## ADDED Requirements

### Requirement: The console image's push by digest is the one allowed PUT
Pushing the console image to the container registry SHALL address every blob and the image
manifest by its digest, never by a tag: it creates content that can't change, so it is not a
whole-object write. It SHALL be the only `PUT` in Tackler's commands and their logic.

#### Scenario: The only PUT is the image push by digest
- **WHEN** the code of the Go commands and their logic is read
- **THEN** the only code that sends a `PUT` is the console image's push, and it names no tag

#### Scenario: A PUT elsewhere is still refused
- **WHEN** a copy of the code with one planted `PUT` in another package is read
- **THEN** the check fails, naming the planted file
