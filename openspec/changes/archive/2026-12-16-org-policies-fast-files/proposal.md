## Why

Tackler follows Fabric FAST's layout (tackler#153). FAST keeps organization policies as data,
one file per service, `organization/org-policies/<service>.yaml` (FAST v61.0.0). Tackler keeps
them in `config/gcp/org.yaml` under `policies:`. This is the first small move: only the
policies, nothing else, and no rule changes.

## What Changes

- The policies move from `config/gcp/org.yaml` (`policies.enforce`, `policies.allow`) to
  `config/gcp/org-setup/organization/org-policies/{iam,compute,storage,sql,gcp}.yaml`, in FAST's
  form: constraint → `rules`, `enforce: true` for an on/off rule, `allow: { values: [...] }` for
  a list rule.
- Stage 0 reads them there. Same rules, same addresses: the next Plan shows no change.

## Capabilities

### Modified Capabilities

- `organization-baseline`: requirement "The configured organization policies are in force"
  names where the configuration's policies are.

## Impact

`config/gcp/`, `tofu/0-bootstrap/locals.tf` and `organization.tf`, stage 0's policy scenarios
and the stage test harness (a scenario can bring its own policy file).
