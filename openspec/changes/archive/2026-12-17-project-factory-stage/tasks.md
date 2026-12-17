## 1. Plan and Apply run the stage

- [x] 1.1 Scenario "All stages are planned when none has changes": `2-project-factory` planned after `1-resman`
- [x] 1.2 Scenario "Planning stops at the first stage with changes": `2-project-factory` not used
- [x] 1.3 A sealed plan may be of `2-project-factory` (plan-id), Plan's untaint choice lists it (workflow text)
- [x] 1.4 `tofu/2-project-factory/`: versions, backend prefix, encryption, lock file; stage text checks pass

## 2. The new-organization run

- [x] 2.1 Scenario "A new organization's run starts both states": `2-project-factory` started too
- [x] 2.2 Scenario "Each state uses its own stage's key only": with `2-project-factory`
- [x] 2.3 Scenario "The names are opaque and all different": four state keys

## 3. The stage's roles

- [x] 3.1 `config/gcp/org-setup/`: `project-factory-rw`'s unit roles on `units`, `billing.user` on the billing account; stage 0 scenarios with the repository's configuration pass

## 4. Docs

- [x] 4.1 docs/design.md, docs/fast.md, CLAUDE.md
