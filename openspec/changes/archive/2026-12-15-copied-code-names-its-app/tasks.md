## 1. App import reads the copied string

- [x] 1.1 Scenario "A code becomes a key version" with the string `t49-tackler-labels:<code>` (existing tests move to the string)
- [x] 1.2 Scenario "A string without its App stops before any call": a bare code
- [x] 1.3 Scenario "A string without its App stops before any call": `:<code>`
- [x] 1.4 Scenario "A string naming an App that isn't Tackler's stops before any call"
- [x] 1.5 Scenario "A string without its code stops before any call"
- [x] 1.6 Scenario "A malformed code stops before any call" (the code part)
- [x] 1.7 Scenario "Spaces around the string are ignored"
- [x] 1.8 Scenario "An App other than the one chosen is imported and the run says so" (the App from the string, not `APP`)
- [x] 1.9 Scenario "The log names the App first"

## 2. The workflow

- [x] 2.1 Scenario "The workflow is started by hand with the copied string"
- [x] 2.2 Scenario "The run name holds no input"

## 3. The setup page

- [x] 3.1 Scenario "The code is shown with the steps": the page shows `t49-tackler-signin:c0de-setup`

## 4. Documentation

- [x] 4.1 Update docs/bootstrap.md, docs/design.md, CLAUDE.md and the workflow's header comment
