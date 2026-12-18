## 1. Keys

- [x] 1.1 Scenario "A listed key is planned in its key ring": stage test passes
- [x] 1.2 Scenario "A key taken out of the configuration": stage test passes

## 2. GitHub identity

- [ ] 2.1 Scenario "A provider for one repository's main branch": stage test passes
- [ ] 2.2 Scenario "A key granted to a GitHub environment": stage test passes

## 3. Loom's project

- [ ] 3.1 Scenario "The sandbox's key, for Loom's main environments only": stage test passes with the repository's config
- [ ] 3.2 Scenario "Main's units list Loom's project only" (replaces "Main's unit lists no project"): stage test passes
- [ ] 3.3 Documentation: docs/fast.md (kept differences 2 and 3, the read-write identity's ownership), docs/design.md (stage 2-project-factory), `.config.yaml` comment, CLAUDE.md layout line; `go test ./...` and `openspec validate --all --strict` pass

## Workflow follow-up

- Verify, then archive the change before the PR leaves draft.
