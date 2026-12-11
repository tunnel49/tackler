# Adopt things that already exist, so the first apply changes nothing (docs/design.md, Migration).
# One block per object; remove a block once the apply that used it has run.
#
# import {
#   to = module.labels.tackler_label.this["loom-e2e/loom:queued"]
#   id = "loom-e2e/loom:queued"
# }
#
# import {
#   to = module.dns.gandi_livedns_record.this["tunnel49.net/@/TXT"]
#   id = "tunnel49.net/@/TXT"
# }
