# code-owners-check Specification

## Purpose

Notice within a day when a branch's code owners are missing or differ from the default branch's, since GitHub asks for
reviews from the copy on the branch a pull request goes to. The command is made to be run every night, and by hand.

Conventions used in the scenarios below. "A valid run" is `check-code-owners`, run with the settings
`GITHUB_REPOSITORY=tunnel49/tackler`, `GITHUB_REF=refs/heads/main`, `GITHUB_API_URL` (the fake GitHub API's address),
`GITHUB_TOKEN=ghs_example`, `GITHUB_SERVER_URL=https://github.com`, `GITHUB_RUN_ID=555` and `GITHUB_STEP_SUMMARY` naming a
writable file, in a working directory whose `config/github/repos.yaml` lists `tackler` and `loom`.

The GitHub API is a fake that records every request. `tunnel49/tackler` has the branches `main` and `environment/prod`;
`tunnel49/loom` has `main`, `environment`, `backup/x` and `feature/x`. `main` is the default branch of both. GitHub says that
the organization's ruleset `30116132` holds for all of them but `backup/x`, for which only another ruleset holds, and
`feature/x`, for which none does. The branches it holds for are "covered". Each of them has the file `.github/CODEOWNERS`
with the same content, and the other two have none. This is "in order"; each scenario says what differs from it.

"The title" is `Code owners: copies to check`; "the issue" is an open issue of `tunnel49/tackler` with the title, opened by
`github-actions[bot]`. There is none unless the scenario says so. "Reports" means that after the run the
issue's body has one line that holds what is named; "nothing else", that it has no other line about a repository. "The
run's address" is `https://github.com/tunnel49/tackler/actions/runs/555`. "Stopped" means: exit code 1, and one line on
stderr that starts with `::error::` and names the cause. The token never appears on stdout or stderr.

## Requirements

### Requirement: Every listed repository is checked on the branches the ruleset covers
The command SHALL check each repository that `config/github/repos.yaml` lists, of the owner in `GITHUB_REPOSITORY`, on
every existing branch for which GitHub says that the organization's ruleset `30116132` holds, however many there are. It
SHALL ask GitHub in every run, and hold no list of branches or patterns of its own.

#### Scenario: Only covered branches are checked
- **WHEN** a valid run is made and neither loom's `environment` nor tackler's `environment/prod` has a code owners file
- **THEN** the command exits 0 and reports `environment` of loom and `environment/prod` of tackler, and nothing else

#### Scenario: A branch added to the ruleset is checked from the next run
- **WHEN** a valid run is made while loom also has a branch `release` without a code owners file that isn't covered, and another after GitHub says that the ruleset holds for it
- **THEN** the first run opens no issue, and the second reports `release` of loom

#### Scenario: A branch a repository doesn't have is not reported
- **WHEN** a valid run is made and loom has no branch `environment`
- **THEN** the command exits 0 and opens no issue

#### Scenario: More than a hundred branches
- **WHEN** a valid run is made and loom also has the branches `a-1` to `a-150`, for which another ruleset holds, and its `environment` has no code owners file
- **THEN** it reports `environment` of loom, and nothing else

### Requirement: A list of repositories that can't be read stops the run
The run SHALL stop before any request when `config/github/repos.yaml` is missing, lists no repository, or has a line
without indentation that is neither a repository's key, a comment nor blank, so that no repository is left out unnoticed.

#### Scenario: The repositories are read from the list
- **WHEN** a valid run is made with a `repos.yaml` that holds comments, blank lines, `tackler:` with indented settings, one of them `create: {visibility: public}`, and `loom:` with indented settings; and again with the repository's own `config/github/repos.yaml`, with every repository in it in order
- **THEN** the first run asks GitHub about the repositories `tunnel49/tackler` and `tunnel49/loom` and no other, and the second about every repository that file lists, `dialekt` among them

#### Scenario: A line of the list that can't be read
- **WHEN** a valid run is made with a `repos.yaml` that also has the line `- temple`, without indentation, and again with one that holds only comments, and without one
- **THEN** each is stopped, naming `repos.yaml`, the first also `- temple`, and no request was made

### Requirement: A copy that is missing or differs is reported
A covered branch without a code owners file, the default branch included, SHALL be reported as missing, with a link to the
branch. One whose file's content is not exactly the default branch's SHALL be reported as different, with a link to that
file on the branch. A branch that has a file while the default branch has none SHALL NOT get a line of its own.

#### Scenario: A branch without the file
- **WHEN** a valid run is made and loom's `environment` has no code owners file
- **THEN** the command exits 0 and reports `loom`, `environment`, `missing` and `https://github.com/tunnel49/loom/tree/environment` on one line, and nothing else

#### Scenario: A branch with another file
- **WHEN** a valid run is made and `.github/CODEOWNERS` on tackler's `environment/prod` differs from `main`'s only by a line more
- **THEN** the command exits 0 and reports `tackler`, `environment/prod`, `differs` and `https://github.com/tunnel49/tackler/blob/environment/prod/.github/CODEOWNERS` on one line, and nothing else

#### Scenario: No file on the default branch
- **WHEN** a valid run is made and loom's `main` has no code owners file while its `environment` has one, and again when neither has one
- **THEN** each time it reports `loom`, `main`, `missing` and `https://github.com/tunnel49/loom/tree/main` on one line
- **AND** the second time it also reports `loom`, `environment`, `missing` and `https://github.com/tunnel49/loom/tree/environment` on another line, and neither time anything else

### Requirement: The file compared is the one GitHub uses
A branch's code owners file SHALL be the first that exists of `.github/CODEOWNERS`, `CODEOWNERS` and `docs/CODEOWNERS`.

#### Scenario: The same content in another place is in order
- **WHEN** a valid run is made and loom's `environment` has the content of `main`'s file in `CODEOWNERS` instead, and tackler's `environment/prod` has it in `docs/CODEOWNERS`
- **THEN** the command exits 0 and opens no issue

#### Scenario: The file GitHub uses is the one compared
- **WHEN** a valid run is made and loom's `environment` has `main`'s content in `CODEOWNERS` and other content in `.github/CODEOWNERS`
- **THEN** it reports `loom`, `environment`, `differs` and `https://github.com/tunnel49/loom/blob/environment/.github/CODEOWNERS` on one line

#### Scenario: A branch name with special characters
- **WHEN** a valid run is made and tackler also has a branch `environment/a#b` without a code owners file
- **THEN** it reports `environment/a#b` with the link `https://github.com/tunnel49/tackler/tree/environment/a%23b`

### Requirement: What can't be read is reported as not checked
When GitHub refuses to show something about a repository, or can't be reached for it, the command SHALL report it as not
checked, with GitHub's own message or the reason in a code span on the same line, and go on with the rest. For a covered
branch's file or a branch's rules, the line SHALL name that branch and link to it. For anything else, the default branch's
file included, it SHALL be one line for the whole repository, with a link to it.

#### Scenario: A repository that can't be read
- **WHEN** a valid run is made, GitHub answers the request for `tunnel49/tackler` with 404 and the message `Not Found`, and loom's `environment` has no code owners file
- **THEN** the command exits 0 and reports `tackler`, `not checked`, `Not Found` and `https://github.com/tunnel49/tackler` on one line
- **AND** it reports `environment` of loom as missing

#### Scenario: Branches that can't be listed
- **WHEN** a valid run is made and GitHub answers the request for loom's branches with 502 and the message `Server Error`
- **THEN** it reports `loom`, `not checked`, `Server Error` and `https://github.com/tunnel49/loom` on one line, and nothing else

#### Scenario: A branch's file that can't be read
- **WHEN** a valid run is made and GitHub answers the requests for files on loom's `environment` with 403 and the message `example-refusal`
- **THEN** it reports `loom`, `environment`, `not checked`, `example-refusal` and `https://github.com/tunnel49/loom/tree/environment` on one line, and nothing else

#### Scenario: A branch's rules that can't be read
- **WHEN** a valid run is made and GitHub answers the request for the rules of loom's `environment` with 502 and the message `Server Error`
- **THEN** it reports `loom`, `environment`, `not checked`, `Server Error` and `https://github.com/tunnel49/loom/tree/environment` on one line, and nothing else

#### Scenario: The default branch's file can't be read
- **WHEN** a valid run is made and GitHub answers the requests for files on loom's `main` with 403 and the message `example-refusal`
- **THEN** it reports `loom`, `not checked`, `example-refusal` and `https://github.com/tunnel49/loom` on one line, and nothing else

#### Scenario: What isn't checked keeps the issue open
- **WHEN** a valid run is made as in "A branch's file that can't be read", and the issue exists
- **THEN** the issue is still open

### Requirement: A ruleset that can't be read fails the run
When GitHub refuses to show the ruleset or can't be reached for it, the command SHALL stop with a message that names the
ruleset and holds GitHub's own message or the reason. It SHALL also stop when every branch's rules could be read and the
ruleset holds for none of them. The issue SHALL stay as it is.

#### Scenario: GitHub refuses to show the ruleset
- **WHEN** a valid run is made while the issue exists, and GitHub answers the request for the ruleset with 404 and the message `Not Found`
- **THEN** it is stopped with a message that holds `30116132` and `Not Found`, and the issue is unchanged

#### Scenario: A ruleset that covers nothing
- **WHEN** a valid run is made while the issue exists, and GitHub says that the ruleset holds for no branch of either repository
- **THEN** it is stopped with a message that holds `30116132`, and the issue is unchanged

### Requirement: Everything reported is on one issue
When there is something to report, the command SHALL open the issue, or replace the body of the one that exists, with this
run's lines and the run's address. When there is nothing to report, it SHALL close the issue as completed. It SHALL say on
stdout and on the run page which issue it opened, updated or closed. A run with nothing to report and no issue SHALL write
nothing to GitHub, stdout, stderr or the run page.

#### Scenario: The issue is opened
- **WHEN** a valid run is made and loom's `environment` has no code owners file
- **THEN** `tunnel49/tackler` has one open issue with the title, without a label, whose body holds the run's address
- **AND** stdout and `GITHUB_STEP_SUMMARY` name the issue's address

#### Scenario: The issue is updated
- **WHEN** a valid run is made, the issue exists with a line about `environment/prod` of tackler, and only loom's `environment` has no code owners file
- **THEN** the issue's body reports `environment` of loom, and nothing else, and holds the run's address, and no issue was opened
- **AND** stdout and `GITHUB_STEP_SUMMARY` name the issue's address

#### Scenario: The issue is closed
- **WHEN** a valid run is made, the issue exists and everything is in order
- **THEN** the command exits 0, the issue is closed as completed, and stdout and `GITHUB_STEP_SUMMARY` name its address

#### Scenario: Nothing to say
- **WHEN** a valid run is made and everything is in order
- **THEN** the command exits 0, stdout, stderr and `GITHUB_STEP_SUMMARY` are empty, and no request changes anything

#### Scenario: GitHub refuses to open the issue
- **WHEN** a valid run is made, loom's `environment` has no code owners file, and GitHub answers the request that opens an issue with 403 and the message `example-refusal`
- **THEN** it is stopped with a message that holds `can't open` and `example-refusal`

### Requirement: Nothing but that issue is changed
The command SHALL send no request that changes anything but those that open, update or close the issue. An issue that
someone else opened, whatever its title, SHALL be neither edited nor closed.

#### Scenario: Only the issue is written
- **WHEN** a valid run is made while loom's `environment` has no code owners file, and another once it has `main`'s
- **THEN** the only requests that aren't a `GET` are the one that opens the issue and the one that closes it

#### Scenario: Someone else's issue with the title
- **WHEN** a valid run is made while the only issue is open, has the title and was opened by `someone-else`, once with everything in order and once with loom's `environment` without a code owners file
- **THEN** that issue is unchanged both times, and only the second run opens an issue

### Requirement: Only a run on main, with its settings, touches the issue
On any other ref than `refs/heads/main` the command SHALL make no request and SHALL say on stdout that the issue is left as
it is, since a branch may list other repositories. It SHALL take no argument, and SHALL stop before any request when one of
the settings of a valid run is missing, naming each that is.

#### Scenario: A branch's run leaves the issue alone
- **WHEN** a valid run is made with `GITHUB_REF=refs/heads/feature`
- **THEN** the command exits 0, makes no request, and stdout says the issue is left as it is

#### Scenario: Settings are missing
- **WHEN** a valid run is made without `GITHUB_TOKEN` and `GITHUB_API_URL`
- **THEN** it is stopped with one message that names both, and no request was made

#### Scenario: Wrong arguments
- **WHEN** the command is run as `check-code-owners loom`
- **THEN** it exits 2, prints `usage: check-code-owners` on stderr and makes no request
