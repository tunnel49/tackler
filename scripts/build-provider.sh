#!/usr/bin/env bash
# build-provider — build provider/ into a filesystem mirror and point OpenTofu at it.
# No registry for ours: OpenTofu installs tunnel49.local/tunnel49/tackler only from this mirror.
# Providers for other systems (Gandi) come from the OpenTofu registry.
#
# Packed layout (a zip), so `tofu init` copies the binary into tofu/2-workloads/.terraform rather than
# linking to the mirror: Plan hands that directory to Apply, which then runs the same binary.
# Writes TF_CLI_CONFIG_FILE to $GITHUB_ENV when run in Actions; locally, export it yourself.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
version="$(sed -n 's/^var version = "\(.*\)"/\1/p' "$root/provider/main.go")"
os="$(go env GOOS)"; arch="$(go env GOARCH)"
tmp="${RUNNER_TEMP:-${TMPDIR:-/tmp}}/tackler-provider"
mirror="$tmp/mirror/tunnel49.local/tunnel49/tackler"
rm -rf "$tmp"; mkdir -p "$mirror" "$tmp/bin"

bin="terraform-provider-tackler_v${version}"
( cd "$root/provider" && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$tmp/bin/$bin" . )
( cd "$tmp/bin" && zip -q -X "$mirror/terraform-provider-tackler_${version}_${os}_${arch}.zip" "$bin" )

cat > "$tmp/tofurc" <<RC
provider_installation {
  filesystem_mirror {
    path    = "$tmp/mirror"
    include = ["tunnel49.local/*/*"]
  }
  # Providers for systems other than GitHub (Gandi, Google) come from the registry,
  # pinned by each root's .terraform.lock.hcl. Ours never does.
  direct {
    exclude = ["tunnel49.local/*/*"]
  }
}
RC

echo "Built tackler provider $version for ${os}_${arch}"
if [ -n "${GITHUB_ENV:-}" ]; then
  echo "TF_CLI_CONFIG_FILE=$tmp/tofurc" >> "$GITHUB_ENV"
else
  echo "export TF_CLI_CONFIG_FILE=$tmp/tofurc"
fi
