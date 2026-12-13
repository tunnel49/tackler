## MODIFIED Requirements

### Requirement: Tackler never replaces a whole policy or object
Nothing Tackler runs (its Go commands, its workflows and actions, its stage code, the App console)
SHALL make a call that sets a whole access policy, or a request that replaces a whole object's
settings or a whole set of items where a call for a single item exists. Access SHALL be added and
removed one grant at a time. An organization policy (one rule) is written whole, as it has no call
for a part of it, so it is allowed. Stage code declares no Gandi resource: Tackler manages nothing
at Gandi.

#### Scenario: No program holds a whole-policy call
- **WHEN** the code of the Go commands and their logic, the workflows and actions under `.github/`, and the stage code under `tofu/` are read
- **THEN** none of them holds a call that sets a whole access policy (`set-iam-policy` in any `gcloud` group, or the `setIamPolicy` API method)

#### Scenario: No program replaces a whole object over the GitHub API
- **WHEN** the code of the Go commands and their logic, the App console's, and the workflows and actions under `.github/`, are read
- **THEN** every `PUT` request to the GitHub API among them is to a path on the list of per-item paths (requirement "A GitHub PUT goes only to an allowed per-item path"), and none of the workflows and actions sends a `PUT`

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

## ADDED Requirements

### Requirement: A GitHub PUT goes only to an allowed per-item path
A GitHub `PUT` SHALL be sent only to a path on this list, each of which adds one item; adding a
path is a change of its own that names the need. Workflows and actions send no `PUT`.

- `/user/installations/{installation_id}/repositories/{repository_id}`: add one repository to an
  App's installation (the App console).

#### Scenario: A PUT to another path is found
- **WHEN** a copy of the code is read with one planted `PUT` to `/repos/{owner}/{repo}/topics`, and again with one planted `PUT` whose path the check can't read as one literal path
- **THEN** the check fails each time, naming the file of the planted request

#### Scenario: The console's PUT is allowed
- **WHEN** the code is read with the App console's request that adds a repository to an installation
- **THEN** the check passes
