# object-writes Specification

## Purpose

How Tackler's programs and stage code change live objects in Google Cloud, GitHub and Gandi:
one grant or item at a time, never by replacing a whole access policy or a whole object's
settings. A real need for a whole-object write is met by a change of its own that amends this
spec, not by an exception in code.

## Requirements

### Requirement: Tackler never replaces a whole policy or object
Nothing Tackler runs (its Go commands, its workflows and actions, its stage code) SHALL make a
call that sets a whole access policy, or a request that replaces a whole object's settings or a
whole set of items where a call for a single item exists. Access SHALL be added and removed one
grant at a time. A Gandi record set is written whole: Gandi stores all values of a name and type
as one set and has no call for a single value, so that is allowed.

#### Scenario: No program holds a whole-policy call
- **WHEN** the code of the Go commands and their logic, the workflows and actions under `.github/`, and the stage code under `tofu/` are read
- **THEN** none of them holds a call that sets a whole access policy (`set-iam-policy` in any `gcloud` group, or the `setIamPolicy` API method)

#### Scenario: No program replaces a whole object over the GitHub API
- **WHEN** the code of the Go commands and their logic, and the workflows and actions under `.github/`, are read
- **THEN** none of them sends a `PUT` request to the GitHub API

#### Scenario: A whole-policy call fails under test
- **WHEN** a command runs in a test with the stand-in `gcloud` and calls `set-iam-policy` on any object, even where the test scripted an answer for that call
- **THEN** the call fails with a message naming this rule, and the call is recorded as refused

#### Scenario: The only whole write to Gandi is a record set
- **WHEN** the stage code under `tofu/`, its modules included, is read
- **THEN** the only Gandi resource it declares is the record set `gandi_livedns_record`, one name and type of one zone per object
- **AND** it declares no Gandi resource that manages a zone's whole record list, a zone's or domain's settings, or anything else at Gandi
