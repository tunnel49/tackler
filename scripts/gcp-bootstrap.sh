#!/usr/bin/env bash
# gcp-bootstrap — the hand-run root of trust in Google Cloud (docs/bootstrap.md, step 5).
#
# Layout (design.md, Google Cloud): organization tunnel49.net → folder `foundation` (org-wide,
# shared: project t49-seed, this script's target) and one folder per unit (`weave` first, made
# by Tackler), each unit isolated from the others.
#
# Run in Cloud Shell as the organization admin (console.cloud.google.com → the >_ icon; works in
# a phone browser), in project t49-seed, made by hand in folder `foundation` in step 4:
#   export PROJECT=<seed project id> ORG=<organization id> BILLING=<billing account id>
# then paste this whole file (or `bash gcp-bootstrap.sh`). The body runs in a subshell, so a
# failure stops the script without closing Cloud Shell. Safe to run again: what exists is left.
#
# Everything here is adopted by Tackler's seed root afterwards (import blocks; the first seed
# plan must show only imports). Changes after that go through Tackler, not through this script,
# which stays as the way to rebuild trust from scratch (docs/bootstrap.md, Break-glass).
#
# Creates:
#   - APIs in the seed project
#   - Workload Identity pool `github` / provider `tackler`: GitHub OIDC tokens from
#     tunnel49/tackler on main only. Roles go to GitHub environments, never to a key.
#   - KMS key ring `tackler` in europe-north1: import-only signing keys readonly, repos, labels,
#     planning (GitHub App keys) and the symmetric key `state`
#   - Cloud Storage bucket <project>-tackler-state (europe-north1, versioned, no public access)
#     for OpenTofu's state, which is encrypted with KMS key `state` before it gets there
#   - Secret Manager secrets gandi-read and gandi-write (europe-north1), empty: you add the Gandi
#     tokens as their first versions in the Console
#   - service accounts for Tackler's Google modules, a read-only (-ro) and a read-write (-rw) one
#     each (seed, gcp-org), with no keys. Units (weave first) get theirs from Tackler when
#     gcp-org creates their folder, scoped to that folder only
#   - who may use what:
#       environment plan        sign with readonly; state key; read the state; read gandi-read; impersonate every -ro
#       environment apply       sign with the module keys; state key; read and write the state; read gandi-write;
#                               impersonate every -rw
#       environment app-import  import App keys (role tacklerKeyImporter), nothing else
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
APP_KEYS=(readonly repos labels planning)
GCP_MODULES=(seed gcp-org)

gcloud config set project "$PROJECT" >/dev/null
NUM=$(gcloud projects describe "$PROJECT" --format='value(projectNumber)')
POOL="projects/$NUM/locations/global/workloadIdentityPools/github"
env_principal() { echo "principalSet://iam.googleapis.com/$POOL/attribute.environment/$1"; }
sa() { echo "tackler-$1@$PROJECT.iam.gserviceaccount.com"; }
exists() { "$@" >/dev/null 2>&1; }
quiet() { "$@" >/dev/null; }

echo "== APIs"
gcloud services enable cloudkms.googleapis.com iam.googleapis.com iamcredentials.googleapis.com \
  sts.googleapis.com secretmanager.googleapis.com cloudresourcemanager.googleapis.com \
  cloudbilling.googleapis.com orgpolicy.googleapis.com serviceusage.googleapis.com storage.googleapis.com

echo "== Workload Identity: pool github, provider tackler (only $REPO, only main)"
exists gcloud iam workload-identity-pools describe github --location=global ||
  gcloud iam workload-identity-pools create github --location=global --display-name="GitHub Actions"
exists gcloud iam workload-identity-pools providers describe tackler --location=global --workload-identity-pool=github ||
  gcloud iam workload-identity-pools providers create-oidc tackler \
    --location=global --workload-identity-pool=github --display-name="tackler" \
    --issuer-uri="https://token.actions.githubusercontent.com" \
    --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.environment=assertion.environment,attribute.ref=assertion.ref" \
    --attribute-condition="assertion.repository == '$REPO' && assertion.ref == 'refs/heads/main'"

