## REMOVED Requirements

### Requirement: Only the image push, a ruleset and topics are written with a PUT
**Reason**: one more `PUT` is allowed, which adds a single repository to an App's installation.
**Migration**: replaced by "Only the image push, a ruleset, topics and an App's repository are written with a PUT".

## ADDED Requirements

### Requirement: Only the image push, a ruleset, topics and an App's repository are written with a PUT
The only `PUT` requests Tackler's Go commands send SHALL be the sign-in image's push, of a blob or a
manifest by digest, to a container registry. The only `PUT`s that reach the GitHub API SHALL be the
GitHub provider's, of three kinds: the update of one repository ruleset, the update of one
repository's topics, and the adding of one repository to an App's installation. The first two are
sent whole because GitHub has no call for a part of them; the third replaces nothing.

#### Scenario: The image push is the only PUT
- **WHEN** the code of the Go commands and their logic is read, and again a copy of it with one planted `PUT` outside the image push
- **THEN** the only `PUT` requests it holds are the image push's, of a blob or a manifest by digest, and none is to the GitHub API
- **AND** the check fails on the copy, naming the planted file

#### Scenario: A manifest is pushed by digest, never by tag
- **WHEN** the image is pushed as in `stage-apply`'s "The image is pushed before the stage is applied"
- **THEN** every `PUT` of a manifest names it by its digest, so no tag is moved and no other image is replaced

#### Scenario: Only three updates are a PUT to the GitHub API
- **WHEN** the GitHub provider's checks of whole-object writes read requests to the fake GitHub API: a `PUT` to one repository's ruleset by its ID, one to a repository's topics and one to a repository of an App's installation, both by their IDs, and in turn a `PUT` to a repository's whole list of rulesets, to an issue's labels, to a branch's protection and to an installation's whole list of repositories
- **THEN** they accept the first three, whatever their bodies hold
- **AND** they report each of the others as a write that replaces a whole object
