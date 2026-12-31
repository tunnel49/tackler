# Scenario: The Weave project's Status options and views are configured
# Scenario: The Weave project's field PR kind is configured
# (openspec/specs/github-projects/spec.md.)
# Runs with the repository's config/github/projects.yaml.

# Tackler's provider, stood in for, under the local names the stage gives its GitHub modules.
mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "github" {
  alias = "planning"
}

# The test inputs: owner tunnel49, the placeholder token none for every module, seed project
# t49-seedaa (number 123456789012) and the image digest sha256: followed by 64 a.
variables {
  owner               = "tunnel49"
  token_labels        = "none"
  token_repos         = "none"
  token_planning      = "none"
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  signin_image        = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

# Google, stood in for.
mock_provider "google" {}

run "the_weave_projects_status_options_and_views_are_configured" {
  command = plan

  assert {
    condition = jsonencode([
      for o in module.planning.status_options : [o.project, [for option in o.options : option.name]]
    ]) == jsonencode([[2, ["Draft", "Backlog", "Todo", "In progress", "In review", "Done", "Not planned", "Duplicate"]]])
    error_message = "project 2's Status options are not planned as the issue statuses, in order"
  }
  assert {
    condition = jsonencode([
      for f in module.planning.fields : [f.project, f.name, [for option in f.options : option.name]]
    ]) == jsonencode([[2, "PR kind", ["Decision", "Design", "Code", "Other"]]])
    error_message = "stage 2 does not plan exactly the field PR kind of project 2, as configured"
  }
  assert {
    condition = toset([
      for v in module.planning.views : jsonencode([v.project, v.name, v.layout, v.filter, v.group_by, v.vertical_group_by, v.visible_fields])
      ]) == toset([
      jsonencode([2, "Board", "board", "is:issue -status:Draft,\"In review\",\"Not planned\",Duplicate", null, "Status", ["Title", "Labels", "Linked pull requests", "Sub-issues progress"]]),
      jsonencode([2, "By type", "table", "is:open", "Type", null, ["Title", "Labels", "Status", "Repository", "Linked pull requests"]]),
      jsonencode([2, "Pull requests", "board", "is:pr is:open status:\"In progress\",\"In review\" OR is:pr status:Done updated:>=@today-1d", "PR kind", "Status", ["Title", "Labels", "Reviewers"]]),
      jsonencode([2, "Needs approval", "table", "is:pr is:open status:\"In review\" -reviews:approved OR is:issue is:open label:needs-approval", "PR kind", null, ["Title", "Labels", "Repository", "Reviewers"]]),
      jsonencode([2, "Starred", "table", "is:open label:⭐focus -status:Draft", null, null, ["Title", "Labels", "Status", "Repository", "Reviewers"]]),
    ])
    error_message = "stage 2 does not plan exactly the views Board, By type, Pull requests, Needs approval and Starred of project 2, as configured"
  }
}
