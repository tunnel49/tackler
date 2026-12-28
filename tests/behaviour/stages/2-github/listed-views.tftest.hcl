# Scenario: Listed Status options and views are planned
# Scenario: A listed field is planned
# (openspec/specs/github-projects/spec.md.)
# Runs with the test projects of board-with-views.projects.yaml.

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

run "listed_status_options_and_views_are_planned" {
  command = plan

  assert {
    condition = (
      toset(keys(module.planning.status_options)) == toset(["board"]) &&
      module.planning.status_options["board"].project == 7
    )
    error_message = "stage 2 does not plan exactly project 7's Status options"
  }
  assert {
    condition = jsonencode([for o in module.planning.status_options["board"].options : [o.name, o.color, o.description]]) == jsonencode([
      ["Todo", "blue", "Ready"],
      ["Done", "green", ""],
    ])
    error_message = "project 7's Status options are not planned as listed"
  }
  assert {
    condition = jsonencode([
      for key, f in module.planning.fields : [key, f.project, f.name, [for o in f.options : [o.name, o.color, o.description]]]
    ]) == jsonencode([["board/size", 7, "Size", [["Small", "green", "A day"], ["Large", "red", ""]]]])
    error_message = "stage 2 does not plan exactly the field board/size, as listed"
  }
  assert {
    condition     = toset(keys(module.planning.views)) == toset(["board/lanes", "board/open"])
    error_message = "stage 2 does not plan exactly the views board/lanes and board/open"
  }
  assert {
    condition = (
      module.planning.views["board/lanes"].project == 7 && module.planning.views["board/lanes"].name == "Lanes" &&
      module.planning.views["board/lanes"].layout == "board" && module.planning.views["board/lanes"].filter == "" &&
      module.planning.views["board/lanes"].group_by == null && module.planning.views["board/lanes"].vertical_group_by == "Status"
    )
    error_message = "the view lanes is not planned as listed"
  }
  assert {
    condition = (
      module.planning.views["board/open"].project == 7 && module.planning.views["board/open"].name == "Open" &&
      module.planning.views["board/open"].layout == "table" && module.planning.views["board/open"].filter == "is:open" &&
      module.planning.views["board/open"].group_by == "Type" && module.planning.views["board/open"].vertical_group_by == null &&
      jsonencode(module.planning.views["board/open"].visible_fields) == jsonencode(["Title", "Labels"])
    )
    error_message = "the view open is not planned as listed"
  }
}
