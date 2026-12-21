## 1. The rename

- [x] 1.1 `tofu/0-org-setup/` and `tests/behaviour/stages/0-org-setup/`; commands, workflow and tests name the stage `0-org-setup`; unit and behaviour tests pass
- [x] 1.2 The `tackler-bootstrap-*` accounts keep their grants on `0-bootstrap/` (stage tests "A read-only identity reads its own state with its own key", "A read-write identity reads and writes its own state")
- [x] 1.3 The bootstrap program still first moves stage 0's state to `0-bootstrap/`, now under the key labelled `tackler-role=state-0-org-setup`

## 2. The former label

- [x] 2.1 Scenario "Plan finds stage 0's key under its former label": fails, then passes
- [x] 2.2 Scenario "Two keys under stage 0's labels stop the run": fails, then passes
- [x] 2.3 Scenario "Apply finds stage 0's key under its former label": passes with the same code

## 3. Documentation

- [x] 3.1 `CLAUDE.md`, `docs/design.md`, `docs/bootstrap.md`, `docs/fast.md` name the stage `0-org-setup`; `openspec validate --all --strict` passes
