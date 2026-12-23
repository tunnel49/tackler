## MODIFIED Requirements

### Requirement: Only the image push writes whole objects to a registry
The only `PUT` requests Tackler's Go commands send SHALL be the sign-in image's push: a blob or a
manifest by digest, to a container registry. These write content-addressed objects that no call
writes in part, and replace nothing. The only `PUT` that reaches the GitHub API SHALL be
Tackler's GitHub provider's update of one repository ruleset, named by its ID: GitHub has no
call for one of a ruleset's rules.

#### Scenario: The image push is the only PUT
- **WHEN** the code of the Go commands and their logic is read, and again a copy of it with one planted `PUT` outside the image push
- **THEN** the only `PUT` requests it holds are the image push's, of a blob or a manifest by digest, and none is to the GitHub API
- **AND** the check fails on the copy, naming the planted file

#### Scenario: A manifest is pushed by digest, never by tag
- **WHEN** the image is pushed as in `stage-apply`'s "The image is pushed before the stage is applied"
- **THEN** every `PUT` of a manifest names it by its digest, so no tag is moved and no other image is replaced

#### Scenario: Only one ruleset's update is a PUT to the GitHub API
- **WHEN** the GitHub provider's checks of whole-object writes read requests to the fake GitHub API: a `PUT` to one repository's ruleset by its ID, and in turn a `PUT` to a repository's whole list of rulesets, its topics and its branch protection
- **THEN** they accept the ruleset's update, whatever its body holds
- **AND** they report each of the others as a write that replaces a whole object
