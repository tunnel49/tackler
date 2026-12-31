# hand-made-keys Specification

## Purpose

Some keys can only be made by a person, in another service's console. The runs say themselves when one is
missing or about to expire, and how to make it, from its description in `config/keys/`.

A "described key" in the scenarios is one with a file there that gives its secret, its lifetime in days, a
title and steps. gcloud is a fake.

## Requirements

### Requirement: Plan shows how to make a key that is missing
For each key described in `config/keys/`, a Plan run SHALL look whether its secret has an enabled version. When it has none, the run page SHALL show the key's title, that it has no value yet, and its steps, before the last section. A run SHALL never read a key's value to tell this.

#### Scenario: A missing key is shown with its steps
- **WHEN** a Plan run is made with a described key whose secret has no enabled version
- **THEN** the run exits 0, and the run page has a section `## Keys to make by hand` with the key's title, `no value yet`, its steps, and the address in Google Cloud's console where its value is added
- **AND** that section comes before the last one, and no value of a secret was read

#### Scenario: A key that is there isn't mentioned
- **WHEN** a Plan run is made with a described key whose secret has an enabled version made today
- **THEN** the run page has no section `## Keys to make by hand`

#### Scenario: A secret that isn't made yet
- **WHEN** a Plan run is made with a described key whose secret doesn't exist
- **THEN** the run exits 0 and the run page has no section `## Keys to make by hand`

### Requirement: Plan shows a key that is about to expire
When the newest enabled version of a described key's secret is within 30 days of the lifetime the description gives, or past it, the run page SHALL show the key as one that is missing, with the date it expires in place of `no value yet`. A key whose description gives no lifetime SHALL never be shown as one that expires.

#### Scenario: A key that expires soon
- **WHEN** a Plan run is made with a described key that lasts 365 days, whose newest enabled version was made 340 days ago
- **THEN** the run page shows the key's title, its steps, and `renew it before` with the date 25 days from now

#### Scenario: A key that doesn't expire
- **WHEN** a Plan run is made with a described key without a lifetime, whose newest enabled version was made 1000 days ago
- **THEN** the run exits 0, and the run page has no section `## Keys to make by hand`

### Requirement: A plan that needs a missing key says so beside its plan ID
When the stage to apply is the one a missing key names, the run page's last section SHALL say to make that key before Apply is started. The plan ID SHALL still be given, since Apply reads the key when it runs.

#### Scenario: The stage to apply needs the key
- **WHEN** a Plan run is made in which `3-weave` has changes and a described key of `3-weave` has no enabled version
- **THEN** the last section names the key as the one to make first, and gives the plan ID

#### Scenario: Another stage goes on without the key
- **WHEN** a Plan run is made in which `2-github` has changes and a described key of `3-weave` has no enabled version
- **THEN** the last section gives the plan ID and names no key to make first

### Requirement: Plan goes on when it can't look
When it can't be told whether a described key is there or how old it is, for another reason than that the secret doesn't exist, Plan and Apply SHALL go on. The run page SHALL say so in one line, with the key's title and the reason in short, and SHALL show no steps for that key. The log SHALL hold gcloud's own message.

#### Scenario: The versions can't be listed
- **WHEN** a Plan or Apply run is made with a described key, and gcloud refuses to list its secret's versions with `PERMISSION_DENIED`
- **THEN** the run exits 0, and the run page has a line with the key's title and `PERMISSION_DENIED`, without the rest of gcloud's message and without the key's steps
- **AND** the log has gcloud's message

#### Scenario: The list can't be read
- **WHEN** a Plan run is made with a described key, and gcloud's list of its secret's versions isn't in the form expected
- **THEN** the run exits 0, the run page has a line that says so without the key's steps, and the log says what is wrong with it

### Requirement: Apply shows the steps too
When Apply stops because a key its stage needs can't be read, the run page SHALL show the steps of the keys described for that stage. After a stage is applied, the run page SHALL show the described keys that are missing or about to expire, as Plan does.

#### Scenario: Apply stops on a missing key
- **WHEN** Apply is started for a stage that needs Tackler's Temporal key, described for that stage, and the secret has no version
- **THEN** nothing is applied, and the run page shows the key's title and steps

#### Scenario: Apply shows what to make next
- **WHEN** a stage is applied, and a described key's secret has no enabled version
- **THEN** the run exits 0, and the run page shows the key's title and steps

### Requirement: A description that can't be used stops Plan first
Plan SHALL stop before it calls any program when a file in `config/keys/` has no title, no steps, no secret given as `projects/<project>/secrets/<name>`, a lifetime that isn't a positive number of days, or a stage that doesn't exist, naming the file and what is wrong.

#### Scenario: A description without a secret
- **WHEN** a Plan run is made with a file in `config/keys/` that gives no secret
- **THEN** the run stops, naming the file and `secret`, and no program was called

#### Scenario: The repository's own descriptions
- **WHEN** the files in the repository's `config/keys/` are read
- **THEN** there is one for each of `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key`, each needed by `3-weave`, and all can be used
