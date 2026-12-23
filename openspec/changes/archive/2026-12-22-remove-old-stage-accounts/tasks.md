## 1. The accounts

- [x] 1.1 Scenario: Accounts, pool, provider and secrets have main's names (two of main's accounts left)
- [x] 1.2 Scenarios: tackler-workloads-rw reads and writes its own state; No other account reaches the old state bucket
- [x] 1.3 Scenarios: The plan environment acts as each read-only identity; holds nothing else; Approved Apply runs act as every read-write identity

## 2. The configured roles

- [x] 2.1 Scenarios: iac-org-rw, iac-pf-rw and iac-github-rw hold their configured roles, under their own names
- [x] 2.2 Scenarios: A role for a read-only identity, for an unknown identity is refused
- [x] 2.3 Scenarios: iac-org-rw holds the baseline's roles; manages Artifact Registry; Every resource type of stage 2-project-factory has its role

## 3. What stage 0 hands on

- [x] 3.1 Scenario: Stage 0 hands on nothing else (one object, in iac-outputs)
- [x] 3.2 Scenario: A FAST account holds nothing else (no grant on the old state bucket)
- [x] 3.3 Drop `from` from both `state-place.json`

## 4. Documentation

- [x] 4.1 docs/design.md, docs/fast.md, docs/bootstrap.md, docs/owner-review.md, CLAUDE.md
