## REMOVED Requirements

### Requirement: Only Tackler's Apps, as their manifests define them, get a key
**Reason**: Google's side is now checked before the code is redeemed, so a refusal follows a Cloud KMS read.
**Migration**: Replaced by "Only Tackler's Apps, as their manifests define them, get a key imported".

### Requirement: A bad code or a missing key stops the import
**Reason**: A missing key is now found before the code is redeemed.
**Migration**: Replaced by "A bad code stops the import" and "Google's side is checked before the code is used".

## ADDED Requirements

### Requirement: Only Tackler's Apps, as their manifests define them, get a key imported
The App import SHALL refuse, importing nothing, an App whose name is not the name of a manifest `config/github/apps/<role>.json`, that is not owned by the repository's owner, or whose permissions or events differ from its manifest.

#### Scenario: An App that isn't Tackler's is refused
- **WHEN** the code is for an App named `someone-else`, or for the labels App owned by another account
- **THEN** it stops with an error naming the App, and imports no key

#### Scenario: An App with other permissions is refused
- **WHEN** the code is for the labels App with a permission its manifest doesn't give
- **THEN** it stops with an error that says to delete the App and create it again from the bootstrap page, and imports no key

### Requirement: A bad code stops the import
The App import SHALL stop with an error that says what to do, and import nothing, when the code is malformed or GitHub refuses it; GitHub's answer SHALL be in the error.

#### Scenario: A malformed code stops before any call
- **WHEN** the code holds anything but letters and digits
- **THEN** it stops before calling GitHub or Cloud KMS

#### Scenario: A code GitHub refuses stops
- **WHEN** GitHub refuses the code (used, or older than an hour)
- **THEN** it stops with an error that says to create the App again, and imports no key

### Requirement: Google's side is checked before the code is used
Before GitHub redeems the one-time code, the App import SHALL find exactly one key labelled `tackler-role=app-<role>` for every App manifest and make an active import job; when either fails it SHALL stop with Google's reason, say that the code was not used, and not call GitHub.

#### Scenario: No key, or more than one, labelled for the App stops
- **WHEN** the ring holds no key labelled `tackler-role=app-labels`, or two
- **THEN** it stops with an error naming the label, imports nothing, and makes no request to GitHub

#### Scenario: A key ring Google won't open keeps the code
- **WHEN** gcloud refuses to list the key ring, or to make the import job, printing its reason
- **THEN** it stops with an error that holds gcloud's reason and says the same code can be used again, and makes no request to GitHub
