## MODIFIED Requirements

### Requirement: The service needs its settings to start
The service SHALL start only when the approver's GitHub user ID, the organization, its own
address, the sign-in secret's name, the sign-in App's manifest and the other Apps' manifests are
all set; otherwise it SHALL stop before listening, with one log line that names each missing
setting.

#### Scenario: A setting is missing
- **WHEN** the service is started without the organization, without the approver's ID, without the sign-in App's manifest, or without `APP_MANIFESTS`
- **THEN** it returns an error before it listens, and the log names the missing setting
- **AND** no request reached any fake

## ADDED Requirements

### Requirement: The other Apps' manifests are a list of named Apps
The service SHALL start only when `APP_MANIFESTS` holds a JSON array of objects, each with a
`name` that is letters, digits and hyphens, and no two with the same name or the sign-in App's
name; otherwise it SHALL stop before listening, with one log line that names `APP_MANIFESTS`
and says what is wrong with it.

#### Scenario: Manifests that aren't a list of named Apps
- **WHEN** the service is started with `APP_MANIFESTS` set to `{"name":"t49-tackler-labels"}` (not an array), `[{"url":"x"}]` (no name), `[{"name":"a b"}]`, two manifests named `t49-tackler-labels`, or one named `t49-tackler-signin`
- **THEN** it returns an error before it listens, and the log names `APP_MANIFESTS`
- **AND** no request reached any fake

### Requirement: The setup page offers to create each of Tackler's Apps
`GET /setup` SHALL also link to `/setup?app=<name>` for each App in `APP_MANIFESTS`.
`GET /setup?app=<name>` SHALL answer as `GET /setup` does, with that App's manifest. For a name that isn't one
of them it SHALL answer 404 with a page that links to `/setup`, setting no cookie. No request
SHALL reach GitHub, the metadata server or Secret Manager.

#### Scenario: The setup page links to each App
- **WHEN** a browser asks for `GET /setup`, `APP_MANIFESTS` being `[{"name":"t49-tackler-labels","url":"https://tackler.example","public":false}]` (as in every scenario of this requirement and the next)
- **THEN** the page links to `/setup?app=t49-tackler-labels`

#### Scenario: The Create form of another App
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels`
- **THEN** the answer is 200 with a form whose action is `https://github.com/organizations/tunnel49/settings/apps/new?state=<a state>`, holding the field `manifest` whose value is JSON equal to the labels manifest of `APP_MANIFESTS` with `"redirect_url":"https://tackler.example/setup"`
- **AND** it sets the setup cookie, and no request reached any fake

#### Scenario: An App that isn't Tackler's
- **WHEN** a browser asks for `GET /setup?app=someone-else`
- **THEN** the answer is 404, its page links to `/setup`, it sets no cookie, and no request reached any fake

### Requirement: GitHub's return names the App its setup was for
GitHub's return to `/setup` with its valid state SHALL show the string `<App name>:<code>` and the
install link of the App the setup was started for, sealed in the setup cookie, whatever else the
return's address holds.

#### Scenario: The return names the App
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels` and comes back with `GET /setup?code=c0de-setup&state=<its form's state>` and its setup cookie
- **THEN** the page holds `t49-tackler-labels:c0de-setup` and links to `https://github.com/apps/t49-tackler-labels/installations/new`

#### Scenario: The return's address can't change the App
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels` and comes back with `GET /setup?code=c0de-setup&state=<its form's state>&app=t49-tackler-signin` and its setup cookie
- **THEN** the page holds `t49-tackler-labels:c0de-setup` and not `t49-tackler-signin:c0de-setup`
