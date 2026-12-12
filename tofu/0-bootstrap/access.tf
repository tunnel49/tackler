# Who may use what (docs/design.md, Access). Additive bindings (*_iam_member). Every grant
# resource here is one of design.md Decision 6's addresses: the stage tests read them by address.

# GitHub environments → service accounts: any plan run may act as every -ro; only the
# approver's own run of apply.yaml as every -rw.
resource "google_service_account_iam_member" "impersonate" {
  for_each           = local.service_accounts
  service_account_id = local.sa_name[each.key]
  role               = "roles/iam.serviceAccountTokenCreator"
  member             = each.value.mode == "ro" ? local.environment.plan : local.environment.apply
  depends_on         = [google_service_account.tackler]
}

# GitHub App keys: approved Apply runs sign with every App's key, the read-only App's included.
resource "google_kms_crypto_key_iam_member" "app_sign" {
  for_each      = local.app_key_id
  crypto_key_id = each.value
  role          = "roles/cloudkms.signer"
  member        = local.environment.apply
  depends_on    = [google_kms_crypto_key.app]
}

# Approved apply and app-import runs find keys by label, so they may list the ring (names,
# labels and versions; no key material). The plan environment may not.
resource "google_kms_key_ring_iam_member" "find_keys" {
  for_each    = { for env in ["apply", "app-import"] : env => local.environment[env] }
  key_ring_id = var.kms_key_ring
  role        = "roles/cloudkms.viewer"
  member      = each.value
  depends_on  = [google_kms_key_ring.tackler]
}

# app-import: import jobs on the ring, new versions on the App keys only (never a state key).
resource "google_kms_key_ring_iam_member" "app_import" {
  key_ring_id = var.kms_key_ring
  role        = "projects/${var.seed_project}/roles/tacklerImportJobs"
  member      = local.environment["app-import"]
  depends_on  = [google_kms_key_ring.tackler, google_project_iam_custom_role.import_jobs]
}

resource "google_kms_crypto_key_iam_member" "app_import" {
  for_each      = local.app_key_id
  crypto_key_id = each.value
  role          = "projects/${var.seed_project}/roles/tacklerKeyImporter"
  member        = local.environment["app-import"]
  depends_on    = [google_kms_crypto_key.app, google_project_iam_custom_role.key_importer]
}

# Both Gandi tokens, to approved Apply runs only.
resource "google_secret_manager_secret_iam_member" "gandi" {
  for_each   = toset(["gandi-read", "gandi-write"])
  project    = var.seed_project
  secret_id  = "projects/${var.seed_project}/secrets/${each.key}"
  role       = "roles/secretmanager.secretAccessor"
  member     = local.environment.apply
  depends_on = [google_secret_manager_secret.gandi]
}

# Each stage's state key, to that stage's service accounts only: decrypt the state, encrypt the
# saved plan.
resource "google_kms_crypto_key_iam_member" "state" {
  for_each      = local.service_accounts
  crypto_key_id = "${var.kms_key_ring}/cryptoKeys/${var.state_keys[each.value.prefix]}"
  role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
  member        = "serviceAccount:${local.sa_email[each.key]}"
  depends_on    = [google_kms_crypto_key.state, google_service_account.tackler]
}

# State bucket: each stage's objects under its own prefix; -ro reads them, -rw reads, writes and
# deletes them (object user covers the lock object). The bucket-level
# clause allows listing object names (the gcs backend lists at init), which IAM conditions can't
# narrow by prefix; object names are not secret. It gives no access to the bucket's settings.
locals {
  bucket_object = "projects/_/buckets/${var.state_bucket}/objects/"
  bucket_access = {
    for k, sa in local.service_accounts : k => {
      role = sa.mode == "ro" ? "roles/storage.objectViewer" : "roles/storage.objectUser"
      prefixes = concat(
        ["${sa.prefix}/"],
        sa.stage == "resman" && sa.mode == "rw" ? ["outputs/"] : [],
      )
    }
  }
}

resource "google_storage_bucket_iam_member" "state" {
  for_each = local.bucket_access
  bucket   = var.state_bucket
  role     = each.value.role
  member   = "serviceAccount:${local.sa_email[each.key]}"
  condition {
    title = "${local.service_accounts[each.key].prefix} only"
    expression = join(" || ", concat(
      ["resource.type == \"storage.googleapis.com/Bucket\""],
      [for p in each.value.prefixes : "resource.name.startsWith(\"${local.bucket_object}${p}\")"],
    ))
  }
  depends_on = [google_storage_bucket.state, google_service_account.tackler]
}

# outputs/ carries the values stage 1 hands on (resman-rw writes them, above); the last stage
# reads them, in Plan too. No earlier read-only identity does.
resource "google_storage_bucket_iam_member" "outputs" {
  for_each = { for k, sa in local.service_accounts : k => sa if sa.stage == "workloads" }
  bucket   = var.state_bucket
  role     = "roles/storage.objectViewer"
  member   = "serviceAccount:${local.sa_email[each.key]}"
  condition {
    title      = "outputs only"
    expression = "resource.name.startsWith(\"${local.bucket_object}outputs/\")"
  }
  depends_on = [google_storage_bucket.state, google_service_account.tackler]
}

# What each stage's read-write service account may do beyond its state (config/gcp/org.yaml,
# stages:). checks.tf refuses an entry for a read-only or unknown identity before anything is
# planned. Roles for resman and workloads on their own folders are granted where those folders
# are made.
locals {
  # scope -> { "<identity> <role>" = { identity, role } }
  configured = {
    for scope in ["seed_project", "organization", "units_folder", "billing_account"] : scope => merge([
      for identity, roles in try(local.org.stages[scope], {}) : { for r in roles : "${identity} ${r}" => { identity = identity, role = r } }
    ]...)
  }
}

resource "google_project_iam_member" "stage" {
  for_each   = local.configured.seed_project
  project    = var.seed_project
  role       = each.value.role
  member     = "serviceAccount:tackler-${each.value.identity}@${var.seed_project}.iam.gserviceaccount.com"
  depends_on = [terraform_data.config, google_service_account.tackler]
}

resource "google_organization_iam_member" "stage" {
  for_each   = local.configured.organization
  org_id     = var.org_id
  role       = each.value.role
  member     = "serviceAccount:tackler-${each.value.identity}@${var.seed_project}.iam.gserviceaccount.com"
  depends_on = [terraform_data.config, google_service_account.tackler]
}

resource "google_folder_iam_member" "stage" {
  for_each   = local.configured.units_folder
  folder     = "folders/${var.units_folder}"
  role       = each.value.role
  member     = "serviceAccount:tackler-${each.value.identity}@${var.seed_project}.iam.gserviceaccount.com"
  depends_on = [terraform_data.config, google_service_account.tackler]
}

resource "google_billing_account_iam_member" "stage" {
  for_each           = local.configured.billing_account
  billing_account_id = var.billing_account
  role               = each.value.role
  member             = "serviceAccount:tackler-${each.value.identity}@${var.seed_project}.iam.gserviceaccount.com"
  depends_on         = [terraform_data.config, google_service_account.tackler]
}
