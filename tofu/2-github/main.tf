locals {
  # What to manage, as data: config/github/, read from the repository. The units' projects are
  # stage 2-project-factory's.
  labels       = yamldecode(file("${path.module}/../../config/github/labels.yaml"))
  repos        = yamldecode(file("${path.module}/../../config/github/repos.yaml"))
  projects     = yamldecode(file("${path.module}/../../config/github/projects.yaml"))
  rulesets     = yamldecode(file("${path.module}/../../config/github/rulesets.yaml"))
  environments = yamldecode(file("${path.module}/../../config/github/environments.yaml"))
  issues       = yamldecode(file("${path.module}/../../config/github/issues.yaml"))
}

module "labels" {
  source    = "./modules/labels"
  providers = { github = github.labels }

  labels = local.labels
}

module "repos" {
  source    = "./modules/repos"
  providers = { github = github.repos }

  repos        = local.repos
  rulesets     = local.rulesets
  environments = local.environments
}

module "planning" {
  source    = "./modules/planning"
  providers = { github = github.planning }

  projects = local.projects
  issues   = local.issues
}
