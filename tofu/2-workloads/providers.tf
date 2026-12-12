# One provider configuration per module, each with that module's token only. There is no
# default (unaliased) configuration: a resource that forgets its module's provider fails
# validation instead of borrowing a token.

provider "github" {
  alias = "labels"
  owner = var.owner
  token = var.token_labels
}

provider "gandi" {
  alias                 = "dns"
  personal_access_token = var.token_gandi
}
