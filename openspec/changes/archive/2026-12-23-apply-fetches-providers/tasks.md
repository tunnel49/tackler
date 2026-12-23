## 1. Test list

- [x] 1.1 plan-run, scenarios: The stage to apply is sealed; A different seal gives a different plan ID
- [x] 1.2 plan-id, scenarios: An added file is refused; A removed sealed file is refused; The sealed files are laid over the checkout
- [x] 1.3 stage-plan, scenario: The stage is initialised with the committed lock's providers only
- [x] 1.4 stage-apply, scenario: Apply fetches the providers the committed lock names
- [x] 1.5 stage-apply, scenario: A provider the committed lock doesn't name stops Apply
- [x] 1.6 A stage whose state moves is initialised at its state's old place first (state-move, scenario: Apply moves the state, then applies)
- [x] 1.7 plan-run, scenario: Stage 2 is initialised with the built provider and nothing fetched (real OpenTofu, read-only lock)

## 2. Documentation

- [x] 2.1 Update docs/design.md and the workflow's comments
