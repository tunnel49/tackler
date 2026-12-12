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

# Each unit's projects, in its folder: only the units stage 1 has handed on.
module "unit" {
  source   = "./modules/unit"
  for_each = { for unit, u in local.units : unit => u if contains(keys(local.unit_folders), unit) }

  unit            = each.key
  folder_id       = local.unit_folders[each.key]
  billing_account = var.billing_account
  projects        = lookup(each.value, "projects", {})
}

# A unit the configuration lists that stage 1 has not handed on gets no projects; the plan says so.
check "units_handed_on" {
  assert {
    condition     = length(setsubtract(keys(local.units), keys(local.unit_folders))) == 0
    error_message = "stage 1 has not handed on yet: ${join(", ", sort(setsubtract(keys(local.units), keys(local.unit_folders))))}. These units get no projects until stage 1 is applied."
  }
}
