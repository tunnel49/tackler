## ADDED Requirements

### Requirement: Stage code grants access one member at a time
Every stage's code SHALL grant access only with resources that add one member to one role on
one object. It SHALL use no resource that sets an object's whole access policy, all members of
a role, a whole audit-log configuration or a whole access-control list. This can change only by
a change of its own that names the need.

#### Scenario: No stage uses an authoritative IAM or ACL resource
- **WHEN** the code under every `tofu/<n>-<name>/` directory, its modules included, is read
- **THEN** it declares no `google_*_iam_policy`, `google_*_iam_binding` or `google_*_iam_audit_config` resource, no `google_iam_policy` data source, and no `google_storage_bucket_acl`, `google_storage_object_acl` or `google_storage_default_object_acl` resource
- **AND** it declares at least one grant, each of type `google_*_iam_member`
