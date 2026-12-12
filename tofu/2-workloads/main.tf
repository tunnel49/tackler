locals {
  # What to manage, as data: config/github/ and config/gcp/, read from the repository.
  labels = yamldecode(file("${path.module}/../../config/github/labels.yaml"))
  units  = yamldecode(file("${path.module}/../../config/gcp/units.yaml"))

  # The unit folders' IDs, as stage 1 hands them on.
  unit_folders = jsondecode(data.google_storage_bucket_object_content.handed_on.content).units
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

# Each unit's projects, in its folder.
module "unit" {
  source   = "./modules/unit"
  for_each = local.units

  unit            = each.key
  folder_id       = local.unit_folders[each.key]
  billing_account = var.billing_account
  projects        = lookup(each.value, "projects", {})
}
