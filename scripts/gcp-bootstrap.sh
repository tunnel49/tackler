#!/usr/bin/env bash
# gcp-bootstrap — one-time setup of tackler's Google Cloud project (docs/setup.md, step 2).
#
# Run it in Cloud Shell (console.cloud.google.com → the >_ icon; works in a phone browser):
# `export PROJECT=<project id>`, then paste this whole file (or `bash gcp-bootstrap.sh`).
# The body runs in a subshell, so a failure stops the script without closing Cloud Shell.
# Safe to run again: everything that exists is left as it is.
#
# Creates, in project $PROJECT:
#   - the APIs it needs (KMS, IAM, IAM Credentials, STS)
#   - Workload Identity pool `github`, provider `tackler`: trusts GitHub's OIDC tokens, but only
#     from tunnel49/tackler on main. No service account and no key: roles go straight to the
#     GitHub environments (principalSet …/attribute.environment/<env>).
#   - key ring `tackler` (location global) with
#       readonly, repos, labels, planning   RSA 2048 signing keys, import-only, no version yet
#                                           (the App's key is imported later by app-import)
#       state                               symmetric key that encrypts the OpenTofu state and plan
#   - who may use what:
#       environment plan        sign with readonly; encrypt/decrypt with state
#       environment apply       sign with repos, labels, planning; encrypt/decrypt with state
#       environment app-import  create import jobs and import key versions (role tacklerKeyImporter)
# Prints the two repository variables to set in GitHub.
(
set -euo pipefail

: "${PROJECT:?Set PROJECT to the Google Cloud project id, e.g. PROJECT=tackler-123 bash gcp-bootstrap.sh}"
REPO="${REPO:-tunnel49/tackler}"
LOC=global
RING=tackler
SIGNING_KEYS=(readonly repos labels planning)

gcloud config set project "$PROJECT" >/dev/null
NUM=$(gcloud projects describe "$PROJECT" --format='value(projectNumber)')
POOL="projects/$NUM/locations/global/workloadIdentityPools/github"
env_principal() { echo "principalSet://iam.googleapis.com/$POOL/attribute.environment/$1"; }
exists() { "$@" >/dev/null 2>&1; }

echo "== APIs"
gcloud services enable cloudkms.googleapis.com iam.googleapis.com iamcredentials.googleapis.com sts.googleapis.com

echo "== Workload Identity: pool github, provider tackler (only $REPO, only main)"
exists gcloud iam workload-identity-pools describe github --location=global ||
  gcloud iam workload-identity-pools create github --location=global --display-name="GitHub Actions"
exists gcloud iam workload-identity-pools providers describe tackler --location=global --workload-identity-pool=github ||
  gcloud iam workload-identity-pools providers create-oidc tackler \
    --location=global --workload-identity-pool=github --display-name="tackler" \
    --issuer-uri="https://token.actions.githubusercontent.com" \
    --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.environment=assertion.environment,attribute.ref=assertion.ref" \
    --attribute-condition="assertion.repository == '$REPO' && assertion.ref == 'refs/heads/main'"

echo "== Key ring $RING and keys"
exists gcloud kms keyrings describe "$RING" --location="$LOC" ||
  gcloud kms keyrings create "$RING" --location="$LOC"
for k in "${SIGNING_KEYS[@]}"; do
  exists gcloud kms keys describe "$k" --keyring="$RING" --location="$LOC" ||
    gcloud kms keys create "$k" --keyring="$RING" --location="$LOC" \
      --purpose=asymmetric-signing --default-algorithm=rsa-sign-pkcs1-2048-sha256 \
      --protection-level=software --import-only --skip-initial-version-creation
done
exists gcloud kms keys describe state --keyring="$RING" --location="$LOC" ||
  gcloud kms keys create state --keyring="$RING" --location="$LOC" \
    --purpose=encryption --protection-level=software

echo "== Who may use what"
bind_key() {  # bind_key <key> <environment> <role>
  gcloud kms keys add-iam-policy-binding "$1" --keyring="$RING" --location="$LOC" \
    --member="$(env_principal "$2")" --role="$3" >/dev/null
  echo "  $2: $3 on $1"
}
bind_key readonly plan roles/cloudkms.signer
for k in repos labels planning; do bind_key "$k" apply roles/cloudkms.signer; done
bind_key state plan roles/cloudkms.cryptoKeyEncrypterDecrypter
bind_key state apply roles/cloudkms.cryptoKeyEncrypterDecrypter

exists gcloud iam roles describe tacklerKeyImporter --project="$PROJECT" ||
  gcloud iam roles create tacklerKeyImporter --project="$PROJECT" \
    --title="tackler key importer" \
    --description="Import a GitHub App key into an import-only KMS key; cannot sign, decrypt or destroy" \
    --permissions=cloudkms.importJobs.create,cloudkms.importJobs.get,cloudkms.importJobs.useToImport,cloudkms.cryptoKeys.get,cloudkms.cryptoKeyVersions.create,cloudkms.cryptoKeyVersions.get,cloudkms.cryptoKeyVersions.list
gcloud kms keyrings add-iam-policy-binding "$RING" --location="$LOC" \
  --member="$(env_principal app-import)" --role="projects/$PROJECT/roles/tacklerKeyImporter" >/dev/null
echo "  app-import: tacklerKeyImporter on key ring $RING"

cat <<EOF

Done. In GitHub: tunnel49/tackler → Settings → Secrets and variables → Actions → Variables →
New repository variable, twice:

  GCP_WIF_PROVIDER   $POOL/providers/tackler
  GCP_KMS_KEYRING    projects/$PROJECT/locations/$LOC/keyRings/$RING
EOF
)
