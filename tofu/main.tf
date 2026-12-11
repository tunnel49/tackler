locals {
  # What to manage, as data. Edit config/*.yaml, not this file.
  repos  = yamldecode(file("${path.module}/../config/repos.yaml"))
  labels = yamldecode(file("${path.module}/../config/labels.yaml"))
}

module "labels" {
  source    = "./modules/labels"
  providers = { tackler = tackler.labels }

  labels = local.labels
}

# Enable each module once the provider has its resources (docs/design.md, Build order).
#
# module "repos" {
#   source    = "./modules/repos"
#   providers = { tackler = tackler.repos }
#   repos     = local.repos
# }
#
# module "planning" {
#   source    = "./modules/planning"
#   providers = { tackler = tackler.planning }
#   repos     = local.repos
# }
