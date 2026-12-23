## ADDED Requirements

### Requirement: Tackler makes and renews each service account's key
For each service account the configuration lists, an Apply of the stage SHALL make a key at Temporal that lasts 548 days and add it to the secret `key_secret` names. A plan SHALL show the key as an object to create, with its secret and never its value, and SHALL replace it when the account or the secret changes and once a year, on 2 July, so that a new key is in place at least five months before the old one expires.

#### Scenario: The plan shows the key
- **WHEN** the stage is planned with the repository's configuration
- **THEN** the plan creates one key for `loom-build`, for Loom's secret `temporal-api-key`, and names the year it is for

### Requirement: A made key goes only into its secret
The program that makes a key SHALL add it to the secret as its newest version, and SHALL never show it, nor either of the tokens it uses.

#### Scenario: The key is made and stored
- **WHEN** the program is run for `loom-build`, the secret can be written, and Temporal makes the key
- **THEN** it exits 0, one key was made for that account, expiring in 548 days, and the secret's newest version is that key
- **AND** the output holds neither the key nor a token

### Requirement: A key that can't be stored isn't left behind
Before it makes a key, the program SHALL check that it may add a version to the secret. When a key was made but isn't stored, it SHALL delete the key at Temporal. Either way it SHALL fail with the service's own message.

#### Scenario: The secret can't be written
- **WHEN** the program is run and its Google account may not add a version to the secret
- **THEN** it fails naming the secret and the missing permission, and no key was made

#### Scenario: Temporal refuses to make the key
- **WHEN** the program is run and Temporal refuses to make a key
- **THEN** it fails with Temporal's message, and the secret got no version

#### Scenario: Storing the key fails
- **WHEN** the program is run, Temporal makes the key and Google refuses to add the version
- **THEN** it fails with Google's message, and the key was deleted

#### Scenario: Temporal doesn't finish making the key
- **WHEN** the program is run and Temporal says that making the key failed
- **THEN** it fails with Temporal's reason, the key was deleted, and the secret got no version

## MODIFIED Requirements

### Requirement: No Temporal key is in the state
The stage SHALL declare no object that keeps a Temporal API key, and SHALL take Tackler's own only as an
ephemeral, sensitive input, so that no key is ever in code, plan or state.

#### Scenario: The stage makes no key and keeps none
- **WHEN** the code of stage `3-weave` is read
- **THEN** it declares no Temporal API key
- **AND** its input `token_temporal` is declared with `ephemeral = true` and `sensitive = true`
