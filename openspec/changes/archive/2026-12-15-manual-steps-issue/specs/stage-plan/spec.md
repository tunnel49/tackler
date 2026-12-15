## MODIFIED Requirements

### Requirement: The run page names each module left out and what to do
When stage 2 leaves out a module, the command SHALL append after the stage's section a section
naming each module left out, its App, what is missing, and where to fix it: the sign-in page's
`/setup?app=<App>` (`/setup` when the App's manifest can't be read), and `Setup · Import an App
key` when the App's key is what is missing. When no module is left out, it SHALL append no such
section.

#### Scenario: A module left out for its client ID
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/planning.client-id` missing
- **THEN** `GITHUB_STEP_SUMMARY` gains, after the section `## Stage 2-workloads`, a section that starts with `## Stage 2-workloads: modules left out` and holds a line that starts with `` - `planning` `` and contains `t49-tackler-tracking`, `config/github/apps/planning.client-id` and `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`
- **AND** no line in it names `repos` or `labels`, and no line contains `tunnel49.github.io`

#### Scenario: A module left out for its key
- **WHEN** a run as in "A module's App isn't ready" is made with the key labelled `tackler-role=app-planning` holding no enabled version
- **THEN** the line for `planning` contains `tackler-role=app-planning`, `no enabled version`, `Setup · Import an App key` and `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`

#### Scenario: A module left out for its manifest
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/planning.json` missing
- **THEN** the line for `planning` contains `config/github/apps/planning.json` and `https://tackler-737222645890.europe-north1.run.app/setup`, and no `?app=`

#### Scenario: Modules left out for the read-only App
- **WHEN** a run as in "The read-only App isn't ready" is made
- **THEN** the section holds a line for each of `labels`, `planning` and `repos`, in that order, each containing `t49-tackler-plan` and `tackler-role=app-readonly`

#### Scenario: No section when nothing is left out
- **WHEN** a run as in "Every App is ready" is made
- **THEN** `GITHUB_STEP_SUMMARY` holds no line that starts with `## Stage 2-workloads: modules left out`

## ADDED Requirements

### Requirement: The sign-in page's address comes from the sign-in App's manifest
The address the reasons link to SHALL be the callback URL of the sign-in App's manifest,
`config/github/apps/signin.json`, without its path; when a module is left out and that address
can't be read, the command SHALL stop, naming the file.

#### Scenario: The sign-in page's address can't be read
- **WHEN** a run as in "A module's App isn't ready" is made with `config/github/apps/signin.json` missing
- **THEN** the command stops with a message that names `config/github/apps/signin.json`
