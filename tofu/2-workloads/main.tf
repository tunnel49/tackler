locals {
  # What to manage, as data: config/github/, read from the repository.
  labels = yamldecode(file("${path.module}/../../config/github/labels.yaml"))
}

module "labels" {
  source    = "./modules/labels"
  providers = { github = github.labels }

  labels = local.labels
}

# What stage 1 hands on (tofu/1-resman/units.tf: the unit folders' IDs), read from the state bucket.
data "google_storage_bucket_object_content" "handed_on" {
  bucket = var.state_bucket
  name   = "outputs/1-resman.json"
}
