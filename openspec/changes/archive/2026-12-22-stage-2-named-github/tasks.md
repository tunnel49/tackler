## 1. The rename

- [x] 1.1 `tofu/2-github/` and `tests/behaviour/stages/2-github/`; commands, workflow and tests name the stage `2-github`; unit and behaviour tests pass
- [x] 1.2 The `tackler-workloads-*` accounts keep their grants on `2-workloads/` (stage tests "A read-only identity reads its own state with its own key", "tackler-workloads-rw reads and writes its own state", "No other account reaches the old state bucket")

## 2. The former label

- [x] 2.1 Scenario "Plan gives stage 0 stage 2-github's key found under its former label": fails, then passes
- [x] 2.2 Scenario "Plan finds stage 2-github's key under its former label": fails, then passes
- [x] 2.3 Scenario "Two keys under stage 2-github's labels stop the run": fails, then passes
- [x] 2.4 Scenario "Apply gives stage 0 stage 2-github's key found under its former label": fails, then passes

## 3. Documentation

- [x] 3.1 `CLAUDE.md`, `docs/design.md`, `docs/bootstrap.md`, `docs/fast.md` name the stage `2-github`; `openspec validate --all --strict` passes
