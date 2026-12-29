## ADDED Requirements

### Requirement: Our Grafana gets a receiver and alerts
The program that sets up alerts SHALL make in our Grafana the folder `tackler-alerts`, the receiver it is given and, in that folder, each alert
it is given. The receiver SHALL call its address with a `POST` that carries the key as bearer token and the extra headers, and SHALL NOT call it
when an alert is over. An alert SHALL hold when its query on Grafana's logs answers more than 0, and SHALL NOT hold when it answers nothing.

#### Scenario: An empty Grafana gets the folder, the receiver and the alerts
- **WHEN** the program is run on a Grafana without any of them, with the receiver `example-receiver`, its address, an extra header and a key, and
  two alerts with different titles, queries and intervals
- **THEN** it exits 0, and Grafana has one folder, `tackler-alerts`, one receiver, `example-receiver`, and the two alerts, both in that folder
- **AND** the receiver calls that address by `POST` with that key as bearer token and that header, and not when an alert is over
- **AND** each alert has its own title, query and interval, and notifies `example-receiver`

#### Scenario: What makes an alert hold
- **WHEN** the program has set up an alert
- **THEN** the alert's condition is that its query, asked of `grafanacloud-logs` over the last ten minutes, answers more than 0
- **AND** no answer counts as not holding

### Requirement: A second run changes the receiver and the alerts
When Grafana already has the receiver or an alert of the name it is given, the program SHALL change it to what it is given now and SHALL NOT make
another. It SHALL send the key each time. It SHALL leave the folder that is there, and an alert that it is no longer given, as they are.

#### Scenario: The receiver gets another address, key and headers
- **WHEN** the program is run again with another address, another key and another extra header in place of the first
- **THEN** it exits 0, and Grafana still has one folder and one receiver, which has the new address, the new key and only the new header

#### Scenario: An alert gets another query
- **WHEN** the program is run again with another title, query and interval for an alert
- **THEN** it exits 0, and Grafana still has one alert of that name, with the new title, query and interval

#### Scenario: One alert more and one less
- **WHEN** the program is run again with one of its two alerts and a new one
- **THEN** it exits 0, and Grafana has all three alerts

### Requirement: A query that keeps failing is reported
Each alert SHALL be set up so that a failure of its query raises an alert of its own at the same receiver. The receiver SHALL first be called five
minutes after an alert began, so a failure that is over by then calls nothing. An alert that goes on SHALL call it again after five days.

#### Scenario: What an alert does when its query fails
- **WHEN** the program has set up an alert
- **THEN** the alert's `execErrState` is `Error`
- **AND** its notifications are grouped by `alertname`, wait five minutes before the first and are repeated after five days

### Requirement: Alerts that can't be set up fail the program
The program SHALL check what it is given before it calls Grafana, and SHALL fail and say what is wrong when something is missing or two alerts have
the same name. When Grafana refuses the folder, the receiver or an alert, it SHALL fail with Grafana's own message and name the object.

#### Scenario: Grafana refuses the receiver
- **WHEN** the program is run and Grafana refuses the receiver
- **THEN** it fails with Grafana's message and the receiver's name, and no alert was made

#### Scenario: Grafana refuses an alert
- **WHEN** the program is run and Grafana refuses an alert
- **THEN** it fails with Grafana's message and that alert's name

#### Scenario: Something for the alerts is missing
- **WHEN** the program is run without the receiver's key, or with an alert that has no query
- **THEN** it fails, says what is missing, and calls neither Grafana Cloud nor our Grafana

#### Scenario: Two alerts have the same name
- **WHEN** the program is run with two alerts of the same name
- **THEN** it fails, names the alert, and calls neither Grafana Cloud nor our Grafana

#### Scenario: The program for alerts is run at Plan
- **WHEN** the program is run with `none` as Tackler's key
- **THEN** it fails, says that the key is missing, and calls neither Grafana Cloud nor our Grafana

### Requirement: The receiver's key is never shown
The program that sets up alerts SHALL never show the receiver's key, nor either of the tokens it uses, in its output or in an error, also when
Grafana's own message holds the key.

#### Scenario: The output of a run holds no key
- **WHEN** the program has set up the receiver and the alerts, and again when it has changed them
- **THEN** its output and its errors hold neither the receiver's key nor a token

#### Scenario: Grafana's refusal repeats the key
- **WHEN** the program is run and Grafana refuses the receiver with a message that holds the receiver's key
- **THEN** it fails with the rest of Grafana's message, and neither its output nor its errors hold the key

## MODIFIED Requirements

### Requirement: The sign-in to our Grafana doesn't outlive the program
A program that sets something up in our Grafana, a repository or alerts, SHALL sign in to it with a service account that it makes for itself,
whose token lasts ten minutes at most. It SHALL delete the account before it ends, also when a step fails.

#### Scenario: The service account is gone after a run
- **WHEN** the program has run and exited 0
- **THEN** the service account it made is deleted

#### Scenario: The service account is gone after a failure
- **WHEN** the program is run and Grafana refuses the repository
- **THEN** it fails with Grafana's message, and the service account it made is deleted

#### Scenario: Deleting the service account fails
- **WHEN** the program is run and Grafana refuses to delete the service account
- **THEN** it fails with Grafana's message and the ID of the account to delete by hand, and the output holds no token

#### Scenario: The service account for alerts is gone after a run
- **WHEN** the program that sets up alerts has run and exited 0
- **THEN** the service account it made is deleted

#### Scenario: The service account for alerts is gone after a failure
- **WHEN** the program that sets up alerts is run and Grafana refuses the receiver, and again when Grafana refuses an alert
- **THEN** it fails with Grafana's message, and the service account it made is deleted

#### Scenario: Deleting the service account for alerts fails
- **WHEN** the program that sets up alerts is run and Grafana refuses to delete the service account
- **THEN** it fails with Grafana's message and the ID of the account to delete by hand, and the output holds neither the receiver's key nor a token
