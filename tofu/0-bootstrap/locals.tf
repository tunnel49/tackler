locals {
  # What to grant beyond each stage's state (config/gcp/org.yaml): read from the repository,
  # not from Google Cloud.
  org = yamldecode(file("${path.module}/../../config/gcp/org.yaml"))
}
