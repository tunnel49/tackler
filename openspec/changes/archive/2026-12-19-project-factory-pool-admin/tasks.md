## 1. Access

- [x] 1.1 Scenario "Every resource type of stage 2-project-factory has its role": the check fails on main's config (iam.workloadIdentityPools, Apply 50494261166), passes with the roles added
- [x] 1.2 Scenario "A resource type without a known role": the check names the type
- [x] 1.3 Documentation: docs/fast.md and docs/design.md (the project factory's unit roles, no reliance on the creator's ownership); `go test ./...` and `openspec validate --all --strict` pass
