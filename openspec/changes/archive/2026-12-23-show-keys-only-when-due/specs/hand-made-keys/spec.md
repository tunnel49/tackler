## MODIFIED Requirements

### Requirement: Plan goes on when it can't look
When it can't be told whether a described key is there or how old it is, for another reason than that the secret doesn't exist, Plan and Apply SHALL go on. The run page SHALL say so in one line, with the key's title and the reason in short, and SHALL show no steps for that key. The log SHALL hold gcloud's own message.

#### Scenario: The versions can't be listed
- **WHEN** a Plan or Apply run is made with a described key, and gcloud refuses to list its secret's versions with `PERMISSION_DENIED`
- **THEN** the run exits 0, and the run page has a line with the key's title and `PERMISSION_DENIED`, without the rest of gcloud's message and without the key's steps
- **AND** the log has gcloud's message

#### Scenario: The list can't be read
- **WHEN** a Plan run is made with a described key, and gcloud's list of its secret's versions isn't in the form expected
- **THEN** the run exits 0, the run page has a line that says so without the key's steps, and the log says what is wrong with it