echo "== KMS key ring $RING ($LOC)"
exists gcloud kms keyrings describe "$RING" --location="$LOC" ||
  gcloud kms keyrings create "$RING" --location="$LOC"
for k in "${APP_KEYS[@]}"; do
  exists gcloud kms keys describe "$k" --keyring="$RING" --location="$LOC" ||
    gcloud kms keys create "$k" --keyring="$RING" --location="$LOC" \
      --purpose=asymmetric-signing --default-algorithm=rsa-sign-pkcs1-2048-sha256 \
      --protection-level=software --import-only --skip-initial-version-creation
done
exists gcloud kms keys describe state --keyring="$RING" --location="$LOC" ||
  gcloud kms keys create state --keyring="$RING" --location="$LOC" --purpose=encryption --protection-level=software

echo "== State bucket gs://$BUCKET ($LOC)"
exists gcloud storage buckets describe "gs://$BUCKET" ||
  gcloud storage buckets create "gs://$BUCKET" --location="$LOC" \
    --uniform-bucket-level-access --public-access-prevention
# Every state write keeps the previous version: rolling back is restoring an older generation.
quiet gcloud storage buckets update "gs://$BUCKET" --versioning

echo "== Secret Manager: gandi-read, gandi-write (no value yet)"
for s in gandi-read gandi-write; do
  exists gcloud secrets describe "$s" ||
    gcloud secrets create "$s" --replication-policy=user-managed --locations="$LOC"
done

echo "== Service accounts for Tackler's Google modules (no keys)"
for m in "${GCP_MODULES[@]}"; do
  for mode in ro rw; do
    exists gcloud iam service-accounts describe "$(sa "$m-$mode")" ||
      gcloud iam service-accounts create "tackler-$m-$mode" --display-name="Tackler $m ($mode)"
  done
done

echo "== Who may use what"
bind_key() {  # bind_key <key> <environment> <role>
  quiet gcloud kms keys add-iam-policy-binding "$1" --keyring="$RING" --location="$LOC" \
    --member="$(env_principal "$2")" --role="$3"
  echo "  $2: $3 on key $1"
}
bind_key readonly plan roles/cloudkms.signer
for k in repos labels planning; do bind_key "$k" apply roles/cloudkms.signer; done
bind_key state plan roles/cloudkms.cryptoKeyEncrypterDecrypter
bind_key state apply roles/cloudkms.cryptoKeyEncrypterDecrypter

# objectUser, not objectAdmin: read, write and delete objects (state and its lock), no IAM.
quiet gcloud storage buckets add-iam-policy-binding "gs://$BUCKET" --member="$(env_principal plan)" --role=roles/storage.objectViewer
quiet gcloud storage buckets add-iam-policy-binding "gs://$BUCKET" --member="$(env_principal apply)" --role=roles/storage.objectUser
echo "  plan: read the state; apply: read and write the state"

quiet gcloud secrets add-iam-policy-binding gandi-read --member="$(env_principal plan)" --role=roles/secretmanager.secretAccessor
quiet gcloud secrets add-iam-policy-binding gandi-write --member="$(env_principal apply)" --role=roles/secretmanager.secretAccessor
echo "  plan: read gandi-read; apply: read gandi-write"

for m in "${GCP_MODULES[@]}"; do
  quiet gcloud iam service-accounts add-iam-policy-binding "$(sa "$m-ro")" \
    --member="$(env_principal plan)" --role=roles/iam.serviceAccountTokenCreator
  quiet gcloud iam service-accounts add-iam-policy-binding "$(sa "$m-rw")" \
    --member="$(env_principal apply)" --role=roles/iam.serviceAccountTokenCreator
done
echo "  plan: impersonate tackler-*-ro; apply: impersonate tackler-*-rw"

