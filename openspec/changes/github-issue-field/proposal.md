## Why

Issues need more fields, such as a Story's kind and a Task's size. The organization's settings on GitHub are kept as
code here, so that a new field, or a new value in one, is a line of configuration that shows in a plan. The provider
can't make an issue field: it knows issue types and the fields of a GitHub Project, which are something else.

Task: [tackler#435](https://github.com/tunnel49/tackler/issues/435), for
[loom#909](https://github.com/tunnel49/loom/issues/909).

## What Changes

- New resource `github_issue_field`: one single-select issue field of the `owner` organization, with its `name`, its
  `description` (empty by default) and its `options` in order, which have the same form as those of
  `github_project_field`.
- Applying it makes the field, or takes over the one that already has that name, and writes only what differs. Taking
  it out of the configuration leaves the field on GitHub with its values.
- Its attribute `visibility` is read-only and always planned as `all`. So nobody sets it, and a field that only members
  can see shows in a plan and is set back.
- An option is recognized by its name, or as renamed when the new name stands at the old one's place. So an option
  that is replaced by another at the same place counts as renamed, and its issues get the new name. A change in which
  a rename can't be told from a removal fails the plan. The person then makes it in two steps.
- Taking an option out of the configuration removes it once a plan has shown that, and its issues lose that value.

## Limits to hold to

- **All requests go over REST.** GraphQL's `updateIssueField` takes options without an ID, so issues would lose their
  values. The provider's library go-github (v93) has no calls for issue fields, but it can send a request to any path,
  as `github_project_view` already does.

| Request | What it does |
|---|---|
| `GET /orgs/{org}/issue-fields` | A list of `{"id": 51524788, "node_id": "…", "name": "Capture kind", "description": "…", "data_type": "single_select", "visibility": "all", "options": [{"id": 90233169, "name": "Signal", "description": "…", "color": "orange", "priority": 1}]}`. A field of another type has no options |
| `POST /orgs/{org}/issue-fields` | Makes one, from `name`, `description`, `data_type`, `visibility` and `options`, each with `name`, `description`, `color` and `priority`. Without `visibility: all` only members see it |
| `PATCH /orgs/{org}/issue-fields/{id}` | Changes what is sent. `options` replaces the whole list: an option sent with its `id` stays, one sent without is new, and one left out is deleted. The data type can't be changed |

- **`priority` is an option's place**, counted from 1. The order is taken from it, not from the answer's order.
- **Colours are in lower case** in both directions: gray, blue, green, yellow, orange, red, pink, purple. GitHub checks
  them, not the provider.
- **`visibility` is compared with `all` only.** What GitHub calls the other value wasn't looked up, so the fake may use
  any.
- **A plan from the state alone makes no request,** since Plan has no access to live objects. It therefore shows a field
  that is to be taken over as one to create.
- **No import, and no other data type.**

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-provider`: adds "An issue field is made as configured", "Issues keep their value when an issue field changes",
  "A rename that could be a removal fails the plan", "An issue field is read first and only differences are written",
  "Issue fields the configuration doesn't hold are left alone", "Taking an issue field out of the configuration changes
  nothing on GitHub" and "GitHub's refusals of an issue field say what to check"; modifies "The provider is Tackler's
  own and offers only the resources listed" (one more).
- `object-writes`: modifies "A Status field's options are written as one list that keeps their IDs", which now also
  allows the list of an issue field's options, since GitHub has no call for one option.

## Impact

- `internal/githubprovider`, `internal/testsupport/githubapi` (which has no issue fields yet, nor issues' values in
  them), `tests/behaviour/github-provider/`, `docs/design.md`.
- After every test in `tests/behaviour/github-provider/` a check reports each write that holds a list. It is to accept
  `options` in the `POST` and the `PATCH` above, and nothing else new.
- Those tests run `tofu` and skip themselves where it is missing. They run in ci.
- `github_project_field` and `github_project_status_options` keep their behaviour.
- No stage uses the resource yet, so there is nothing to apply. The fields, the stage's use of them and the Apps'
  permission for issue fields (read for Plan's token, write for Apply's) come with a Task of their own.
- The change `app-installation-repositories` ([tackler#384](https://github.com/tunnel49/tackler/issues/384)) replaces
  the same requirement on the provider's resources. Whichever is built second is brought up to date first.
