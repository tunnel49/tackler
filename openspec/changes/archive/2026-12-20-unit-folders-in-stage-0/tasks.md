## 1. Stage 0 makes the unit folders

- [x] 1.1 Scenario "Each unit gets a folder inside units"
- [x] 1.2 Scenario "Main's unit stays"
- [x] 1.3 Scenario "A unit taken out of the configuration"

## 2. Stage 0 hands them on

- [x] 2.1 Scenario "The units folder's ID is handed on" (content now a JSON object holding it)
- [x] 2.2 Scenario "The unit folders' IDs are handed on with it"
- [x] 2.3 Scenario "Stage 0 hands on nothing else" still passes

## 3. Stage 1 lets them go

- [x] 3.1 Scenario "Stage 1 makes no folder"
- [x] 3.2 Scenario "Stage 1 forgets its folders without deleting them"
- [x] 3.3 Scenario "The unit folders' IDs are handed on" (from stage 0's hand-on)

## 4. The live folder

- [x] 4.1 Import block in tofu/0-bootstrap/maintenance.tf and its description from the live values (ci's import rules pass)

## 5. Documentation

- [x] 5.1 docs/design.md, docs/bootstrap.md
