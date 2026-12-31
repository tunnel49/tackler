## Why

An alert in our Grafana starts a Claude thread, but the thread isn't told which alert it was. Grafana sends the alert's name in its own form of
the body, and Claude's address reads only the field `text`. So the thread has to guess from the runs on GitHub, which gets harder with each alert
we add. Grafana's webhook has a setting for the body, Custom Payload, which the program doesn't use yet.

Story: [weave#126](https://github.com/tunnel49/weave/issues/126).

## What Changes

- The command `grafana-alerts` can be given a template for the body of the receiver's call. Without one, Grafana's own body is sent, as today.

## Limits to hold to

- **The flag** is `-payload`, a text in Grafana's template language. It may be left out. The program passes it on as it is and doesn't check it:
  only Grafana can.
- **The receiver** gets it in its integration's `settings`, as `payload`: `{template: <text>}`. Without the flag, `settings` has no `payload`.
  The receiver's patch replaces the whole integration, so a template that is no longer given is gone after the next run.
- `config/` and `tofu/` stay as they are, so no Apply behaves differently yet. The template for Claude comes with them, in a change of its own:
  `{{ coll.Dict "text" (tmpl.Exec "default.message" .) | data.ToJSON }}`.

### What was tried

On a local Grafana 13.4.0, the version our stack runs, with that template and the receiver made by the same call as the program's. No feature
had to be switched on. An alert sent `{"text": "…"}` with its name in it. A query that failed sent `DatasourceError`, with the alert's name and
the error. The key and the extra header were sent as before.

Not tried: our own Grafana. Its documentation says that Custom Payload is "not yet generally available in Grafana Cloud". The first call after
the Apply that uses it will show whether that still holds.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: adds "The receiver's call can have a body of our own".

## Impact

- `internal/`, `tests/behaviour/` and `docs/design.md`. Nothing changes live.
- Using it is OpenTofu and configuration, and comes after this.
