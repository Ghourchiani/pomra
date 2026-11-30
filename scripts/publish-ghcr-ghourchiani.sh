#!/usr/bin/env bash
# Push Pomra image to ghcr.io/ghourchiani/pomra (+ legacy mirror under personal login).
# Requires: org `ghourchiani` exists and you are owner; docker logged into ghcr.io.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ORG="${POMRA_GHCR_ORG:-ghourchiani}"
LEGACY="${POMRA_GHCR_LEGACY:-btf-kabir-2020}"
VER="${1:-0.1.0}"

if ! curl -fsS "https://api.github.com/users/${ORG}" | grep -q '"Organization"'; then
  echo "FAIL: GitHub org '${ORG}' not found."
  echo "Create once (free): https://github.com/account/organizations/new?plan=free"
  echo "  Organization name: ${ORG}"
  echo "Then re-run: bash scripts/publish-ghcr-ghourchiani.sh ${VER}"
  exit 2
fi

echo "$(gh auth token)" | docker login ghcr.io -u "$(gh api user --jq .login)" --password-stdin >/dev/null

cd "$ROOT"
docker buildx build --provenance=false --sbom=false \
  -t "ghcr.io/${ORG}/pomra:${VER}" \
  -t "ghcr.io/${ORG}/pomra:latest" \
  -t "ghcr.io/${LEGACY}/pomra:${VER}" \
  -t "ghcr.io/${LEGACY}/pomra:latest" \
  --push .

echo "OK · docker pull ghcr.io/${ORG}/pomra:${VER}"
