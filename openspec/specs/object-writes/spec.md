# object-writes Specification

## Purpose

How Tackler's programs and stage code change live objects in Google Cloud and GitHub:
one grant or item at a time, never by replacing a whole access policy or a whole object's
settings. A real need for a whole-object write is met by a change of its own that amends this
spec, not by an exception in code.

## Requirements

### Requirement: Tackler never replaces a whole policy or object
Nothing Tackler runs (its Go commands, its workflows and actions, its stage code) SHALL make a
call that sets a whole access policy, or a request that replaces a whole object's settings or a
whole set of items where a call for a single item exists. Access SHALL be added and removed one
grant at a time. An organization policy (one rule) is written whole, as it has no call for a part
of it, so it is allowed. Stage code declares no Gandi resource: Tackler manages nothing at Gandi.

#### Scenario: No program holds a whole-policy call
- **WHEN** the code of the Go commands and their logic, the workflows and actions under `.github/`, and the stage code under `tofu/` are read
- **THEN** none of them holds a call that sets a whole access policy (`set-iam-policy` in any `gcloud` group, or the `setIamPolicy` API method)

#### Scenario: No program replaces a whole object over the GitHub API
- **WHEN** the code of the Go commands and their logic, and the workflows and actions under `.github/`, are read
- **THEN** none of them sends a `PUT` request to the GitHub API

#### Scenario: A whole-policy call fails under test
- **WHEN** a command runs in a test with the stand-in `gcloud` and calls `set-iam-policy` on any object, even where the test scripted an answer for that call
- **THEN** the call fails with a message naming this rule, and the call is recorded as refused

#### Scenario: No stage code writes to Gandi
- **WHEN** the stage code under `tofu/`, its modules included, is read, and again a copy of it with one planted Gandi resource
- **THEN** the stage code declares no Gandi resource, and the check fails on the copy, naming the planted resource

#### Scenario: Organization policies are written one rule per object
- **WHEN** the stage code under `tofu/`, its modules included, is read
- **THEN** every organization policy it declares is a `google_org_policy_policy`, each object holding one rule of one organization, folder or project
- **AND** the only other organization policy resource it declares is `google_org_policy_custom_constraint`, which defines one rule of our own and sets no policy

### Requirement: A Status field's options are written as one list that keeps their IDs
The options of a GitHub Project's single-select field, its Status field among them, the options of an
organization's single-select issue field, and a repository's topics SHALL be the only sets of items
Tackler's GitHub provider writes as a whole list: GitHub has no call for one option or one topic.
Every write of the options of a field that exists SHALL name each option that stays by the ID GitHub
has for it, so no item of a project and no issue loses its value.

#### Scenario: The options that stay are named by their IDs
- **WHEN** Status options are changed as in `github-provider`'s "A renamed option keeps its items"
- **THEN** the one write holds the field's four options, each with the ID GitHub had for it before the write

#### Scenario: The options of a project's own field are named by their IDs
- **WHEN** a project field is changed as in `github-provider`'s "A renamed option of a project field keeps its items"
- **THEN** the one write holds the field's three options, each with the ID GitHub had for it before the write

#### Scenario: The options of an issue field are named by their IDs
- **WHEN** an issue field is changed as in `github-provider`'s "A renamed option of an issue field keeps its issues"
- **THEN** the one write holds the field's three options, each with the ID GitHub had for it before the write

### Requirement: Only the image push, a ruleset, topics and an environment are written with a PUT
The only `PUT` requests Tackler's Go commands send SHALL be the sign-in image's push, of a blob or a
manifest by digest, to a container registry. The only `PUT`s that reach the GitHub API SHALL be the
GitHub provider's update of one repository ruleset, of one repository's topics, and of one
environment: GitHub has no call for a part of them. An environment's branches SHALL be added and
removed one at a time.

#### Scenario: The image push is the only PUT
- **WHEN** the code of the Go commands and their logic is read, and again a copy of it with one planted `PUT` outside the image push
- **THEN** the only `PUT` requests it holds are the image push's, of a blob or a manifest by digest, and none is to the GitHub API
- **AND** the check fails on the copy, naming the planted file

#### Scenario: A manifest is pushed by digest, never by tag
- **WHEN** the image is pushed as in `stage-apply`'s "The image is pushed before the stage is applied"
- **THEN** every `PUT` of a manifest names it by its digest, so no tag is moved and no other image is replaced

#### Scenario: Only updates GitHub has no smaller call for are a PUT to the GitHub API
- **WHEN** the GitHub provider's checks of whole-object writes read requests to the fake GitHub API: a `PUT` to one repository's ruleset by its ID, one to a repository's topics and one to an environment by its name, and in turn a `PUT` to a repository's whole list of rulesets, to an issue's labels and to a branch's protection
- **THEN** they accept the first three, whatever their bodies hold
- **AND** they report each of the others as a write that replaces a whole object