exists gcloud iam roles describe tacklerKeyImporter --project="$PROJECT" ||
  gcloud iam roles create tacklerKeyImporter --project="$PROJECT" \
    --title="tackler key importer" \
    --description="Import a GitHub App key into an import-only KMS key; cannot sign, decrypt or destroy" \
    --permissions=cloudkms.importJobs.create,cloudkms.importJobs.get,cloudkms.importJobs.useToImport,cloudkms.cryptoKeys.get,cloudkms.cryptoKeyVersions.create,cloudkms.cryptoKeyVersions.get,cloudkms.cryptoKeyVersions.list
quiet gcloud kms keyrings add-iam-policy-binding "$RING" --location="$LOC" \
  --member="$(env_principal app-import)" --role="projects/$PROJECT/roles/tacklerKeyImporter"
echo "  app-import: tacklerKeyImporter on key ring $RING"

echo "== What each module's service accounts may do"
grant_project() { quiet gcloud projects add-iam-policy-binding "$PROJECT" --member="serviceAccount:$(sa "$1")" --role="$2" --condition=None; echo "  $1: $2 on $PROJECT"; }
grant_org() { quiet gcloud organizations add-iam-policy-binding "$ORG" --member="serviceAccount:$(sa "$1")" --role="$2" --condition=None; echo "  $1: $2 on the organization"; }
grant_billing() { quiet gcloud billing accounts add-iam-policy-binding "$BILLING" --member="serviceAccount:$(sa "$1")" --role="$2"; echo "  $1: $2 on the billing account"; }

grant_project seed-ro roles/viewer
grant_project seed-ro roles/cloudkms.viewer
grant_project seed-ro roles/iam.workloadIdentityPoolViewer
grant_project seed-ro roles/secretmanager.viewer
grant_project seed-rw roles/cloudkms.admin
grant_project seed-rw roles/iam.workloadIdentityPoolAdmin
grant_project seed-rw roles/iam.serviceAccountAdmin
grant_project seed-rw roles/secretmanager.admin
grant_project seed-rw roles/iam.roleAdmin
grant_project seed-rw roles/storage.admin

grant_org gcp-org-ro roles/browser
grant_org gcp-org-ro roles/orgpolicy.policyViewer
grant_org gcp-org-rw roles/resourcemanager.folderAdmin
grant_org gcp-org-rw roles/orgpolicy.policyAdmin
grant_billing gcp-org-ro roles/billing.viewer
# gcp-org creates each unit's folder and its service accounts' grants on that folder (project
# creation, billing links), so it needs to grant roles on folders and use the billing account.
grant_billing gcp-org-rw roles/billing.admin

echo "== Org policies (last, so nothing above is blocked by them)"
me=$(gcloud config get-value account)
quiet gcloud organizations add-iam-policy-binding "$ORG" --member="user:$me" --role=roles/orgpolicy.policyAdmin --condition=None
cat > /tmp/no-sa-keys.yaml <<EOF
name: organizations/$ORG/policies/iam.disableServiceAccountKeyCreation
spec:
  rules:
    - enforce: true
EOF
cat > /tmp/eu-only.yaml <<EOF
name: organizations/$ORG/policies/gcp.resourceLocations
spec:
  rules:
    - values:
        allowedValues:
          - in:eu-locations
EOF
gcloud org-policies set-policy /tmp/no-sa-keys.yaml >/dev/null && echo "  no service-account keys"
gcloud org-policies set-policy /tmp/eu-only.yaml >/dev/null && echo "  resources only in EU locations"

cat <<EOF

Done. In GitHub: tunnel49/tackler → Settings → Secrets and variables → Actions → Variables →
New repository variable, four times (none is secret):

  GCP_WIF_PROVIDER   $POOL/providers/tackler
  GCP_KMS_KEYRING    projects/$PROJECT/locations/$LOC/keyRings/$RING
  GCP_SEED_PROJECT   $PROJECT
  GCP_STATE_BUCKET   $BUCKET

Then add the Gandi tokens: Console → Security → Secret Manager → gandi-read and gandi-write →
New version (docs/bootstrap.md, step 7).
EOF
)
