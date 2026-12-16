locals {
  # The units: the folders of the project-factory dataset (config/gcp/project-factory/folders/,
  # in FAST's 2-project-factory layout), one directory with a .config.yaml each. Read from the
  # repository, not from Google Cloud. A file that isn't a YAML mapping is refused, naming it
  # (not_mappings); a file of comments only is empty.
  folders_dir = "${path.module}/../../config/gcp/project-factory/folders"
  unit_text = {
    for f in fileset(local.folders_dir, "*/.config.yaml") : dirname(f) => file("${local.folders_dir}/${f}")
  }
  units = { for u, text in local.unit_text : u => try(yamldecode(text), null) }
  not_mappings = sort([
    for u, text in local.unit_text : u
    if !try(yamldecode(text) == null || can(keys(yamldecode(text))), false)
  ])

  # A unit's file names its own folder inside units, as FAST writes a folder inside another: name
  # is the unit's directory, parent the folder units. Anything else is refused
  # (google_storage_bucket_object.outputs).
  folders_name    = "config/gcp/project-factory/folders"
  misnamed_units  = [for u, c in local.units : u if try(c.name, null) != u && !contains(local.not_mappings, u)]
  misplaced_units = [for u, c in local.units : u if try(c.parent, null) != "$folder_ids:units" && !contains(local.not_mappings, u)]
  # Stage 1 reads only folders/<unit>/.config.yaml: a folder inside a unit, or any other file, is
  # refused.
  unread_files = setsubtract(fileset(local.folders_dir, "**"), fileset(local.folders_dir, "*/.config.yaml"))

  # The units folder's ID, as stage 0 hands it on.
  units_folder = jsondecode(data.google_storage_bucket_object_content.handed_on.content).units_folder

  # Stage 2's read-write identity, named as stage 0 names its service accounts.
  workloads_rw = "serviceAccount:tackler-workloads-rw@${var.seed_project}.iam.gserviceaccount.com"

  # The roles stage 2's read-write identity gets on each unit folder.
  unit_roles = [
    "roles/resourcemanager.projectCreator",
    "roles/resourcemanager.projectIamAdmin",
    "roles/serviceusage.serviceUsageAdmin",
    "roles/resourcemanager.folderViewer",
  ]
}

# What stage 0 hands on (tofu/0-bootstrap/organization.tf), read from the state bucket.
data "google_storage_bucket_object_content" "handed_on" {
  bucket = var.state_bucket
  name   = "outputs/0-bootstrap.json"
}

# One folder for each unit, directly inside the folder units.
resource "google_folder" "unit" {
  for_each     = toset(keys(local.units))
  display_name = each.key
  parent       = "folders/${local.units_folder}"

  # A unit taken out of config/gcp/project-factory/folders/ keeps its folder: a plan that would delete one fails.
  lifecycle {
    prevent_destroy = true
  }
}

# Stage 2's read-write identity works inside each unit folder: one member at a time.
resource "google_folder_iam_member" "unit" {
  for_each = {
    for pair in setproduct(keys(local.units), local.unit_roles) : "${pair[0]} ${pair[1]}" => {
      unit = pair[0]
      role = pair[1]
    }
  }
  folder = google_folder.unit[each.value.unit].name
  role   = each.value.role
  member = local.workloads_rw
}

# The unit folders' IDs, handed on to stage 2 by the unit's name.
resource "google_storage_bucket_object" "outputs" {
  bucket       = var.state_bucket
  name         = "outputs/1-resman.json"
  content_type = "application/json"
  content      = jsonencode({ units = { for unit, folder in google_folder.unit : unit => folder.folder_id } })

  # The dataset says only what stage 1 does; a failed precondition fails the whole plan, so
  # nothing is planned.
  lifecycle {
    precondition {
      condition     = length(local.not_mappings) == 0
      error_message = join("\n", [for u in local.not_mappings : "${local.folders_name}/${u}/.config.yaml: not a YAML mapping (FAST's dataset files are mappings), so stage 1 can't read it"])
    }
    precondition {
      condition     = length(local.misnamed_units) == 0
      error_message = join("\n", [for u in local.misnamed_units : "${local.folders_name}/${u}/.config.yaml: name is not ${u}, the unit's directory"])
    }
    precondition {
      condition     = length(local.misplaced_units) == 0
      error_message = join("\n", [for u in local.misplaced_units : "${local.folders_name}/${u}/.config.yaml: parent is not $folder_ids:units, the folder units"])
    }
    precondition {
      condition     = length(local.unread_files) == 0
      error_message = join("\n", [for f in sort(local.unread_files) : "${local.folders_name}/${f}: a file stage 1 doesn't read (a unit is folders/<unit>/.config.yaml, and holds no folder)"])
    }
  }
}
