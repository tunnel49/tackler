## MODIFIED Requirements

### Requirement: GitHub's code is shown only to the browser that started the setup
`GET /setup?code=<code>&state=<state>` SHALL, when `state` is the one sealed in the browser's
setup cookie by this run of the service at most an hour before, answer 200 with a page that shows
as text the one string to copy into `Setup · Import an App key`, `<App name>:<code>`, the steps to
import it and a link to that workflow; otherwise 400, with a page that doesn't hold the code and
links to `/setup`. The service SHALL never redeem the code, nor log the code or the state.

#### Scenario: The code is shown with the steps
- **WHEN** a browser asks for `GET /setup` and comes back with `GET /setup?code=c0de-setup&state=<its form's state>` and its setup cookie
- **THEN** the answer is 200 and its page holds `t49-tackler-signin:c0de-setup`, names `Setup · Import an App key`, and links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`
- **AND** no request reached any fake

#### Scenario: A return without its valid state is refused
- **WHEN** after `GET /setup` the browser comes back with `code=c0de-setup` and no `state`, another `state`, no setup cookie, the setup cookie with one character changed
- **THEN** the answer is 400, its page doesn't hold `c0de-setup` and links to `/setup`

#### Scenario: An expired setup is refused
- **WHEN** the clock moves an hour and one second between `GET /setup` and the return with its state and cookie
- **THEN** the answer is 400 and its page doesn't hold `c0de-setup`

#### Scenario: A restart cancels setups under way
- **WHEN** a browser asks for `GET /setup`, the service is started again with the same settings, and the browser comes back to the new service with its state and setup cookie
- **THEN** the answer is 400 and its page doesn't hold `c0de-setup`

#### Scenario: The code's page is neither kept nor referred
- **WHEN** a browser comes back with `code=c0de-setup` and its state and cookie
- **THEN** the answer carries `Cache-Control: no-store` and `Referrer-Policy: no-referrer`

#### Scenario: The code never reaches the log
- **WHEN** a browser comes back with `code=c0de-setup` once with its state and cookie and once with another state
- **THEN** neither `c0de-setup` nor the state appears in the log
