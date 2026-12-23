## RENAMED Requirements

- FROM: `### Requirement: The alert address is never printed`
- TO: `### Requirement: The alert address is printed only among the settings`

## MODIFIED Requirements

### Requirement: The new-organization run prints the settings to commit
At the end of a run that finished, and of a preview, the new-organization run SHALL print the whole
content of `bootstrap.env` on the branch `environment`, one `<NAME>=<value>` per line: `WIF_PROVIDER`, `SEED_PROJECT`, `SEED_PROJECT_NUMBER`, `STATE_BUCKET`, `KEYRING`, `ORG_ID`, `BILLING_ACCOUNT` and `ALERT_EMAIL`, in that order. It SHALL print no
secret.

#### Scenario: The settings match what was created
- **WHEN** the new-organization run finishes on a new organization whose seed project `t49-abc123` has the number `123456789012`
- **THEN** it prints, one line after the other, `WIF_PROVIDER=projects/123456789012/locations/global/workloadIdentityPools/github/providers/tackler`, `SEED_PROJECT=t49-abc123`, `SEED_PROJECT_NUMBER=123456789012`, `STATE_BUCKET=` and the bucket's name, `KEYRING=projects/t49-abc123/locations/europe-north1/keyRings/<ring>`, `ORG_ID=` and `ORG`, `BILLING_ACCOUNT=` and `BILLING`, and `ALERT_EMAIL=` and `ALERT_EMAIL`
- **AND** its output holds neither the passphrase nor an access token

### Requirement: The alert address is printed only among the settings
The new-organization run SHALL pass the alert address to stage 0 only as an input in OpenTofu's
environment, never as an argument, and SHALL print it only as the setting `ALERT_EMAIL` to commit.

#### Scenario: The alert address is only in the settings
- **WHEN** the new-organization run runs against a new organization, once without and once with `PLAN=1`
- **THEN** its output holds the alert address once, in the line `ALERT_EMAIL=` of the settings to commit, and no call's argument holds it
