variable "seed_project" {
  description = "Project ID of t49-seed, where every root's service accounts live (GCP_SEED_PROJECT)."
  type        = string
}

variable "units_folder" {
  description = "Folder ID of units, without folders/ (GCP_UNITS_FOLDER)."
  type        = string
}

variable "state_bucket" {
  description = "State bucket name (GCP_STATE_BUCKET); outputs/1-resman.json goes there."
  type        = string
}

locals {
  units = yamldecode(file("${path.module}/../../config/gcp/units.yaml"))
  sa    = { for m in ["ro", "rw"] : m => "serviceAccount:tackler-workloads-${m}@${var.seed_project}.iam.gserviceaccount.com" }

  # Root 2's roles on each unit folder: read everything there, create projects and link them
  # to billing (billing.user on the account comes from root 0).
  workload_roles = {
    ro = ["roles/browser", "roles/iam.securityReviewer", "roles/serviceusage.serviceUsageViewer"]
    rw = ["roles/resourcemanager.projectCreator", "roles/resourcemanager.projectIamAdmin", "roles/serviceusage.serviceUsageAdmin", "roles/resourcemanager.folderViewer"]
  }
  grants = merge([
    for unit, _ in local.units : merge([
      for mode, roles in local.workload_roles : { for r in roles : "${unit} ${mode} ${r}" => { unit = unit, mode = mode, role = r } }
    ]...)
  ]...)
}

resource "google_folder" "unit" {
  for_each     = local.units
  display_name = each.key
  parent       = "folders/${var.units_folder}"
}

resource "google_folder_iam_member" "workloads" {
  for_each = local.grants
  folder   = google_folder.unit[each.value.unit].name
  role     = each.value.role
  member   = local.sa[each.value.mode]
}

# Handed to root 2: it reads this object (it can't read this root's state).
resource "google_storage_bucket_object" "outputs" {
  bucket       = var.state_bucket
  name         = "outputs/1-resman.json"
  content_type = "application/json"
  content = jsonencode({
    units = { for unit, f in google_folder.unit : unit => f.folder_id }
  })
}
