# The configuration can't widen a read-only identity (docs/design.md, Access): every identity
# named under iam_by_principals in config/gcp/org-setup/ must be one of the three read-write
# identities. Nor can it give a person a role: every other entry is a group (group:<address>),
# and only on the organization and the billing account. Nor can it hold an address: the only
# contact is $email_addresses:alerts. Nor can it hold an org policy rule stage 0 would leave out,
# or a file that isn't a YAML mapping (read as empty, it would plan its grants or policies away).
# A failed precondition fails the whole plan, so nothing is planned. The built-in provider makes
# no remote call.

locals {
  dataset_name          = "config/gcp/org-setup"
  read_write_identities = [for k, sa in local.service_accounts : k if sa.mode == "rw"]
  read_only_identities  = [for k, sa in local.service_accounts : k if sa.mode == "ro"]
  configured_entries = flatten([
    for scope, identities in local.org.stages : [
      for identity, _ in identities : { scope = scope, identity = identity }
    ]
  ])
  tackler_accounts = [for e in local.identity_entries : e if startswith(e.account, "tackler-")]
  read_only_entries = [
    for e in local.tackler_accounts : e if contains(local.read_only_identities, e.identity)
  ]
  unknown_entries = [
    for e in local.identity_entries : e
    if !startswith(e.account, "tackler-") || !contains(concat(local.read_write_identities, local.read_only_identities), e.identity)
  ]
  # Any other principal is a group's, and only on the organization and the billing account.
  other_principals = [for p in local.principals : p if p.group == null && p.account == null]
  misplaced_groups = [
    for p in local.principals : p if p.group != null && !contains(["organization", "billing_account"], p.scope)
  ]
  # An org policy rule Tackler doesn't apply (FAST's deny, allow all, condition, parameters,
  # several rules, enforce: false) would be left out silently.
  other_rules = [for e in local.policy_entries : e if !e.enforce && e.allow == null]
  # A constraint is one policy: listed in two files, one would hide the other.
  constraint_files     = { for e in local.policy_entries : e.constraint => e.file... }
  repeated_constraints = { for c, files in local.constraint_files : c => files if length(files) > 1 }
  # The folder units is stage 0's, named units: its file can't rename it.
  units_folder_file = "folders/units/.config.yaml"
  units_folder_name = contains(keys(local.dataset), local.units_folder_file) ? try(tostring(local.dataset[local.units_folder_file].name), "nothing") : "units"
  # The files stage 0 reads and the keys it applies in each (a.b: the key b under a); FAST has
  # many more, which would show a configuration that isn't in force.
  applied_keys = {
    "defaults.yaml"                 = ["tackler", "tackler.approver_github_id"]
    "organization/.config.yaml"     = ["contacts", "iam_by_principals"]
    "billing-accounts/default.yaml" = ["iam_by_principals"]
    "folders/units/.config.yaml"    = ["name", "iam_by_principals"]
    "projects/core/iac-0.yaml"      = ["iam_by_principals"]
    "projects/core/log-0.yaml"      = ["descriptive_name", "log_buckets", "log_buckets.audit-logs", "log_buckets.audit-logs.retention"]
  }
  unread_files = [
    for f in keys(local.dataset) : f
    if !contains(keys(local.applied_keys), f) && !contains(local.policy_files, f)
  ]
  # config/gcp/ holds the two datasets and nothing else (such as the files they replaced).
  gcp_files = [
    for f in fileset("${path.module}/../../config/gcp", "**") : f
    if !startswith(f, "org-setup/") && !startswith(f, "project-factory/")
  ]
  key_paths = {
    for f in keys(local.applied_keys) : f => concat(
      try(keys(local.dataset[f]), []),
      [for k in try(keys(local.dataset[f].tackler), []) : "tackler.${k}"],
      [for k in try(keys(local.dataset[f].log_buckets), []) : "log_buckets.${k}"],
      [for k in try(keys(local.dataset[f].log_buckets["audit-logs"]), []) : "log_buckets.audit-logs.${k}"],
    )
  }
  unapplied_keys = flatten([
    for f, paths in local.key_paths : [for p in paths : { file = f, key = p } if !contains(local.applied_keys[f], p)]
  ])
  # The only contact is $email_addresses:alerts, which stands for the address the stage is given.
  other_contacts = [for c, _ in local.org.contacts : c if c != "alerts"]
}

resource "terraform_data" "config" {
  input = local.configured_entries

  lifecycle {
    precondition {
      condition     = length(local.read_only_entries) == 0
      error_message = join("\n", [for e in local.read_only_entries : "${local.dataset_name}/${e.file} gives ${e.account} a role: read-only identities get no role beyond their own state"])
    }
    precondition {
      condition     = length(local.unknown_entries) == 0
      error_message = join("\n", [for e in local.unknown_entries : "${local.dataset_name}/${e.file} names ${e.account} under iam_by_principals: not an identity of Tackler"])
    }
    precondition {
      condition     = length(local.other_principals) == 0
      error_message = join("\n", [for p in local.other_principals : "${local.dataset_name}/${p.file} names ${p.principal} under iam_by_principals: roles go to a group (group:<address>) or to one of Tackler's read-write identities"])
    }
    precondition {
      condition     = length(local.misplaced_groups) == 0
      error_message = join("\n", [for p in local.misplaced_groups : "${local.dataset_name}/${p.file} names ${p.principal}: groups get roles only on the organization and the billing account"])
    }
    precondition {
      condition     = length(local.other_rules) == 0
      error_message = join("\n", [for e in local.other_rules : "${local.dataset_name}/${e.file}: ${e.constraint} is not one rule `enforce: true` or `allow: { values: [...] }`, the only rules stage 0 applies"])
    }
    precondition {
      condition     = length(local.repeated_constraints) == 0
      error_message = join("\n", [for c, files in local.repeated_constraints : "${c} is in more than one file: ${join(", ", [for f in files : "${local.dataset_name}/${f}"])}"])
    }
    precondition {
      condition     = local.units_folder_name == "units"
      error_message = "${local.dataset_name}/${local.units_folder_file} names the folder ${local.units_folder_name}: the folder is units, made by stage 0"
    }
    precondition {
      condition     = length(local.gcp_files) == 0
      error_message = join("\n", [for f in local.gcp_files : "config/gcp/${f}: config/gcp/ holds only the datasets org-setup/ and project-factory/"])
    }
    precondition {
      condition     = length(local.not_mappings) == 0
      error_message = join("\n", [for f in local.not_mappings : "${local.dataset_name}/${f}: not a YAML mapping (FAST's dataset files are mappings), so stage 0 can't read it"])
    }
    precondition {
      condition     = length(local.unread_files) == 0
      error_message = join("\n", [for f in local.unread_files : "${local.dataset_name}/${f}: a file stage 0 doesn't read"])
    }
    precondition {
      condition     = length(local.unapplied_keys) == 0
      error_message = join("\n", [for e in local.unapplied_keys : "${local.dataset_name}/${e.file} holds ${e.key}: a key stage 0 doesn't apply"])
    }
    precondition {
      condition     = length(local.other_contacts) == 0
      error_message = join("\n", [for c in local.other_contacts : "${local.dataset_name}/organization/.config.yaml names ${c} under contacts: the only contact is $email_addresses:alerts, the address the stage is given"])
    }
  }
}
