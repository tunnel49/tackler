## 1. The key's label

- [x] 1.1 Drop the former label's scenarios, tests and lookup (Plan and Apply); a unit test that a key under `state-2-workloads` isn't stage 2-github's

## 2. The accounts

- [x] 2.1 Scenario: Accounts, pool, provider and secrets have main's names (none of main's stage accounts)
- [x] 2.2 Scenario: No planned grant is on the old state bucket
- [x] 2.3 Scenarios: The plan environment acts as each read-only identity; holds nothing else; Approved Apply runs act as every read-write identity
- [x] 2.4 Scenarios: A read-only identity holds no role on a project, folder, the organization or billing; can create, replace or delete nothing (FAST's accounts)
- [x] 2.5 Scenarios: iac-github-rw pushes to the repository; acts as the service's account; manages Cloud Run; The Cloud Run roles are granted without a condition

## 3. Documentation

- [x] 3.1 docs/design.md, docs/fast.md, docs/owner-review.md
