## Why

Stage 2's Gandi DNS module manages nothing yet (`config/gandi/dns.yaml` was empty), but Apply still
read a Gandi token for it before planning, so the first stage 2 Apply stopped on an empty
`gandi-read` secret. Gandi tokens can't be created by API, only renewed, so they would stay a
long-lived credential to look after. DNS is dropped until it is needed, and then comes back
through Cloud DNS under workload identity, with no token (tackler#101).

## What Changes

- Stage 2 has no `dns` module, no Gandi provider and no `token_gandi` input; `config/gandi/` is gone.
- Apply reads no Gandi secret: the modules with a credential are `repos`, `labels` and `planning`.
- Stage code declares no Gandi resource at all (object-writes).
- Stage 0 keeps the `gandi-read` and `gandi-write` secrets and their grants for now: removing them
  would make stage 0 the next stage to apply, ahead of stage 2, and they cost nothing while empty.
  They go with tackler#101.

## Capabilities

### Modified Capabilities
- `stage-apply`: no Gandi credential, examples without `dns`.
- `stage-plan`, `plan-run`: no Gandi token placeholder.
- `object-writes`: no Gandi resource, in place of the record-set exception.
- `stage-code`: the dns module requirement goes.

### Removed Capabilities
- `dns-records`: retired.

## Impact

`tofu/2-workloads/` (main, providers, versions, variables, lock file, `modules/dns`),
`internal/stage` (credentials, env), stage 2 tests, workflow comments, docs.
