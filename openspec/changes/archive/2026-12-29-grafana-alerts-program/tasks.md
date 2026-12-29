# Tasks

## 1. The receiver and the alerts

- [x] 1.1 Scenario "An empty Grafana gets the folder, the receiver and the alerts", also without extra headers
- [x] 1.2 Scenario "What makes an alert hold"
- [x] 1.3 Scenario "What an alert does when its query fails"

## 2. A second run

- [x] 2.1 Scenario "The receiver gets another address, key and headers", with no `PUT` sent
- [x] 2.2 Scenario "An alert gets another query"
- [x] 2.3 Scenario "One alert more and one less"

## 3. What can go wrong

- [x] 3.1 Scenario "Grafana refuses the receiver", also when it refuses to change one that is there
- [x] 3.2 Scenario "Grafana refuses an alert"
- [x] 3.3 Scenario "Something for the alerts is missing": the receiver's key, its name, its address, the alerts, and each of an alert's four values
- [x] 3.4 Scenario "Two alerts have the same name"
- [x] 3.5 Scenario "The program for alerts is run at Plan"
- [x] 3.6 Scenario "The output of a run holds no key"
- [x] 3.7 Scenario "Grafana's refusal repeats the key", also with a key that JSON writes in another way, such as one with a quote or an `&`

## 4. The sign-in

- [x] 4.1 Scenario "The service account for alerts is gone after a run"
- [x] 4.2 Scenario "The service account for alerts is gone after a failure", also when making its token fails
- [x] 4.3 Scenario "Deleting the service account for alerts fails"
- [x] 4.4 The scenarios of `grafana-repository` still pass

## 5. Documentation

- [x] 5.1 `docs/design.md` says how our Grafana gets its alerts, that each one calls the address five minutes late and why, that an interval
      should be under five minutes and a query should count over ten, and that an alert no longer given stays until a person deletes it
