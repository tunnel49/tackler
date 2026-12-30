## Why

Our Grafana has no alerts. It reads its dashboards from weave's repository by itself, but it can't read alerts that way. Grafana's own
provider for OpenTofu could make them, but it needs a lasting token to our Grafana, and Tackler keeps none.

Task: [tackler#482](https://github.com/tunnel49/tackler/issues/482).

## What Changes

- A new command, `grafana-alerts`, sets up one receiver in a stack's Grafana, which calls a web address with a key, and the alerts it is given.
  Run again, it changes what is there and makes no second one.
- It signs in with a service account that it makes for itself and deletes before it ends, as `grafana-repository` does.

## Limits to hold to

- **The command** is `cmd/grafana-alerts`, which only calls `Main` of a package in `internal/`, as `cmd/grafana-repository` does. What the two
  have in common, the sign-in above all, is written once. It is given:
  - `-stack` and `-stack-id`, as `grafana-repository` is.
  - `-receiver` (the receiver's name), `-url` (the address it calls) and `-headers` (the extra headers, a JSON object of names and values; may be
    left out).
  - `-alerts`, a JSON list of one alert or more, each with `name`, `title`, `query` and `interval` (such as `1m`).
  - In the environment, the receiver's key as `RECEIVER_KEY` and Tackler's key as `TF_VAR_token_grafana`. `GRAFANA_CLOUD_API_URL` and
    `GRAFANA_URL` give other addresses in tests, as for `grafana-repository`.
- **The sign-in** makes the same calls as `grafana-repository`'s, with the role `Admin` and a token of 600 seconds. The account's name begins
  with `tackler-alerts-`, since a name can't be used twice and an Apply may run both programs in the same second.
- **The objects** are in the stack's own Grafana, at `https://<stack>.grafana.net`, with the service account's token as bearer token. They are
  set up in the order below, because an alert names the folder and the receiver. `<namespace>` is `stacks-<stack ID>`. `apiVersion` is what stands
  between `/apis/` and `/namespaces/`.

  | Object | Path | `kind` |
  |---|---|---|
  | Folder | `/apis/folder.grafana.app/v1beta1/namespaces/<namespace>/folders` | `Folder` |
  | Receiver | `/apis/notifications.alerting.grafana.app/v1beta1/namespaces/<namespace>/receivers` | `Receiver` |
  | Alert | `/apis/rules.alerting.grafana.app/v1beta1/namespaces/<namespace>/alertrules` | `AlertRule` |

- **Make or change:** `GET <path>/<name>` tells whether an object is there. On a 404, `POST <path>` makes it, with its name in `metadata.name`.
  When it is there, `PATCH <path>/<name>` with the content type `application/merge-patch+json` changes it. Never a `PUT`. Don't rely on a 409 to
  a `POST`, as `grafana-repository` does: it isn't known whether these three answer so. A merge patch replaces a list as a whole, so the
  receiver's patch holds its whole integration, the key included, each time.
- **The folder** is `tackler-alerts`, with `spec.title` `Alerts`. One that is there is left as it is.
- **The receiver** has the given name as `metadata.name` and as `spec.title`. `spec.integrations` holds one, with `type` `webhook`, `version` `v1`,
  `disableResolveMessage` `true` and `settings`: `url`, `httpMethod` `POST`, `authorization_scheme` `Bearer`, `authorization_credentials` (the key)
  and `headers` (a map). Grafana's answer holds `secureFields.authorization_credentials: true` in place of the key.
- **An alert** has the annotation `grafana.app/folder` with the folder's name, and this `spec`:
  - `title`, `trigger.interval`, `noDataState` `Ok` and `execErrState` `Error`.
  - `expressions.A`: `datasourceUID` `grafanacloud-logs`, `queryType` `instant`, `relativeTimeRange` `{from: 10m, to: 0s}` and `model`
    `{refId: A, expr: <query>, queryType: instant}`.
  - `expressions.B`: `source` `true` and `model`
    `{refId: B, type: threshold, expression: A, conditions: [{evaluator: {type: gt, params: [0]}}]}`.
  - `notificationSettings`: `type` `SimplifiedRouting`, `receiver` (the receiver's name), `groupBy` `[alertname]`, `groupWait` `5m`,
    `groupInterval` `5m` and `repeatInterval` `5d`.
- **Nothing is deleted** but the service account. An alert that is no longer given stays at Grafana until a person deletes it.
- `config/` and `tofu/` stay as they are, so no Apply behaves differently yet.

### When a query fails

A query that keeps failing must be noticed, but Grafana's log store being slow for a moment must not call the address. `KeepLast` would leave the
alert as it was, so a query that never works would go unseen. With `Error`, Grafana raises an alert of its own, `DatasourceError`, which goes to
the same receiver. `groupWait` holds back the first call for five minutes, and an alert that is over by then isn't sent.

- The price is that every alert calls the address five minutes after it began, not at once.
- Five minutes is longer than a query's `interval` should be, so that one failed query is followed by a good one in time. An alert asked every
  five minutes or less often can call the address after a single failure. The program doesn't refuse such an interval; `docs/design.md` says it.
- An alert that holds for less than those five minutes calls nothing either. So a query should count over ten minutes (`[10m]` in the query
  itself), which keeps the alert up long enough after a single log line. The program doesn't check it; `docs/design.md` says it.

### What wasn't tried

The paths and bodies were tried on a local Grafana 13.4, but not at Grafana Cloud, where the namespace and the data source `grafanacloud-logs`
are. `execErrState` `Error` together with `groupWait` was tried locally too, with a shorter wait: a query that failed for less than the wait
called nothing, and one that kept failing called the receiver once, with the alert `DatasourceError`. All three paths answered 404 to a `GET` of a name that isn't there.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: adds "Our Grafana gets a receiver and alerts", "A second run changes the receiver and the alerts", "A query that keeps failing
  is reported", "Alerts that can't be set up fail the program" and "The receiver's key is never shown". Modifies "The sign-in to our Grafana
  doesn't outlive the program", so that it holds for both programs.

## Impact

- `cmd/`, `internal/`, `tests/behaviour/` and `docs/design.md`. Nothing changes live.
- Decision record: [0011](../../../docs/decisions/0011-grafana-reads-dashboards-from-git/adr.md). What Tackler does inside our Grafana, it does with a
  service account that is deleted before the program ends, and no token of it is kept.
- Using it is OpenTofu, and a Task of its own.
