#!/usr/bin/env bash
# gcp-bootstrap — the hand-run start of trust in Google Cloud (docs/bootstrap.md, step 5).
#
# Creates only what root 0 (tofu/0-bootstrap) needs to run at all; root 0's first apply makes
# the rest (other keys, secrets, the other roots' service accounts, t49-logs, org policies) and
# imports what this script made (tofu/0-bootstrap/imports.tf). After that, changes go through
# Tackler; this script stays as the way to rebuild trust from scratch (Break-glass).
#
# Run in Cloud Shell as the organization admin (console.cloud.google.com → the >_ icon; works in
# a phone browser), with project t49-seed made by hand in folder `foundation` (step 4):
#   export PROJECT=<seed project id> ORG=<organization id> BILLING=<billing account id>
# then paste this whole file (or `bash gcp-bootstrap.sh`). The body runs in a subshell, so a
# failure stops the script without closing Cloud Shell. Safe to run again: what exists is left.
#
# Creates:
#   - APIs in the seed project
#   - Workload Identity pool `github` / provider `tackler`: GitHub OIDC tokens from
#     tunnel49/tackler on main only. Roles go to GitHub environments, never to a key.
#   - KMS key ring `tackler` (europe-north1) with root 0's state key, state-0-bootstrap
#   - state bucket <project>-tackler-state (versioned, no public access) and outputs/1-resman.json
#   - folder `units` (where every unit's folder goes; root 1 may act only inside it)
#   - root 0's service accounts tackler-bootstrap-ro / -rw: plan may act as -ro, apply as -rw;
#     their state key, their state prefix, and the roles root 0 needs (config/org.yaml, roots)
#   - org policies, last: no service-account keys; resources only in EU locations
# Prints the repository variables to set in GitHub.
(
set -euo pipefail

: "${PROJECT:?export PROJECT=<seed project id>}"
: "${ORG:?export ORG=<organization id> (IAM & Admin → Settings, or: gcloud organizations list)}"
: "${BILLING:?export BILLING=<billing account id> (Billing → Account management, or: gcloud billing accounts list)}"
REPO="${REPO:-tunnel49/tackler}"
LOC=europe-north1
RING=tackler
BUCKET="${BUCKET:-$PROJECT-tackler-state}"

gcloud config set project "$PROJECT" >/dev/null
NUM=$(gcloud projects describe "$PROJECT" --format='value(projectNumber)')
POOL="projects/$NUM/locations/global/workloadIdentityPools/github"
env_principal() { echo "principalSet://iam.googleapis.com/$POOL/attribute.environment/$1"; }
sa() { echo "tackler-bootstrap-$1@$PROJECT.iam.gserviceaccount.com"; }
exists() { "$@" >/dev/null 2>&1; }
quiet() { "$@" >/dev/null; }

echo "== APIs"
gcloud services enable cloudkms.googleapis.com iam.googleapis.com iamcredentials.googleapis.com \
  sts.googleapis.com secretmanager.googleapis.com cloudresourcemanager.googleapis.com \
  cloudbilling.googleapis.com orgpolicy.googleapis.com serviceusage.googleapis.com \
  storage.googleapis.com logging.googleapis.com essentialcontacts.googleapis.com

echo "== Workload Identity: pool github, provider tackler (only $REPO, only main)"
exists gcloud iam workload-identity-pools describe github --location=global ||
  gcloud iam workload-identity-pools create github --location=global --display-name="GitHub Actions"
exists gcloud iam workload-identity-pools providers describe tackler --location=global --workload-identity-pool=github ||
  gcloud iam workload-identity-pools providers create-oidc tackler \
    --location=global --workload-identity-pool=github --display-name="tackler" \
    --issuer-uri="https://token.actions.githubusercontent.com" \
    --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.environment=assertion.environment,attribute.ref=assertion.ref" \
    --attribute-condition="assertion.repository == '$REPO' && assertion.ref == 'refs/heads/main'"

echo "== KMS key ring $RING ($LOC), key state-0-bootstrap"
exists gcloud kms keyrings describe "$RING" --location="$LOC" ||
  gcloud kms keyrings create "$RING" --location="$LOC"
exists gcloud kms keys describe state-0-bootstrap --keyring="$RING" --location="$LOC" ||
  gcloud kms keys create state-0-bootstrap --keyring="$RING" --location="$LOC" --purpose=encryption --protection-level=software

echo "== State bucket gs://$BUCKET ($LOC)"
exists gcloud storage buckets describe "gs://$BUCKET" ||
  gcloud storage buckets create "gs://$BUCKET" --location="$LOC" \
    --uniform-bucket-level-access --public-access-prevention
quiet gcloud storage buckets update "gs://$BUCKET" --versioning
# Root 2 reads unit folders from here; root 1 rewrites it on its first apply.
exists gcloud storage objects describe "gs://$BUCKET/outputs/1-resman.json" ||
  echo '{"units":{}}' | gcloud storage cp - "gs://$BUCKET/outputs/1-resman.json" --content-type=application/json

echo "== Folder units"
UNITS=$(gcloud resource-manager folders list --organization="$ORG" --filter='displayName=units' --format='value(name)' | head -n1)
[ -n "$UNITS" ] || UNITS=$(gcloud resource-manager folders create --display-name=units --organization="$ORG" --format='value(name)')
UNITS="${UNITS#folders/}"
FOUNDATION=$(gcloud resource-manager folders list --organization="$ORG" --filter='displayName=foundation' --format='value(name)' | head -n1)
FOUNDATION="${FOUNDATION#folders/}"
[ -n "$FOUNDATION" ] || { echo "No folder foundation: make it first (docs/bootstrap.md, step 4)."; exit 1; }

echo "== Root 0's service accounts (no keys)"
for mode in ro rw; do
  exists gcloud iam service-accounts describe "$(sa "$mode")" ||
    gcloud iam service-accounts create "tackler-bootstrap-$mode" --display-name="Tackler bootstrap ($mode)"
done
quiet gcloud iam service-accounts add-iam-policy-binding "$(sa ro)" --member="$(env_principal plan)" --role=roles/iam.serviceAccountTokenCreator
quiet gcloud iam service-accounts add-iam-policy-binding "$(sa rw)" --member="$(env_principal apply)" --role=roles/iam.serviceAccountTokenCreator
echo "  plan may act as tackler-bootstrap-ro, apply as tackler-bootstrap-rw"

for mode in ro rw; do
  quiet gcloud kms keys add-iam-policy-binding state-0-bootstrap --keyring="$RING" --location="$LOC" \
    --member="serviceAccount:$(sa "$mode")" --role=roles/cloudkms.cryptoKeyEncrypterDecrypter
done
cond="resource.type == \"storage.googleapis.com/Bucket\" || resource.name.startsWith(\"projects/_/buckets/$BUCKET/objects/0-bootstrap/\")"
quiet gcloud storage buckets add-iam-policy-binding "gs://$BUCKET" --member="serviceAccount:$(sa ro)" \
  --role=roles/storage.objectViewer --condition="title=0-bootstrap only,expression=$cond"
quiet gcloud storage buckets add-iam-policy-binding "gs://$BUCKET" --member="serviceAccount:$(sa rw)" \
  --role=roles/storage.objectUser --condition="title=0-bootstrap only,expression=$cond"
echo "  their state: key state-0-bootstrap, prefix 0-bootstrap/"

# The same roles as config/org.yaml → roots, for root 0 only. Root 0 grants the others.
grant_project() { quiet gcloud projects add-iam-policy-binding "$PROJECT" --member="serviceAccount:$(sa "$1")" --role="$2" --condition=None; echo "  bootstrap-$1: $2 on $PROJECT"; }
grant_org() { quiet gcloud organizations add-iam-policy-binding "$ORG" --member="serviceAccount:$(sa "$1")" --role="$2" --condition=None; echo "  bootstrap-$1: $2 on the organization"; }
grant_billing() { quiet gcloud billing accounts add-iam-policy-binding "$BILLING" --member="serviceAccount:$(sa "$1")" --role="$2"; echo "  bootstrap-$1: $2 on the billing account"; }
for r in roles/viewer roles/cloudkms.viewer roles/iam.workloadIdentityPoolViewer roles/secretmanager.viewer roles/iam.securityReviewer; do grant_project ro "$r"; done
for r in roles/cloudkms.admin roles/iam.workloadIdentityPoolAdmin roles/iam.serviceAccountAdmin roles/secretmanager.admin roles/iam.roleAdmin roles/storage.admin roles/serviceusage.serviceUsageAdmin; do grant_project rw "$r"; done
for r in roles/browser roles/iam.securityReviewer roles/orgpolicy.policyViewer roles/logging.viewer roles/essentialcontacts.viewer roles/bigquery.metadataViewer; do grant_org ro "$r"; done
for r in roles/resourcemanager.organizationAdmin roles/resourcemanager.folderAdmin roles/resourcemanager.projectCreator roles/orgpolicy.policyAdmin roles/logging.admin roles/essentialcontacts.admin roles/bigquery.admin roles/serviceusage.serviceUsageAdmin; do grant_org rw "$r"; done
grant_billing ro roles/billing.viewer
grant_billing rw roles/billing.admin

echo "== Org policies (last, so nothing above is blocked by them)"
me=$(gcloud config get-value account)
quiet gcloud organizations add-iam-policy-binding "$ORG" --member="user:$me" --role=roles/orgpolicy.policyAdmin --condition=None
cat > /tmp/no-sa-keys.yaml <<POL
name: organizations/$ORG/policies/iam.disableServiceAccountKeyCreation
spec:
  rules:
    - enforce: true
POL
cat > /tmp/eu-only.yaml <<POL
name: organizations/$ORG/policies/gcp.resourceLocations
spec:
  rules:
    - values:
        allowedValues:
          - in:eu-locations
POL
gcloud org-policies set-policy /tmp/no-sa-keys.yaml >/dev/null && echo "  no service-account keys"
gcloud org-policies set-policy /tmp/eu-only.yaml >/dev/null && echo "  resources only in EU locations"

cat <<VARS

Done. In GitHub: tunnel49/tackler → Settings → Secrets and variables → Actions → Variables →
New repository variable, once for each line (none is secret):

  GCP_WIF_PROVIDER        $POOL/providers/tackler
  GCP_KMS_KEYRING         projects/$PROJECT/locations/$LOC/keyRings/$RING
  GCP_SEED_PROJECT        $PROJECT
  GCP_STATE_BUCKET        $BUCKET
  GCP_ORG_ID              $ORG
  GCP_BILLING_ACCOUNT     $BILLING
  GCP_FOUNDATION_FOLDER   $FOUNDATION
  GCP_UNITS_FOLDER        $UNITS

Then run Setup · Plan and apply: root 0 creates the rest (docs/bootstrap.md, step 7).
VARS
)
