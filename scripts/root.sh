#!/usr/bin/env bash
# root — plan or apply one OpenTofu root as that root's own Google identity.
#
#   scripts/root.sh plan  <root>   e.g. 0-bootstrap: init, plan -out, outputs for the workflow
#   scripts/root.sh apply <root>   refuse if the state changed since plan, then apply the saved plan
#
# Called by .github/workflows/apply.yaml after google-github-actions/auth, so gcloud acts as the
# job's GitHub environment (plan or apply). Per root it:
#   - mints a one-hour access token for tackler-<name>-ro (plan) or -rw (apply) and hands it to
#     OpenTofu as GOOGLE_OAUTH_ACCESS_TOKEN: the gcs backend, the gcp_kms key provider and the
#     google provider all use it, so a root touches only what its service account may
#   - sets TF_ENCRYPTION with that root's own KMS key, state-<root>
# Needs: STATE_BUCKET, KEYS (…/keyRings/tackler/cryptoKeys), SEED_PROJECT.
set -euo pipefail

mode="${1:?plan or apply}"; root="${2:?root, e.g. 0-bootstrap}"
case "$root" in
  0-bootstrap) name=bootstrap ;;
  1-resman)    name=resman ;;
  2-workloads) name=workloads ;;
  *) echo "::error::Unknown root $root"; exit 1 ;;
esac
case "$mode" in
  plan)  sa_mode=ro ;;
  apply) sa_mode=rw ;;
  *) echo "::error::Mode is plan or apply"; exit 1 ;;
esac
: "${STATE_BUCKET:?}" "${KEYS:?}" "${SEED_PROJECT:?}"
[[ "$KEYS" =~ ^projects/[a-z0-9-]+/locations/[a-z0-9-]+/keyRings/[A-Za-z0-9_-]+/cryptoKeys$ ]] || {
  echo "::error title=root::Not a KMS key ring path: '$KEYS'. Set GCP_KMS_KEYRING (docs/bootstrap.md)."; exit 1; }

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo/tofu/$root"
out="${GITHUB_OUTPUT:-/dev/null}"
state_object="gs://$STATE_BUCKET/$root/default.tfstate"

sa="tackler-$name-$sa_mode@$SEED_PROJECT.iam.gserviceaccount.com"
GOOGLE_OAUTH_ACCESS_TOKEN="$(gcloud auth print-access-token --impersonate-service-account="$sa" 2>/dev/null)" || {
  echo "::error title=$root::Could not act as $sa. Check the bindings made by root 0 (scripts/gcp-bootstrap.sh)."; exit 1; }
echo "::add-mask::$GOOGLE_OAUTH_ACCESS_TOKEN"
export GOOGLE_OAUTH_ACCESS_TOKEN

TF_ENCRYPTION="$(cat <<HCL
key_provider "gcp_kms" "main" {
  kms_encryption_key = "$KEYS/state-$root"
  key_length         = 32
}
method "aes_gcm" "main" {
  keys = key_provider.gcp_kms.main
}
state {
  method = method.aes_gcm.main
}
plan {
  method = method.aes_gcm.main
}
HCL
)"
export TF_ENCRYPTION

# The generation of the state object, "none" before the first apply. Read as the root's own
# service account, the only identity besides root 0 that may.
generation() {
  CLOUDSDK_AUTH_ACCESS_TOKEN="$GOOGLE_OAUTH_ACCESS_TOKEN" gcloud storage objects describe "$state_object" \
    --format='value(generation)' 2>/dev/null || true
}

if [ "$mode" = plan ]; then
  tofu init -input=false -backend-config="bucket=$STATE_BUCKET"
  gen="$(generation)"
  rc=0
  # No lock: plan may only read. The workflow's concurrency group keeps runs apart; apply locks.
  tofu plan -input=false -lock=false -detailed-exitcode -out=plan.tfplan || rc=$?
  case "$rc" in
    0) changes=false; rm -f plan.tfplan ;;
    2) changes=true ;;
    *) echo "::error title=$root: plan failed::See this step's log."; exit "$rc" ;;
  esac
  modules='[]'
  if [ "$changes" = true ]; then
    modules=$(tofu show -json plan.tfplan | jq -c '
      [.resource_changes[]?
       | select(.change.actions != ["no-op"] and .change.actions != ["read"])
       | (.module_address // "") | select(startswith("module."))
       | ltrimstr("module.") | split(".")[0] | split("[")[0]] | unique')
  fi
  {
    echo "changes=$changes"
    echo "generation=${gen:-none}"
    echo "modules=$modules"
  } >> "$out"
  {
    echo "## Root $root"
    echo
    if [ "$changes" = true ]; then
      echo '```'
      tofu show -no-color plan.tfplan | head -c 300000
      echo '```'
    else
      echo "No changes."
    fi
    echo
  } >> "${GITHUB_STEP_SUMMARY:-/dev/null}"
else
  : "${PLANNED_GENERATION:?}"
  now="$(generation)"
  [ "${now:-none}" = "$PLANNED_GENERATION" ] || {
    echo "::error title=$root: state changed::The state is at generation ${now:-none}, the plan was made at $PLANNED_GENERATION. Run the workflow again."
    exit 1; }
  chmod -R u+x .terraform/providers
  # Takes the lock in the bucket and writes the state there, after a failed apply too.
  tofu apply -input=false plan.tfplan
fi
