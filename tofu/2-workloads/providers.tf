# One provider configuration per module, each with that module's token. OpenTofu runs each
# configuration as its own plugin process, so a module never holds another module's token.
# The default (unaliased) configuration is deliberately absent: a resource that forgets its
# module's provider fails validation instead of borrowing a token.

provider "github" {
  alias = "repos"
  owner = var.owner
  token = var.token_repos
}

provider "github" {
  alias = "labels"
  owner = var.owner
  token = var.token_labels
}

provider "github" {
  alias = "planning"
  owner = var.owner
  token = var.token_planning
}

provider "gandi" {
  alias                 = "dns"
  personal_access_token = var.token_gandi
}

# Google: one configuration, credentials from GOOGLE_OAUTH_ACCESS_TOKEN (tackler-workloads-*).
provider "google" {
  # Labelling policy (docs/design.md, Marking what Tackler manages).
  default_labels = { managed-by = "tackler", tackler-root = "2-workloads" }
}
