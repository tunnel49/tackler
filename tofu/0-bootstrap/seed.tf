# t49-seed: identity pool, keys, state bucket, Gandi secrets and every root's service accounts.

locals {
  seed_apis = toset([
    "cloudkms.googleapis.com", "iam.googleapis.com", "iamcredentials.googleapis.com",
    "sts.googleapis.com", "secretmanager.googleapis.com", "cloudresourcemanager.googleapis.com",
    "cloudbilling.googleapis.com", "orgpolicy.googleapis.com", "serviceusage.googleapis.com",
    "storage.googleapis.com", "logging.googleapis.com", "essentialcontacts.googleapis.com",
  ])
}

resource "google_project_service" "seed" {
  for_each           = local.seed_apis
  project            = var.seed_project
  service            = each.key
  disable_on_destroy = false
}

# Workload Identity: GitHub's OIDC tokens from this repo's main branch only. Roles are granted
# to one repository's GitHub environments (attribute.repo_env, "<owner>/<repo>:<environment>"),
# never to a key, so a second provider in the pool can't inherit them. The bootstrap program
# matches the repository by name; this pins it by ID too, so a repository made later under the
# same name is not trusted.
resource "google_iam_workload_identity_pool" "github" {
  project                   = var.seed_project
  workload_identity_pool_id = "github"
  display_name              = "GitHub Actions"
  description               = "Managed by Tackler (tunnel49/tackler, root 0-bootstrap)."
}

resource "google_iam_workload_identity_pool_provider" "tackler" {
  project                            = var.seed_project
  workload_identity_pool_id          = google_iam_workload_identity_pool.github.workload_identity_pool_id
  workload_identity_pool_provider_id = "tackler"
  display_name                       = "tackler"
  description                        = "Managed by Tackler (tunnel49/tackler, root 0-bootstrap)."
  attribute_mapping = {
    "google.subject"        = "assertion.sub"
    "attribute.repository"  = "assertion.repository"
    "attribute.environment" = "assertion.environment"
    "attribute.ref"         = "assertion.ref"
    "attribute.repo_env"    = "assertion.repository + ':' + assertion.environment"
    # "<owner>/<repo>:<environment>" only for a first attempt of a manual run, started by the
    # approver, of the workflow named after the environment (apply.yaml for apply, app-import.yaml
    # for app-import) on main; "none" for anything else. This is the approval: GitHub signs these
    # claims, so a scheduled or pushed run, another workflow naming the environment, a job of a
    # reusable workflow it calls (job_workflow_ref), someone else's run, or a re-run (which keeps
    # the original actor) gets nothing (docs/design.md).
    "attribute.approved" = local.approved_mapping
  }
  attribute_condition = "assertion.repository == '${var.repo}' && assertion.repository_id == '${var.repo_id}' && assertion.repository_owner_id == '${var.owner_id}' && assertion.ref == 'refs/heads/main'"
  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

# Names that can never be deleted or changed are opaque (t49-<random>); what a key
# is for lives in its label tackler-role, which can change. Workflows find keys by that label.
resource "google_kms_key_ring" "tackler" {
  project  = var.seed_project
  name     = element(split("/", var.kms_key_ring), 5)
  location = var.location
}

resource "random_string" "key" {
  for_each = setunion(toset([for k in local.app_keys : "app-${k}"]), toset([for r, p in local.roots : "state-${p}" if r != "bootstrap"]))
  length   = 6
  upper    = false
  special  = false
}

resource "google_kms_crypto_key" "app" {
  for_each                      = toset(local.app_keys)
  name                          = "t49-${random_string.key["app-${each.key}"].result}"
  labels                        = { tackler-role = "app-${each.key}" }
  key_ring                      = google_kms_key_ring.tackler.id
  purpose                       = "ASYMMETRIC_SIGN"
  import_only                   = true
  skip_initial_version_creation = true
  version_template {
    algorithm        = "RSA_SIGN_PKCS1_2048_SHA256"
    protection_level = "SOFTWARE"
  }
  lifecycle {
    prevent_destroy = true
  }
}

# One state key per root: a root's service accounts can decrypt only their own state.
resource "google_kms_crypto_key" "state" {
  for_each = local.roots
  # Root 0's own key comes from the bootstrap program, so its name is passed in.
  name     = each.key == "bootstrap" ? var.bootstrap_state_key : "t49-${random_string.key["state-${each.value}"].result}"
  labels   = { tackler-role = "state-${each.value}" }
  key_ring = google_kms_key_ring.tackler.id
  purpose  = "ENCRYPT_DECRYPT"
  lifecycle {
    prevent_destroy = true
  }
}

resource "google_storage_bucket" "state" {
  project                     = var.seed_project
  name                        = var.state_bucket
  location                    = upper(var.location)
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  labels                      = { tackler-role = "state" }
  versioning {
    enabled = true
  }
  lifecycle {
    prevent_destroy = true
  }
}

resource "google_secret_manager_secret" "gandi" {
  for_each  = toset(["gandi-read", "gandi-write"])
  project   = var.seed_project
  secret_id = each.key
  labels    = { tackler-role = each.key }
  replication {
    user_managed {
      replicas {
        location = var.location
      }
    }
  }
}

resource "google_service_account" "tackler" {
  for_each     = local.service_accounts
  project      = var.seed_project
  account_id   = "tackler-${each.key}"
  display_name = "Tackler ${each.value.root} (${each.value.mode})"
  description  = "Managed by Tackler (tunnel49/tackler, root 0-bootstrap)."
}

# Importing an App key takes two grants: import jobs live on the key ring, key versions on a
# key. The ring role can't touch a key; the key role is granted on the App keys only, so
# app-import can never add a version to a state key. Neither can sign, decrypt or destroy.
resource "google_project_iam_custom_role" "key_importer" {
  project     = var.seed_project
  role_id     = "tacklerKeyImporter"
  title       = "tackler key importer"
  description = "Add an imported version to a GitHub App key; cannot sign, decrypt or destroy"
  permissions = [
    "cloudkms.cryptoKeys.get", "cloudkms.cryptoKeyVersions.create", "cloudkms.cryptoKeyVersions.get",
    "cloudkms.cryptoKeyVersions.list",
  ]
}

resource "google_project_iam_custom_role" "import_jobs" {
  project     = var.seed_project
  role_id     = "tacklerImportJobs"
  title       = "tackler import jobs"
  description = "Create and use KMS import jobs on the key ring; no access to any key"
  permissions = ["cloudkms.importJobs.create", "cloudkms.importJobs.get", "cloudkms.importJobs.useToImport"]
}
