# One provider configuration per module, each with that module's token only. There is no
# default (unaliased) configuration: a resource that forgets its module's provider fails
# validation instead of borrowing a token.

provider "github" {
  alias = "labels"
  owner = var.owner
  token = var.token_labels
}

provider "github" {
  alias = "repos"
  owner = var.owner
  token = var.token_repos
}

provider "github" {
  alias = "planning"
  owner = var.owner
  token = var.token_planning
}
