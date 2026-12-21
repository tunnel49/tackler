locals {
  # The units, in FAST's project-factory dataset (config/gcp/project-factory/, FAST v61.0.0):
  # each folders/<unit>/.config.yaml is a unit, each other folders/<unit>/<name>.yaml one of its
  # projects. Read from the repository, not from Google Cloud.
  pf = "${path.module}/../../config/gcp/project-factory"
  units = {
    for c in fileset(local.pf, "folders/*/.config.yaml") : split("/", c)[1] => {
      projects = {
        for p in fileset(local.pf, "folders/${split("/", c)[1]}/*.yaml") :
        trimsuffix(basename(p), ".yaml") => yamldecode(file("${local.pf}/${p}")) if basename(p) != ".config.yaml"
      }
    }
  }

  # The unit folders' IDs, as stage 0 hands them on.
  unit_folders = jsondecode(data.google_storage_bucket_object_content.handed_on.content).units

  # The units the configuration lists that stage 0 has not handed on yet: no projects for them.
  not_handed_on = sort(setsubtract(keys(local.units), keys(local.unit_folders)))
}

# What stage 0 hands on (tofu/0-bootstrap/organization.tf: the unit folders' IDs under units),
# read from FAST's iac-outputs.
data "google_storage_bucket_object_content" "handed_on" {
  bucket = var.outputs_bucket
  name   = "tfvars/0-org-setup.auto.tfvars.json"
}

# Each unit's projects, in its folder: only the units stage 0 has handed on.
module "unit" {
  source   = "./modules/unit"
  for_each = { for unit, u in local.units : unit => u if !contains(local.not_handed_on, unit) }

  unit            = each.key
  folder_id       = local.unit_folders[each.key]
  billing_account = var.billing_account
  projects        = lookup(each.value, "projects", {})
}

# A unit the configuration lists that stage 0 has not handed on gets no projects; the plan says so.
check "units_handed_on" {
  assert {
    condition     = length(local.not_handed_on) == 0
    error_message = "stage 0 has not handed on yet: ${join(", ", local.not_handed_on)}. These units get no projects until stage 0 is applied."
  }
}
