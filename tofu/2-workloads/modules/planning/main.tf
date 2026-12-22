# planning: the organization's existing GitHub Projects, with the planning module's own
# credential. Keyed by Tackler's own name for the project, so a new title is an update. It never
# creates or deletes a project.

terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}
