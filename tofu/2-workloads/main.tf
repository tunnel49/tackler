locals {
  # What to manage, as data: config/github/, read from the repository.
  labels = yamldecode(file("${path.module}/../../config/github/labels.yaml"))
}

module "labels" {
  source    = "./modules/labels"
  providers = { github = github.labels }

  labels = local.labels
}
