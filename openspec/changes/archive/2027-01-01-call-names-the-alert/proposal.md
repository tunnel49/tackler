## Why

An alert in our Grafana starts a Claude thread, but the thread isn't told which alert it was. Claude's address reads only the field `text`, which
Grafana's own body doesn't have. The program that sets up the receiver can be given a body since the change `alert-says-what-is-firing`.

Story: [weave#126](https://github.com/tunnel49/weave/issues/126).

## What Changes

- `config/weave/grafana.yaml` gets a template for the receiver's call: one field, `text`, with Grafana's own message. It names the alert, and
  holds the error when an alert's query failed. Stage `3-weave` hands it to the program.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: modifies "Our Grafana starts a Claude thread when an alert holds", so that the call says which alert it is.

## Impact

- Live, one Apply of `3-weave`: the object that runs the program is replaced, which changes the receiver at Grafana. Nothing else may change.
- The first call after it shows whether our Grafana sends the template's body. If it doesn't, it sends its own, as before.
