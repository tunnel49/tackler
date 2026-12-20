# What stage 0 hands on (tofu/0-bootstrap/organization.tf: the units folder's ID and the unit
# folders' IDs), read from the state bucket. Stage 0 makes the unit folders; stage 1 passes their
# IDs on to the project factory until it reads them from stage 0 (tackler#175).
data "google_storage_bucket_object_content" "handed_on" {
  bucket = var.state_bucket
  name   = "outputs/0-bootstrap.json"
}

# The unit folders' IDs, handed on to stage 2 by the unit's name.
resource "google_storage_bucket_object" "outputs" {
  bucket       = var.state_bucket
  name         = "outputs/1-resman.json"
  content_type = "application/json"
  content      = jsonencode({ units = jsondecode(data.google_storage_bucket_object_content.handed_on.content).units })
}
