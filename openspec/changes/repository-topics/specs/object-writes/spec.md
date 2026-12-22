## MODIFIED Requirements

### Requirement: Only the image push writes whole objects to a registry
The only `PUT` requests Tackler's Go commands send SHALL be the sign-in image's push: a blob or a
manifest by digest, to a container registry. These write content-addressed objects that no call
writes in part, and replace nothing. The only `PUT`s that reach the GitHub API SHALL be
the GitHub provider's update of one repository ruleset, named by its ID, and of one repository's
topics: GitHub has no call for one of a ruleset's rules, or for one topic.

#### Scenario: The image push is the only PUT
- **WHEN** the code of the Go commands and their logic is read, and again a copy of it with one planted `PUT` outside the image push
- **THEN** the only `PUT` requests it holds are the image push's, of a blob or a manifest by digest, and none is to the GitHub API
- **AND** the check fails on the copy, naming the planted file

#### Scenario: A manifest is pushed by digest, never by tag
- **WHEN** the image is pushed as in `stage-apply`'s "The image is pushed before the stage is applied"
- **THEN** every `PUT` of a manifest names it by its digest, so no tag is moved and no other image is replaced

#### Scenario: Only a ruleset's and a repository's topics' updates are a PUT to the GitHub API
- **WHEN** the GitHub provider's checks of whole-object writes read requests to the fake GitHub API: a `PUT` to one repository's ruleset by its ID and one to a repository's topics, and in turn a `PUT` to a repository's whole list of rulesets, to an issue's labels and to a branch's protection
- **THEN** they accept the ruleset's update and the topics' update, whatever their bodies hold
- **AND** they report each of the others as a write that replaces a whole object
