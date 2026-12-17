## 1. plan-id

- [x] 1.1 Scenario "A pasted plan ID with spaces and upper case is checked": ` 555-ABCDEFGHIJKLMNOP ` is the plan ID 555-abcdefghijklmnop (unit and behaviour)
- [x] 1.2 Scenario "Not a plan ID": each case refused, the old hex form among them; the message names `<run number>-<16 letters a to p>`
- [x] 1.3 Scenario "A pasted plan ID with spaces and upper case is opened": the seal's hash, written in letters, opens

## 2. plan-run

- [x] 2.1 Scenario "The plan ID on the run page": the line matches `^555-[a-p]{16}$`
- [x] 2.2 Scenario "The plan ID is shown once": still holds with the new form

## 3. Documentation

- [x] 3.1 docs/design.md (the plan ID), CLAUDE.md if it names the form, and at archive the `plan-id` spec's conventions paragraph (`555-0123456789abcdef` → `555-abcdefghijklmnop`)
