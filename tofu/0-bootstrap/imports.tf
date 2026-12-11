# Adopt what cmd/gcp-bootstrap made by hand, and the org policies Google sets on a new
# organization. In the first plan of this root, these show as imports, and everything else as
# creates: the other keys and secrets, the other roots' service accounts and grants, t49-logs,
# the rest of the org policies. Bindings the script
# already made show as creates too (*_iam_member is additive; applying them changes nothing).
# The blocks stay: once imported they do nothing.

import {
  to = google_folder.foundation
  id = "folders/${var.foundation_folder}"
}

import {
  to = google_folder.units
  id = "folders/${var.units_folder}"
}

import {
  for_each = local.seed_apis
  to       = google_project_service.seed[each.key]
  id       = "${var.seed_project}/${each.key}"
}

import {
  to = google_iam_workload_identity_pool.github
  id = "projects/${var.seed_project}/locations/global/workloadIdentityPools/github"
}

import {
  to = google_iam_workload_identity_pool_provider.tackler
  id = "projects/${var.seed_project}/locations/global/workloadIdentityPools/github/providers/tackler"
}

import {
  to = google_kms_key_ring.tackler
  id = var.kms_key_ring
}

import {
  to = google_kms_crypto_key.state["bootstrap"]
  id = "${var.kms_key_ring}/cryptoKeys/${var.bootstrap_state_key}"
}

# project/bucket: from the bucket name alone the provider looks the project up through the
# Compute API, which the seed project doesn't enable, so the import gets no project and the
# plan would replace the bucket (blocked by prevent_destroy).
import {
  to = google_storage_bucket.state
  id = "${var.seed_project}/${var.state_bucket}"
}

import {
  for_each = toset(["bootstrap-ro", "bootstrap-rw"])
  to       = google_service_account.tackler[each.key]
  id       = "projects/${var.seed_project}/serviceAccounts/${local.sa_email[each.key]}"
}

import {
  for_each = toset(concat(local.org.policies.bootstrap, local.org.policies.google_defaults))
  to       = google_org_policy_policy.boolean[each.key]
  id       = "organizations/${var.org_id}/policies/${each.key}"
}

import {
  to = google_org_policy_policy.list["gcp.resourceLocations"]
  id = "organizations/${var.org_id}/policies/gcp.resourceLocations"
}
