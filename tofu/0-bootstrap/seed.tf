# The seed project's objects that say who may do what: identity pool and provider, key ring and
# keys, state bucket, Gandi secrets and every stage's service accounts. Every name comes from an
# input or is main's fixed name; nothing is named anew (docs/design.md, Stage 0).

locals {
  description = "Managed by Tackler (tunnel49/tackler, stage 0-bootstrap)."
  # projects/<seed>/locations/<location>/keyRings/<name>
  key_ring_location = element(split("/", var.kms_key_ring), 3)
  key_ring_name     = element(split("/", var.kms_key_ring), 5)
}

# Workload Identity: GitHub's OIDC tokens. Roles are granted to one repository's GitHub
# environments (attribute.repo_env, attribute.approved), never to a key.
resource "google_iam_workload_identity_pool" "github" {
  project                   = var.seed_project
  workload_identity_pool_id = "github"
  display_name              = "GitHub Actions"
  description               = local.description
}

resource "google_iam_workload_identity_pool_provider" "tackler" {
  project                            = var.seed_project
  workload_identity_pool_id          = "github"
  workload_identity_pool_provider_id = "tackler"
  display_name                       = "tackler"
  description                        = local.description
  attribute_mapping = {
    "google.subject"        = "assertion.sub"
    "attribute.repository"  = "assertion.repository"
    "attribute.environment" = "assertion.environment"
    "attribute.ref"         = "assertion.ref"
    "attribute.repo_env"    = "assertion.repository + ':' + assertion.environment"
  }
  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
  depends_on = [google_iam_workload_identity_pool.github]
}

# Keys, the ring and the bucket are permanent: a plan that would destroy or replace one fails
# (prevent_destroy). Names that can never be deleted or changed are opaque (t49-<6>), given once and kept as
# inputs; what a key is for lives in its label tackler-role, which can change.
resource "google_kms_key_ring" "tackler" {
  project  = var.seed_project
  name     = local.key_ring_name
  location = local.key_ring_location
  lifecycle {
    prevent_destroy = true
  }
}

# One state key per stage: a stage's service accounts can use only their own.
resource "google_kms_crypto_key" "state" {
  for_each   = local.stages
  name       = var.state_keys[each.value]
  labels     = { tackler-role = "state-${each.value}" }
  key_ring   = var.kms_key_ring
  purpose    = "ENCRYPT_DECRYPT"
  depends_on = [google_kms_key_ring.tackler]
  lifecycle {
    prevent_destroy = true
  }
}

# GitHub App keys: import-only, Cloud KMS signs with them (.github/actions/mint-app-token).
resource "google_kms_crypto_key" "app" {
  for_each                      = var.app_keys
  name                          = each.value
  labels                        = { tackler-role = "app-${each.key}" }
  key_ring                      = var.kms_key_ring
  purpose                       = "ASYMMETRIC_SIGN"
  import_only                   = true
  skip_initial_version_creation = true
  version_template {
    algorithm        = "RSA_SIGN_PKCS1_2048_SHA256"
    protection_level = "SOFTWARE"
  }
  depends_on = [google_kms_key_ring.tackler]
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
  display_name = "Tackler ${each.value.stage} (${each.value.mode})"
  description  = local.description
}
