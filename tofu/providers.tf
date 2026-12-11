# One provider configuration per module, each with that module's token. OpenTofu runs each
# configuration as its own plugin process, so a module never holds another module's token.
# The default (unaliased) configuration is deliberately absent: a resource that forgets its
# module's provider fails validation instead of borrowing a token.

provider "tackler" {
  alias = "repos"
  owner = var.owner
  token = var.token_repos
}

provider "tackler" {
  alias = "labels"
  owner = var.owner
  token = var.token_labels
}

provider "tackler" {
  alias = "planning"
  owner = var.owner
  token = var.token_planning
}

provider "gandi" {
  alias                 = "dns"
  personal_access_token = var.token_gandi
}
