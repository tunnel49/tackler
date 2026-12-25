# grafana-cloud Specification

## Purpose

How Tackler makes keys at Grafana Cloud. In the scenarios Grafana and Google are fakes, and the program is given Tackler's
key and Google's access token as an Apply gives them.

## Requirements

### Requirement: A Grafana key goes only into its secret
The program that makes a Grafana key SHALL make it for the access policy, name and number of days it is given, and add it to the secret as its
newest version. It SHALL never show the key, nor either of the tokens it uses.

#### Scenario: A Grafana key is made and stored
- **WHEN** the program is run for the policy `example-policy` in the region `prod-eu-west-2`, with the name `loom-builds` and 548 days, and the secret can be written
- **THEN** it exits 0, one key was made for that policy in that region, expiring in 548 days, and the secret's newest version is that key
- **AND** the output holds neither the key nor a token

#### Scenario: A second key of the same name
- **WHEN** the program is run again a year later with the same arguments, while the first key still exists
- **THEN** it exits 0, and the two keys have different names, both beginning with `loom-builds`

#### Scenario: The program is run at Plan
- **WHEN** the program is run with `none` as Tackler's key
- **THEN** it fails, says that the key is missing, and calls neither Grafana nor Google

### Requirement: A Grafana key that can't be stored isn't left behind
Before it makes a key, the program SHALL check that it may add a version to the secret. When a key was made but isn't stored, it SHALL delete
the key at Grafana. Either way it SHALL fail with the service's own message.

#### Scenario: The secret for a Grafana key can't be written
- **WHEN** the program is run and its Google account may not add a version to the secret
- **THEN** it fails naming the secret and the missing permission, and no key was made

#### Scenario: Grafana refuses to make the key
- **WHEN** the program is run and Grafana refuses to make a key
- **THEN** it fails with Grafana's message, and the secret got no version

#### Scenario: Storing a Grafana key fails
- **WHEN** the program is run, Grafana makes the key and Google refuses to add the version
- **THEN** it fails with Google's message, and the key was deleted

#### Scenario: Deleting a Grafana key fails too
- **WHEN** the program is run, Google refuses to add the version, and Grafana refuses to delete the key
- **THEN** it fails with both messages and the ID of the key to delete by hand, and the output doesn't hold the key
