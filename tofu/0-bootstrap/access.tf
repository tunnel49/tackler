# Who may use what. Additive bindings (*_iam_member): a binding the bootstrap script already
# made shows as a create in the first plan and changes nothing when applied.

# GitHub environments → service accounts: any plan run may act as every -ro; only the
# approver's own run of apply.yaml as every -rw (its drift check too; locals.tf, environment).
resource "google_service_account_iam_member" "impersonate" {
  for_each           = local.service_accounts
  service_account_id = google_service_account.tackler[each.key].name
  role               = "roles/iam.serviceAccountTokenCreator"
  member             = each.value.mode == "ro" ? local.environment.plan : local.environment.apply
}

# GitHub App keys: the readonly key to plan and apply (its drift check), the module keys to
# apply only.
resource "google_kms_crypto_key_iam_member" "app_sign" {
  for_each = merge([
    for k in local.app_keys : {
      for env in(k == "readonly" ? ["plan", "apply"] : ["apply"]) : "${k} ${env}" => { key = k, member = local.environment[env] }
    }
  ]...)
  crypto_key_id = google_kms_crypto_key.app[each.value.key].id
  role          = "roles/cloudkms.signer"
  member        = each.value.member
}

# Plan, apply and app-import find keys by label, so they may list the ring (names, labels and
# versions; no key material).
resource "google_kms_key_ring_iam_member" "find_keys" {
  for_each    = local.environment
  key_ring_id = google_kms_key_ring.tackler.id
  role        = "roles/cloudkms.viewer"
  member      = each.value
}

# app-import: import jobs on the ring, new versions on the App keys only (never a state key).
resource "google_kms_key_ring_iam_member" "app_import" {
  key_ring_id = google_kms_key_ring.tackler.id
  role        = google_project_iam_custom_role.import_jobs.name
  member      = local.environment["app-import"]
}

resource "google_kms_crypto_key_iam_member" "app_import" {
  for_each      = toset(local.app_keys)
  crypto_key_id = google_kms_crypto_key.app[each.key].id
  role          = google_project_iam_custom_role.key_importer.name
  member        = local.environment["app-import"]
}

# Each root's state key, to that root's two service accounts only.
resource "google_kms_crypto_key_iam_member" "state" {
  for_each      = local.service_accounts
  crypto_key_id = google_kms_crypto_key.state[each.value.root].id
  role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
  member        = "serviceAccount:${google_service_account.tackler[each.key].email}"
}

# State bucket: each root's objects under its own prefix. -ro reads, -rw reads and writes
# (object user covers the lock file). The bucket-level clause allows listing, which IAM
# conditions can't narrow by prefix; object names are not secret. outputs/ carries values one
# root hands to the next (1-resman writes, 2-workloads reads).
locals {
  bucket_object = "projects/_/buckets/${var.state_bucket}/objects/"
  bucket_access = {
    for k, sa in local.service_accounts : k => {
      role = sa.mode == "ro" ? "roles/storage.objectViewer" : "roles/storage.objectUser"
      prefixes = concat(
        ["${sa.prefix}/"],
        sa.root == "resman" && sa.mode == "rw" ? ["outputs/"] : [],
      )
    }
  }
}

resource "google_storage_bucket_iam_member" "state" {
  for_each = local.bucket_access
  bucket   = google_storage_bucket.state.name
  role     = each.value.role
  member   = "serviceAccount:${google_service_account.tackler[each.key].email}"
  condition {
    title = "${local.service_accounts[each.key].prefix} only"
    expression = join(" || ", concat(
      ["resource.type == \"storage.googleapis.com/Bucket\""],
      [for p in each.value.prefixes : "resource.name.startsWith(\"${local.bucket_object}${p}\")"],
    ))
  }
}

# A root's first plan: OpenTofu's gcs backend writes an empty state, under a lock, when a root
# has none yet, even for a plan. So each -ro may create its root's state object (not replace it:
# that needs delete as well) and use its lock object, and nothing else under the prefix.
resource "google_storage_bucket_iam_member" "first_state" {
  for_each = merge([
    for k, sa in local.service_accounts : {
      "${k} state" = { sa = k, role = "roles/storage.objectCreator", title = "${sa.prefix} first state", object = "${sa.prefix}/default.tfstate" }
      "${k} lock"  = { sa = k, role = "roles/storage.objectUser", title = "${sa.prefix} lock", object = "${sa.prefix}/default.tflock" }
    } if sa.mode == "ro"
  ]...)
  bucket = google_storage_bucket.state.name
  role   = each.value.role
  member = "serviceAccount:${google_service_account.tackler[each.value.sa].email}"
  condition {
    title      = each.value.title
    expression = "resource.name == \"${local.bucket_object}${each.value.object}\""
  }
}

# Everyone after root 1 reads what it hands on.
resource "google_storage_bucket_iam_member" "outputs" {
  for_each = { for k, sa in local.service_accounts : k => sa if sa.root == "workloads" || (sa.root == "resman" && sa.mode == "ro") }
  bucket   = google_storage_bucket.state.name
  role     = "roles/storage.objectViewer"
  member   = "serviceAccount:${google_service_account.tackler[each.key].email}"
  condition {
    title      = "outputs only"
    expression = "resource.name.startsWith(\"${local.bucket_object}outputs/\")"
  }
}

# gandi-read to plan and apply (its drift check), gandi-write to apply only.
resource "google_secret_manager_secret_iam_member" "gandi" {
  for_each = {
    "gandi-read plan"   = { secret = "gandi-read", member = local.environment.plan }
    "gandi-read apply"  = { secret = "gandi-read", member = local.environment.apply }
    "gandi-write apply" = { secret = "gandi-write", member = local.environment.apply }
  }
  project   = var.seed_project
  secret_id = google_secret_manager_secret.gandi[each.value.secret].secret_id
  role      = "roles/secretmanager.secretAccessor"
  member    = each.value.member
}

# What each root's service accounts may do (config/gcp/org.yaml, roots). Roles for resman and
# workloads on their own folders are granted where those folders are made.
resource "google_project_iam_member" "seed" {
  for_each = merge([
    for sa, roles in local.org.roots.seed_project : { for r in roles : "${sa} ${r}" => { sa = sa, role = r } }
  ]...)
  project = var.seed_project
  role    = each.value.role
  member  = "serviceAccount:${local.sa_email[each.value.sa]}"
}

resource "google_organization_iam_member" "roots" {
  for_each = merge([
    for sa, roles in local.org.roots.organization : { for r in roles : "${sa} ${r}" => { sa = sa, role = r } }
  ]...)
  org_id = var.org_id
  role   = each.value.role
  member = "serviceAccount:${local.sa_email[each.value.sa]}"
}

resource "google_folder_iam_member" "units" {
  for_each = merge([
    for sa, roles in local.org.roots.units_folder : { for r in roles : "${sa} ${r}" => { sa = sa, role = r } }
  ]...)
  folder = "folders/${var.units_folder}"
  role   = each.value.role
  member = "serviceAccount:${local.sa_email[each.value.sa]}"
}

resource "google_billing_account_iam_member" "roots" {
  for_each = merge([
    for sa, roles in local.org.roots.billing_account : { for r in roles : "${sa} ${r}" => { sa = sa, role = r } }
  ]...)
  billing_account_id = var.billing_account
  role               = each.value.role
  member             = "serviceAccount:${local.sa_email[each.value.sa]}"
}
