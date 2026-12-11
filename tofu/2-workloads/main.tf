locals {
  # What to manage, as data. Edit config/*.yaml, not this file.
  repos  = yamldecode(file("${path.module}/../../config/repos.yaml"))
  labels = yamldecode(file("${path.module}/../../config/labels.yaml"))
  dns    = yamldecode(file("${path.module}/../../config/dns.yaml"))
  units  = yamldecode(file("${path.module}/../../config/units.yaml"))

  # Unit folders made by root 1. A unit added to config/units.yaml gets its folder from root 1
  # first; its projects follow in the next run (docs/design.md, Roots).
  unit_folders = jsondecode(data.google_storage_bucket_object_content.resman.content).units
}

data "google_storage_bucket_object_content" "resman" {
  bucket = var.state_bucket
  name   = "outputs/1-resman.json"
}

module "unit" {
  source   = "./modules/unit"
  for_each = { for u, cfg in local.units : u => cfg if contains(keys(local.unit_folders), u) }

  unit            = each.key
  folder_id       = local.unit_folders[each.key]
  billing_account = var.billing_account
  projects        = each.value.projects
}

module "dns" {
  source    = "./modules/dns"
  providers = { gandi = gandi.dns }

  zones = local.dns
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
