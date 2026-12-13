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
- **AND** it declares no other organization policy resource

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
