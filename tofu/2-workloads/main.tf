locals {
  # What to manage, as data: config/github/ and config/gcp/, read from the repository.
  labels = yamldecode(file("${path.module}/../../config/github/labels.yaml"))
  repos  = yamldecode(file("${path.module}/../../config/github/repos.yaml"))

  # The units' projects: the project-factory dataset's files projects/<unit>/<name>.yaml (in
  # FAST's 2-project-factory layout), the project's APIs under services and its classes as the
  # labels integrity-tier and data-class (absent: "", which modules/unit refuses). A file that
  # isn't a YAML mapping is refused, naming it (not_mappings); a file of comments only is empty.
  projects_dir = "${path.module}/../../config/gcp/project-factory/projects"
  project_text = {
    for f in fileset(local.projects_dir, "*/*.yaml") : f => file("${local.projects_dir}/${f}")
  }
  not_mappings = sort([
    for f, text in local.project_text : f
    if !try(yamldecode(text) == null || can(keys(yamldecode(text))), false)
  ])
  project_files = {
    for f, text in local.project_text : f => {
      unit   = dirname(f)
      name   = trimsuffix(basename(f), ".yaml")
      config = yamldecode(text)
    } if !contains(local.not_mappings, f)
  }

  # The units: the project-factory dataset's folders (folders/<unit>/.config.yaml, which stage 1
  # reads and checks), with or without projects.
  folders_dir  = "${path.module}/../../config/gcp/project-factory/folders"
  folder_units = [for f in fileset(local.folders_dir, "*/.config.yaml") : dirname(f)]
  units = {
    for unit in local.folder_units : unit => {
      projects = {
        for p in local.project_files : p.name => {
          apis           = try(p.config.services, [])
          integrity_tier = try(p.config.labels["integrity-tier"], "")
          data_class     = try(p.config.labels["data-class"], "")
        } if p.unit == unit
      }
    }
  }

  # A project file says only what stage 2 does: its classes are its only labels (checked on
  # data.google_storage_bucket_object_content.handed_on, so a refusal plans nothing).
  projects_name  = "config/gcp/project-factory/projects"
  project_labels = ["integrity-tier", "data-class"]
  other_labels = flatten([
    for f, p in local.project_files : [
      for l in try(keys(p.config.labels), []) : { file = f, unit = p.unit, name = p.name, label = l }
      if !contains(local.project_labels, l)
    ]
  ])

  # A project's directory is a unit: projects/<x>/ with no folders/<x>/ is refused (rather than
  # said to be not handed on yet, which it never would be).
  unlisted_units = sort(setsubtract(distinct([for f in keys(local.project_text) : dirname(f)]), local.folder_units))

  # Stage 2 reads only projects/<unit>/<name>.yaml: a file directly in projects/, deeper, or not
  # ending in .yaml (such as .yml) is refused.
  unread_files = sort(setsubtract(fileset(local.projects_dir, "**"), fileset(local.projects_dir, "*/*.yaml")))

  # Of FAST's project keys, stage 2 applies only these.
  project_keys = ["services", "labels"]
  other_keys = flatten([
    for f, p in local.project_files : [
      for k in try(keys(p.config), []) : { file = f, key = k } if !contains(local.project_keys, k)
    ]
  ])

  # The unit folders' IDs, as stage 1 hands them on.
  unit_folders = jsondecode(data.google_storage_bucket_object_content.handed_on.content).units

  # The units the configuration lists that stage 1 has not handed on yet: no projects for them.
  not_handed_on = sort(setsubtract(keys(local.units), keys(local.unit_folders)))
}

module "labels" {
  source    = "./modules/labels"
  providers = { github = github.labels }

  labels = local.labels
}

module "repos" {
  source    = "./modules/repos"
  providers = { github = github.repos }

  repos = local.repos
}

# What stage 1 hands on (tofu/1-resman/units.tf: the unit folders' IDs), read from the state bucket.
data "google_storage_bucket_object_content" "handed_on" {
  bucket = var.state_bucket
  name   = "outputs/1-resman.json"

  # The project-factory dataset's projects say only what stage 2 does. A failed precondition
  # fails the whole plan, so nothing is planned.
  lifecycle {
    precondition {
      condition     = length(local.unread_files) == 0
      error_message = join("\n", [for f in local.unread_files : "${local.projects_name}/${f}: a file stage 2 doesn't read (a project is projects/<unit>/<name>.yaml)"])
    }
    precondition {
      condition     = length(local.unlisted_units) == 0
      error_message = join("\n", [for u in local.unlisted_units : "${local.projects_name}/${u}/: ${u} is not a unit (no config/gcp/project-factory/folders/${u}/.config.yaml), so its projects have no folder"])
    }
    precondition {
      condition     = length(local.not_mappings) == 0
      error_message = join("\n", [for f in local.not_mappings : "${local.projects_name}/${f}: not a YAML mapping (FAST's dataset files are mappings), so stage 2 can't read it"])
    }
    precondition {
      condition     = length(local.other_keys) == 0
      error_message = join("\n", [for e in local.other_keys : "${local.projects_name}/${e.file} holds ${e.key}: a key stage 2 doesn't apply (only ${join(" and ", local.project_keys)})"])
    }
    precondition {
      condition     = length(local.other_labels) == 0
      error_message = join("\n", [for e in local.other_labels : "${local.projects_name}/${e.file}: unit ${e.unit}, project ${e.name}: the label ${e.label} is not one stage 2 applies (only ${join(" and ", local.project_labels)})"])
    }
  }
}

# Each unit's projects, in its folder: only the units stage 1 has handed on.
module "unit" {
  source   = "./modules/unit"
  for_each = { for unit, u in local.units : unit => u if !contains(local.not_handed_on, unit) }

  unit            = each.key
  folder_id       = local.unit_folders[each.key]
  billing_account = var.billing_account
  projects        = lookup(each.value, "projects", {})
}

# A unit the configuration lists that stage 1 has not handed on gets no projects; the plan says so.
check "units_handed_on" {
  assert {
    condition     = length(local.not_handed_on) == 0
    error_message = "stage 1 has not handed on yet: ${join(", ", local.not_handed_on)}. These units get no projects until stage 1 is applied."
  }
}
