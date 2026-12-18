## 1. Configured roles for FAST's read-write IaC accounts

- [x] 1.1 Scenario "iac-org-rw holds stage 0's and stage 1's configured roles"
- [x] 1.2 Scenario "Configured roles reach the read-write identities" (counts the `tackler-*` grants only)
- [x] 1.3 Scenario "iac-pf-rw holds the project factory's configured roles"
- [x] 1.4 Scenario "iac-github-rw holds the workloads stage's configured roles"
- [ ] 1.5 Scenario "A FAST account holds nothing else" (replaces "A FAST account has no role beyond its state yet")

## 2. Documentation

- [ ] 2.1 `docs/design.md` (Access: the IaC accounts' configured roles), `docs/fast.md` (the IaC accounts' row; the roles kept under the `tackler-*` keys until tackler#176), and the comments in `config/gcp/org-setup/` that say only the `tackler-*` read-write identities get the roles
