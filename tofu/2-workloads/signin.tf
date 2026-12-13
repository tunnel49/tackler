# The sign-in service (openspec/specs/signin-service): Cloud Run in the seed project, from the
# image Apply pushes to stage 0's repository, run as stage 0's account tackler-web. Stage 0's
# objects are named from their fixed names and the inputs; nothing is handed on for them.
locals {
  signin_repository = "${var.location}-docker.pkg.dev/${var.seed_project}/tackler"
  signin_account    = "tackler-web@${var.seed_project}.iam.gserviceaccount.com"
}

resource "google_cloud_run_v2_service" "tackler" {
  project  = var.seed_project
  location = var.location
  name     = "tackler"

  template {
    service_account = local.signin_account
    containers {
      image = "${local.signin_repository}/signin@${var.signin_image}"
    }
  }
}
