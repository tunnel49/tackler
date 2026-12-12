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
  depends_on  = [google_kms_key_ring.tackler]
}

resource "google_kms_crypto_key_iam_member" "app_import" {
  for_each      = local.app_key_id
  crypto_key_id = each.value
  role          = "projects/${var.seed_project}/roles/tacklerKeyImporter"
  member        = local.environment["app-import"]
  depends_on    = [google_kms_crypto_key.app]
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

resource "google_kms_crypto_key_iam_member" "state" {
  for_each      = {}
  crypto_key_id = each.value
  role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
  member        = each.value
}

resource "google_storage_bucket_iam_member" "state" {
  for_each = {}
  bucket   = each.value
  role     = each.value
  member   = each.value
}

resource "google_storage_bucket_iam_member" "outputs" {
  for_each = {}
  bucket   = each.value
  role     = each.value
  member   = each.value
}

resource "google_project_iam_member" "stage" {
  for_each = {}
  project  = each.value
  role     = each.value
  member   = each.value
}

resource "google_organization_iam_member" "stage" {
  for_each = {}
  org_id   = each.value
  role     = each.value
  member   = each.value
}

resource "google_folder_iam_member" "stage" {
  for_each = {}
  folder   = each.value
  role     = each.value
  member   = each.value
}

resource "google_billing_account_iam_member" "stage" {
  for_each           = {}
  billing_account_id = each.value
  role               = each.value
  member             = each.value
}
