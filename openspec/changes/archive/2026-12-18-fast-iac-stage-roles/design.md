## Context

`config/gcp/org-setup/` gives roles under `stages:`, keyed by Tackler's read-write identities
(`bootstrap-rw`, `resman-rw`, `project-factory-rw`, `workloads-rw`); `checks.tf` refuses any
other key. FAST's read-write IaC accounts now need the same roles while both sets of accounts
live side by side, until each stage moves (tackler#172).

## Decisions

### Decision 1: Mirror the configured roles in stage 0's code, not in the configuration

Stage 0 grants each configured role to the `tackler-*` identity and to the IaC account that
stands for its stage (`bootstrap-rw`, `resman-rw` → `iac-org-rw`; `project-factory-rw` →
`iac-pf-rw`; `workloads-rw` → `iac-github-rw`). The configuration keeps one list per stage.

Alternative: entries under `iac-*` keys beside the `tackler-*` ones. Rejected: every role would
be written twice and the two lists could drift during the move; the contract step
(tackler#176) renames the keys to FAST's once the `tackler-*` identities go, so `iac-*` keys
stay refused until then.

## Risks / Trade-offs

- `iac-org-rw` holds the union of stage 0's and stage 1's roles, as FAST's org setup does
  (tackler#175).
