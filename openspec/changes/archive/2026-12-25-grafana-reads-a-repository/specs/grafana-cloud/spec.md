## ADDED Requirements

### Requirement: Grafana is told which repository holds its dashboards
The program that sets up a repository SHALL make our Grafana read dashboards from the folder and branch of the public GitHub repository it is
given, once a minute, without a key to GitHub and without the right to write there. When Grafana already has a repository of that name, the
program SHALL change it to what it is given. It SHALL never show the tokens it uses.

#### Scenario: Grafana gets a repository to read
- **WHEN** the program is run for the stack `tunnel49` with the repository `weave`, its branch `main` and its folder `grafana/`
- **THEN** it exits 0 once Grafana has read the folder
- **AND** Grafana has one repository, `weave`, with that address, branch and folder, read once a minute, with no GitHub token and no way to write
- **AND** the output holds no token

#### Scenario: Grafana already reads the repository
- **WHEN** the program is run again with another folder
- **THEN** it exits 0, and Grafana still has one repository, `weave`, which now has the new folder

#### Scenario: The program for a repository is run at Plan
- **WHEN** the program is run with `none` as Tackler's key
- **THEN** it fails, says that the key is missing, and doesn't call Grafana

### Requirement: A repository Grafana can't read fails the program
The program SHALL fail with Grafana's own message when Grafana refuses the repository, can't reach it or can't use a file in it, and when
Grafana hasn't read it within two minutes.

#### Scenario: Grafana can't reach the repository
- **WHEN** the program is run and Grafana says that it can't reach the repository
- **THEN** it fails with Grafana's message

#### Scenario: Grafana can't use a file
- **WHEN** the program is run and Grafana says that a file in the folder is no dashboard
- **THEN** it fails with Grafana's message, which names the file

#### Scenario: Grafana doesn't get to reading the repository
- **WHEN** the program is run and Grafana hasn't read the repository after two minutes
- **THEN** it fails and says so

### Requirement: The sign-in to our Grafana doesn't outlive the program
The program SHALL sign in to our Grafana with a service account that it makes for itself, whose token lasts ten minutes at most. It SHALL delete
the account before it ends, also when a step fails.

#### Scenario: The service account is gone after a run
- **WHEN** the program has run and exited 0
- **THEN** the service account it made is deleted

#### Scenario: The service account is gone after a failure
- **WHEN** the program is run and Grafana refuses the repository
- **THEN** it fails with Grafana's message, and the service account it made is deleted

#### Scenario: Deleting the service account fails
- **WHEN** the program is run and Grafana refuses to delete the service account
- **THEN** it fails with Grafana's message and the ID of the account to delete by hand, and the output holds no token
